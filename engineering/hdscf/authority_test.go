//go:build linux

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
)

func authSettings(fields ...string) AuthoritySettings {
	sort.Strings(fields)
	s := AuthoritySettings{Units{4, 4, 8, 1000000}, 1000, []FieldAllowance{}}
	for _, f := range fields {
		s.Fields = append(s.Fields, FieldAllowance{f, 1000})
	}
	return s
}
func authRoot(t *testing.T, s AuthoritySettings) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "ledger")
	if err := initAuthority(d, s); err != nil {
		t.Fatal(err)
	}
	return d
}
func primeAuth(t *testing.T, f, x string, epoch, n, shards, workers int) AuthorityPlan {
	t.Helper()
	q := sampleRequest()
	q.Field = f
	q.Execution = x
	q.Epoch = epoch
	q.N = n
	q.Shards = shards
	q.Workers = workers
	q.MaxPhases = 11
	q.AllInBudget = 100
	e, err := Build(q)
	if err != nil {
		t.Fatal(err)
	}
	return AuthorityPlan{Kind: "prime", Prime: &PrimePlan{q, e}}
}
func dagAuth(t *testing.T, f, x string, epoch int) AuthorityPlan {
	t.Helper()
	q := sampleDAG()
	q.Field = f
	q.Execution = x
	q.Epoch = epoch
	e, err := BuildDAG(q)
	if err != nil {
		t.Fatal(err)
	}
	return AuthorityPlan{Kind: "dag", DAG: &IntegerDAGPlan{q, e}}
}
func mustReserve(t *testing.T, d string, p AuthorityPlan, until int) GrantView {
	t.Helper()
	v, e := reserveAuthority(d, p, until, nil)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func mustStatus(t *testing.T, d string) AuthorityView {
	t.Helper()
	v, e := statusAuthority(d)
	if e != nil {
		t.Fatal(e)
	}
	return v
}
func mustErr(t *testing.T, e error, s string) {
	t.Helper()
	if e == nil || !strings.Contains(e.Error(), s) {
		t.Fatalf("wanted %s got %v", s, e)
	}
}
func testAuthBackend(t *testing.T, failPrime, failDAG string) authorityChildSpec {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	return authorityChildSpec{exe, []string{"-test.run=^TestWorkerHelper$"}, append(os.Environ(), "HDSCF_TEST_CHILD=1", "HDSCF_TEST_FAIL="+failPrime, "GORACE=atexit_sleep_ms=0"), []string{"-test.run=^TestDAGWorkerHelper$"}, append(os.Environ(), "HDSCF_DAG_TEST_CHILD=1", "HDSCF_DAG_TEST_FAIL="+failDAG, "GORACE=atexit_sleep_ms=0")}
}
func runAuth(t *testing.T, d, g string, b authorityChildSpec) (GrantView, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return runAuthority(ctx, d, g, b)
}

func TestAuthorityCapacityAndBudget(t *testing.T) {
	for _, tc := range []struct {
		name     string
		settings func() AuthoritySettings
		want     string
	}{
		{"workers", func() AuthoritySettings { s := authSettings("a", "b"); s.Capacity.Workers = 4; return s }, "AUTH_CAPACITY"},
		{"ipc", func() AuthoritySettings { s := authSettings("a", "b"); s.Capacity.IPC = 3; return s }, "AUTH_CAPACITY"},
		{"retained-bytes", func() AuthoritySettings { s := authSettings("a", "b"); s.Capacity.RetainedBytes = 1000; return s }, "AUTH_CAPACITY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := tc.settings()
			d := authRoot(t, s)
			p := primeAuth(t, "a", "prime-a", 1, 600, 4, 2)
			b := primeAuth(t, "b", "prime-b", 1, 600, 4, 2)
			if tc.name == "workers" {
				b = dagAuth(t, "b", "dag-b", 1)
			}
			mustReserve(t, d, p, 10)
			before := mustStatus(t, d)
			_, err := reserveAuthority(d, b, 20, nil)
			mustErr(t, err, tc.want)
			if !sameBytes(before, mustStatus(t, d)) {
				t.Fatal("rejected transaction changed ledger")
			}
		})
	}
	t.Run("ports", func(t *testing.T) {
		s := authSettings("a")
		s.Capacity.Ports = 5
		d := authRoot(t, s)
		_, e := reserveAuthority(d, dagAuth(t, "a", "d", 1), 10, nil)
		mustErr(t, e, "AUTH_CAPACITY")
		if mustStatus(t, d).Spent != 0 {
			t.Fatal("charge")
		}
	})
	t.Run("authority-budget", func(t *testing.T) {
		s := authSettings("a", "b")
		s.Budget = 12
		d := authRoot(t, s)
		p := primeAuth(t, "a", "x", 1, 64, 1, 1)
		mustReserve(t, d, p, 10)
		_, e := reserveAuthority(d, primeAuth(t, "b", "y", 1, 64, 1, 1), 10, nil)
		mustErr(t, e, "AUTH_BUDGET")
		v := mustStatus(t, d)
		if v.Spent != 8 || v.Seq != 1 {
			t.Fatal(v)
		}
	})
	t.Run("field-budget-no-refund", func(t *testing.T) {
		s := authSettings("a")
		s.Fields[0].Budget = 15
		d := authRoot(t, s)
		v := mustReserve(t, d, primeAuth(t, "a", "x", 1, 64, 1, 1), 10)
		if e := cancelAuthority(d, v.Grant); e != nil {
			t.Fatal(e)
		}
		_, e := reserveAuthority(d, primeAuth(t, "a", "y", 2, 64, 1, 1), 10, nil)
		mustErr(t, e, "AUTH_BUDGET")
		w := mustStatus(t, d)
		if w.Held != (Units{}) || w.Spent != 8 {
			t.Fatal(w)
		}
	})
}
func TestAuthorityEnvelopeAndIdentity(t *testing.T) {
	d := authRoot(t, authSettings("a", "b"))
	p := primeAuth(t, "a", "one", 1, 128, 4, 2)
	for _, c := range []struct {
		name   string
		mutate func(*AuthorityPlan)
	}{
		{"omitted", func(p *AuthorityPlan) { p.Prime.Envelope.Body.Claims = p.Prime.Envelope.Body.Claims[1:] }},
		{"shifted", func(p *AuthorityPlan) { x := p.Prime.Envelope.Body.Claims[0].Slots; x[0], x[1] = x[1], x[0] }},
		{"charge", func(p *AuthorityPlan) { p.Prime.Envelope.Body.Charges.Total = 0 }},
		{"job", func(p *AuthorityPlan) { p.Prime.Envelope.Body.Jobs[0].Epoch++ }},
	} {
		t.Run(c.name, func(t *testing.T) {
			bad := copyJSON(p)
			c.mutate(&bad)
			bad.Prime.Envelope.Digest = digest(canonical(bad.Prime.Envelope.Body))
			_, e := reserveAuthority(d, bad, 10, nil)
			mustErr(t, e, "ENVELOPE_MISMATCH")
			if mustStatus(t, d).Seq != 0 {
				t.Fatal("mutated")
			}
		})
	}
	v := mustReserve(t, d, p, 10)
	same := mustReserve(t, d, p, 10)
	if !sameBytes(v, same) || mustStatus(t, d).Seq != 1 {
		t.Fatal("reserve replay")
	}
	_, e := reserveAuthority(d, p, 11, nil)
	mustErr(t, e, "AUTH_EXECUTION_REUSE")
	_, e = reserveAuthority(d, primeAuth(t, "b", "one", 1, 128, 4, 2), 10, nil)
	mustErr(t, e, "AUTH_EXECUTION_REUSE")
	_, e = reserveAuthority(d, primeAuth(t, "a", "two", 2, 128, 4, 2), 10, nil)
	mustErr(t, e, "AUTH_FIELD_CONTINUITY")
	_, e = reserveAuthority(d, primeAuth(t, "b", "b-2", 2, 128, 4, 2), 10, nil)
	mustErr(t, e, "AUTH_EPOCH")
	_, e = reserveAuthority(d, primeAuth(t, "c", "c-1", 1, 128, 4, 2), 10, nil)
	mustErr(t, e, "AUTH_FIELD_NOT_APPROVED")
	if e = cancelAuthority(d, v.Grant); e != nil {
		t.Fatal(e)
	}
	if e = cancelAuthority(d, v.Grant); e != nil {
		t.Fatal(e)
	}
	same = mustReserve(t, d, p, 10)
	if same.State != "CANCELLED" || mustStatus(t, d).Seq != 2 {
		t.Fatal("cancelled replay")
	}
	_, e = startAuthority(d, v.Grant)
	mustErr(t, e, "AUTH_START_STATE")
	_, e = reserveAuthority(d, primeAuth(t, "a", "changed", 2, 129, 4, 2), 10, nil)
	mustErr(t, e, "AUTH_FIELD_CONTINUITY")
	_, e = reserveAuthority(d, dagAuth(t, "a", "changed-kind", 2), 10, nil)
	mustErr(t, e, "AUTH_FIELD_CONTINUITY")
	n := mustReserve(t, d, primeAuth(t, "a", "two", 2, 128, 4, 1), 10)
	if n.Grant == v.Grant {
		t.Fatal("grant reused")
	}
	if e = cancelAuthority(d, v.Grant); e != nil {
		t.Fatal(e)
	}
	if mustStatus(t, d).Held != n.Peak {
		t.Fatal("old cancellation touched new grant")
	}
	t.Log("exact reserve/cancel replay is idempotent; execution and semantic generation isolation")
}
func TestAuthorityExpiryAndUncertainRelease(t *testing.T) {
	d := authRoot(t, authSettings("a", "b"))
	v := mustReserve(t, d, primeAuth(t, "a", "x", 1, 128, 4, 4), 2)
	if _, e := startAuthority(d, v.Grant); e != nil {
		t.Fatal(e)
	}
	if e := tickAuthority(d, 2); e != nil {
		t.Fatal(e)
	}
	if w := mustStatus(t, d); w.Held != v.Peak || w.Grants[0].State != "ACTIVE" {
		t.Fatal(w)
	}
	mustErr(t, cancelAuthority(d, v.Grant), "AUTH_CANCEL_STATE")
	_, e := startAuthority(d, v.Grant)
	mustErr(t, e, "AUTH_START_STATE")
	_, e = reserveAuthority(d, dagAuth(t, "b", "y", 1), 20, nil)
	mustErr(t, e, "AUTH_CAPACITY")
	_, e = finishAuthority(d, v.Grant, AuthorityCompletion{Outcome: "FAILED", Reason: "EXECUTION_FAILED", Launched: 1, Reaped: 0})
	mustErr(t, e, "AUTH_NOT_QUIET")
	_, e = finishAuthority(d, "old-grant", AuthorityCompletion{Outcome: "FAILED", Reason: "EXECUTION_FAILED"})
	mustErr(t, e, "AUTH_FINISH_STATE")
	if mustStatus(t, d).Held != v.Peak {
		t.Fatal("released without proof")
	}
	d2 := authRoot(t, authSettings("a"))
	r := mustReserve(t, d2, primeAuth(t, "a", "x", 1, 128, 4, 4), 1)
	if e := tickAuthority(d2, 1); e != nil {
		t.Fatal(e)
	}
	_, e = startAuthority(d2, r.Grant)
	mustErr(t, e, "AUTH_START_STATE")
	if mustStatus(t, d2).Held != r.Peak {
		t.Fatal("expiry release")
	}
	if e = cancelAuthority(d2, r.Grant); e != nil {
		t.Fatal(e)
	}
	if mustStatus(t, d2).Held != (Units{}) {
		t.Fatal("never started cancellation")
	}
}
func TestAuthorityRealExecution(t *testing.T) {
	d := authRoot(t, authSettings("dag-demo", "prime-demo"))
	q := sampleRequest()
	e := mustPlan(t, q)
	p := AuthorityPlan{Kind: "prime", Prime: &PrimePlan{q, e}}
	v := mustReserve(t, d, p, 10)
	_, err := reserveAuthority(d, dagAuth(t, "dag-demo", "dag-exec-1", 1), 10, nil)
	mustErr(t, err, "AUTH_CAPACITY")
	b := testAuthBackend(t, "", "")
	x, err := runAuth(t, d, v.Grant, b)
	if err != nil || x.State != "SUCCEEDED" || x.Launched != 8 || x.Reaped != 8 {
		t.Fatal(x, err)
	}
	raw, err := authorityResult(d, v.Grant)
	if err != nil {
		t.Fatal(err)
	}
	r := raw.(Result)
	if r.Body.Count != 9592 || r.Body.Sum != 454396537 || CheckResult(q, e, r) != nil {
		t.Fatal("prime result")
	}
	y := mustReserve(t, d, dagAuth(t, "dag-demo", "dag-exec-1", 1), 10)
	z, err := runAuth(t, d, y.Grant, b)
	if err != nil || z.State != "SUCCEEDED" || z.Launched != 8 || z.Reaped != 8 {
		t.Fatal(z, err)
	}
	raw, err = authorityResult(d, y.Grant)
	if err != nil {
		t.Fatal(err)
	}
	if CheckDAGResult(sampleDAG(), mustDAG(t, sampleDAG()), raw.(DAGResult)) != nil {
		t.Fatal("dag result")
	}
	w := mustStatus(t, d)
	if w.Held != (Units{}) || w.Spent != 70 || w.Seq != 6 {
		t.Fatal(w)
	}
	_, err = runAuth(t, d, v.Grant, b)
	mustErr(t, err, "AUTH_START_STATE")
	t.Logf("real_prime_children=%d real_dag_children=%d held=%+v spent=%d", x.Launched, z.Launched, w.Held, w.Spent)
}
func TestAuthorityRealFailure(t *testing.T) {
	d := authRoot(t, authSettings("a"))
	v := mustReserve(t, d, primeAuth(t, "a", "x", 1, 128, 8, 1), 10)
	r, e := runAuth(t, d, v.Grant, testAuthBackend(t, "1", ""))
	mustErr(t, e, "exit status 17")
	if r.State != "FAILED" || r.Launched != 2 || r.Reaped != 2 {
		t.Fatal(r)
	}
	_, e = authorityResult(d, v.Grant)
	mustErr(t, e, "AUTH_NO_RESULT")
	w := mustStatus(t, d)
	if w.Held != (Units{}) || w.Spent != 29 {
		t.Fatal(w)
	}
	next := mustReserve(t, d, primeAuth(t, "a", "y", 2, 128, 8, 1), 20)
	if next.Epoch != 2 || mustStatus(t, d).Spent != 58 {
		t.Fatal(next)
	}
	t.Log("actual_exit=17, launched=reaped=2, no result, new generation reserved")
}
func TestAuthorityConcurrentGoroutines(t *testing.T) {
	fields := []string{}
	for i := 0; i < 12; i++ {
		fields = append(fields, fmt.Sprintf("f%02d", i))
	}
	d := authRoot(t, authSettings(fields...))
	plans := []AuthorityPlan{}
	for _, f := range fields {
		plans = append(plans, primeAuth(t, f, f+"-exec", 1, 128, 4, 4))
	}
	var wg sync.WaitGroup
	res := make(chan error, len(plans))
	for _, p := range plans {
		wg.Add(1)
		go func(p AuthorityPlan) { defer wg.Done(); _, e := reserveAuthority(d, p, 10, nil); res <- e }(p)
	}
	wg.Wait()
	close(res)
	n := 0
	for e := range res {
		if e == nil {
			n++
		} else {
			mustErr(t, e, "AUTH_CAPACITY")
		}
	}
	v := mustStatus(t, d)
	if n != 1 || v.Seq != 1 || v.Spent != 17 || v.Held.Workers != 4 {
		t.Fatal(n, v)
	}
	t.Log("12 concurrent goroutines, exactly one shared-capacity reservation")
}

