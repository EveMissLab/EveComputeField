//go:build linux

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// Closing descriptors, NEVER LOCK_UN: all child copies refer to the same OFD.
// Only these cooperating trusted direct worker processes are covered.
type fenceSession struct {
	reservation Reservation
	fence       ExecutionFence
	file        *os.File
	root        string
}

func statFence(f *os.File) (uint64, uint64, error) {
	var st syscall.Stat_t
	if err := syscall.Fstat(int(f.Fd()), &st); err != nil {
		return 0, 0, err
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFREG || st.Nlink != 1 {
		return 0, 0, fmt.Errorf("FENCE_FILE_TYPE")
	}
	return uint64(st.Dev), st.Ino, nil
}
func openFence(root, g string) (*os.File, error) {
	return os.OpenFile(filepath.Join(root, fenceName(g)), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
}
func tryFenceLock(f *os.File) error {
	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == syscall.EINTR {
			continue
		}
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return fmt.Errorf("FENCE_BUSY")
		}
		return err
	}
}
func readMarker(f *os.File) (FenceMarker, error) {
	var m FenceMarker
	_, err := f.Seek(0, io.SeekStart)
	if err == nil {
		err = readCanonical(f, &m, 4096)
	}
	return m, err
}
func checkFenceFile(f *os.File, c AuthorityConfig, r Reservation, x ExecutionFence) error {
	dev, ino, err := statFence(f)
	if err != nil {
		return err
	}
	if dev != x.Device || ino != x.Inode {
		return fmt.Errorf("FENCE_INODE_MISMATCH")
	}
	// ReadAt avoids racing shared OFD offsets across multiple child processes.
	st, err := f.Stat()
	if err != nil || st.Size() < 1 || st.Size() > 4096 {
		return fmt.Errorf("FENCE_MARKER_SIZE")
	}
	b := make([]byte, int(st.Size()))
	if _, err = f.ReadAt(b, 0); err != nil {
		return err
	}
	var m FenceMarker
	if err = readCanonical(bytes.NewReader(b), &m, 4096); err != nil {
		return err
	}
	if m != (FenceMarker{c.ID, r.Grant, r.EnvelopeDigest, x.Token}) {
		return fmt.Errorf("FENCE_MARKER_MISMATCH")
	}
	return nil
}
func startFenced(root, g string, hook func(string)) (*fenceSession, error) {
	return startFencedFor(root, g, fencedAuthorityProtocol, hook)
}
func startFencedFor(root, g, proto string, hook func(string)) (*fenceSession, error) {
	var ss *fenceSession
	err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if !matchesProtocol(s.Config.Protocol, proto) || e == nil || e.State != "RESERVED" || s.Tick >= e.Reservation.Until {
			return fmt.Errorf("FENCE_START_STATE")
		}
		r := e.Reservation
		p := filepath.Join(root, fenceName(g))
		var nonce [32]byte
		if _, err := os.Lstat(p); os.IsNotExist(err) {
			if _, err = rand.Read(nonce[:]); err != nil {
				return err
			}
			if err = immutable(p, FenceMarker{s.Config.ID, g, r.EnvelopeDigest, hex.EncodeToString(nonce[:])}); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		f, err := openFence(root, g)
		if err != nil {
			return err
		}
		keep := false
		defer func() {
			if !keep {
				f.Close()
			}
		}()
		if err = tryFenceLock(f); err != nil {
			return err
		}
		dev, ino, err := statFence(f)
		if err != nil {
			return err
		}
		m, err := readMarker(f)
		if err != nil {
			return err
		}
		x := ExecutionFence{m.Token, dev, ino, s.Seq + 1}
		if !validFence(&x) {
			return fmt.Errorf("FENCE_ID_INVALID")
		}
		if err = checkFenceFile(f, s.Config, r, x); err != nil {
			return err
		}
		// The file and START record are synced before any worker can be spawned.
		if err = appendAuthority(root, s, AuthorityEvent{Kind: "START", Grant: g, Fence: &x}, hook); err != nil {
			return err
		}
		ss = &fenceSession{r, x, f, root}
		keep = true
		return nil
	})
	return ss, err
}
func fencePermit(root, g string, x ExecutionFence, f *os.File) (Reservation, error) {
	return fencePermitFor(root, g, x, f, fencedAuthorityProtocol)
}
func fencePermitFor(root, g string, x ExecutionFence, f *os.File, proto string) (Reservation, error) {
	var r Reservation
	err := withAuthority(root, func(s *authorityState) error {
		e, err := permitLocked(s, root, g, x, f, proto)
		if err == nil {
			r = e.Reservation
		}
		return err
	})
	return r, err
}
func permitLocked(s *authorityState, root, g string, x ExecutionFence, f *os.File, proto string) (*AuthorityEntry, error) {
	e := s.entry(g)
	if !matchesProtocol(s.Config.Protocol, proto) || e == nil || e.State != "ACTIVE" || e.Fence == nil || *e.Fence != x || s.Tick >= e.Reservation.Until {
		return nil, fmt.Errorf("FENCE_NOT_ACTIVE")
	}
	if err := checkFenceFile(f, s.Config, e.Reservation, x); err != nil {
		return nil, err
	}
	other, err := openFence(root, g)
	if err != nil {
		return nil, err
	}
	defer other.Close()
	if err = checkFenceFile(other, s.Config, e.Reservation, x); err != nil {
		return nil, err
	}
	if err = tryFenceLock(other); err == nil {
		return nil, fmt.Errorf("FENCE_LOCK_NOT_HELD")
	} else if err.Error() != "FENCE_BUSY" {
		return nil, err
	}
	if err = tryFenceLock(f); err != nil {
		return nil, fmt.Errorf("FENCE_DESCRIPTOR_NOT_OWNER: %w", err)
	}
	return e, nil
}
func fenceAuthority(root, g string) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if !isFencedProtocol(s.Config.Protocol) || e == nil || e.Fence == nil {
			return fmt.Errorf("FENCE_STATE")
		}
		if e.State == "STOPPING" || e.State == "RECOVERED" {
			v = grantView(*e)
			return nil
		}
		if err := appendAuthority(root, s, AuthorityEvent{Kind: "FENCE", Grant: g, Fence: e.Fence}, nil); err != nil {
			return err
		}
		v = grantView(*s.entry(g))
		return nil
	})
	return v, err
}
func recoverFenced(root, g string, hook func(string)) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if !isFencedProtocol(s.Config.Protocol) || e == nil || e.Fence == nil {
			return fmt.Errorf("FENCE_RECOVER_STATE")
		}
		if e.State == "RECOVERED" {
			v = grantView(*e)
			return nil
		}
		if e.State != "STOPPING" {
			return fmt.Errorf("FENCE_RECOVER_STATE")
		}
		f, err := openFence(root, g)
		if err != nil {
			return err
		}
		defer f.Close()
		if err = checkFenceFile(f, s.Config, e.Reservation, *e.Fence); err != nil {
			return err
		}
		if err = tryFenceLock(f); err != nil {
			return err
		}
		// The new OFD owns the lock while the permanent terminal tombstone is published.
		// No fabricated success, historical PID, or launched/reaped counts.
		if err = appendAuthority(root, s, AuthorityEvent{Kind: "RECOVER", Grant: g, Fence: e.Fence}, hook); err != nil {
			return err
		}
		v = grantView(*s.entry(g))
		return nil
	})
	return v, err
}
func finishFenced(ss *fenceSession, c AuthorityCompletion, hook func(string)) (GrantView, error) {
	var v GrantView
	err := withAuthority(ss.root, func(s *authorityState) error {
		e := s.entry(ss.reservation.Grant)
		if e == nil || e.Fence == nil || *e.Fence != ss.fence {
			return fmt.Errorf("FENCE_FINISH_ID")
		}
		if err := checkFenceFile(ss.file, s.Config, e.Reservation, ss.fence); err != nil {
			return err
		}
		if e.State == "STOPPING" {
			c.Outcome = "FAILED"
			c.Reason = "FENCED"
			c.Prime = nil
			c.DAG = nil
			c.Journal = nil
		} else if s.Tick >= e.Reservation.Until && c.Outcome == "SUCCEEDED" {
			c.Outcome = "FAILED"
			c.Reason = "EXPIRED"
			c.Prime = nil
			c.DAG = nil
			c.Journal = nil
		}
		if err := appendAuthority(ss.root, s, AuthorityEvent{Kind: "FINISH", Grant: e.Reservation.Grant, Fence: &ss.fence, Completion: &c}, hook); err != nil {
			return err
		}
		v = grantView(*s.entry(ss.reservation.Grant))
		return nil
	})
	return v, err
}

