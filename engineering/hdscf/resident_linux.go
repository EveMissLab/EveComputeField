//go:build linux

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

// Each exchange is a bounded, canonical frame. EOF at a frame boundary is the
// only clean shutdown. Never interpret the stream as commands or shell input.
func readResidentFrame(r io.Reader, v any) error {
	var h [4]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return err
	}
	n := binary.BigEndian.Uint32(h[:])
	if n == 0 || n > maxWire {
		return fmt.Errorf("RESIDENT_FRAME_LIMIT")
	}
	b := make([]byte, int(n))
	if _, err := io.ReadFull(r, b); err != nil {
		if err == io.EOF {
			return io.ErrUnexpectedEOF
		}
		return err
	}
	return readCanonical(bytes.NewReader(b), v, maxWire)
}
func writeResidentFrame(w io.Writer, v any) error {
	b := canonical(v)
	if len(b) == 0 || len(b) > maxWire {
		return fmt.Errorf("RESIDENT_FRAME_LIMIT")
	}
	var h [4]byte
	binary.BigEndian.PutUint32(h[:], uint32(len(b)))
	for _, p := range [][]byte{h[:], b} {
		n, e := w.Write(p)
		if e != nil {
			return e
		}
		if n != len(p) {
			return io.ErrShortWrite
		}
	}
	return nil
}

// The resident is grant-scoped and serial. Each job still claims against the
// current complete authority (including both anchors), and retains fd3 to exit.
func residentLoop(in io.Reader, out io.Writer, f *os.File, hook func(int, FencedWork, FencedReply) error) error {
	var first FencedWork
	for i := 0; ; i++ {
		var w FencedWork
		err := readResidentFrame(in, &w)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if i >= 8 {
			return fmt.Errorf("RESIDENT_EXCHANGE_LIMIT")
		}
		if i == 0 {
			first = w
		} else if w.Root != first.Root || w.Grant != first.Grant || w.Fence != first.Fence || (w.Prime == nil) != (first.Prime == nil) || (w.DAG == nil) != (first.DAG == nil) || (w.Matrix == nil) != (first.Matrix == nil) {
			return fmt.Errorf("RESIDENT_SCOPE")
		}
		// A v3 worker must not become a resident writer. Check under the normal locks.
		v, err := journalWorkerFor(w, f, nil, anchoredAuthorityProtocol)
		if err != nil {
			return err
		}
		if hook != nil {
			if err = hook(i, w, v); err != nil {
				return err
			}
		}
		if err = writeResidentFrame(out, v); err != nil {
			return err
		}
	}
}
func residentWorkerIO(in io.Reader, out io.Writer) error {
	f := os.NewFile(3, "resident-fence")
	if f == nil {
		return fmt.Errorf("RESIDENT_FD")
	}
	inheritedFence = f
	return residentLoop(in, out, f, nil)
}

type residentProcess struct {
	ctx            context.Context
	ss             *fenceSession
	backend        authorityChildSpec
	accounting     *childAccounting
	cmd            *exec.Cmd
	in             io.WriteCloser
	out            io.ReadCloser
	pid, exchanges int
	closed         bool
	closeErr       error
}

func (p *residentProcess) exchange(w FencedWork) (FencedReply, int, error) {
	var v FencedReply
	if p.closed {
		return v, 0, fmt.Errorf("RESIDENT_CLOSED")
	}
	if _, e := fencePermitFor(p.ss.root, p.ss.reservation.Grant, p.ss.fence, p.ss.file, anchoredAuthorityProtocol); e != nil {
		return v, 0, e
	}
	if p.cmd == nil {
		args, env := p.backend.PrimeArgs, p.backend.PrimeEnv
		if w.DAG != nil {
			args, env = p.backend.DAGArgs, p.backend.DAGEnv
		}
		c := exec.CommandContext(p.ctx, p.backend.Exe, args...)
		c.Env = env
		c.ExtraFiles = []*os.File{p.ss.file}
		c.Stderr = &limitBuffer{max: 8192}
		c.WaitDelay = 2 * time.Second
		in, e := c.StdinPipe()
		if e != nil {
			return v, 0, e
		}
		out, e := c.StdoutPipe()
		if e != nil {
			in.Close()
			return v, 0, e
		}
		if e = c.Start(); e != nil {
			in.Close()
			out.Close()
			return v, 0, e
		}
		p.cmd, p.in, p.out, p.pid = c, in, out, c.Process.Pid
		p.accounting.launched.Add(1)
	}
	p.exchanges++
	if e := writeResidentFrame(p.in, w); e != nil {
		return v, p.pid, e
	}
	if e := readResidentFrame(p.out, &v); e != nil {
		return v, p.pid, e
	}
	if v.Grant != w.Grant || v.Fence != w.Fence {
		return v, p.pid, fmt.Errorf("RESIDENT_REPLY_ID")
	}
	// The normal VERIFIED reducer checks this PID against durable CLAIM and the
	// actual full reply; the process remains live until explicit shutdown/Wait.
	return v, p.pid, nil
}
func (p *residentProcess) close(abort bool) error {
	if p.closed {
		return p.closeErr
	}
	p.closed = true
	if p.cmd == nil {
		return nil
	}
	if abort {
		_ = p.cmd.Process.Kill()
	}
	if e := p.in.Close(); e != nil && !abort {
		p.closeErr = e
		_ = p.cmd.Process.Kill()
	}
	if !abort && p.closeErr == nil {
		var b [1]byte
		n, e := p.out.Read(b[:])
		if n != 0 || e != io.EOF {
			p.closeErr = fmt.Errorf("RESIDENT_TRAILING_OR_IO")
			_ = p.cmd.Process.Kill()
		}
	}
	_ = p.out.Close()
	e := p.cmd.Wait()
	if p.cmd.ProcessState != nil {
		p.accounting.reaped.Add(1)
	} else {
		p.closeErr = fmt.Errorf("RESIDENT_UNREAPED")
	}
	if p.closeErr == nil && e != nil {
		p.closeErr = e
	}
	return p.closeErr
}
func productionResidentChild() (authorityChildSpec, error) {
	e, err := os.Executable()
	return authorityChildSpec{Exe: e, PrimeArgs: []string{"authority-journal-resident-worker"}, DAGArgs: []string{"authority-journal-resident-worker"}}, err
}
func runResident(ctx context.Context, root, g string, b authorityChildSpec, hook func(string)) (GrantView, error) {
	return runJournalMode(ctx, root, g, b, hook, true)
}
