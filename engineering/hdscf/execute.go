package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"
)

type WorkerRequest struct {
	Envelope Envelope `json:"envelope"`
	Job      Job      `json:"job"`
}
type Reply struct {
	EnvelopeDigest string `json:"envelope_digest"`
	Job            Job    `json:"job"`
	PID            int    `json:"pid"`
	Bitmap         []byte `json:"bitmap"`
	BitmapSHA      string `json:"bitmap_sha256"`
}
type Receipt struct {
	Job       Job    `json:"job"`
	PID       int    `json:"pid"`
	BitmapSHA string `json:"bitmap_sha256"`
}
type ResultBody struct {
	EnvelopeDigest string    `json:"envelope_digest"`
	Field          string    `json:"field"`
	Epoch          int       `json:"epoch"`
	Execution      string    `json:"execution"`
	Verifier       string    `json:"verifier"`
	Evidence       string    `json:"evidence"`
	Bitmap         []byte    `json:"bitmap"`
	BitmapSHA      string    `json:"bitmap_sha256"`
	Count          int       `json:"count"`
	Sum            int64     `json:"sum"`
	Receipts       []Receipt `json:"receipts"`
}
type Result struct {
	Body   ResultBody `json:"body"`
	Digest string     `json:"digest"`
}

// segment uses Eratosthenes base primes; 0 = prime, 1 = not prime.
func segment(j Job) []byte {
	a := make([]byte, j.Hi-j.Lo)
	root := 0
	for (root+1)*(root+1) < j.Hi {
		root++
	}
	base := make([]bool, root+1)
	for p := 2; p <= root; p++ {
		if base[p] {
			continue
		}
		for k := p * p; k <= root; k += p {
			base[k] = true
		}
		start := ((j.Lo + p - 1) / p) * p
		if start < p*p {
			start = p * p
		}
		for k := start; k < j.Hi; k += p {
			a[k-j.Lo] = 1
		}
	}
	for k := j.Lo; k < j.Hi && k < 2; k++ {
		a[k-j.Lo] = 1
	}
	return a
}

// reference is a separate Euler linear sieve, not a worker-supplied checksum.
func reference(n int) []byte {
	a := make([]byte, n)
	a[0] = 1
	a[1] = 1
	ps := []int{}
	for i := 2; i < n; i++ {
		if a[i] == 0 {
			ps = append(ps, i)
		}
		for _, p := range ps {
			if p > (n-1)/i {
				break
			}
			a[i*p] = 1
			if i%p == 0 {
				break
			}
		}
	}
	return a
}
func totals(b []byte) (int, int64) {
	n := 0
	var s int64
	for i, v := range b {
		if v == 0 {
			n++
			s += int64(i)
		}
	}
	return n, s
}
func worker(w WorkerRequest) (Reply, error) {
	e := w.Envelope
	j := w.Job
	if err := Bind(e.Body.Request, e); err != nil {
		return Reply{}, err
	}
	if j.Shard < 0 || j.Shard >= len(e.Body.Jobs) || j != e.Body.Jobs[j.Shard] {
		return Reply{}, fmt.Errorf("WORKER_JOB_MISMATCH")
	}
	b := segment(j)
	return Reply{e.Digest, j, os.Getpid(), b, digest(b)}, nil
}
func workerIO(in io.Reader, out io.Writer) error {
	var w WorkerRequest
	if err := readCanonical(in, &w, maxWire); err != nil {
		return err
	}
	r, err := worker(w)
	if err != nil {
		return err
	}
	_, err = out.Write(canonical(r))
	return err
}

type limitBuffer struct {
	b   bytes.Buffer
	max int
}

func (w *limitBuffer) Write(p []byte) (int, error) {
	if len(p) > w.max-w.b.Len() {
		return 0, fmt.Errorf("OUTPUT_LIMIT")
	}
	return w.b.Write(p)
}

type launchFunc func(context.Context, WorkerRequest) (Reply, int, error)