type FencedWork struct {
	Root   string            `json:"root"`
	Grant  string            `json:"grant"`
	Fence  ExecutionFence    `json:"fence"`
	Prime  *WorkerRequest    `json:"prime"`
	DAG    *DAGWorkerRequest `json:"dag"`
	Matrix *MatrixWork       `json:"matrix,omitempty"`
}
type FencedReply struct {
	Grant  string         `json:"grant"`
	Fence  ExecutionFence `json:"fence"`
	Prime  *Reply         `json:"prime"`
	DAG    *DAGReceipt    `json:"dag"`
	Matrix *MatrixReceipt `json:"matrix,omitempty"`
}

func fencedWorker(w FencedWork, f *os.File) (FencedReply, error) {
	var out FencedReply
	r, err := fencePermit(w.Root, w.Grant, w.Fence, f)
	if err != nil {
		return out, err
	}
	out.Grant = w.Grant
	out.Fence = w.Fence
	if r.Plan.Kind == "prime" && w.Prime != nil && w.DAG == nil && w.Matrix == nil && sameBytes(w.Prime.Envelope, r.Plan.Prime.Envelope) {
		v, e := worker(*w.Prime)
		if e != nil {
			return out, e
		}
		out.Prime = &v
		return out, nil
	}
	if r.Plan.Kind == "dag" && w.DAG != nil && w.Prime == nil && w.Matrix == nil && sameBytes(w.DAG.Envelope, r.Plan.DAG.Envelope) {
		v, e := dagWorker(*w.DAG)
		if e != nil {
			return out, e
		}
		out.DAG = &v
		return out, nil
	}
	return out, fmt.Errorf("FENCE_WORK_SCOPE")
}

