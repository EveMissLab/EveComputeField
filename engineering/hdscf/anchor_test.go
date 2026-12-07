//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func anchorRoot(t *testing.T, s AuthoritySettings) (string, string) {
	t.Helper()
	d := t.TempDir()
	r, a := filepath.Join(d, "ledger"), filepath.Join(d, "witness")
	if err := initAnchored(r, a, s); err != nil {
		t.Fatal(err)
	}
	return r, a
}
func anchorConsistent(t *testing.T, r, a string, seq int) {
	t.Helper()
	v := mustStatus(t, r)
	p, c, e := anchorInventory(a)
	if e != nil || v.Seq != seq || p != seq || c != seq {
		t.Fatal(v.Seq, p, c, e, seq)
	}
	for i := 1; i <= seq; i++ {
		x, e := os.ReadFile(filepath.Join(r, recordName(i)))
		if e != nil {
			t.Fatal(e)
		}
		y, e := os.ReadFile(filepath.Join(a, recordName(i)))
		if e != nil || !bytes.Equal(x, y) {
			t.Fatal("mirror", i, e)
		}
	}
}
func TestAnchorGenesisAndManagedAllowlist(t *testing.T) {
	d := t.TempDir()
	s := authSettings("a")
	for _, tc := range []struct{ name, r, a string }{{"same", filepath.Join(d, "a"), filepath.Join(d, "a")}, {"child", filepath.Join(d, "b"), filepath.Join(d, "b", "a")}, {"parent", filepath.Join(d, "c", "a"), filepath.Join(d, "c")}} {
		t.Run(tc.name, func(t *testing.T) {
			if initAnchored(tc.r, tc.a, s) == nil {
				t.Fatal("invalid paths")
			}
		})
	}
	r, a := anchorRoot(t, s)
	anchorConsistent(t, r, a, 0)
	if initAnchored(r, a, s) == nil {
		t.Fatal("reinit")
	}
	for _, cmd := range []string{"run", "demo", "worker", "dag-run", "dag-worker", "dag-demo", "field-start", "field-next", "authority-anchor-init", "authority-init", "authority-init-fenced", "authority-init-journal", "authority-run", "authority-run-fenced", "authority-fenced-worker", "authority-reserve-prime", "authority-reserve-dag", "unknown"} {
		t.Run(cmd, func(t *testing.T) {
			if managedCommand(cmd) {
				t.Fatal("managed bypass")
			}
		})
	}
	for _, cmd := range []string{"authority-anchor-reconcile", "authority-journal-reserve", "authority-journal-run", "authority-journal-worker", "authority-fence", "authority-recover", "authority-status", "authority-export"} {
		if !managedCommand(cmd) {
			t.Fatal(cmd)
		}
	}
}
func TestAnchorCrashHelper(t *testing.T) {
	stage := os.Getenv("HDSCF_ANCHOR_CRASH")
	if stage == "" {
		t.Skip("subprocess entry")
	}
	r := os.Getenv("HDSCF_ANCHOR_ROOT")
	err := withAuthority(r, func(s *authorityState) error {
		return appendAuthority(r, s, AuthorityEvent{Kind: "TICK", Tick: 1}, func(x string) {
			if x == stage {
				os.Exit(49)
			}
		})
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(50)
	}
	os.Exit(51)
}
func TestAnchorNineCrashWindows(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, phase := range []string{"PREPARE", "LEDGER", "COMMIT"} {
		for _, point := range []string{"BEFORE_LINK", "AFTER_LINK", "AFTER_SYNC"} {
			stage := phase + "-" + point
			t.Run(stage, func(t *testing.T) {
				r, a := anchorRoot(t, authSettings("a"))
				cmd := exec.Command(exe, "-test.run=^TestAnchorCrashHelper$")
				cmd.Env = append(os.Environ(), "HDSCF_ANCHOR_CRASH="+stage, "HDSCF_ANCHOR_ROOT="+r, "GORACE=atexit_sleep_ms=0")
				out, e := cmd.CombinedOutput()
				ee, ok := e.(*exec.ExitError)
				if !ok || ee.ExitCode() != 49 {
					t.Fatal(stage, e, string(out))
				}
				pre, commit, e := anchorInventory(a)
				if e != nil {
					t.Fatal(e)
				}
				v, e := statusAuthority(r)
				if pre != commit {
					mustErr(t, e, "ANCHOR_PENDING_RECONCILE")
					mustErr(t, tickAuthority(r, 2), "ANCHOR_PENDING_RECONCILE")
				} else if e != nil {
					t.Fatal(e, v)
				}
				if e = reconcileAnchor(r); e != nil {
					t.Fatal(e)
				}
				seq := 1
				if stage == "PREPARE-BEFORE_LINK" {
					seq = 0
				}
				anchorConsistent(t, r, a, seq)
				if mustStatus(t, r).Tick != seq {
					t.Fatal("tick")
				}
				if e = reconcileAnchor(r); e != nil {
					t.Fatal(e)
				}
				anchorConsistent(t, r, a, seq)
			})
		}
	}
}
func TestAnchorDivergence(t *testing.T) {
	for _, name := range []string{"ledger-tail", "ledger-rehash", "anchor-tail", "anchor-fork", "commit-bad", "missing-anchor", "copied-root", "config-mismatch", "commit-gap", "root-symlink", "lock-hardlink"} {
		t.Run(name, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			if e := tickAuthority(r, 1); e != nil {
				t.Fatal(e)
			}
			if e := tickAuthority(r, 2); e != nil {
				t.Fatal(e)
			}
			switch name {
			case "ledger-tail":
				if e := os.Remove(filepath.Join(r, recordName(2))); e != nil {
					t.Fatal(e)
				}
			case "ledger-rehash":
				var x AuthorityRecord
				f := filepath.Join(r, recordName(2))
				if e := readAuthorityFile(f, &x); e != nil {
					t.Fatal(e)
				}
				x.Body.Event.Tick = 3
				x.Digest = digest(canonical(x.Body))
				if e := os.WriteFile(f, canonical(x), 0600); e != nil {
					t.Fatal(e)
				}
			case "anchor-tail":
				for _, f := range []string{commitName(2), recordName(2)} {
					if e := os.Remove(filepath.Join(a, f)); e != nil {
						t.Fatal(e)
					}
				}
			case "anchor-fork":
				var x AuthorityRecord
				f := filepath.Join(a, recordName(2))
				if e := readAuthorityFile(f, &x); e != nil {
					t.Fatal(e)
				}
				x.Body.Event.Tick = 3
				x.Digest = digest(canonical(x.Body))
				if e := os.WriteFile(f, canonical(x), 0600); e != nil {
					t.Fatal(e)
				}
			case "commit-bad":
				var c AnchorCommit
				f := filepath.Join(a, commitName(2))
				if e := readAuthorityFile(f, &c); e != nil {
					t.Fatal(e)
				}
				c.Head = strings.Repeat("0", 64)
				if e := os.WriteFile(f, canonical(c), 0600); e != nil {
					t.Fatal(e)
				}
			case "missing-anchor":
				if e := os.Rename(a, a+"-missing"); e != nil {
					t.Fatal(e)
				}
			case "copied-root":
				dest := r + "-copy"
				if e := os.Mkdir(dest, 0700); e != nil {
					t.Fatal(e)
				}
				for _, n := range []string{"config.json", "AUTHORITY.LOCK", recordName(1), recordName(2)} {
					b, e := os.ReadFile(filepath.Join(r, n))
					if e != nil {
						t.Fatal(e)
					}
					if e = os.WriteFile(filepath.Join(dest, n), b, 0600); e != nil {
						t.Fatal(e)
					}
				}
				r = dest
			case "config-mismatch":
				var c AuthorityConfig
				f := filepath.Join(a, "config.json")
				if e := readAuthorityFile(f, &c); e != nil {
					t.Fatal(e)
				}
				c.Settings.Budget--
				if e := os.WriteFile(f, canonical(c), 0600); e != nil {
					t.Fatal(e)
				}
			case "commit-gap":
				if e := os.Remove(filepath.Join(a, commitName(1))); e != nil {
					t.Fatal(e)
				}
			case "lock-hardlink":
				if e := os.Remove(filepath.Join(a, "AUTHORITY.LOCK")); e != nil {
					t.Fatal(e)
				}
				if e := os.Link(filepath.Join(r, "AUTHORITY.LOCK"), filepath.Join(a, "AUTHORITY.LOCK")); e != nil {
					t.Fatal(e)
				}
			case "root-symlink":
				dest := r + "-alias"
				if e := os.Symlink(r, dest); e != nil {
					t.Fatal(e)
				}
				r = dest
			}
			if _, e := statusAuthority(r); e == nil {
				t.Fatal("accepted divergent history")
			}
			if e := tickAuthority(r, 4); e == nil {
				t.Fatal("mutation admitted")
			}
			if e := reconcileAnchor(r); e == nil {
				t.Fatal("repair accepted corrupt history")
			}
		})
	}
}
func TestAnchorRealExecutionAndAdopt(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a", "b"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
	if _, e := reserveAuthority(r, primeAuth(t, "b", "other", 1, 128, 2, 1), 10, nil); e == nil {
		t.Fatal("legacy reserve")
	}
	if _, e := startAuthority(r, g.Grant); e == nil {
		t.Fatal("legacy start")
	}
	if _, e := startFenced(r, g.Grant, nil); e == nil {
		t.Fatal("v2 start")
	}
	v, e := runJournalTest(t, r, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=1"), nil)
	if e == nil || v.State != "FAILED" {
		t.Fatal(v, e)
	}
	p := primeAuth(t, "a", "y", 2, 128, 2, 1)
	ad, e := suggestJournal(r, p)
	if e != nil || len(ad) != 1 {
		t.Fatal(ad, e)
	}
	g2 := mustJournalReserve(t, r, p, ad)
	v, e = runJournalTest(t, r, g2.Grant, journalBackend(t), nil)
	if e != nil || v.State != "SUCCEEDED" {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, g2.Grant, "prime", 1, 1)
	dag := mustJournalReserve(t, r, dagAuth(t, "b", "z", 1), nil)
	v, e = runJournalTest(t, r, dag.Grant, journalBackend(t), nil)
	if e != nil || v.State != "SUCCEEDED" {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, dag.Grant, "dag", 0, 8)
	v2 := mustStatus(t, r)
	if v2.Held != (Units{}) || v2.Spent != 63 {
		t.Fatal(v2.Held, v2.Spent)
	}
	anchorConsistent(t, r, a, v2.Seq)
	t.Logf("anchored two-contract execution seq=%d spent=%d adopted=1", v2.Seq, v2.Spent)
}
func TestAnchorVerifiedCrashRecovery(t *testing.T) {
	for _, stage := range []string{"VERIFIED-PREPARE-AFTER_SYNC", "VERIFIED-LEDGER-AFTER_SYNC", "VERIFIED-COMMIT-AFTER_SYNC"} {
		t.Run(stage, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			g := mustJournalReserve(t, r, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
			cmd := journalCoordinator(t, r, g.Grant, stage, "")
			out, e := cmd.CombinedOutput()
			ee, ok := e.(*exec.ExitError)
			if !ok || ee.ExitCode() != 47 {
				t.Fatal(e, string(out))
			}
			if stage != "VERIFIED-COMMIT-AFTER_SYNC" {
				_, e = statusAuthority(r)
				mustErr(t, e, "ANCHOR_PENDING_RECONCILE")
			}
			if e = reconcileAnchor(r); e != nil {
				t.Fatal(e)
			}
			if x := journalEntry(t, r, g.Grant); x.Attempts[0].State != "VERIFIED" || x.State != "ACTIVE" {
				t.Fatal(x.State, x.Attempts[0].State)
			}
			if _, e = fenceAuthority(r, g.Grant); e != nil {
				t.Fatal(e)
			}
			if _, e = recoverFenced(r, g.Grant, nil); e != nil {
				t.Fatal(e)
			}
			p := primeAuth(t, "a", "y", 2, 128, 2, 1)
			ad, e := suggestJournal(r, p)
			if e != nil || len(ad) != 1 {
				t.Fatal(ad, e)
			}
			g2 := mustJournalReserve(t, r, p, ad)
			v, e := runJournalTest(t, r, g2.Grant, journalBackend(t), nil)
			if e != nil || v.State != "SUCCEEDED" {
				t.Fatal(v, e)
			}
			verifyJournalResult(t, r, g2.Grant, "prime", 1, 1)
			anchorConsistent(t, r, a, mustStatus(t, r).Seq)
		})
	}
}
func TestAnchorConcurrentReserve(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a", "b"))
	ps := []AuthorityPlan{primeAuth(t, "a", "x", 1, 128, 4, 4), dagAuth(t, "b", "y", 1)}
	var wg sync.WaitGroup
	out := make(chan error, 2)
	for _, p := range ps {
		wg.Add(1)
		go func(p AuthorityPlan) { defer wg.Done(); _, e := reserveJournal(r, p, 10, nil); out <- e }(p)
	}
	wg.Wait()
	close(out)
	n := 0
	for e := range out {
		if e == nil {
			n++
		} else {
			mustErr(t, e, "AUTH_CAPACITY")
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
	anchorConsistent(t, r, a, 1)
}

func TestAnchorControlCrashHelper(t *testing.T) {
	mode := os.Getenv("HDSCF_ANCHOR_CONTROL")
	if mode == "" {
		t.Skip("subprocess entry")
	}
	r, g := os.Getenv("HDSCF_ANCHOR_ROOT"), os.Getenv("HDSCF_ANCHOR_GRANT")
	hook := func(s string) {
		if s == "PREPARE-AFTER_SYNC" {
			os.Exit(52)
		}
	}
	var err error
	if mode == "start" {
		var ss *fenceSession
		ss, err = startFencedFor(r, g, journalAuthorityProtocol, hook)
		if ss != nil {
			ss.file.Close()
		}
	} else if mode == "recover" {
		_, err = recoverFenced(r, g, hook)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	os.Exit(53)
}
func TestAnchorControlPending(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, mode := range []string{"start", "finish", "recover"} {
		t.Run(mode, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			g := mustJournalReserve(t, r, primeAuth(t, "a", "x", 1, 64, 1, 1), nil)
			if mode == "recover" {
				ss, e := startFencedFor(r, g.Grant, journalAuthorityProtocol, nil)
				if e != nil {
					t.Fatal(e)
				}
				ss.file.Close()
				if _, e = fenceAuthority(r, g.Grant); e != nil {
					t.Fatal(e)
				}
			}
			var cmd *exec.Cmd
			expected := 52
			if mode == "finish" {
				cmd = journalCoordinator(t, r, g.Grant, "FINISH-PREPARE-AFTER_SYNC", "")
				expected = 47
			} else {
				cmd = exec.Command(exe, "-test.run=^TestAnchorControlCrashHelper$")
				cmd.Env = append(os.Environ(), "HDSCF_ANCHOR_CONTROL="+mode, "HDSCF_ANCHOR_ROOT="+r, "HDSCF_ANCHOR_GRANT="+g.Grant, "GORACE=atexit_sleep_ms=0")
			}
			out, e := cmd.CombinedOutput()
			ee, ok := e.(*exec.ExitError)
			if !ok || ee.ExitCode() != expected {
				t.Fatal(e, string(out))
			}
			_, e = statusAuthority(r)
			mustErr(t, e, "ANCHOR_PENDING_RECONCILE")
			if _, e = authorityResult(r, g.Grant); e == nil {
				t.Fatal("premature result")
			}
			if e = reconcileAnchor(r); e != nil {
				t.Fatal(e)
			}
			switch mode {
			case "start":
				if x := journalEntry(t, r, g.Grant); x.State != "ACTIVE" || x.Attempts[0].State != "PENDING" {
					t.Fatal(x.State)
				}
				if _, e = fenceAuthority(r, g.Grant); e != nil {
					t.Fatal(e)
				}
				if _, e = recoverFenced(r, g.Grant, nil); e != nil {
					t.Fatal(e)
				}
			case "finish":
				verifyJournalResult(t, r, g.Grant, "prime", 0, 1)
			case "recover":
				if journalEntry(t, r, g.Grant).State != "RECOVERED" {
					t.Fatal("not recovered")
				}
			}
			v := mustStatus(t, r)
			if v.Held != (Units{}) || v.Spent != 8 {
				t.Fatal(v)
			}
			anchorConsistent(t, r, a, v.Seq)
		})
	}
}
func TestAnchorLiveOrphan(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "x", 1, 128, 2, 1), nil)
	gate := filepath.Join(t.TempDir(), "gate")
	cmd := journalCoordinator(t, r, g.Grant, "unused", gate)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = os.WriteFile(gate+".release", []byte("1"), 0600); _ = cmd.Process.Kill() }()
	waitFor(t, "v4 live child", func() bool { _, e := os.Stat(gate + ".ready"); return e == nil })
	if x := journalEntry(t, r, g.Grant); x.Attempts[0].State != "CLAIMED" {
		t.Fatal(x.Attempts[0].State)
	}
	if e := cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	if e := cmd.Wait(); e == nil {
		t.Fatal("not killed")
	}
	if _, e := fenceAuthority(r, g.Grant); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		_, e := recoverFenced(r, g.Grant, nil)
		mustErr(t, e, "FENCE_BUSY")
		if mustStatus(t, r).Held != g.Peak {
			t.Fatal("premature release")
		}
	}
	if e := reconcileAnchor(r); e != nil {
		t.Fatal(e)
	}
	if mustStatus(t, r).Held != g.Peak {
		t.Fatal("reconcile released live worker")
	}
	if e := os.WriteFile(gate+".release", []byte("1"), 0600); e != nil {
		t.Fatal(e)
	}
	waitFor(t, "v4 quiet child", func() bool { v, e := recoverFenced(r, g.Grant, nil); return e == nil && v.State == "RECOVERED" })
	if x := journalEntry(t, r, g.Grant); x.Attempts[0].State != "CLAIMED" {
		t.Fatal("late verified")
	}
	p := primeAuth(t, "a", "y", 2, 128, 2, 1)
	ad, e := suggestJournal(r, p)
	if e != nil || len(ad) != 0 {
		t.Fatal(ad, e)
	}
	g2 := mustJournalReserve(t, r, p, ad)
	v, e := runJournalTest(t, r, g2.Grant, journalBackend(t), nil)
	if e != nil || v.State != "SUCCEEDED" {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, g2.Grant, "prime", 0, 2)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
}

