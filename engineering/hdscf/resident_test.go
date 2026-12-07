//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestResidentWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_RESIDENT_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	f := os.NewFile(3, "resident-test-fence")
	inheritedFence = f
	err := residentLoop(os.Stdin, os.Stdout, f, func(i int, w FencedWork, v FencedReply) error {
		if os.Getenv("HDSCF_RESIDENT_FAIL") == strconv.Itoa(i) {
			os.Exit(17)
		}
		if os.Getenv("HDSCF_RESIDENT_BAD_PID") == strconv.Itoa(i) {
			if v.Prime != nil {
				v.Prime.PID++
			} else {
				v.DAG.PID++
			}
		}
		if gate := os.Getenv("HDSCF_RESIDENT_GATE"); gate != "" && i == 0 {
			if e := os.WriteFile(gate+".ready", []byte(strconv.Itoa(os.Getpid())), 0600); e != nil {
				return e
			}
			end := time.Now().Add(12 * time.Second)
			for {
				if _, e := os.Stat(gate + ".release"); e == nil {
					break
				}
				if time.Now().After(end) {
					return fmt.Errorf("gate timeout")
				}
				time.Sleep(5 * time.Millisecond)
			}
		}
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(81)
	}
	os.Exit(0)
}
func residentBackend(t *testing.T, extra ...string) authorityChildSpec {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	a := []string{"-test.run=^TestResidentWorkerHelper$"}
	env := append(os.Environ(), "HDSCF_RESIDENT_CHILD=1", "GORACE=atexit_sleep_ms=0")
	env = append(env, extra...)
	return authorityChildSpec{exe, a, env, a, env}
}
func runResidentTest(t *testing.T, r, g string, b authorityChildSpec, hook func(string)) (GrantView, error) {
	t.Helper()
	ctx, c := context.WithTimeout(context.Background(), 20*time.Second)
	defer c()
	return runResident(ctx, r, g, b, hook)
}
func TestResidentFrame(t *testing.T) {
	v := struct{ A int }{1}
	var b bytes.Buffer
	if e := writeResidentFrame(&b, v); e != nil {
		t.Fatal(e)
	}
	var got struct{ A int }
	if e := readResidentFrame(&b, &got); e != nil || got != v {
		t.Fatal(e)
	}
	if readResidentFrame(&b, &got) != io.EOF {
		t.Fatal("clean EOF")
	}
	for _, x := range []struct {
		name string
		data []byte
	}{{"header", []byte{0, 0}}, {"zero", []byte{0, 0, 0, 0}}, {"truncated-body", []byte{0, 0, 0, 5}}, {"partial-body", []byte{0, 0, 0, 5, '{'}}, {"noncanonical", append([]byte{0, 0, 0, 9}, []byte("{\"A\": 1} ")...)}, {"oversize", binary.BigEndian.AppendUint32(nil, uint32(maxWire+1))}} {
		t.Run(x.name, func(t *testing.T) {
			e := readResidentFrame(bytes.NewReader(x.data), &got)
			if e == nil || e == io.EOF {
				t.Fatal("accepted as clean", e)
			}
		})
	}
}
func TestResidentComplete(t *testing.T) {
	for _, k := range []string{"prime", "dag"} {
		t.Run(k, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			p := primeAuth(t, "a", "one", 1, 100000, 4, 4)
			n := 4
			if k == "dag" {
				p = dagAuth(t, "a", "one", 1)
				n = 8
			}
			g := mustJournalReserve(t, r, p, nil)
			v, e := runResidentTest(t, r, g.Grant, residentBackend(t), nil)
			if e != nil || v.State != "SUCCEEDED" || v.Launched != 1 || v.Reaped != 1 || v.Resident == nil || v.Resident.Exchanges != n {
				t.Fatal(v, e)
			}
			en := journalEntry(t, r, g.Grant)
			for _, x := range en.Attempts {
				if x.PID != v.Resident.PID || x.State != "VERIFIED" {
					t.Fatal(x.State, x.PID)
				}
			}
			if _, e = authorityResult(r, g.Grant); e != nil {
				t.Fatal(e)
			}
			optReplayPair(t, r)
			anchorConsistent(t, r, a, 3+3*n)
			if mustStatus(t, r).Held != (Units{}) {
				t.Fatal("held")
			}
		})
	}
}
func TestResidentFailureAndAdopt(t *testing.T) {
	for _, k := range []string{"prime", "dag"} {
		t.Run(k, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			p := primeAuth(t, "a", "one", 1, 128, 4, 4)
			p2 := primeAuth(t, "a", "two", 2, 128, 4, 4)
			if k == "dag" {
				p = dagAuth(t, "a", "one", 1)
				p2 = dagAuth(t, "a", "two", 2)
			}
			g := mustJournalReserve(t, r, p, nil)
			v, e := runResidentTest(t, r, g.Grant, residentBackend(t, "HDSCF_RESIDENT_FAIL=2"), nil)
			if e == nil || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 || v.Resident.Exchanges != 3 {
				t.Fatal(v, e)
			}
			ad, e := suggestJournal(r, p2)
			if e != nil || len(ad) != 2 {
				t.Fatal(ad, e)
			}
			g2 := mustJournalReserve(t, r, p2, ad)
			v, e = runResidentTest(t, r, g2.Grant, residentBackend(t), nil)
			n := len(initialAttempts(journalEntry(t, r, g2.Grant).Reservation))
			if e != nil || v.State != "SUCCEEDED" || v.Launched != 1 || v.Reaped != 1 || v.Resident.Exchanges != n-2 {
				t.Fatal(v, e)
			}
			verifyJournalResult(t, r, g2.Grant, k, 2, 1)
			optReplayPair(t, r)
			anchorConsistent(t, r, a, mustStatus(t, r).Seq)
		})
	}
}
func TestResidentFenceAndExpiry(t *testing.T) {
	for _, mode := range []string{"fence", "expiry"} {
		t.Run(mode, func(t *testing.T) {
			r, _ := anchorRoot(t, authSettings("a"))
			g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 4), nil)
			v, e := runResidentTest(t, r, g.Grant, residentBackend(t), func(stage string) {
				if stage == "AFTER_VERIFIED_0" {
					if mode == "fence" {
						if _, e := fenceAuthority(r, g.Grant); e != nil {
							t.Fatal(e)
						}
						if _, e := recoverFenced(r, g.Grant, nil); e == nil || !strings.Contains(e.Error(), "FENCE_BUSY") {
							t.Fatal("early recover", e)
						}
					} else {
						if e := tickAuthority(r, 10); e != nil {
							t.Fatal(e)
						}
					}
				}
			})
			if e == nil || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 || v.Resident.Exchanges != 1 || mustStatus(t, r).Held != (Units{}) {
				t.Fatal(v, e)
			}
			if _, e = authorityResult(r, g.Grant); e == nil {
				t.Fatal("failed result")
			}
		})
	}
}
func TestResidentWrongPID(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 4), nil)
	v, e := runResidentTest(t, r, g.Grant, residentBackend(t, "HDSCF_RESIDENT_BAD_PID=1"), nil)
	if e == nil || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 {
		t.Fatal(v, e)
	}
}
func TestResidentRejectV3(t *testing.T) {
	r := journalRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 4), nil)
	before := mustStatus(t, r)
	if _, e := runResidentTest(t, r, g.Grant, residentBackend(t), nil); e == nil {
		t.Fatal("v3 accepted")
	}
	if !sameBytes(before, mustStatus(t, r)) {
		t.Fatal("state changed")
	}
}
func TestResidentCompletionTamper(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 4), nil)
	if _, e := runResidentTest(t, r, g.Grant, residentBackend(t), nil); e != nil {
		t.Fatal(e)
	}
	en := journalEntry(t, r, g.Grant)
	for _, f := range []struct {
		n string
		m func(*AuthorityCompletion)
	}{{"wrong-pid", func(c *AuthorityCompletion) { c.Resident.PID++ }}, {"exchange-count", func(c *AuthorityCompletion) { c.Resident.Exchanges-- }}, {"missing-wait", func(c *AuthorityCompletion) { c.Reaped = 0 }}, {"wrong-process-count", func(c *AuthorityCompletion) { c.Launched = 2; c.Reaped = 2 }}, {"legacy-confusion", func(c *AuthorityCompletion) { c.Resident = nil }}, {"no-child", func(c *AuthorityCompletion) { c.Launched = 0; c.Reaped = 0 }}} {
		t.Run(f.n, func(t *testing.T) {
			bad := copyJSON(*en.Completion)
			f.m(&bad)
			if validateJournalCompletion(&en, &bad, 0) == nil {
				t.Fatal("accepted")
			}
		})
	}
}
func TestResidentCoordinatorHelper(t *testing.T) {
	r := os.Getenv("HDSCF_RESIDENT_COORD")
	if r == "" {
		t.Skip("subprocess entry")
	}
	g := os.Getenv("HDSCF_RESIDENT_GRANT")
	gate := os.Getenv("HDSCF_RESIDENT_COORD_GATE")
	_, _ = runResident(context.Background(), r, g, residentBackend(t, "HDSCF_RESIDENT_GATE="+gate), nil)
	os.Exit(85)
}
func TestResidentOrphan(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 4), nil)
	gate := filepath.Join(t.TempDir(), "gate")
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(exe, "-test.run=^TestResidentCoordinatorHelper$")
	cmd.Env = append(os.Environ(), "HDSCF_RESIDENT_COORD="+r, "HDSCF_RESIDENT_GRANT="+g.Grant, "HDSCF_RESIDENT_COORD_GATE="+gate, "GORACE=atexit_sleep_ms=0")
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = os.WriteFile(gate+".release", nil, 0600); _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	end := time.Now().Add(10 * time.Second)
	for {
		if _, e = os.Stat(gate + ".ready"); e == nil {
			break
		}
		if time.Now().After(end) {
			t.Fatal("ready timeout")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if e = cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	_ = cmd.Wait()
	if _, e = fenceAuthority(r, g.Grant); e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 3; i++ {
		if _, e = recoverFenced(r, g.Grant, nil); e == nil || !strings.Contains(e.Error(), "FENCE_BUSY") {
			t.Fatal("early recover", e)
		}
	}
	if e = os.WriteFile(gate+".release", nil, 0600); e != nil {
		t.Fatal(e)
	}
	end = time.Now().Add(10 * time.Second)
	for {
		v, e := recoverFenced(r, g.Grant, nil)
		if e == nil {
			if v.State != "RECOVERED" {
				t.Fatal(v)
			}
			break
		}
		if !strings.Contains(e.Error(), "FENCE_BUSY") || time.Now().After(end) {
			t.Fatal(e)
		}
		time.Sleep(10 * time.Millisecond)
	}
	if mustStatus(t, r).Held != (Units{}) {
		t.Fatal("held")
	}
	t.Log("actual SIGKILL, three busy rejections, RECOVERED only after kernel lock closed")
}

func TestResidentAllAdopt(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 2, 1), nil)
	v, e := runResidentTest(t, r, g.Grant, residentBackend(t), func(stage string) {
		if stage == "AFTER_VERIFIED_1" {
			if _, er := fenceAuthority(r, g.Grant); er != nil {
				t.Fatal(er)
			}
		}
	})
	if e == nil || v.State != "FAILED" {
		t.Fatal(v, e)
	}
	p := primeAuth(t, "a", "two", 2, 128, 2, 2)
	ad, e := suggestJournal(r, p)
	if e != nil || len(ad) != 2 {
		t.Fatal(ad, e)
	}
	g2 := mustJournalReserve(t, r, p, ad)
	v, e = runResidentTest(t, r, g2.Grant, authorityChildSpec{Exe: "/nonexistent-worker"}, nil)
	if e != nil || v.State != "SUCCEEDED" || v.Launched != 0 || v.Reaped != 0 || v.Resident == nil || *v.Resident != (ResidentEvidence{}) {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, g2.Grant, "prime", 2, 0)
	if mustStatus(t, r).Spent != g.Charge+g2.Charge {
		t.Fatal("refund")
	}
}
func TestResidentStreamScope(t *testing.T) {
	for _, kind := range []string{"repeat", "grant", "token"} {
		t.Run(kind, func(t *testing.T) {
			r, _ := anchorRoot(t, authSettings("a"))
			g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 2, 1), nil)
			ss, e := startFencedFor(r, g.Grant, anchoredAuthorityProtocol, nil)
			if e != nil {
				t.Fatal(e)
			}
			defer ss.file.Close()
			ctx, c := context.WithTimeout(context.Background(), 5*time.Second)
			defer c()
			a := &childAccounting{}
			p := residentProcess{ctx: ctx, ss: ss, backend: residentBackend(t), accounting: a}
			defer p.close(true)
			en := journalEntry(t, r, g.Grant)
			if e = journalEvent(ss, "INTENT", AttemptEvent{Index: 0, ID: en.Attempts[0].ID}, nil); e != nil {
				t.Fatal(e)
			}
			w, e := journalWork(r, &en, 0)
			if e != nil {
				t.Fatal(e)
			}
			reply, pid, e := p.exchange(w)
			if e != nil {
				t.Fatal(e)
			}
			if e = journalEvent(ss, "VERIFIED", AttemptEvent{Index: 0, ID: en.Attempts[0].ID, PID: pid, Prime: reply.Prime}, nil); e != nil {
				t.Fatal(e)
			}
			switch kind {
			case "grant":
				w.Grant = "other"
			case "token":
				w.Fence.Token = "other"
			}
			if _, _, e = p.exchange(w); e == nil {
				t.Fatal("invalid second frame accepted")
			}
			_ = p.close(true)
			if a.launched.Load() != 1 || a.reaped.Load() != 1 {
				t.Fatal("reap")
			}
			en = journalEntry(t, r, g.Grant)
			if en.Attempts[1].State != "PENDING" {
				t.Fatal("unauthorized next work")
			}
			if _, e = fenceAuthority(r, g.Grant); e != nil {
				t.Fatal(e)
			}
			ss.file.Close()
			if _, e = recoverFenced(r, g.Grant, nil); e != nil {
				t.Fatal(e)
			}
		})
	}
}
