package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func recoveryRequest(n int) Request {
	q := sampleRequest()
	q.N = n
	q.Workers = 1
	q.MaxPhases = 11
	q.AllInBudget = 29
	return q
}
func nextRequest(q Request) Request {
	q.Epoch++
	q.Execution = fmt.Sprintf("exec-%d", q.Epoch)
	q.Workers = 4
	return q
}
func policyFor(q Request, budget int) FieldPolicy {
	return FieldPolicy{q.Field, q.N, q.Shards, 4, budget}
}
func stubObserved(fail int) observedLaunch {
	return func(_ context.Context, w WorkerRequest) (Reply, int, bool, error) {
		if w.Job.Shard == fail {
			return Reply{}, os.Getpid(), true, fmt.Errorf("INJECTED_LOCAL_FAILURE")
		}
		r, err := worker(w)
		return r, r.PID, true, err
	}
}
func actualObserved(t *testing.T, fail string) observedLaunch {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return observeChild(exe, []string{"-test.run=^TestWorkerHelper$"}, append(os.Environ(), "HDSCF_TEST_CHILD=1", "HDSCF_TEST_FAIL="+fail, "GORACE=atexit_sleep_ms=0"))
}
func setupFailed(t *testing.T, budget int) (string, Request, Envelope, Adoption) {
	t.Helper()
	root := filepath.Join(t.TempDir(), "field")
	q := recoveryRequest(128)
	e := mustPlan(t, q)
	if err := fieldStart(context.Background(), root, policyFor(q, budget), q, e, stubObserved(1)); err == nil {
		t.Fatal("expected failure")
	}
	next := nextRequest(q)
	ne := mustPlan(t, next)
	a, err := suggest(root, next, ne)
	if budget >= 58 {
		if err != nil {
			t.Fatal(err)
		}
		if len(a.Items) != 1 || a.Items[0].Shard != 0 {
			t.Fatal("fresh coverage")
		}
	}
	return root, next, ne, a
}
func replaceStored(t *testing.T, path string, v any) {
	t.Helper()
	if err := os.WriteFile(path, canonical(v), 0600); err != nil {
		t.Fatal(err)
	}
}
func readT[T any](t *testing.T, path string) T {
	t.Helper()
	var v T
	if err := readStored(path, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// This helper is launched twice by TestTwoCoordinatorProcesses. Its workers
// are separate real child processes. The second coordinator has no in-memory
// state from the first one.
func TestRecoveryCoordinator(t *testing.T) {
	mode := os.Getenv("HDSCF_RECOVERY_COORDINATOR")
	if mode == "" {
		t.Skip("coordinator subprocess entry")
	}
	root := os.Getenv("HDSCF_RECOVERY_ROOT")
	q := recoveryRequest(100000)
	e := mustPlan(t, q)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var calls atomic.Int32
	launch := actualObserved(t, map[string]string{"first": "1", "second": ""}[mode])
	tracked := func(c context.Context, w WorkerRequest) (Reply, int, bool, error) { calls.Add(1); return launch(c, w) }
	if mode == "first" {
		err := fieldStart(ctx, root, policyFor(q, 58), q, e, tracked)
		if err == nil || !strings.Contains(err.Error(), "exit status 17") || calls.Load() != 2 {
			t.Fatalf("err=%v calls=%d", err, calls.Load())
		}
		_, h, err := fieldRead(root)
		if err != nil || last(h).End.Body.State != "FAILED" || len(last(h).Fresh) != 1 {
			t.Fatal("first closure", err)
		}
		t.Logf("coordinator_pid=%d epoch=1 actual_exit=17 launches=%d durable_fresh=1 reserved=29", os.Getpid(), calls.Load())
		return
	}
	if mode != "second" {
		t.Fatal("unknown helper mode")
	}
	q = nextRequest(q)
	e = mustPlan(t, q)
	a, err := suggest(root, q, e)
	if err != nil {
		t.Fatal(err)
	}
	if err = fieldNext(ctx, root, q, e, a, tracked); err != nil {
		t.Fatal(err)
	}
	_, h, err := fieldRead(root)
	if err != nil || len(h) != 2 || last(h).End.Body.State != "SUCCESS" || calls.Load() != 7 || len(last(h).Fresh) != 7 || last(h).Plan.Body.Reserved != 58 {
		t.Fatal("second closure", err, calls.Load())
	}
	r := readT[Recovered](t, filepath.Join(epochDir(root, 2), "result.json"))
	if r.Body.Count != 9592 || r.Body.Sum != 454396537 || r.Body.BitmapSHA != "32f9f807dbaf0a49441275b2f91e1e92d852e663b4b35219be0cc30a2f81e2db" {
		t.Fatal("output")
	}
	a0 := r.Body.Rows[0]
	if a0.Kind != "ADOPT" || a0.Target.Epoch != 2 || a0.Source.Epoch != 1 || a0.Artifact != h[0].Fresh[0].Digest {
		t.Fatal("lineage")
	}
	for _, x := range r.Body.Rows[1:] {
		if x.Kind != "FRESH" || x.Source != x.Target {
			t.Fatal("fresh lineage")
		}
	}
	t.Logf("coordinator_pid=%d epoch=2 launches=%d adopted=1 fresh=7 reserved=58 count=%d", os.Getpid(), calls.Load(), r.Body.Count)
}
func TestTwoCoordinatorProcesses(t *testing.T) {
	root := filepath.Join(t.TempDir(), "field")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	pids := []int{}
	for _, mode := range []string{"first", "second"} {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		cmd := exec.CommandContext(ctx, exe, "-test.run=^TestRecoveryCoordinator$", "-test.v")
		cmd.Env = append(os.Environ(), "HDSCF_RECOVERY_COORDINATOR="+mode, "HDSCF_RECOVERY_ROOT="+root, "GORACE=atexit_sleep_ms=0")
		out, err := cmd.CombinedOutput()
		cancel()
		if err != nil {
			t.Fatalf("%s %v\n%s", mode, err, out)
		}
		pids = append(pids, cmd.Process.Pid)
		t.Logf("%s coordinator pid=%d\n%s", mode, cmd.Process.Pid, out)
	}
	if pids[0] == pids[1] {
		t.Fatal("unexpected PID reuse in experiment")
	}
	_, h, err := fieldRead(root)
	if err != nil || len(h) != 2 {
		t.Fatal(err)
	}
	t.Log("actual_worker_launches=9; new_coordinator=2; adopted=1; complete_bitmap=PASS")
}
func TestAdoptRejectBeforeLaunch(t *testing.T) {
	root, q, e, a := setupFailed(t, 58)
	calls := 0
	never := func(context.Context, WorkerRequest) (Reply, int, bool, error) {
		calls++
		return Reply{}, 0, true, fmt.Errorf("UNEXPECTED_LAUNCH")
	}
	cases := []struct {
		name   string
		mutate func(*Request, *Envelope, *Adoption)
	}{
		{"target", func(_ *Request, _ *Envelope, a *Adoption) { a.Target = "wrong" }}, {"parent", func(_ *Request, _ *Envelope, a *Adoption) { a.Parent = "wrong" }}, {"nil-items", func(_ *Request, _ *Envelope, a *Adoption) { a.Items = nil }}, {"duplicate", func(_ *Request, _ *Envelope, a *Adoption) { a.Items = append(a.Items, a.Items[0]) }}, {"missing-source", func(_ *Request, _ *Envelope, a *Adoption) { a.Items[0].Shard = 1 }}, {"wrong-digest", func(_ *Request, _ *Envelope, a *Adoption) { a.Items[0].Digest = "wrong" }}, {"negative-shard", func(_ *Request, _ *Envelope, a *Adoption) { a.Items[0].Shard = -1 }}, {"shard-overflow", func(_ *Request, _ *Envelope, a *Adoption) { a.Items[0].Shard = 8 }}, {"field", func(q *Request, e *Envelope, a *Adoption) {
			q.Field = "alien"
			*e = mustPlan(t, *q)
			a.Target = e.Digest
		}}, {"input", func(q *Request, e *Envelope, a *Adoption) { q.N++; *e = mustPlan(t, *q); a.Target = e.Digest }}, {"partition", func(q *Request, e *Envelope, a *Adoption) { q.Shards = 4; *e = mustPlan(t, *q); a.Target = e.Digest }}, {"epoch-leap", func(q *Request, e *Envelope, a *Adoption) { q.Epoch++; *e = mustPlan(t, *q); a.Target = e.Digest }}, {"execution-reuse", func(q *Request, e *Envelope, a *Adoption) {
			q.Execution = "exec-1"
			*e = mustPlan(t, *q)
			a.Target = e.Digest
		}}, {"underbudget", func(q *Request, e *Envelope, a *Adoption) { q.AllInBudget = 28 }}, {"envelope-rehash", func(_ *Request, e *Envelope, a *Adoption) {
			e.Body.Claims = e.Body.Claims[1:]
			e.Digest = digest(canonical(e.Body))
			a.Target = e.Digest
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			x, y, z := q, copyJSON(e), copyJSON(a)
			c.mutate(&x, &y, &z)
			if fieldNext(context.Background(), root, x, y, z, never) == nil || calls != 0 {
				t.Fatal("admitted")
			}
			if _, err := os.Stat(epochDir(root, 2)); !os.IsNotExist(err) {
				t.Fatal("mutated field")
			}
			if _, err := os.Stat(filepath.Join(root, "LOCK")); !os.IsNotExist(err) {
				t.Fatal("unexpected lock")
			}
		})
	}
}
func TestFieldBudgetAndAlreadyComplete(t *testing.T) {
	root, q, e, _ := setupFailed(t, 57)
	_, h, err := fieldRead(root)
	if err != nil {
		t.Fatal(err)
	}
	a := Adoption{last(h).End.Digest, e.Digest, last(h).End.Body.Fresh}
	calls := 0
	if err = fieldNext(context.Background(), root, q, e, a, func(context.Context, WorkerRequest) (Reply, int, bool, error) { calls++; return Reply{}, 0, true, nil }); err == nil || err.Error() != "FIELD_BUDGET" || calls != 0 {
		t.Fatal(err, calls)
	}
	root, q, e, a = setupFailed(t, 58)
	if err = fieldNext(context.Background(), root, q, e, a, stubObserved(-1)); err != nil {
		t.Fatal(err)
	}
	n := nextRequest(q)
	ne := mustPlan(t, n)
	if _, err = suggest(root, n, ne); err == nil {
		t.Fatal("completed field reopened")
	}
}
func TestDiskCorruption(t *testing.T) {
	cases := []string{"truncate", "content-rehash", "job-rehash", "plan-rehash", "missing-closure", "extra-file", "symlink", "fresh-coverage", "wrong-source-pid"}
	for _, kind := range cases {
		t.Run(kind, func(t *testing.T) {
			root, q, e, a := setupFailed(t, 58)
			dir := epochDir(root, 1)
			fp := artifactPath(dir, 0)
			cp := filepath.Join(dir, "closed.json")
			switch kind {
			case "truncate":
				if err := os.WriteFile(fp, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			case "content-rehash", "job-rehash", "wrong-source-pid":
				x := readT[Artifact](t, fp)
				if kind == "content-rehash" {
					x.Body.Bitmap[0] ^= 1
					x.Body.BitmapSHA = digest(x.Body.Bitmap)
				} else if kind == "job-rehash" {
					x.Body.Job.Epoch++
				} else {
					x.Body.PID++
				}
				x.Digest = digest(canonical(x.Body))
				replaceStored(t, fp, x)
				c := readT[Closed](t, cp)
				c.Body.Fresh[0].Digest = x.Digest
				c.Digest = digest(canonical(c.Body))
				replaceStored(t, cp, c)
			case "plan-rehash":
				gp := filepath.Join(dir, "plan.json")
				x := readT[Generation](t, gp)
				x.Body.Envelope.Body.Claims = x.Body.Envelope.Body.Claims[:2]
				x.Body.Envelope.Digest = digest(canonical(x.Body.Envelope.Body))
				x.Digest = digest(canonical(x.Body))
				replaceStored(t, gp, x)
			case "missing-closure":
				if err := os.Remove(cp); err != nil {
					t.Fatal(err)
				}
			case "extra-file":
				if err := os.WriteFile(filepath.Join(dir, "extra"), []byte("x"), 0600); err != nil {
					t.Fatal(err)
				}
			case "symlink":
				tmp := filepath.Join(t.TempDir(), "copy.json")
				x := readT[Artifact](t, fp)
				replaceStored(t, tmp, x)
				if err := os.Remove(fp); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(tmp, fp); err != nil {
					t.Fatal(err)
				}
			case "fresh-coverage":
				c := readT[Closed](t, cp)
				c.Body.Fresh = []ArtifactRef{}
				c.Digest = digest(canonical(c.Body))
				replaceStored(t, cp, c)
			}
			calls := 0
			if fieldNext(context.Background(), root, q, e, a, func(context.Context, WorkerRequest) (Reply, int, bool, error) { calls++; return Reply{}, 0, true, nil }) == nil || calls != 0 {
				t.Fatal("corruption admitted")
			}
		})
	}
}
func TestResultLineageTampering(t *testing.T) {
	for _, kind := range []string{"source", "target", "kind", "bitmap", "coverage"} {
		t.Run(kind, func(t *testing.T) {
			root, q, e, a := setupFailed(t, 58)
			if err := fieldNext(context.Background(), root, q, e, a, stubObserved(-1)); err != nil {
				t.Fatal(err)
			}
			rp := filepath.Join(epochDir(root, 2), "result.json")
			r := readT[Recovered](t, rp)
			switch kind {
			case "source":
				r.Body.Rows[0].Source.Epoch = 2
			case "target":
				r.Body.Rows[0].Target.Attempt = "alien"
			case "kind":
				r.Body.Rows[0].Kind = "FRESH"
			case "bitmap":
				r.Body.Bitmap[0] ^= 1
				r.Body.BitmapSHA = digest(r.Body.Bitmap)
			case "coverage":
				r.Body.Rows = r.Body.Rows[1:]
			}
			r.Digest = digest(canonical(r.Body))
			replaceStored(t, rp, r)
			cp := filepath.Join(epochDir(root, 2), "closed.json")
			c := readT[Closed](t, cp)
			c.Body.Result = r.Digest
			c.Digest = digest(canonical(c.Body))
			replaceStored(t, cp, c)
			if _, _, err := fieldRead(root); err == nil {
				t.Fatal("accepted rehashed result")
			}
		})
	}
}
func TestUnknownTerminationQuarantine(t *testing.T) {
	root := filepath.Join(t.TempDir(), "field")
	q := recoveryRequest(128)
	e := mustPlan(t, q)
	err := fieldStart(context.Background(), root, policyFor(q, 58), q, e, func(context.Context, WorkerRequest) (Reply, int, bool, error) {
		return Reply{}, 123, false, fmt.Errorf("UNKNOWN")
	})
	if err == nil || err.Error() != "UNCONFIRMED_CHILD_TERMINATION" {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(root, "LOCK")); err != nil {
		t.Fatal("no lock")
	}
	if _, err = os.Stat(filepath.Join(epochDir(root, 1), "closed.json")); !os.IsNotExist(err) {
		t.Fatal("closed unknown")
	}
	if _, _, err = fieldRead(root); err == nil {
		t.Fatal("read accepted lock")
	}
	n := nextRequest(q)
	ne := mustPlan(t, n)
	a := Adoption{"unknown", ne.Digest, []ArtifactRef{}}
	if fieldNext(context.Background(), root, n, ne, a, stubObserved(-1)) == nil {
		t.Fatal("admitted")
	}
	if err = os.Remove(filepath.Join(root, "LOCK")); err != nil {
		t.Fatal(err)
	} // test-only simulation of a lost lock; never an operator recovery instruction.
	if fieldNext(context.Background(), root, n, ne, a, stubObserved(-1)) == nil {
		t.Fatal("incomplete generation accepted")
	}
}
func TestConcurrentNextLock(t *testing.T) {
	root, q, e, a := setupFailed(t, 58)
	entered, unblock := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	var once atomic.Bool
	go func() {
		done <- fieldNext(context.Background(), root, q, e, a, func(c context.Context, w WorkerRequest) (Reply, int, bool, error) {
			if once.CompareAndSwap(false, true) {
				close(entered)
				<-unblock
			}
			return stubObserved(-1)(c, w)
		})
	}()
	<-entered
	calls := 0
	err := fieldNext(context.Background(), root, q, e, a, func(context.Context, WorkerRequest) (Reply, int, bool, error) { calls++; return Reply{}, 0, true, nil })
	close(unblock)
	first := <-done
	if err == nil || !strings.Contains(err.Error(), "FIELD_LOCKED") || calls != 0 || first != nil {
		t.Fatal(err, calls, first)
	}
}
func TestAllAdoptNoLaunch(t *testing.T) {
	root := filepath.Join(t.TempDir(), "field")
	q := recoveryRequest(128)
	e := mustPlan(t, q)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := fieldStart(ctx, root, policyFor(q, 58), q, e, func(c context.Context, w WorkerRequest) (Reply, int, bool, error) {
		r, p, j, err := stubObserved(-1)(c, w)
		if w.Job.Shard == 7 {
			cancel()
		}
		return r, p, j, err
	})
	if err == nil {
		t.Fatal("expected cancellation")
	}
	n := nextRequest(q)
	ne := mustPlan(t, n)
	a, err := suggest(root, n, ne)
	if err != nil || len(a.Items) != 8 {
		t.Fatal(err)
	}
	calls := 0
	if err = fieldNext(context.Background(), root, n, ne, a, func(context.Context, WorkerRequest) (Reply, int, bool, error) { calls++; return Reply{}, 0, true, nil }); err != nil || calls != 0 {
		t.Fatal(err, calls)
	}
	_, h, err := fieldRead(root)
	if err != nil || last(h).Plan.Body.Reserved != 58 || len(last(h).Fresh) != 0 {
		t.Fatal(err)
	}
	t.Log("all_adopt=8 launches=0; full conservative generation charge retained")
}
func TestImmutablePublication(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.json")
	if err := immutable(path, 1); err != nil {
		t.Fatal(err)
	}
	if err := immutable(path, 2); err == nil {
		t.Fatal("overwrite")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != "1" {
		t.Fatal(err, string(b))
	}
}

// A real abrupt exit after durable plan publication must not be mistaken for
// closure. No worker is launched in this crash-point test.
func TestAbandonedCoordinator(t *testing.T) {
	if root := os.Getenv("HDSCF_ABANDON_ROOT"); root != "" {
		q := recoveryRequest(128)
		e := mustPlan(t, q)
		p := policyFor(q, 58)
		g, err := buildGeneration(p, nil, q, e, Adoption{"", e.Digest, []ArtifactRef{}})
		if err != nil {
			t.Fatal(err)
		}
		if err = os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		if err = acquire(root); err != nil {
			t.Fatal(err)
		}
		if err = immutable(filepath.Join(root, "field.json"), p); err != nil {
			t.Fatal(err)
		}
		d := epochDir(root, 1)
		if err = os.Mkdir(d, 0700); err != nil {
			t.Fatal(err)
		}
		if err = syncDir(root); err != nil {
			t.Fatal(err)
		}
		if err = immutable(filepath.Join(d, "plan.json"), g); err != nil {
			t.Fatal(err)
		}
		os.Exit(23)
	}
	root := filepath.Join(t.TempDir(), "field")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAbandonedCoordinator$")
	cmd.Env = append(os.Environ(), "HDSCF_ABANDON_ROOT="+root, "GORACE=atexit_sleep_ms=0")
	err = cmd.Run()
	x, ok := err.(*exec.ExitError)
	if !ok || x.ExitCode() != 23 {
		t.Fatalf("exit=%v", err)
	}
	if _, _, err = fieldRead(root); err == nil || !strings.Contains(err.Error(), "FIELD_LOCKED") {
		t.Fatal("abandoned coordinator not blocked", err)
	}
	q := nextRequest(recoveryRequest(128))
	e := mustPlan(t, q)
	calls := 0
	a := Adoption{"unknown", e.Digest, []ArtifactRef{}}
	if fieldNext(ctx, root, q, e, a, func(context.Context, WorkerRequest) (Reply, int, bool, error) { calls++; return Reply{}, 0, true, nil }) == nil || calls != 0 {
		t.Fatal("abandoned plan launched")
	}
	t.Log("actual_coordinator_exit=23; lock retained; no automatic recovery; zero new launches")
}

func TestAttemptWavePrefix(t *testing.T) {
	q := recoveryRequest(128)
	q.Workers = 4
	e := mustPlan(t, q)
	old := map[int]Artifact{0: {}, 2: {}}
	r := func(i int, s string) AttemptRow { return AttemptRow{i, 1, s} }
	for _, tc := range []struct {
		name string
		rows []AttemptRow
		ok   bool
	}{
		{"no-attempts", nil, true},
		{"first-wave", []AttemptRow{r(1, "VERIFIED"), r(3, "FAILED")}, true},
		{"partial-wave", []AttemptRow{r(1, "VERIFIED")}, false},
		{"skip-first", []AttemptRow{r(4, "VERIFIED"), r(5, "VERIFIED"), r(6, "VERIFIED"), r(7, "VERIFIED")}, false},
		{"after-failed-wave", []AttemptRow{r(1, "FAILED"), r(3, "VERIFIED"), r(4, "VERIFIED"), r(5, "VERIFIED"), r(6, "VERIFIED"), r(7, "VERIFIED")}, false},
		{"two-complete-waves", []AttemptRow{r(1, "VERIFIED"), r(3, "VERIFIED"), r(4, "VERIFIED"), r(5, "VERIFIED"), r(6, "VERIFIED"), r(7, "FAILED")}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if attemptPrefix(e, old, tc.rows) != tc.ok {
				t.Fatal("wave prefix")
			}
		})
	}
}
func TestFieldEnvelopeCLI(t *testing.T) {
	q := recoveryRequest(128)
	d := t.TempDir()
	qp := filepath.Join(d, "q.json")
	ep := filepath.Join(d, "e.json")
	if err := writeNew(qp, q); err != nil {
		t.Fatal(err)
	}
	if err := cli([]string{"field-envelope", qp, ep}); err != nil {
		t.Fatal(err)
	}
	e := readT[Envelope](t, ep)
	if err := Bind(q, e); err != nil {
		t.Fatal(err)
	}
	if err := cli([]string{"field-envelope", qp, ep}); err == nil {
		t.Fatal("overwrote envelope")
	}
}