func TestAnchorManagedScope(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	s, e := replayAuthority(r)
	if e != nil {
		t.Fatal(e)
	}
	oldR, oldA, oldSHA := managedRoot, managedAnchor, managedConfigSHA
	defer func() { managedRoot, managedAnchor, managedConfigSHA = oldR, oldA, oldSHA }()
	managedRoot, managedAnchor, managedConfigSHA = r, a, digest(canonical(s.Config))
	if !managedConfigured() || managedScope(r, s.Config) != nil {
		t.Fatal("valid pin")
	}
	for _, name := range []string{"wrong-root", "wrong-anchor", "wrong-genesis", "downgrade", "unprovisioned"} {
		t.Run(name, func(t *testing.T) {
			c := copyJSON(s.Config)
			root := r
			switch name {
			case "wrong-root":
				root = r + "-different"
			case "wrong-anchor":
				c.Anchor.Path = a + "-different"
			case "wrong-genesis":
				c.Settings.Budget--
			case "downgrade":
				c.Protocol = journalAuthorityProtocol
				c.Anchor = nil
			case "unprovisioned":
				managedConfigSHA = ""
				defer func() { managedConfigSHA = digest(canonical(s.Config)) }()
			}
			if managedScope(root, c) == nil {
				t.Fatal("scope accepted")
			}
		})
	}
}

