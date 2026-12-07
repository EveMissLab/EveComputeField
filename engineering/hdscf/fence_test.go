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

func fencedRoot(t *testing.T, fields ...string) string {
	t.Helper()
	d := filepath.Join(t.TempDir(), "ledger")
	if err := initAuthorityProtocol(d, authSettings(fields...), fencedAuthorityProtocol); err != nil {
		t.Fatal(err)
	}
	return d
}
func waitFor(t *testing.T, what string, f func() bool) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if f() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("timeout " + what)
}
func TestFencedWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_FENCED_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	f := os.NewFile(3, "fence")
	inheritedFence = f
	var w FencedWork
	if err := readCanonical(os.Stdin, &w, maxWire); err != nil {
		os.Exit(81)
	}
	if _, err := fencePermit(w.Root, w.Grant, w.Fence, f); err != nil {
		os.Exit(82)
	}
	if gate := os.Getenv("HDSCF_FENCED_GATE"); gate != "" {
		var early FencedReply
		completed := os.Getenv("HDSCF_FENCED_AFTER_WORK") == "1"
		if completed {
			var err error
			early, err = fencedWorker(w, f)
			if err != nil {
				os.Exit(87)
			}
		}
		if err := os.WriteFile(gate+".ready", []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			os.Exit(83)
		}
		until := time.Now().Add(12 * time.Second)
		for {
			if _, err := os.Stat(gate + ".release"); err == nil {
				break
			}
			if time.Now().After(until) {
				os.Exit(84)
			}
			time.Sleep(10 * time.Millisecond)
		}
		if completed {
			_, _ = os.Stdout.Write(canonical(early))
			os.Exit(0)
		}
		// Delayed work is forced through the durable fence again.
		_, err := fencedWorker(w, f)
		if err == nil {
			_ = os.WriteFile(gate+".outcome", []byte("unexpected-accept"), 0600)
			os.Exit(85)
		}
		_ = os.WriteFile(gate+".outcome", []byte(err.Error()), 0600)
		os.Exit(17)
	}
	v, err := fencedWorker(w, f)
	if err != nil {
		os.Exit(86)
	}
	if os.Getenv("HDSCF_FENCED_FAIL") == "1" {
		os.Exit(17)
	}
	if os.Getenv("HDSCF_FENCED_WRONG_REPLY") == "1" {
		v.Fence.Token = strings.Repeat("0", 64)
	}
	_, _ = os.Stdout.Write(canonical(v))
	os.Exit(0)
}
func fencedBackend(t *testing.T, extra ...string) authorityChildSpec {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	env := append(append(os.Environ(), "HDSCF_FENCED_CHILD=1", "GORACE=atexit_sleep_ms=0"), extra...)
	a := []string{"-test.run=^TestFencedWorkerHelper$"}
	return authorityChildSpec{Exe: exe, PrimeArgs: a, PrimeEnv: env, DAGArgs: a, DAGEnv: env}
}
func TestFencedCoordinatorHelper(t *testing.T) {
	mode := os.Getenv("HDSCF_FENCED_COORD")
	if mode == "" {
		t.Skip("subprocess entry")
	}
	root, g := os.Getenv("HDSCF_FENCED_ROOT"), os.Getenv("HDSCF_FENCED_GRANT")
	hook := func(s string) {
		if s == mode {
			os.Exit(37)
		}
	}
	switch {
	case strings.HasPrefix(mode, "RECOVER-"):
		_, err := recoverFenced(root, g, func(s string) {
			if "RECOVER-"+s == mode {
				os.Exit(38)
			}
		})
		if err != nil {
			os.Exit(91)
		}
	case strings.HasPrefix(mode, "START-"):
		ss, err := startFenced(root, g, func(s string) {
			if "START-"+s == mode {
				os.Exit(39)
			}
		})
		if err != nil {
			os.Exit(92)
		}
		ss.file.Close()
	default:
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		extra := []string{}
		if gate := os.Getenv("HDSCF_FENCED_GATE"); gate != "" {
			extra = append(extra, "HDSCF_FENCED_GATE="+gate)
			if mode == "LIVE_FINISH" {
				extra = append(extra, "HDSCF_FENCED_AFTER_WORK=1")
			}
		}
		_, err := runFenced(ctx, root, g, fencedBackend(t, extra...), hook)
		if err != nil {
			if mode == "LIVE_FINISH" {
				os.Exit(40)
			}
			os.Exit(93)
		}
	}
	os.Exit(0)
}
func coordinatorCmd(t *testing.T, root, g, mode, gate string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(exe, "-test.run=^TestFencedCoordinatorHelper$")
	cmd.Env = append(os.Environ(), "HDSCF_FENCED_COORD="+mode, "HDSCF_FENCED_ROOT="+root, "HDSCF_FENCED_GRANT="+g, "HDSCF_FENCED_GATE="+gate, "GORACE=atexit_sleep_ms=0")
	return cmd
}
func fencedExitCode(t *testing.T, cmd *exec.Cmd, n int) {
	t.Helper()
	b, err := cmd.CombinedOutput()
	e, ok := err.(*exec.ExitError)
	if !ok || e.ExitCode() != n {
		t.Fatalf("wanted exit %d got %v %s", n, err, b)
	}
}
func TestFencedNormalAndFailure(t *testing.T) {
	for _, kind := range []string{"prime", "dag", "exit17", "wrong-token"} {
		t.Run(kind, func(t *testing.T) {
			root := fencedRoot(t, "a")
			p := primeAuth(t, "a", "x", 1, 128, 2, 1)
			if kind == "dag" {
				p = dagAuth(t, "a", "x", 1)
			}
			g := mustReserve(t, root, p, 10)
			if _, err := startAuthority(root, g.Grant); err == nil {
				t.Fatal("legacy start bypass")
			}
			b := fencedBackend(t)
			if kind == "exit17" {
				b = fencedBackend(t, "HDSCF_FENCED_FAIL=1")
			}
			if kind == "wrong-token" {
				b = fencedBackend(t, "HDSCF_FENCED_WRONG_REPLY=1")
			}
			v, err := runFenced(context.Background(), root, g.Grant, b, nil)
			if kind == "prime" || kind == "dag" {
				if err != nil || v.State != "SUCCEEDED" {
					t.Fatal(err, v.State)
				}
				if _, err = authorityResult(root, g.Grant); err != nil {
					t.Fatal(err)
				}
			} else {
				if err == nil || v.State != "FAILED" {
					t.Fatal("failure accepted", err, v.State)
				}
				if _, err = authorityResult(root, g.Grant); err == nil {
					t.Fatal("result")
				}
			}
			s := mustStatus(t, root)
			if s.Held != (Units{}) || s.Spent != g.Charge || v.Fence == nil || v.Launched != v.Reaped {
				t.Fatal(s)
			}
			if _, err = runFenced(context.Background(), root, g.Grant, b, nil); err == nil {
				t.Fatal("relaunch")
			}
			if _, err = recoverFenced(root, g.Grant, nil); err == nil {
				t.Fatal("recovery without fence")
			}
			t.Logf("kind=%s state=%s launched=%d reaped=%d", kind, v.State, v.Launched, v.Reaped)
		})
	}
}
func TestFencePermitAndIdentity(t *testing.T) {
	root := fencedRoot(t, "a")
	p := primeAuth(t, "a", "x", 1, 128, 2, 1)
	g := mustReserve(t, root, p, 10)
	ss, err := startFenced(root, g.Grant, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.file.Close()
	w := FencedWork{Root: root, Grant: g.Grant, Fence: ss.fence, Prime: &WorkerRequest{p.Prime.Envelope, p.Prime.Envelope.Body.Jobs[0]}}
	if _, err = fencedWorker(w, ss.file); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"token", "inode", "startseq", "grant", "envelope", "job", "independent-fd", "closed-fd"} {
		t.Run(name, func(t *testing.T) {
			bad := copyJSON(w)
			f := ss.file
			switch name {
			case "token":
				bad.Fence.Token = strings.Repeat("0", 64)
			case "inode":
				bad.Fence.Inode++
			case "startseq":
				bad.Fence.StartSeq++
			case "grant":
				bad.Grant = "other"
			case "envelope":
				bad.Prime.Envelope.Digest = "other"
			case "job":
				bad.Prime.Job.Attempt = "other"
			case "independent-fd":
				f, err = openFence(root, g.Grant)
				if err != nil {
					t.Fatal(err)
				}
				defer f.Close()
			case "closed-fd":
				f, err = openFence(root, g.Grant)
				if err != nil {
					t.Fatal(err)
				}
				f.Close()
			}
			if _, err := fencedWorker(bad, f); err == nil {
				t.Fatal("accepted")
			}
		})
	}
	if _, err = finishAuthority(root, g.Grant, AuthorityCompletion{Outcome: "FAILED", Reason: "EXECUTION_FAILED"}); err == nil {
		t.Fatal("legacy finish bypass")
	}
	if _, err = recoverFenced(root, g.Grant, nil); err == nil {
		t.Fatal("not fenced")
	}
	v, err := fenceAuthority(root, g.Grant)
	if err != nil || v.State != "STOPPING" {
		t.Fatal(err, v)
	}
	if _, err = fencedWorker(w, ss.file); err == nil {
		t.Fatal("delayed worker")
	}
	if _, err = recoverFenced(root, g.Grant, nil); err == nil || !strings.Contains(err.Error(), "FENCE_BUSY") {
		t.Fatal(err)
	}
	if s := mustStatus(t, root); s.Held != g.Peak {
		t.Fatal(s)
	}
	ss.file.Close()
	v, err = recoverFenced(root, g.Grant, nil)
	if err != nil || v.State != "RECOVERED" {
		t.Fatal(err, v)
	}
	old := mustStatus(t, root)
	again, err := recoverFenced(root, g.Grant, nil)
	if err != nil || !sameBytes(again, v) || !sameBytes(old, mustStatus(t, root)) {
		t.Fatal("nonidempotent")
	}
	if _, err = authorityResult(root, g.Grant); err == nil {
		t.Fatal("recovered result fabricated")
	}
	next := primeAuth(t, "a", "y", 2, 128, 2, 1)
	n := mustReserve(t, root, next, 12)
	ss2, err := startFenced(root, n.Grant, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss2.file.Close()
	if ss2.fence.Token == ss.fence.Token || ss2.fence.Inode == ss.fence.Inode && ss2.fence.Device == ss.fence.Device {
		t.Fatal("reused")
	}
	if _, err = fencedWorker(w, ss2.file); err == nil {
		t.Fatal("old start")
	}
	if s := mustStatus(t, root); s.Spent != g.Charge+n.Charge {
		t.Fatal("refunded")
	}
}
func TestActualOrphanFence(t *testing.T) {
	root := fencedRoot(t, "a", "b")
	g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
	gate := filepath.Join(t.TempDir(), "gate")
	cmd := coordinatorCmd(t, root, g.Grant, "WAIT", gate)
	var buf bytes.Buffer
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.WriteFile(gate+".release", []byte("1"), 0600)
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	waitFor(t, "worker permit", func() bool { _, err := os.Stat(gate + ".ready"); return err == nil })
	b, err := os.ReadFile(gate + ".ready")
	if err != nil {
		t.Fatal(err)
	}
	workerPID, err := strconv.Atoi(string(b))
	if err != nil || workerPID == cmd.Process.Pid {
		t.Fatal("pid")
	}
	if err = cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	if err = cmd.Wait(); err == nil {
		t.Fatal("not killed")
	}
	if _, err = fenceAuthority(root, g.Grant); err != nil {
		t.Fatal(err)
	}
	// The actual orphan still holds the inherited OFD, despite coordinator death.
	for i := 0; i < 3; i++ {
		if _, err = recoverFenced(root, g.Grant, nil); err == nil || !strings.Contains(err.Error(), "FENCE_BUSY") {
			t.Fatal("premature release", err)
		}
	}
	if s := mustStatus(t, root); s.Held != g.Peak || s.Grants[0].State != "STOPPING" {
		t.Fatal(s)
	}
	if err = os.WriteFile(gate+".release", []byte("1"), 0600); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "worker rejection", func() bool {
		b, e := os.ReadFile(gate + ".outcome")
		return e == nil && string(b) == "FENCE_NOT_ACTIVE"
	})
	var v GrantView
	waitFor(t, "kernel lock released", func() bool { var e error; v, e = recoverFenced(root, g.Grant, nil); return e == nil })
	if v.State != "RECOVERED" || mustStatus(t, root).Held != (Units{}) {
		t.Fatal(v)
	}
	// Same semantic field may now reserve a distinct new generation; old charge remains.
	n := mustReserve(t, root, primeAuth(t, "a", "x2", 2, 128, 1, 1), 20)
	v, err = runFenced(context.Background(), root, n.Grant, fencedBackend(t), nil)
	if err != nil || v.State != "SUCCEEDED" {
		t.Fatal(err, v)
	}
	t.Logf("actual supervisor SIGKILL; orphan worker PID=%d kept lock; 3 busy refusals; delayed work rejected; new epoch succeeded", workerPID)
}
func TestFencedCrashWindows(t *testing.T) {
	for _, mode := range []string{"START-BEFORE_LINK", "START-AFTER_LINK", "START-AFTER_SYNC", "AFTER_START", "BEFORE_FINISH", "AFTER_LINK", "AFTER_SYNC", "RECOVER-BEFORE_LINK", "RECOVER-AFTER_LINK", "RECOVER-AFTER_SYNC"} {
		t.Run(mode, func(t *testing.T) {
			root := fencedRoot(t, "a")
			g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
			if strings.HasPrefix(mode, "RECOVER-") {
				ss, err := startFenced(root, g.Grant, nil)
				if err != nil {
					t.Fatal(err)
				}
				ss.file.Close()
				if _, err = fenceAuthority(root, g.Grant); err != nil {
					t.Fatal(err)
				}
			}
			code := 37
			if strings.HasPrefix(mode, "START-") {
				code = 39
			}
			if strings.HasPrefix(mode, "RECOVER-") {
				code = 38
			}
			fencedExitCode(t, coordinatorCmd(t, root, g.Grant, mode, ""), code)
			s := mustStatus(t, root)
			v := s.Grants[0]
			if s.Spent != g.Charge {
				t.Fatal("budget")
			}
			switch mode {
			case "START-BEFORE_LINK":
				if v.State != "RESERVED" {
					t.Fatal(v)
				}
				v, err := runFenced(context.Background(), root, g.Grant, fencedBackend(t), nil)
				if err != nil || v.State != "SUCCEEDED" {
					t.Fatal(err, v)
				}
			case "AFTER_LINK", "AFTER_SYNC":
				if v.State != "SUCCEEDED" {
					t.Fatal(v)
				}
				if _, err := authorityResult(root, g.Grant); err != nil {
					t.Fatal(err)
				}
			case "RECOVER-AFTER_LINK", "RECOVER-AFTER_SYNC":
				if v.State != "RECOVERED" || s.Held != (Units{}) {
					t.Fatal(v)
				}
				if _, err := recoverFenced(root, g.Grant, nil); err != nil {
					t.Fatal(err)
				}
			default:
				if s.Held != g.Peak {
					t.Fatal("lost hold", s)
				}
				if v.State == "ACTIVE" {
					if _, err := fenceAuthority(root, g.Grant); err != nil {
						t.Fatal(err)
					}
				}
				if _, err := recoverFenced(root, g.Grant, nil); err != nil {
					t.Fatal(err)
				}
			}
			t.Logf("actual exit=%d window=%s observed=%s", code, mode, v.State)
		})
	}
}
func TestFenceFileReplacement(t *testing.T) {
	for _, mode := range []string{"missing", "copy-new-inode", "bad-marker"} {
		t.Run(mode, func(t *testing.T) {
			root := fencedRoot(t, "a")
			g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
			ss, err := startFenced(root, g.Grant, nil)
			if err != nil {
				t.Fatal(err)
			}
			ss.file.Close()
			if _, err = fenceAuthority(root, g.Grant); err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, fenceName(g.Grant))
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if mode == "bad-marker" {
				if err = os.WriteFile(path, []byte("{}"), 0600); err != nil {
					t.Fatal(err)
				}
			} else { // Keep the original inode alive under an ignored temp name; avoid nondeterministic inode reuse.
				if err = os.Rename(path, filepath.Join(root, ".pending-original")); err != nil {
					t.Fatal(err)
				}
				if mode == "copy-new-inode" {
					if err = os.WriteFile(path, b, 0600); err != nil {
						t.Fatal(err)
					}
				}
			}
			if _, err = recoverFenced(root, g.Grant, nil); err == nil {
				t.Fatal("released")
			}
			if mustStatus(t, root).Held != g.Peak {
				t.Fatal("hold")
			}
		})
	}
}
func TestFenceCheckpoint(t *testing.T) {
	root := fencedRoot(t, "a")
	c0, err := checkpointAuthority(root)
	if err != nil {
		t.Fatal(err)
	}
	g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
	ss, err := startFenced(root, g.Grant, nil)
	if err != nil {
		t.Fatal(err)
	}
	ss.file.Close()
	c, err := checkpointAuthority(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = verifyCheckpoint(root, c0); err != nil {
		t.Fatal(err)
	}
	if err = verifyCheckpoint(root, c); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"scope", "head", "future", "negative"} {
		t.Run(name, func(t *testing.T) {
			x := c
			switch name {
			case "scope":
				x.Authority = "other"
			case "head":
				x.Head = "other"
			case "future":
				x.Seq++
			case "negative":
				x.Seq = -1
			}
			if verifyCheckpoint(root, x) == nil {
				t.Fatal("accepted")
			}
		})
	}
	// No worker was launched. Simulate trusted-storage assumption failure on this disposable ledger.
	if err = os.Remove(filepath.Join(root, recordName(c.Seq))); err != nil {
		t.Fatal(err)
	}
	if mustStatus(t, root).Seq != c.Seq-1 {
		t.Fatal("negative control")
	}
	if verifyCheckpoint(root, c) == nil {
		t.Fatal("rollback undetected")
	}
	t.Log("external retained checkpoint detects tail rollback; no automatic witness")
}
func TestLegacyAuthorityNoRecovery(t *testing.T) {
	root := authRoot(t, authSettings("a"))
	g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
	if _, err := startAuthority(root, g.Grant); err != nil {
		t.Fatal(err)
	}
	if _, err := fenceAuthority(root, g.Grant); err == nil {
		t.Fatal("legacy fence")
	}
	if _, err := recoverFenced(root, g.Grant, nil); err == nil {
		t.Fatal("legacy recovery")
	}
	if mustStatus(t, root).Held != g.Peak {
		t.Fatal("legacy hold")
	}
}
func TestFencedHeadroom(t *testing.T) {
	root := fencedRoot(t, "a")
	var c AuthorityConfig
	if err := readAuthorityFile(filepath.Join(root, "config.json"), &c); err != nil {
		t.Fatal(err)
	}
	s := &authorityState{Config: c, Seq: maxAuthorityRecords - 3, Head: "test"}
	r, e := authorityReservation(c, s.Seq+1, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
	if e != nil {
		t.Fatal(e)
	}
	e = appendAuthority(root, s, AuthorityEvent{Kind: "RESERVE", Reserve: &r}, nil)
	if e == nil || !strings.Contains(e.Error(), "AUTH_JOURNAL_HEADROOM") {
		t.Fatal(fmt.Sprint(e))
	}
}

func TestFencedLiveFinishAndExpiry(t *testing.T) {
	for _, mode := range []string{"fence", "expiry"} {
		t.Run(mode, func(t *testing.T) {
			root := fencedRoot(t, "a", "b")
			g := mustReserve(t, root, primeAuth(t, "a", "x", 1, 128, 1, 1), 10)
			gate := filepath.Join(t.TempDir(), "gate")
			cmd := coordinatorCmd(t, root, g.Grant, "LIVE_FINISH", gate)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				_ = os.WriteFile(gate+".release", []byte("1"), 0600)
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
			}()
			waitFor(t, "computed reply held", func() bool { _, e := os.Stat(gate + ".ready"); return e == nil })
			if mode == "fence" {
				if _, err := fenceAuthority(root, g.Grant); err != nil {
					t.Fatal(err)
				}
				if _, err := recoverFenced(root, g.Grant, nil); err == nil {
					t.Fatal("early recover")
				}
			} else {
				if err := tickAuthority(root, 10); err != nil {
					t.Fatal(err)
				}
			}
			if mustStatus(t, root).Held != g.Peak {
				t.Fatal("released early")
			}
			if err := os.WriteFile(gate+".release", []byte("1"), 0600); err != nil {
				t.Fatal(err)
			}
			e := cmd.Wait()
			x, ok := e.(*exec.ExitError)
			if !ok || x.ExitCode() != 40 {
				t.Fatal(e)
			}
			s := mustStatus(t, root)
			v := s.Grants[0]
			reason := "FENCED"
			if mode == "expiry" {
				reason = "EXPIRED"
			}
			if v.State != "FAILED" || v.Reason != reason || v.Launched != 1 || v.Reaped != 1 || s.Held != (Units{}) {
				t.Fatal(s)
			}
			if _, err := authorityResult(root, g.Grant); err == nil {
				t.Fatal("late result accepted")
			}
			t.Logf("computed reply held until %s; FAILED %s after child Wait", mode, reason)
		})
	}
}