// Separate real processes, not a goroutine simulation. Test helper is never a public CLI.
func TestAuthorityProcessHelper(t *testing.T) {
	if os.Getenv("HDSCF_AUTH_TEST_CHILD") != "1" {
		t.Skip("authority subprocess entry")
	}
	i := 0
	for k, a := range os.Args {
		if a == "--" {
			i = k + 1
			break
		}
	}
	a := os.Args[i:]
	if i == 0 || len(a) < 3 {
		os.Exit(90)
	}
	root := a[1]
	switch a[0] {
	case "reserve":
		var p AuthorityPlan
		if readAuthorityFile(a[2], &p) != nil {
			os.Exit(91)
		}
		hook := func(phase string) {
			if len(a) > 3 && phase == a[3] {
				if phase == "BEFORE_LINK" {
					os.Exit(31)
				}
				if phase == "AFTER_LINK" {
					os.Exit(34)
				}
				os.Exit(32)
			}
		}
		v, e := reserveAuthority(root, p, 10, hook)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		fmt.Println(string(canonical(v)))
		os.Exit(0)
	case "run-gated":
		if len(a) != 4 {
			os.Exit(94)
		}
		exe, e := os.Executable()
		if e != nil {
			os.Exit(95)
		}
		env := append(os.Environ(), "HDSCF_AUTH_GATE="+a[3], "GORACE=atexit_sleep_ms=0")
		spec := authorityChildSpec{exe, []string{"-test.run=^TestAuthorityGateWorker$"}, append(append([]string(nil), env...), "HDSCF_AUTH_GATE_KIND=prime"), []string{"-test.run=^TestAuthorityGateWorker$"}, append(append([]string(nil), env...), "HDSCF_AUTH_GATE_KIND=dag")}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		v, e := runAuthority(ctx, root, a[2], spec)
		cancel()
		fmt.Println(string(canonical(v)))
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		os.Exit(0)
	case "start-crash":
		if _, e := startAuthority(root, a[2]); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(92)
		}
		os.Exit(33)
	case "start-only":
		if _, e := startAuthority(root, a[2]); e != nil {
			fmt.Fprintln(os.Stderr, e)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(93)
}
func authProcess(t *testing.T, args ...string) *exec.Cmd {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, append([]string{"-test.run=^TestAuthorityProcessHelper$", "--"}, args...)...)
	cmd.Env = append(os.Environ(), "HDSCF_AUTH_TEST_CHILD=1", "GORACE=atexit_sleep_ms=0")
	return cmd
}
func planFile(t *testing.T, p AuthorityPlan) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "plan.json")
	if e := os.WriteFile(f, canonical(p), 0600); e != nil {
		t.Fatal(e)
	}
	return f
}
func exitCode(e error) int {
	if e == nil {
		return 0
	}
	if x, ok := e.(*exec.ExitError); ok {
		return x.ExitCode()
	}
	return -1
}
func TestAuthorityProcessCompetition(t *testing.T) {
	for i := 0; i < 8; i++ {
		t.Run(fmt.Sprintf("round-%d", i), func(t *testing.T) {
			s := authSettings("a", "b")
			d := authRoot(t, s)
			p := planFile(t, primeAuth(t, "a", "prime", 1, 128, 4, 4))
			q := planFile(t, dagAuth(t, "b", "dag", 1))
			c1, c2 := authProcess(t, "reserve", d, p), authProcess(t, "reserve", d, q)
			var o1, o2 bytes.Buffer
			c1.Stdout = &o1
			c1.Stderr = &o1
			c2.Stdout = &o2
			c2.Stderr = &o2
			if e := c1.Start(); e != nil {
				t.Fatal(e)
			}
			if e := c2.Start(); e != nil {
				_ = c1.Wait()
				t.Fatal(e)
			}
			a, b := exitCode(c1.Wait()), exitCode(c2.Wait())
			if !(a == 0 && b == 1 || a == 1 && b == 0) {
				t.Fatal(a, b, o1.String(), o2.String())
			}
			if !strings.Contains(o1.String()+o2.String(), "AUTH_CAPACITY") {
				t.Fatal("no capacity rejection")
			}
			v := mustStatus(t, d)
			if v.Seq != 1 || len(v.Grants) != 1 || v.Spent != v.Grants[0].Charge {
				t.Fatal(v)
			}
		})
	}
	t.Run("start-race", func(t *testing.T) {
		d := authRoot(t, authSettings("a"))
		v := mustReserve(t, d, primeAuth(t, "a", "p", 1, 128, 4, 4), 10)
		c1, c2 := authProcess(t, "start-only", d, v.Grant), authProcess(t, "start-only", d, v.Grant)
		if e := c1.Start(); e != nil {
			t.Fatal(e)
		}
		if e := c2.Start(); e != nil {
			_ = c1.Wait()
			t.Fatal(e)
		}
		a, b := exitCode(c1.Wait()), exitCode(c2.Wait())
		if !(a == 0 && b == 1 || a == 1 && b == 0) {
			t.Fatal(a, b)
		}
		w := mustStatus(t, d)
		if w.Seq != 2 || w.Grants[0].State != "ACTIVE" {
			t.Fatal(w)
		}
	})
}
func TestAuthorityActualCrashWindows(t *testing.T) {
	for _, tc := range []struct {
		hook      string
		code, seq int
	}{{"BEFORE_LINK", 31, 0}, {"AFTER_LINK", 34, 1}, {"AFTER_SYNC", 32, 1}} {
		t.Run(tc.hook, func(t *testing.T) {
			d := authRoot(t, authSettings("a"))
			p := primeAuth(t, "a", "p", 1, 128, 4, 4)
			o, e := authProcess(t, "reserve", d, planFile(t, p), tc.hook).CombinedOutput()
			if exitCode(e) != tc.code {
				t.Fatal(e, string(o))
			}
			w := mustStatus(t, d)
			if w.Seq != tc.seq || w.Spent != 17*tc.seq {
				t.Fatal(w)
			}
			v := mustReserve(t, d, p, 10)
			w = mustStatus(t, d)
			if w.Seq != 1 || w.Spent != 17 || w.Held != v.Peak {
				t.Fatal(w)
			}
			t.Logf("actual_exit=%d before retry seq=%d after retry seq=1", tc.code, tc.seq)
		})
	}
	t.Run("after-activation", func(t *testing.T) {
		d := authRoot(t, authSettings("a", "b"))
		v := mustReserve(t, d, primeAuth(t, "a", "p", 1, 128, 4, 4), 10)
		o, e := authProcess(t, "start-crash", d, v.Grant).CombinedOutput()
		if exitCode(e) != 33 {
			t.Fatal(e, string(o))
		}
		w := mustStatus(t, d)
		if w.Grants[0].State != "ACTIVE" || w.Held != v.Peak || w.Seq != 2 {
			t.Fatal(w)
		}
		if e = tickAuthority(d, 10); e != nil {
			t.Fatal(e)
		}
		mustErr(t, cancelAuthority(d, v.Grant), "AUTH_CANCEL_STATE")
		_, e = reserveAuthority(d, dagAuth(t, "b", "d", 1), 20, nil)
		mustErr(t, e, "AUTH_CAPACITY")
		t.Log("actual_exit=33 after durable START before launch; subsequent restart/expiry does not release")
	})
}
func TestAuthorityJournalCorruption(t *testing.T) {
	for _, mode := range []string{"gap", "truncated", "bad-hash", "rehashed-vector", "rehashed-cost", "unknown-file", "symlink"} {
		t.Run(mode, func(t *testing.T) {
			d := authRoot(t, authSettings("a"))
			p := primeAuth(t, "a", "p", 1, 128, 4, 4)
			mustReserve(t, d, p, 10)
			if e := tickAuthority(d, 1); e != nil {
				t.Fatal(e)
			}
			f := filepath.Join(d, recordName(1))
			var r AuthorityRecord
			if e := readAuthorityFile(f, &r); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "gap":
				if e := os.Remove(f); e != nil {
					t.Fatal(e)
				}
			case "truncated":
				if e := os.WriteFile(f, []byte("{"), 0600); e != nil {
					t.Fatal(e)
				}
			case "bad-hash":
				r.Digest = "bad"
				if e := os.WriteFile(f, canonical(r), 0600); e != nil {
					t.Fatal(e)
				}
			case "rehashed-vector", "rehashed-cost":
				if mode == "rehashed-vector" {
					r.Body.Event.Reserve.Vectors[0].Slots[1] = 0
				} else {
					r.Body.Event.Reserve.Charge = 0
				}
				r.Digest = digest(canonical(r.Body))
				if e := os.WriteFile(f, canonical(r), 0600); e != nil {
					t.Fatal(e)
				}
			case "unknown-file":
				if e := os.WriteFile(filepath.Join(d, "unexpected"), []byte("x"), 0600); e != nil {
					t.Fatal(e)
				}
			case "symlink":
				if e := os.Remove(f); e != nil {
					t.Fatal(e)
				}
				if e := os.Symlink(filepath.Join(d, recordName(2)), f); e != nil {
					t.Fatal(e)
				}
			}
			if _, e := statusAuthority(d); e == nil {
				t.Fatal("corrupt journal accepted")
			}
			if _, e := reserveAuthority(d, p, 10, nil); e == nil {
				t.Fatal("corrupt journal used")
			}
		})
	}
}
func TestAuthorityCompletionIntegrity(t *testing.T) {
	d := authRoot(t, authSettings("a"))
	p := primeAuth(t, "a", "p", 1, 128, 4, 4)
	v := mustReserve(t, d, p, 10)
	if _, e := startAuthority(d, v.Grant); e != nil {
		t.Fatal(e)
	}
	r, e := execute(context.Background(), p.Prime.Request, p.Prime.Envelope, func(_ context.Context, w WorkerRequest) (Reply, int, error) { r, e := worker(w); return r, r.PID, e })
	if e != nil {
		t.Fatal(e)
	}
	// Synthetic reducer probes are not live process evidence. No successful synthetic completion is published.
	for _, name := range []string{"missing", "wrong-count", "bad-value", "wrong-execution", "wrong-kind", "unreaped", "early-expiry", "failure-with-result"} {
		t.Run(name, func(t *testing.T) {
			c := AuthorityCompletion{Outcome: "SUCCEEDED", Launched: 4, Reaped: 4, Prime: copyJSON(r)}
			switch name {
			case "missing":
				c.Prime = nil
			case "wrong-count":
				c.Launched = 3
				c.Reaped = 3
			case "bad-value":
				c.Prime.Body.Bitmap[0] ^= 1
				c.Prime.Body.BitmapSHA = digest(c.Prime.Body.Bitmap)
				c.Prime.Digest = digest(canonical(c.Prime.Body))
			case "wrong-execution":
				c.Prime.Body.Execution = "other"
				c.Prime.Digest = digest(canonical(c.Prime.Body))
			case "wrong-kind":
				c.Prime = nil
				c.DAG = &DAGResult{}
			case "unreaped":
				c.Reaped = 3
			case "early-expiry":
				c.Outcome = "FAILED"
				c.Reason = "EXPIRED"
				c.Prime = nil
			case "failure-with-result":
				c.Outcome = "FAILED"
				c.Reason = "EXECUTION_FAILED"
			}
			before := mustStatus(t, d)
			if _, e := finishAuthority(d, v.Grant, c); e == nil {
				t.Fatal("invalid completion accepted")
			}
			if !sameBytes(before, mustStatus(t, d)) {
				t.Fatal("state changed")
			}
		})
	}
}
func TestAuthorityJournalHeadroom(t *testing.T) {
	// In-memory reducer boundary only: no forged disk history or real reservation.
	c := AuthorityConfig{Protocol: authorityProtocol, ID: strings.Repeat("a", 32), Settings: authSettings("a")}
	s := &authorityState{Config: c, Seq: maxAuthorityRecords - 2, Head: "test", Entries: []AuthorityEntry{}}
	p := primeAuth(t, "a", "x", 1, 64, 1, 1)
	r, e := authorityReservation(c, s.Seq+1, p, 10)
	if e != nil {
		t.Fatal(e)
	}
	mustErr(t, appendAuthority(t.TempDir(), s, AuthorityEvent{Kind: "RESERVE", Reserve: &r}, nil), "AUTH_JOURNAL_HEADROOM")
}
func TestAuthorityConfigValidation(t *testing.T) {
	for _, s := range []AuthoritySettings{{}, {Units{5, 4, 8, 1000}, 100, []FieldAllowance{{"a", 100}}}, {Units{4, 4, 8, 1000}, 100, []FieldAllowance{{"a", 100}, {"a", 100}}}, {Units{4, 4, 8, 1000}, -1, []FieldAllowance{{"a", 100}}}, {Units{4, 4, 8, 1000}, 100, []FieldAllowance{{"b", 100}, {"a", 100}}}} {
		d := filepath.Join(t.TempDir(), "ledger")
		mustErr(t, initAuthority(d, s), "AUTH_CONFIG_INVALID")
		if _, e := os.Stat(d); !os.IsNotExist(e) {
			t.Fatal("invalid init created dir")
		}
	}
}
func TestAuthorityOfflineHistoricalPIDBoundary(t *testing.T) {
	// Exact data validation cannot turn recorded PID into authentication.
	q := sampleRequest()
	q.N = 128
	e := mustPlan(t, q)
	r, err := execute(context.Background(), q, e, func(_ context.Context, w WorkerRequest) (Reply, int, error) { x, e := worker(w); return x, x.PID, e })
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Receipts[0].PID++
	r.Digest = digest(canonical(r.Body))
	if CheckResult(q, e, *r) != nil {
		t.Fatal("offline scope")
	}
	t.Log("historical PID/proof relies on trusted local journal, not hash chain alone")
}

