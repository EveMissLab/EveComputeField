//go:build linux

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func journalRoot(t *testing.T, s AuthoritySettings) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "journal")
	if err := initAuthorityProtocol(root, s, journalAuthorityProtocol); err != nil {
		t.Fatal(err)
	}
	return root
}
func mustJournalReserve(t *testing.T, root string, p AuthorityPlan, ad []AdoptRef) GrantView {
	t.Helper()
	v, err := reserveJournal(root, p, 10, ad)
	if err != nil {
		t.Fatal(err)
	}
	return v
}
func journalEntry(t *testing.T, root, g string) AuthorityEntry {
	t.Helper()
	var v AuthorityEntry
	if err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if e == nil {
			return fmt.Errorf("missing grant")
		}
		v = *e
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return v
}
func TestJournalWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_JOURNAL_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	f := os.NewFile(3, "journal-fence")
	inheritedFence = f
	var w FencedWork
	if readCanonical(os.Stdin, &w, maxWire) != nil {
		os.Exit(80)
	}
	at := ""
	if w.Prime != nil {
		at = strconv.Itoa(w.Prime.Job.Shard)
	} else if w.DAG != nil {
		at = w.DAG.Job.Node
	}
	hook := func(stage string) {
		if os.Getenv("HDSCF_JOURNAL_CLAIM_CRASH") == stage {
			os.Exit(45)
		}
	}
	r, err := journalWorker(w, f, hook)
	if err != nil {
		os.Exit(81)
	}
	if os.Getenv("HDSCF_JOURNAL_FAIL") == at {
		os.Exit(17)
	}
	if os.Getenv("HDSCF_JOURNAL_BAD_PID") == "1" {
		if r.Prime != nil {
			r.Prime.PID++
		} else {
			r.DAG.PID++
		}
	}
	if os.Getenv("HDSCF_JOURNAL_BAD_VALUE") == "1" {
		if r.Prime != nil {
			r.Prime.Bitmap[0] ^= 1
			r.Prime.BitmapSHA = digest(r.Prime.Bitmap)
		} else {
			r.DAG.Value = "99"
		}
	}
	if gate := os.Getenv("HDSCF_JOURNAL_GATE"); gate != "" {
		if err := os.WriteFile(gate+".ready", []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(82)
		}
		deadline := time.Now().Add(12 * time.Second)
		for {
			if _, err := os.Stat(gate + ".release"); err == nil {
				break
			}
			if time.Now().After(deadline) {
				os.Exit(83)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if _, err := os.Stdout.Write(canonical(r)); err != nil {
		os.Exit(84)
	}
	os.Exit(0)
}
func journalBackend(t *testing.T, extra ...string) authorityChildSpec {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append(append(os.Environ(), "HDSCF_JOURNAL_CHILD=1", "GORACE=atexit_sleep_ms=0"), extra...)
	args := []string{"-test.run=^TestJournalWorkerHelper$"}
	return authorityChildSpec{exe, args, env, args, env}
}
func runJournalTest(t *testing.T, root, g string, b authorityChildSpec, hook func(string)) (GrantView, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	return runJournal(ctx, root, g, b, hook)
}
func TestJournalCoordinatorHelper(t *testing.T) {
	mode := os.Getenv("HDSCF_JOURNAL_COORD")
	if mode == "" {
		t.Skip("subprocess entry")
	}
	root, g := os.Getenv("HDSCF_JOURNAL_ROOT"), os.Getenv("HDSCF_JOURNAL_GRANT")
	b := journalBackend(t)
	if gate := os.Getenv("HDSCF_JOURNAL_COORD_GATE"); gate != "" {
		b = journalBackend(t, "HDSCF_JOURNAL_GATE="+gate)
	}
	v, err := runJournalTest(t, root, g, b, func(stage string) {
		if mode == stage {
			os.Exit(47)
		}
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err, v.State)
		os.Exit(48)
	}
	os.Exit(0)
}
func journalCoordinator(t *testing.T, root, g, stage, gate string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestJournalCoordinatorHelper$")
	cmd.Env = append(os.Environ(), "HDSCF_JOURNAL_COORD="+stage, "HDSCF_JOURNAL_ROOT="+root, "HDSCF_JOURNAL_GRANT="+g, "HDSCF_JOURNAL_COORD_GATE="+gate, "GORACE=atexit_sleep_ms=0")
	return cmd
}
func verifyJournalResult(t *testing.T, root, g string, kind string, adopt, launched int) JournalResult {
	t.Helper()
	v, err := authorityResult(root, g)
	if err != nil {
		t.Fatal(err)
	}
	r, ok := v.(JournalResult)
	if !ok {
		t.Fatal("wrong result type")
	}
	e := journalEntry(t, root, g)
	if e.State != "SUCCEEDED" || e.Completion.Launched != launched || e.Completion.Reaped != launched || e.Completion.Journal.Digest != r.Digest {
		t.Fatal("completion", e.State)
	}
	if e.Reservation.Plan.Kind != kind || r.Body.Evidence != "EXACT_IN_SCOPE" || r.Digest != digest(canonical(r.Body)) {
		t.Fatal("result identity")
	}
	ac := 0
	for i, p := range r.Body.Proofs {
		a := e.Attempts[i]
		if p.EvidenceSHA != attemptDigest(&e, a) || p.Attempt != a.ID {
			t.Fatal("proof identity")
		}
		if p.Kind == "ADOPT" {
			ac++
			if a.PID != 0 || p.Source == nil || a.Source == nil || a.Source.Grant == g {
				t.Fatal("adoption provenance")
			}
			old := journalEntry(t, root, a.Source.Grant)
			src := old.Attempts[a.Source.Index]
			if src.State != "VERIFIED" || !sameBytes(a.Prime, src.Prime) || !sameBytes(a.DAG, src.DAG) {
				t.Fatal("forged fresh receipt")
			}
		} else if p.Kind != "FRESH" || a.State != "VERIFIED" || a.PID <= 0 || p.Source != nil {
			t.Fatal("fresh provenance")
		}
	}
	if ac != adopt || len(r.Body.Proofs) != len(e.Attempts) || mustStatus(t, root).Held != (Units{}) {
		t.Fatal("coverage", ac, adopt)
	}
	if kind == "prime" {
		if !bytes.Equal(r.Body.Bitmap, reference(e.Reservation.Plan.Prime.Request.N)) {
			t.Fatal("bitmap")
		}
	} else {
		if len(r.Body.Outputs) != 4 || r.Body.Outputs[0].Value != "21" || r.Body.Outputs[1].Value != "5" || r.Body.Outputs[2].Value != "0" || r.Body.Outputs[3].Value != "21" {
			t.Fatal("DAG output", r.Body.Outputs)
		}
	}
	return r
}
func TestJournalNormalAndAdopt(t *testing.T) {
	for _, kind := range []string{"prime", "dag"} {
		t.Run(kind, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			var p, next AuthorityPlan
			fail := "1"
			wantAdopt := 1
			wantJobs := 4
			if kind == "prime" {
				p = primeAuth(t, "a", "x", 1, 128, 4, 2)
				next = primeAuth(t, "a", "y", 2, 128, 4, 1)
			} else {
				p = dagAuth(t, "a", "x", 1)
				next = dagAuth(t, "a", "y", 2)
				fail = "d"
				wantAdopt = 5
				wantJobs = 8
			}
			g := mustJournalReserve(t, root, p, nil)
			before := mustStatus(t, root)
			if _, err := reserveAuthority(root, p, 10, nil); err == nil {
				t.Fatal("legacy reserve")
			}
			if _, err := runFenced(context.Background(), root, g.Grant, journalBackend(t), nil); err == nil {
				t.Fatal("v2 start")
			}
			if r, err := reserveJournal(root, p, 10, nil); err != nil || r.Grant != g.Grant || mustStatus(t, root).Spent != before.Spent {
				t.Fatal("idempotence", err)
			}
			v, err := runJournalTest(t, root, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL="+fail), nil)
			if err == nil || !strings.Contains(err.Error(), "exit status 17") || v.State != "FAILED" || v.Launched != wantAdopt+1 || v.Reaped != v.Launched {
				t.Fatal("failed execution", err, v)
			}
			if _, err = authorityResult(root, g.Grant); err == nil {
				t.Fatal("failed output")
			}
			a, err := suggestJournal(root, next)
			if err != nil || len(a) != wantAdopt {
				t.Fatal("adopt suggestions", err, a)
			}
			g2 := mustJournalReserve(t, root, next, a)
			if g2.Grant == g.Grant {
				t.Fatal("grant reuse")
			}
			if _, err = reserveJournal(root, next, 10, nil); err == nil {
				t.Fatal("changed adoption accepted")
			}
			v, err = runJournalTest(t, root, g2.Grant, journalBackend(t), nil)
			if err != nil || v.State != "SUCCEEDED" {
				t.Fatal(err, v)
			}
			r := verifyJournalResult(t, root, g2.Grant, kind, wantAdopt, wantJobs-wantAdopt)
			if mustStatus(t, root).Spent != g.Charge+g2.Charge {
				t.Fatal("budget refund")
			}
			if _, err = runJournalTest(t, root, g2.Grant, journalBackend(t), nil); err == nil {
				t.Fatal("relaunch")
			}
			t.Logf("kind=%s first_launched=%d adopted=%d fresh=%d result_digest=%s", kind, wantAdopt+1, wantAdopt, v.Launched, r.Digest)
		})
	}
}
func TestJournalRealCrashWindows(t *testing.T) {
	for _, tc := range []struct {
		stage, state string
		ad           int
	}{
		{"INTENT-BEFORE_LINK", "PENDING", 0}, {"INTENT-AFTER_LINK", "INTENT", 0}, {"INTENT-AFTER_SYNC", "INTENT", 0},
		{"AFTER_WAIT_0", "CLAIMED", 0}, {"VERIFIED-BEFORE_LINK", "CLAIMED", 0}, {"VERIFIED-AFTER_LINK", "VERIFIED", 1}, {"VERIFIED-AFTER_SYNC", "VERIFIED", 1}, {"AFTER_VERIFIED_0", "VERIFIED", 1},
	} {
		t.Run(tc.stage, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
			fencedExitCode(t, journalCoordinator(t, root, g.Grant, tc.stage, ""), 47)
			e := journalEntry(t, root, g.Grant)
			if e.State != "ACTIVE" || e.Attempts[0].State != tc.state || mustStatus(t, root).Held != (g.Peak) {
				t.Fatal("crash state", e.State, e.Attempts[0].State)
			}
			p := primeAuth(t, "a", "y", 2, 128, 2, 1)
			if _, err := reserveJournal(root, p, 10, nil); err == nil {
				t.Fatal("advanced before recovery")
			}
			if v, err := fenceAuthority(root, g.Grant); err != nil || v.State != "STOPPING" {
				t.Fatal(err, v)
			}
			if v, err := recoverFenced(root, g.Grant, nil); err != nil || v.State != "RECOVERED" {
				t.Fatal(err, v)
			}
			a, err := suggestJournal(root, p)
			if err != nil || len(a) != tc.ad {
				t.Fatal(err, a)
			}
			g2 := mustJournalReserve(t, root, p, a)
			cmd := journalCoordinator(t, root, g2.Grant, "normal", "")
			if b, err := cmd.CombinedOutput(); err != nil {
				t.Fatal(err, string(b))
			}
			verifyJournalResult(t, root, g2.Grant, "prime", tc.ad, 2-tc.ad)
			t.Logf("stage=%s retained=%s adopted=%d", tc.stage, tc.state, tc.ad)
		})
	}
}
func TestJournalClaimCrash(t *testing.T) {
	for _, stage := range []string{"BEFORE_LINK", "AFTER_LINK", "AFTER_SYNC"} {
		t.Run(stage, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 64, 2, 1), nil)
			v, err := runJournalTest(t, root, g.Grant, journalBackend(t, "HDSCF_JOURNAL_CLAIM_CRASH="+stage), nil)
			if err == nil || !strings.Contains(err.Error(), "exit status 45") || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 {
				t.Fatal(err, v)
			}
			e := journalEntry(t, root, g.Grant)
			if e.Attempts[0].State != "FAILED" || e.Attempts[1].State != "PENDING" {
				t.Fatal("claim crash", e.Attempts)
			}
			a, err := suggestJournal(root, primeAuth(t, "a", "y", 2, 64, 2, 1))
			if err != nil || len(a) != 0 {
				t.Fatal("unverified evidence adopted", err, a)
			}
		})
	}
}
func TestJournalFenceOrExpiry(t *testing.T) {
	for _, mode := range []string{"fence", "expiry", "kill-coordinator"} {
		t.Run(mode, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
			gate := filepath.Join(t.TempDir(), "gate")
			cmd := journalCoordinator(t, root, g.Grant, "normal", gate)
			var b bytes.Buffer
			cmd.Stdout = &b
			cmd.Stderr = &b
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = os.WriteFile(gate+".release", []byte("1"), 0600); _ = cmd.Process.Kill() }()
			waitFor(t, "claimed live child", func() bool { _, err := os.Stat(gate + ".ready"); return err == nil })
			if e := journalEntry(t, root, g.Grant); e.Attempts[0].State != "CLAIMED" {
				t.Fatal(e.Attempts[0].State)
			}
			if mode == "kill-coordinator" {
				if err := cmd.Process.Kill(); err != nil {
					t.Fatal(err)
				}
				if err := cmd.Wait(); err == nil {
					t.Fatal("not killed")
				}
			}
			if mode == "expiry" {
				if err := tickAuthority(root, 10); err != nil {
					t.Fatal(err)
				}
			} else {
				if v, err := fenceAuthority(root, g.Grant); err != nil || v.State != "STOPPING" {
					t.Fatal(err, v)
				}
			}
			if _, err := recoverFenced(root, g.Grant, nil); err == nil {
				t.Fatal("live worker reclaimed")
			}
			if mustStatus(t, root).Held != g.Peak {
				t.Fatal("premature release")
			}
			if err := os.WriteFile(gate+".release", []byte("1"), 0600); err != nil {
				t.Fatal(err)
			}
			if mode == "kill-coordinator" {
				waitFor(t, "quiet orphan", func() bool { v, err := recoverFenced(root, g.Grant, nil); return err == nil && v.State == "RECOVERED" })
			} else {
				if err := cmd.Wait(); err == nil {
					t.Fatal("delivered after fence/expiry", b.String())
				}
			}
			e := journalEntry(t, root, g.Grant)
			if e.Attempts[0].State != "CLAIMED" || mustStatus(t, root).Held != (Units{}) {
				t.Fatal("late receipt or held", e.State)
			}
			if _, err := authorityResult(root, g.Grant); err == nil {
				t.Fatal("late result")
			}
		})
	}
}
func TestJournalRejectBadReply(t *testing.T) {
	for _, bad := range []string{"HDSCF_JOURNAL_BAD_PID=1", "HDSCF_JOURNAL_BAD_VALUE=1"} {
		t.Run(bad, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 64, 2, 1), nil)
			v, err := runJournalTest(t, root, g.Grant, journalBackend(t, bad), nil)
			if err == nil || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 {
				t.Fatal(err, v)
			}
			if e := journalEntry(t, root, g.Grant); e.Attempts[0].State != "FAILED" {
				t.Fatal(e.Attempts[0])
			}
		})
	}
}
func TestJournalAdoptNegative(t *testing.T) {
	root := journalRoot(t, authSettings("a", "b"))
	p := dagAuth(t, "a", "x", 1)
	g := mustJournalReserve(t, root, p, nil)
	v, err := runJournalTest(t, root, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=d"), nil)
	if err == nil || v.State != "FAILED" {
		t.Fatal(err, v)
	}
	next := dagAuth(t, "a", "y", 2)
	ad, err := suggestJournal(root, next)
	if err != nil || len(ad) != 5 {
		t.Fatal(err, ad)
	}
	for _, name := range []string{"digest", "grant", "duplicate", "order", "missing-dependency", "unverified", "different-field", "different-semantic", "wrong-epoch", "old-execution", "node-order"} {
		t.Run(name, func(t *testing.T) {
			q := copyJSON(next)
			a := copyJSON(ad)
			switch name {
			case "digest":
				a[0].EvidenceSHA = strings.Repeat("0", 64)
			case "grant":
				a[0].Grant = "other"
			case "duplicate":
				a = append(a, a[len(a)-1])
			case "order":
				a[0], a[1] = a[1], a[0]
			case "missing-dependency":
				a = a[2:3]
			case "unverified":
				a = append(a, AdoptRef{g.Grant, 5, "bad"})
			case "different-field":
				q.DAG.Request.Field = "b"
			case "different-semantic":
				q.DAG.Request.Graph.Input = "other"
			case "wrong-epoch":
				q.DAG.Request.Epoch = 3
			case "old-execution":
				q.DAG.Request.Execution = "x"
			case "node-order":
				q.DAG.Request.Graph.Nodes[0], q.DAG.Request.Graph.Nodes[1] = q.DAG.Request.Graph.Nodes[1], q.DAG.Request.Graph.Nodes[0]
			}
			q.DAG.Envelope, err = BuildDAG(q.DAG.Request)
			if err != nil {
				t.Fatal(err)
			}
			before := mustStatus(t, root)
			if _, err = reserveJournal(root, q, 10, a); err == nil {
				t.Fatal("accepted", name)
			}
			if !sameBytes(before, mustStatus(t, root)) {
				t.Fatal("state changed")
			}
		})
	}
}
func TestJournalAttemptNegative(t *testing.T) {
	root := journalRoot(t, authSettings("a"))
	p := primeAuth(t, "a", "x", 1, 64, 2, 1)
	g := mustJournalReserve(t, root, p, nil)
	ss, err := startFencedFor(root, g.Grant, journalAuthorityProtocol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.file.Close()
	row := initialAttempts(ss.reservation)[0]
	intent := AttemptEvent{Index: 0, ID: row.ID}
	if err = journalEvent(ss, "VERIFIED", intent, nil); err == nil {
		t.Fatal("without claim")
	}
	if err = journalEvent(ss, "INTENT", intent, nil); err != nil {
		t.Fatal(err)
	}
	if err = journalEvent(ss, "INTENT", intent, nil); err == nil {
		t.Fatal("duplicate intent")
	}
	w := FencedWork{Root: root, Grant: g.Grant, Fence: ss.fence, Prime: &WorkerRequest{p.Prime.Envelope, p.Prime.Envelope.Body.Jobs[0]}}
	bad := copyJSON(w)
	bad.Prime.Job.Attempt = "other"
	if err = journalClaim(bad, ss.file, nil); err == nil {
		t.Fatal("bad work")
	}
	if err = journalClaim(w, ss.file, nil); err != nil {
		t.Fatal(err)
	}
	if err = journalClaim(w, ss.file, nil); err == nil {
		t.Fatal("duplicate claim")
	}
	reply, err := worker(*w.Prime)
	if err != nil {
		t.Fatal(err)
	}
	x := AttemptEvent{Index: 0, ID: row.ID, PID: os.Getpid(), Prime: &reply}
	for _, name := range []string{"pid", "reply-pid", "attempt", "index", "value", "checksum", "reply-envelope", "source", "wrong-kind"} {
		t.Run(name, func(t *testing.T) {
			bad := copyJSON(x)
			switch name {
			case "pid":
				bad.PID++
			case "reply-pid":
				bad.Prime.PID++
			case "attempt":
				bad.ID = "other"
			case "index":
				bad.Index = 1
			case "value":
				bad.Prime.Bitmap[0] ^= 1
				bad.Prime.BitmapSHA = digest(bad.Prime.Bitmap)
			case "checksum":
				bad.Prime.BitmapSHA = "bad"
			case "reply-envelope":
				bad.Prime.EnvelopeDigest = "other"
			case "source":
				bad.Source = &AdoptRef{g.Grant, 0, "bad"}
			case "wrong-kind":
				bad.Prime = nil
			}
			before := mustStatus(t, root)
			if err := journalEvent(ss, "VERIFIED", bad, nil); err == nil {
				t.Fatal("accepted")
			}
			if !sameBytes(before, mustStatus(t, root)) {
				t.Fatal("state changed")
			}
		})
	}
	if err = journalEvent(ss, "VERIFIED", x, nil); err != nil {
		t.Fatal(err)
	}
	if err = journalEvent(ss, "VERIFIED", x, nil); err == nil {
		t.Fatal("duplicate verified")
	}
	if _, err = fenceAuthority(root, g.Grant); err != nil {
		t.Fatal(err)
	}
	if err = journalEvent(ss, "INTENT", AttemptEvent{Index: 1, ID: initialAttempts(ss.reservation)[1].ID}, nil); err == nil {
		t.Fatal("fenced intent")
	}
	ss.file.Close()
	if v, err := recoverFenced(root, g.Grant, nil); err != nil || v.State != "RECOVERED" {
		t.Fatal(err, v)
	}
}

func TestJournalAllAdoptAndNoRecursiveAdopt(t *testing.T) {
	t.Run("all-adopt", func(t *testing.T) {
		root := journalRoot(t, authSettings("a"))
		g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
		fencedExitCode(t, journalCoordinator(t, root, g.Grant, "AFTER_VERIFIED_1", ""), 47)
		if _, err := authorityResult(root, g.Grant); err == nil {
			t.Fatal("result before FINISH")
		}
		if _, err := fenceAuthority(root, g.Grant); err != nil {
			t.Fatal(err)
		}
		if _, err := recoverFenced(root, g.Grant, nil); err != nil {
			t.Fatal(err)
		}
		p := primeAuth(t, "a", "y", 2, 128, 2, 2)
		ad, err := suggestJournal(root, p)
		if err != nil || len(ad) != 2 {
			t.Fatal(err, ad)
		}
		g2 := mustJournalReserve(t, root, p, ad)
		// An invalid executable makes any accidental new child launch fail.
		v, err := runJournalTest(t, root, g2.Grant, authorityChildSpec{Exe: filepath.Join(t.TempDir(), "not-an-executable")}, nil)
		if err != nil || v.State != "SUCCEEDED" {
			t.Fatal(err, v)
		}
		verifyJournalResult(t, root, g2.Grant, "prime", 2, 0)
		if mustStatus(t, root).Spent != g.Charge+g2.Charge {
			t.Fatal("unearned refund")
		}
	})
	t.Run("no-adopt-of-adopt", func(t *testing.T) {
		root := journalRoot(t, authSettings("a"))
		g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 3, 1), nil)
		if v, err := runJournalTest(t, root, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=1"), nil); err == nil || v.State != "FAILED" {
			t.Fatal(err, v)
		}
		p := primeAuth(t, "a", "y", 2, 128, 3, 1)
		ad, err := suggestJournal(root, p)
		if err != nil || len(ad) != 1 {
			t.Fatal(err, ad)
		}
		g2 := mustJournalReserve(t, root, p, ad)
		if v, err := runJournalTest(t, root, g2.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=2"), nil); err == nil || v.State != "FAILED" {
			t.Fatal(err, v)
		}
		p3 := primeAuth(t, "a", "z", 3, 128, 3, 1)
		a3, err := suggestJournal(root, p3)
		if err != nil || len(a3) != 1 || a3[0].Index != 1 {
			t.Fatal(err, a3)
		}
		e := journalEntry(t, root, g2.Grant)
		bad := []AdoptRef{{g2.Grant, 0, attemptDigest(&e, e.Attempts[0])}, a3[0]}
		if _, err = reserveJournal(root, p3, 10, bad); err == nil {
			t.Fatal("adopt of adopt")
		}
		if _, err = reserveJournal(root, p3, 10, ad); err == nil {
			t.Fatal("non-immediate ancestor")
		}
		g3 := mustJournalReserve(t, root, p3, a3)
		if v, err := runJournalTest(t, root, g3.Grant, journalBackend(t), nil); err != nil || v.State != "SUCCEEDED" {
			t.Fatal(err, v)
		}
		verifyJournalResult(t, root, g3.Grant, "prime", 1, 2)
	})
}