// childLaunch directly invokes the same trusted executable; no shell or arbitrary code input.
func childLaunch(exe string, args []string, env []string) launchFunc {
	return func(ctx context.Context, w WorkerRequest) (Reply, int, error) {
		cmd := exec.CommandContext(ctx, exe, args...)
		if env != nil {
			cmd.Env = env
		}
		cmd.Stdin = bytes.NewReader(canonical(w))
		out := limitBuffer{max: maxWire}
		stderr := limitBuffer{max: 8192}
		cmd.Stdout = &out
		cmd.Stderr = &stderr
		cmd.WaitDelay = 2 * time.Second
		if err := cmd.Start(); err != nil {
			return Reply{}, 0, err
		}
		pid := cmd.Process.Pid
		if err := cmd.Wait(); err != nil {
			return Reply{}, pid, fmt.Errorf("CHILD_WAIT: %w", err)
		}
		var r Reply
		if err := readCanonical(&out.b, &r, maxWire); err != nil {
			return Reply{}, pid, err
		}
		return r, pid, nil
	}
}
func checkReply(e Envelope, j Job, r Reply, pid int, ref []byte) error {
	if pid <= 0 || r.PID != pid || r.Job != j || r.EnvelopeDigest != e.Digest {
		return fmt.Errorf("REPLY_IDENTITY")
	}
	if len(r.Bitmap) != j.Hi-j.Lo || r.BitmapSHA != digest(r.Bitmap) || !bytes.Equal(r.Bitmap, ref[j.Lo:j.Hi]) {
		return fmt.Errorf("REPLY_CONTENT")
	}
	return nil
}

// Execute is the only supervisor dispatch path. A failed wave is joined before return.
// Neither the envelope hash nor a local PID is a remote authentication mechanism.
func execute(ctx context.Context, q Request, e Envelope, launch launchFunc) (*Result, error) {
	if err := Bind(q, e); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ref := reference(q.N)
	output := make([]byte, q.N)
	rows := make([]Receipt, q.Shards)
	for start := 0; start < q.Shards; start += q.Workers {
		end := start + q.Workers
		if end > q.Shards {
			end = q.Shards
		}
		errs := make([]error, end-start)
		wave, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		for i := start; i < end; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				j := e.Body.Jobs[i]
				r, pid, err := launch(wave, WorkerRequest{e, j})
				if err == nil {
					err = checkReply(e, j, r, pid, ref)
				}
				if err != nil {
					errs[i-start] = err
					cancel()
					return
				}
				copy(output[j.Lo:j.Hi], r.Bitmap)
				rows[i] = Receipt{j, pid, r.BitmapSHA}
			}(i)
		}
		wg.Wait()
		cancel()
		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	n, s := totals(output)
	b := ResultBody{e.Digest, q.Field, q.Epoch, q.Execution, verifier, "EXACT_IN_SCOPE", output, digest(output), n, s, rows}
	result := &Result{b, digest(canonical(b))}
	if err := CheckResult(q, e, *result); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// CheckResult verifies the complete output and expected receipt coverage. Historical
// PID provenance still depends on the trusted live supervisor, not offline JSON.
func CheckResult(q Request, e Envelope, r Result) error {
	if err := Bind(q, e); err != nil {
		return err
	}
	b := r.Body
	if r.Digest != digest(canonical(b)) || b.EnvelopeDigest != e.Digest || b.Field != q.Field || b.Epoch != q.Epoch || b.Execution != q.Execution || b.Verifier != verifier || b.Evidence != "EXACT_IN_SCOPE" {
		return fmt.Errorf("RESULT_IDENTITY")
	}
	if len(b.Bitmap) != q.N || b.BitmapSHA != digest(b.Bitmap) || !bytes.Equal(b.Bitmap, reference(q.N)) {
		return fmt.Errorf("RESULT_CONTENT")
	}
	n, s := totals(b.Bitmap)
	if b.Count != n || b.Sum != s || len(b.Receipts) != len(e.Body.Jobs) {
		return fmt.Errorf("RESULT_COVERAGE")
	}
	for i, j := range e.Body.Jobs {
		a := b.Receipts[i]
		if a.Job != j || a.PID <= 0 || a.BitmapSHA != digest(b.Bitmap[j.Lo:j.Hi]) {
			return fmt.Errorf("RECEIPT_MISMATCH")
		}
	}
	return nil
}