var inheritedFence *os.File

func fencedWorkerIO(in io.Reader, out io.Writer) error {
	// fd 3 is inherited from the supervising process; retain until process exit.
	f := os.NewFile(3, "inherited-fence")
	if f == nil {
		return fmt.Errorf("FENCE_FD")
	}
	// Keep the descriptor reachable until kernel process exit. No descendants.
	inheritedFence = f
	var w FencedWork
	if err := readCanonical(in, &w, maxWire); err != nil {
		return err
	}
	v, err := fencedWorker(w, f)
	if err != nil {
		return err
	}
	_, err = out.Write(canonical(v))
	return err
}
func launchFenced(ctx context.Context, ss *fenceSession, w FencedWork, b authorityChildSpec, a *childAccounting) (FencedReply, int, error) {
	return launchFencedFor(ctx, ss, w, b, a, fencedAuthorityProtocol)
}
func launchFencedFor(ctx context.Context, ss *fenceSession, w FencedWork, b authorityChildSpec, a *childAccounting, proto string) (FencedReply, int, error) {
	var r FencedReply
	if _, err := fencePermitFor(ss.root, ss.reservation.Grant, ss.fence, ss.file, proto); err != nil {
		return r, 0, err
	}
	args, env := b.PrimeArgs, b.PrimeEnv
	if w.DAG != nil {
		args, env = b.DAGArgs, b.DAGEnv
	}
	cmd := exec.CommandContext(ctx, b.Exe, args...)
	if env != nil {
		cmd.Env = env
	}
	cmd.ExtraFiles = []*os.File{ss.file}
	cmd.Stdin = bytes.NewReader(canonical(w))
	out := limitBuffer{max: maxWire}
	stderr := limitBuffer{max: 8192}
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return r, 0, err
	}
	a.launched.Add(1)
	pid := cmd.Process.Pid
	err := cmd.Wait()
	if cmd.ProcessState != nil {
		a.reaped.Add(1)
	}
	if err != nil {
		return r, pid, fmt.Errorf("FENCE_CHILD_WAIT: %w", err)
	}
	if cmd.ProcessState == nil {
		return r, pid, fmt.Errorf("FENCE_CHILD_UNCERTAIN")
	}
	if err = readCanonical(&out.b, &r, maxWire); err != nil {
		return r, pid, err
	}
	if r.Grant != w.Grant || r.Fence != w.Fence {
		return r, pid, fmt.Errorf("FENCE_REPLY_ID")
	}
	return r, pid, nil
}
func runFenced(ctx context.Context, root, g string, b authorityChildSpec, hook func(string)) (GrantView, error) {
	if err := ctx.Err(); err != nil {
		return GrantView{}, err
	}
	ss, err := startFenced(root, g, nil)
	if err != nil {
		return GrantView{}, err
	}
	defer ss.file.Close()
	if hook != nil {
		hook("AFTER_START")
	}
	a := &childAccounting{}
	c := AuthorityCompletion{Outcome: "SUCCEEDED"}
	r := ss.reservation
	switch r.Plan.Kind {
	case "prime":
		p := r.Plan.Prime
		c.Prime, err = execute(ctx, p.Request, p.Envelope, func(ctx context.Context, w WorkerRequest) (Reply, int, error) {
			v, pid, e := launchFenced(ctx, ss, FencedWork{Root: root, Grant: g, Fence: ss.fence, Prime: &w}, b, a)
			if e != nil {
				return Reply{}, pid, e
			}
			if v.Prime == nil || v.DAG != nil || v.Matrix != nil {
				return Reply{}, pid, fmt.Errorf("FENCE_REPLY_KIND")
			}
			return *v.Prime, pid, nil
		})
	case "dag":
		p := r.Plan.DAG
		c.DAG, err = executeDAG(ctx, p.Request, p.Envelope, func(ctx context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
			v, pid, e := launchFenced(ctx, ss, FencedWork{Root: root, Grant: g, Fence: ss.fence, DAG: &w}, b, a)
			if e != nil {
				return DAGReceipt{}, pid, e
			}
			if v.DAG == nil || v.Prime != nil || v.Matrix != nil {
				return DAGReceipt{}, pid, fmt.Errorf("FENCE_REPLY_KIND")
			}
			return *v.DAG, pid, nil
		})
	}
	c.Launched, c.Reaped = int(a.launched.Load()), int(a.reaped.Load())
	if c.Launched != c.Reaped {
		return GrantView{}, fmt.Errorf("FENCE_UNREAPED")
	}
	if err != nil {
		c.Outcome = "FAILED"
		c.Reason = "EXECUTION_FAILED"
		c.Prime = nil
		c.DAG = nil
	}
	if hook != nil {
		hook("BEFORE_FINISH")
	}
	v, fe := finishFenced(ss, c, hook)
	if fe != nil {
		return GrantView{}, fe
	}
	if err != nil {
		return v, err
	}
	if v.State != "SUCCEEDED" {
		return v, fmt.Errorf("FENCE_NOT_DELIVERED")
	}
	return v, nil
}
func productionFencedChild() (authorityChildSpec, error) {
	exe, err := os.Executable()
	return authorityChildSpec{Exe: exe, PrimeArgs: []string{"authority-fenced-worker"}, DAGArgs: []string{"authority-fenced-worker"}}, err
}