// Recompute the entire suffix chain after altering a closed test ledger. Semantic
// replay, rather than merely a self-consistent digest, must reject these faults.
func TestJournalRehashedReplay(t *testing.T) {
	for _, mode := range []string{"verified-value", "verified-pid", "claim-order", "finish-proof", "finish-output", "adopt-source"} {
		t.Run(mode, func(t *testing.T) {
			root := journalRoot(t, authSettings("a"))
			g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
			if v, err := runJournalTest(t, root, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=1"), nil); err == nil || v.State != "FAILED" {
				t.Fatal(err, v)
			}
			p := primeAuth(t, "a", "y", 2, 128, 2, 1)
			ad, err := suggestJournal(root, p)
			if err != nil || len(ad) != 1 {
				t.Fatal(err, ad)
			}
			g2 := mustJournalReserve(t, root, p, ad)
			if v, err := runJournalTest(t, root, g2.Grant, journalBackend(t), nil); err != nil || v.State != "SUCCEEDED" {
				t.Fatal(err, v)
			}
			seq := mustStatus(t, root).Seq
			changed := false
			prev := ""
			for i := 1; i <= seq; i++ {
				path := filepath.Join(root, recordName(i))
				var r AuthorityRecord
				if err = readAuthorityFile(path, &r); err != nil {
					t.Fatal(err)
				}
				a := &r.Body.Event
				if !changed {
					switch mode {
					case "verified-value":
						if a.Kind == "VERIFIED" {
							a.Attempt.Prime.Bitmap[0] ^= 1
							a.Attempt.Prime.BitmapSHA = digest(a.Attempt.Prime.Bitmap)
							changed = true
						}
					case "verified-pid":
						if a.Kind == "VERIFIED" {
							a.Attempt.PID++
							a.Attempt.Prime.PID++
							changed = true
						}
					case "claim-order":
						if a.Kind == "CLAIM" {
							a.Attempt.Index++
							changed = true
						}
					case "finish-proof":
						if a.Kind == "FINISH" && a.Completion.Journal != nil {
							j := a.Completion.Journal
							j.Body.Proofs[0].Kind = "FRESH"
							j.Digest = digest(canonical(j.Body))
							changed = true
						}
					case "finish-output":
						if a.Kind == "FINISH" && a.Completion.Journal != nil {
							j := a.Completion.Journal
							j.Body.Bitmap[0] ^= 1
							j.Body.BitmapSHA = digest(j.Body.Bitmap)
							j.Digest = digest(canonical(j.Body))
							changed = true
						}
					case "adopt-source":
						if a.Kind == "ADOPT" {
							a.Attempt.Source.EvidenceSHA = strings.Repeat("0", 64)
							changed = true
						}
					}
				}
				if i > 1 {
					r.Body.Previous = prev
				}
				r.Digest = digest(canonical(r.Body))
				prev = r.Digest
				if err = os.WriteFile(path, canonical(r), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if !changed {
				t.Fatal("no mutation")
			}
			if _, err = statusAuthority(root); err == nil || !strings.Contains(err.Error(), "AUTH_REPLAY") {
				t.Fatal("rehashed chain admitted", err)
			}
		})
	}
}

func TestJournalHeadroomDurable(t *testing.T) {
	root := journalRoot(t, authSettings("a"))
	p := primeAuth(t, "a", "x", 1, 64, 1, 1)
	g, err := reserveJournal(root, p, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	// Fill the real ledger under the normal exclusive lock. Leave exactly enough
	// space for the outstanding grant including worst-case fencing/recovery.
	err = withAuthority(root, func(s *authorityState) error {
		if journalHeadroom(s) != 6 {
			return fmt.Errorf("initial headroom %d", journalHeadroom(s))
		}
		for s.Seq+journalHeadroom(s) < maxAuthorityRecords {
			if err := appendAuthority(root, s, AuthorityEvent{Kind: "TICK", Tick: s.Tick + 1}, nil); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	before := mustStatus(t, root)
	if before.Seq != 506 {
		t.Fatal(before.Seq)
	}
	mustErr(t, tickAuthority(root, before.Tick+1), "JOURNAL_HEADROOM")
	if !sameBytes(before, mustStatus(t, root)) {
		t.Fatal("state changed")
	}
	v, err := runJournalTest(t, root, g.Grant, journalBackend(t), nil)
	if err != nil || v.State != "SUCCEEDED" {
		t.Fatal(err, v)
	}
	verifyJournalResult(t, root, g.Grant, "prime", 0, 1)
	if s := mustStatus(t, root); s.Seq != 511 || s.Held != (Units{}) {
		t.Fatal(s)
	}
}

func TestJournalSharedAuthority(t *testing.T) {
	t.Run("cross-contract-capacity", func(t *testing.T) {
		root := journalRoot(t, authSettings("a", "b"))
		p := primeAuth(t, "a", "x", 1, 128, 4, 2)
		d := dagAuth(t, "b", "y", 1)
		type claim struct {
			v   GrantView
			err error
		}
		ch := make(chan claim, 2)
		start := make(chan struct{})
		for _, plan := range []AuthorityPlan{p, d} {
			go func(plan AuthorityPlan) { <-start; v, err := reserveJournal(root, plan, 10, nil); ch <- claim{v, err} }(plan)
		}
		close(start)
		a, b := <-ch, <-ch
		if a.err != nil {
			a, b = b, a
		}
		if a.err != nil || b.err == nil || !strings.Contains(b.err.Error(), "AUTH_CAPACITY") {
			t.Fatal(a, b)
		}
		if s := mustStatus(t, root); s.Held != a.v.Peak || len(s.Grants) != 1 || s.Spent != a.v.Charge {
			t.Fatal(s)
		}
		if err := cancelAuthority(root, a.v.Grant); err != nil {
			t.Fatal(err)
		}
		if s := mustStatus(t, root); s.Held != (Units{}) || s.Spent != a.v.Charge {
			t.Fatal(s)
		}
		next := p
		if a.v.Kind == "prime" {
			next = d
		}
		g := mustJournalReserve(t, root, next, nil)
		if v, err := runJournalTest(t, root, g.Grant, journalBackend(t), nil); err != nil || v.State != "SUCCEEDED" {
			t.Fatal(v, err)
		}
		verifyJournalResult(t, root, g.Grant, g.Kind, 0, len(initialAttempts(journalEntry(t, root, g.Grant).Reservation)))
	})
	t.Run("adoption-is-not-refund", func(t *testing.T) {
		s := authSettings("a")
		s.Budget = 100
		s.Fields[0].Budget = 21
		root := journalRoot(t, s)
		g := mustJournalReserve(t, root, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
		fencedExitCode(t, journalCoordinator(t, root, g.Grant, "AFTER_VERIFIED_1", ""), 47)
		if _, err := fenceAuthority(root, g.Grant); err != nil {
			t.Fatal(err)
		}
		if _, err := recoverFenced(root, g.Grant, nil); err != nil {
			t.Fatal(err)
		}
		p := primeAuth(t, "a", "y", 2, 128, 2, 1)
		ad, err := suggestJournal(root, p)
		if err != nil || len(ad) != 2 {
			t.Fatal(ad, err)
		}
		before := mustStatus(t, root)
		_, err = reserveJournal(root, p, 10, ad)
		mustErr(t, err, "AUTH_BUDGET")
		if !sameBytes(before, mustStatus(t, root)) {
			t.Fatal("budget or state changed")
		}
	})
}