// This extra worker wrapper exists only in the test binary. A marker proves
// that a real process reached the barrier, not that the OS grants physical RAM.
func TestAuthorityGateWorker(t *testing.T) {
	dir := os.Getenv("HDSCF_AUTH_GATE")
	kind := os.Getenv("HDSCF_AUTH_GATE_KIND")
	if dir == "" {
		t.Skip("gated subprocess entry")
	}
	if kind != "prime" && kind != "dag" {
		os.Exit(96)
	}
	if e := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%s-%d", kind, os.Getpid())), []byte("ready"), 0600); e != nil {
		os.Exit(97)
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(dir, "go")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			os.Exit(98)
		}
		time.Sleep(5 * time.Millisecond)
	}
	var err error
	if kind == "prime" {
		err = workerIO(os.Stdin, os.Stdout)
	} else {
		err = dagWorkerIO(os.Stdin, os.Stdout)
	}
	if err != nil {
		os.Exit(99)
	}
	os.Exit(0)
}
func TestAuthorityConcurrentLiveProcesses(t *testing.T) {
	for _, expire := range []bool{false, true} {
		t.Run(fmt.Sprintf("expire-%t", expire), func(t *testing.T) {
			d := authRoot(t, authSettings("a", "b", "c"))
			p := mustReserve(t, d, primeAuth(t, "a", "p", 1, 128, 2, 1), 5)
			q := mustReserve(t, d, dagAuth(t, "b", "d", 1), 10)
			gate := t.TempDir()
			c1, c2 := authProcess(t, "run-gated", d, p.Grant, gate), authProcess(t, "run-gated", d, q.Grant, gate)
			var o1, o2 bytes.Buffer
			c1.Stdout = &o1
			c1.Stderr = &o1
			c2.Stdout = &o2
			c2.Stderr = &o2
			started := []*exec.Cmd{}
			defer func() {
				_ = os.WriteFile(filepath.Join(gate, "go"), nil, 0600)
				for _, c := range started {
					if c.ProcessState == nil {
						_ = c.Wait()
					}
				}
			}()
			if e := c1.Start(); e != nil {
				t.Fatal(e)
			}
			started = append(started, c1)
			if e := c2.Start(); e != nil {
				t.Fatal(e)
			}
			started = append(started, c2)
			seen := false
			deadline := time.Now().Add(8 * time.Second)
			for time.Now().Before(deadline) {
				entries, e := os.ReadDir(gate)
				if e != nil {
					t.Fatal(e)
				}
				a, b := false, false
				for _, x := range entries {
					a = a || strings.HasPrefix(x.Name(), "prime-")
					b = b || strings.HasPrefix(x.Name(), "dag-")
				}
				if a && b {
					seen = true
					break
				}
				time.Sleep(5 * time.Millisecond)
			}
			if !seen {
				t.Fatal("did not observe both live worker families")
			}
			w := mustStatus(t, d)
			if len(w.Grants) != 2 || w.Grants[0].State != "ACTIVE" || w.Grants[1].State != "ACTIVE" || w.Held != p.Peak.add(q.Peak) || w.Held.Workers != 4 {
				t.Fatal(w)
			}
			_, e := reserveAuthority(d, primeAuth(t, "c", "third", 1, 64, 1, 1), 10, nil)
			mustErr(t, e, "AUTH_CAPACITY")
			if expire {
				if e := tickAuthority(d, 5); e != nil {
					t.Fatal(e)
				}
				if mustStatus(t, d).Held != w.Held {
					t.Fatal("expiry reclaimed capacity")
				}
			}
			if e := os.WriteFile(filepath.Join(gate, "go"), nil, 0600); e != nil {
				t.Fatal(e)
			}
			a, b := exitCode(c1.Wait()), exitCode(c2.Wait())
			if b != 0 || (!expire && a != 0) || (expire && a != 1) {
				t.Fatal(a, b, o1.String(), o2.String())
			}
			end := mustStatus(t, d)
			if end.Held != (Units{}) || end.Spent != 52 || end.Grants[0].Launched != 2 || end.Grants[0].Reaped != 2 || end.Grants[1].Launched != 8 || end.Grants[1].Reaped != 8 {
				t.Fatal(end)
			}
			if expire {
				if end.Grants[0].State != "FAILED" || end.Grants[0].Reason != "EXPIRED" {
					t.Fatal(end)
				}
				_, e = authorityResult(d, p.Grant)
				mustErr(t, e, "AUTH_NO_RESULT")
			} else {
				if end.Grants[0].State != "SUCCEEDED" {
					t.Fatal(end)
				}
			}
			if end.Grants[1].State != "SUCCEEDED" {
				t.Fatal(end)
			}
			t.Logf("two real supervisors and both child families overlapped; peak_reserved_workers=%d; prime=%s dag=%s spent=%d", w.Held.Workers, end.Grants[0].State, end.Grants[1].State, end.Spent)
		})
	}
}
func TestAuthorityProcessBudgetCompetition(t *testing.T) {
	s := authSettings("a", "b")
	s.Budget = 10
	d := authRoot(t, s)
	p := planFile(t, primeAuth(t, "a", "p", 1, 64, 1, 1))
	q := planFile(t, primeAuth(t, "b", "q", 1, 64, 1, 1))
	c1, c2 := authProcess(t, "reserve", d, p), authProcess(t, "reserve", d, q)
	var o1, o2 bytes.Buffer
	c1.Stderr = &o1
	c2.Stderr = &o2
	if e := c1.Start(); e != nil {
		t.Fatal(e)
	}
	if e := c2.Start(); e != nil {
		_ = c1.Wait()
		t.Fatal(e)
	}
	a, b := exitCode(c1.Wait()), exitCode(c2.Wait())
	if !(a == 0 && b == 1 || a == 1 && b == 0) || !strings.Contains(o1.String()+o2.String(), "AUTH_BUDGET") {
		t.Fatal(a, b, o1.String(), o2.String())
	}
	w := mustStatus(t, d)
	if w.Seq != 1 || w.Spent != 8 || w.Held.Workers != 1 {
		t.Fatal(w)
	}
	t.Log("real process budget contention: one commit, one rejection, capacity itself was sufficient")
}

func TestAuthorityRollbackAndRootBoundary(t *testing.T) {
	// Deliberate storage rollback in an isolated, never-started fixture. A hash
	// chain is not an external anti-rollback anchor; this is a negative control.
	d := authRoot(t, authSettings("a"))
	p := primeAuth(t, "a", "p", 1, 64, 1, 1)
	v := mustReserve(t, d, p, 10)
	other := authRoot(t, authSettings("a"))
	w := mustReserve(t, other, p, 10)
	if w.Grant == v.Grant {
		t.Fatal("random root identity collision")
	}
	_, e := startAuthority(other, v.Grant)
	mustErr(t, e, "AUTH_GRANT")
	if e := os.Remove(filepath.Join(d, recordName(1))); e != nil {
		t.Fatal(e)
	}
	state := mustStatus(t, d)
	if state.Seq != 0 || state.Spent != 0 || state.Held != (Units{}) {
		t.Fatal("expected missing tail to be undetectable", state)
	}
	t.Log("negative control: complete suffix deletion is NOT detectable without an external anchor; no dispatch performed")
}