func TestAnchorInvalidPending(t *testing.T) {
	for _, mode := range []string{"bad-chain", "bad-event", "two-pending"} {
		t.Run(mode, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			s, e := replayAuthority(r)
			if e != nil {
				t.Fatal(e)
			}
			record := authorityRecord(s, AuthorityEvent{Kind: "TICK", Tick: 1})
			if mode == "bad-chain" {
				record.Body.Previous = "wrong"
				record.Digest = digest(canonical(record.Body))
			}
			if mode == "bad-event" {
				record = authorityRecord(s, AuthorityEvent{Kind: "TICK", Tick: 0})
			}
			if e = publishAuthority(a, record, nil); e != nil {
				t.Fatal(e)
			}
			if mode == "two-pending" {
				record.Body.Seq = 2
				record.Digest = digest(canonical(record.Body))
				if e = publishAuthority(a, record, nil); e != nil {
					t.Fatal(e)
				}
			}
			if e = reconcileAnchor(r); e == nil {
				t.Fatal("invalid pending replay")
			}
			if _, e = os.Stat(filepath.Join(r, recordName(1))); !os.IsNotExist(e) {
				t.Fatal("published invalid record")
			}
		})
	}
}
func TestAnchorPairedRollbackBoundary(t *testing.T) {
	// Deliberate negative control without any active grant: two directories are
	// not independent if the same actor can roll both back. A saved checkpoint helps.
	r, a := anchorRoot(t, authSettings("a"))
	if e := tickAuthority(r, 1); e != nil {
		t.Fatal(e)
	}
	if e := tickAuthority(r, 2); e != nil {
		t.Fatal(e)
	}
	cp, e := checkpointAuthority(r)
	if e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{filepath.Join(r, recordName(2)), filepath.Join(a, recordName(2)), filepath.Join(a, commitName(2))} {
		if e = os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
	anchorConsistent(t, r, a, 1)
	if e = verifyCheckpoint(r, cp); e == nil {
		t.Fatal("saved checkpoint did not detect paired rollback")
	}
	t.Log("paired rollback accepted without independent checkpoint: boundary preserved")
}
