package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_TEST_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	if os.Getenv("HDSCF_TEST_FAIL") != "" {
		var w WorkerRequest
		if readCanonical(os.Stdin, &w, maxWire) != nil {
			os.Exit(18)
		}
		r, err := worker(w)
		if err != nil {
			os.Exit(19)
		}
		if fmt.Sprint(w.Job.Shard) == os.Getenv("HDSCF_TEST_FAIL") {
			os.Exit(17)
		}
		_, _ = os.Stdout.Write(canonical(r))
		os.Exit(0)
	}
	if workerIO(os.Stdin, os.Stdout) != nil {
		os.Exit(18)
	}
	os.Exit(0)
}
func realChild(t *testing.T, fail string) launchFunc {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return childLaunch(exe, []string{"-test.run=^TestWorkerHelper$"}, append(os.Environ(), "HDSCF_TEST_CHILD=1", "HDSCF_TEST_FAIL="+fail, "GORACE=atexit_sleep_ms=0"))
}
func TestRealExecution(t *testing.T) {
	q := sampleRequest()
	q.N = 100000
	e := mustPlan(t, q)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var live, peak, launched atomic.Int32
	launch := realChild(t, "")
	r, err := execute(ctx, q, e, func(c context.Context, w WorkerRequest) (Reply, int, error) {
		launched.Add(1)
		v := live.Add(1)
		for {
			old := peak.Load()
			if old >= v || peak.CompareAndSwap(old, v) {
				break
			}
		}
		defer live.Add(-1)
		return launch(c, w)
	})
	if err != nil {
		t.Fatal(err)
	}
	if r.Body.Count != 9592 || r.Body.Sum != 454396537 || r.Body.BitmapSHA != "32f9f807dbaf0a49441275b2f91e1e92d852e663b4b35219be0cc30a2f81e2db" {
		t.Fatal("output")
	}
	if launched.Load() != 8 || live.Load() != 0 || peak.Load() > 4 {
		t.Fatal("worker bound")
	}
	if err := CheckResult(q, e, *r); err != nil {
		t.Fatal(err)
	}
	t.Logf("actual_children=%d peak_supervised_launches=%d count=%d", launched.Load(), peak.Load(), r.Body.Count)
}
func TestRealChildFailure(t *testing.T) {
	q := sampleRequest()
	q.N = 128
	q.Workers = 1
	q.MaxPhases = 11
	e := mustPlan(t, q)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var launched atomic.Int32
	launch := realChild(t, "1")
	r, err := execute(ctx, q, e, func(c context.Context, w WorkerRequest) (Reply, int, error) { launched.Add(1); return launch(c, w) })
	if r != nil || err == nil || !strings.Contains(err.Error(), "exit status 17") || launched.Load() != 2 {
		t.Fatalf("r=%v err=%v launched=%d", r != nil, err, launched.Load())
	}
	t.Log("actual_exit=17; no result; subsequent waves not dispatched")
}
func TestReplyMutations(t *testing.T) {
	q := sampleRequest()
	q.N = 128
	e := mustPlan(t, q)
	j := e.Body.Jobs[0]
	r, err := worker(WorkerRequest{e, j})
	if err != nil {
		t.Fatal(err)
	}
	ref := reference(q.N)
	if err = checkReply(e, j, r, r.PID, ref); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		mutate func(*Reply)
	}{{"pid", func(r *Reply) { r.PID++ }}, {"digest", func(r *Reply) { r.EnvelopeDigest = "old" }}, {"epoch", func(r *Reply) { r.Job.Epoch++ }}, {"execution", func(r *Reply) { r.Job.Execution = "other" }}, {"grant", func(r *Reply) { r.Job.Grant = "other" }}, {"attempt", func(r *Reply) { r.Job.Attempt = "other" }}, {"shard", func(r *Reply) { r.Job.Shard++ }}, {"range", func(r *Reply) { r.Job.Hi-- }}, {"content", func(r *Reply) { r.Bitmap[0] ^= 1; r.BitmapSHA = digest(r.Bitmap) }}, {"truncated", func(r *Reply) { r.Bitmap = r.Bitmap[1:]; r.BitmapSHA = digest(r.Bitmap) }}, {"checksum", func(r *Reply) { r.BitmapSHA = "bad" }}} {
		t.Run(c.name, func(t *testing.T) {
			bad := copyJSON(r)
			c.mutate(&bad)
			if checkReply(e, j, bad, r.PID, ref) == nil {
				t.Fatal("accepted")
			}
		})
	}
	bad := j
	bad.Attempt = "old"
	if _, err := worker(WorkerRequest{e, bad}); err == nil {
		t.Fatal("worker accepted unbound job")
	}
}
func TestResultMutations(t *testing.T) {
	q := sampleRequest()
	q.N = 128
	e := mustPlan(t, q)
	r, err := execute(context.Background(), q, e, func(_ context.Context, w WorkerRequest) (Reply, int, error) {
		r, err := worker(w)
		return r, r.PID, err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		mutate func(*ResultBody)
	}{{"epoch", func(b *ResultBody) { b.Epoch++ }}, {"evidence", func(b *ResultBody) { b.Evidence = "AUDITED" }}, {"envelope", func(b *ResultBody) { b.EnvelopeDigest = "old" }}, {"wrong-value-rehashed", func(b *ResultBody) { b.Bitmap[0] ^= 1; b.BitmapSHA = digest(b.Bitmap) }}, {"missing-output", func(b *ResultBody) { b.Bitmap = nil; b.BitmapSHA = digest(nil) }}, {"count", func(b *ResultBody) { b.Count++ }}, {"sum", func(b *ResultBody) { b.Sum++ }}, {"missing-receipt", func(b *ResultBody) { b.Receipts = b.Receipts[1:] }}, {"duplicate-receipt", func(b *ResultBody) { b.Receipts[1] = b.Receipts[0] }}, {"receipt-attempt", func(b *ResultBody) { b.Receipts[0].Job.Attempt = "old" }}, {"receipt-sha", func(b *ResultBody) { b.Receipts[0].BitmapSHA = "wrong" }}} {
		t.Run(c.name, func(t *testing.T) {
			bad := copyJSON(*r)
			c.mutate(&bad.Body)
			bad.Digest = digest(canonical(bad.Body))
			if CheckResult(q, e, bad) == nil {
				t.Fatal("accepted")
			}
		})
	}
	// The offline verifier cannot authenticate a historical PID. Preserve this boundary.
	b := copyJSON(*r)
	b.Body.Receipts[0].PID++
	b.Digest = digest(canonical(b.Body))
	if CheckResult(q, e, b) != nil {
		t.Fatal("offline numerical evidence must not pretend to authenticate PID")
	}
	t.Log("offline PID provenance NOT established")
}
func TestCancelledBeforeDispatch(t *testing.T) {
	q := sampleRequest()
	e := mustPlan(t, q)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	r, err := execute(ctx, q, e, func(context.Context, WorkerRequest) (Reply, int, error) { calls++; return Reply{}, 0, nil })
	if r != nil || err == nil || calls != 0 {
		t.Fatal("cancel")
	}
}
