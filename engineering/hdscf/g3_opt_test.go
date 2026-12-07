//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func optReplayPair(t *testing.T, root string) {
	t.Helper()
	unlock, err := lockAuthority(root)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	a, err := replayAuthorityFull(root)
	if err != nil {
		t.Fatal(err)
	}
	b, err := replayIncremental(root)
	if err != nil || !sameBytes(a, b) {
		t.Fatal("full/incremental mismatch", err)
	}
}
func TestOptExactPrefix(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	optReplayPair(t, r)
	g := mustJournalReserve(t, r, primeAuth(t, "a", "one", 1, 128, 4, 1), nil)
	optReplayPair(t, r)
	replayCache.Lock()
	h, ap := replayCache.hits, replayCache.applied
	replayCache.Unlock()
	optReplayPair(t, r)
	replayCache.Lock()
	if replayCache.hits != h+1 || replayCache.applied != ap {
		t.Error("cache did not reuse exact prefix")
	}
	replayCache.Unlock()
	if err := tickAuthority(r, 1); err != nil {
		t.Fatal(err)
	}
	optReplayPair(t, r)
	// Mutating a returned state must not poison the memo (including nested pointers).
	u, e := lockAuthority(r)
	if e != nil {
		t.Fatal(e)
	}
	s, e := replayIncremental(r)
	u()
	if e != nil {
		t.Fatal(e)
	}
	s.Entries[0].Reservation.Plan.Prime.Envelope.Body.Jobs[0].Lo = 99
	s.Entries[0].Reservation.Vectors[0].Slots[0] = 99
	s.Config.Settings.Fields[0].Budget = 0
	s.verifiedPrefix[0].raw[0] ^= 1
	optReplayPair(t, r)
	// Forced cache-size fallback must retain full state, not return a partial prefix.
	u, e = lockAuthority(r)
	if e != nil {
		t.Fatal(e)
	}
	full, e := replayAuthorityFull(r)
	if e != nil {
		u()
		t.Fatal(e)
	}
	small, e := replayIncrementalLimit(r, 1)
	u()
	if e != nil || !sameBytes(full, small) {
		t.Fatal("fallback", e)
	}
	// Cold root switch does not carry over previous state even with equal shape.
	other, _ := anchorRoot(t, authSettings("a"))
	optReplayPair(t, other)
	optReplayPair(t, r)
	if _, e = runJournalTest(t, r, g.Grant, journalBackend(t), nil); e != nil {
		t.Fatal(e)
	}
	verifyJournalResult(t, r, g.Grant, "prime", 0, 4)
	optReplayPair(t, r)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
}
func TestOptWarmMutation(t *testing.T) {
	if !incrementalEnabled {
		t.Skip("incremental writer build")
	}
	for _, kind := range []string{"primary", "anchor", "commit", "tail", "gap", "unknown", "config", "noncanonical"} {
		t.Run(kind, func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			if e := tickAuthority(r, 1); e != nil {
				t.Fatal(e)
			}
			if e := tickAuthority(r, 2); e != nil {
				t.Fatal(e)
			}
			before := mustStatus(t, r)
			_ = mustStatus(t, r)
			path := filepath.Join(r, recordName(2))
			switch kind {
			case "anchor":
				path = filepath.Join(a, recordName(2))
			case "commit":
				path = filepath.Join(a, commitName(2))
			case "gap":
				path = filepath.Join(r, recordName(1))
			case "config":
				path = filepath.Join(r, "config.json")
			case "unknown":
				path = filepath.Join(r, "alien")
			}
			var old []byte
			var err error
			if kind != "unknown" {
				old, err = os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
			}
			if kind == "tail" || kind == "gap" {
				err = os.Remove(path)
			} else {
				b := bytes.Clone(old)
				if kind == "noncanonical" {
					b = append(b, '\n')
				} else if kind == "unknown" {
					b = []byte("x")
				} else {
					b[len(b)/2] ^= 1
				}
				err = os.WriteFile(path, b, 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = statusAuthority(r); err == nil {
				t.Fatal("warm cache accepted corruption", kind)
			}
			if kind == "unknown" {
				err = os.Remove(path)
			} else {
				err = os.WriteFile(path, old, 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			after := mustStatus(t, r)
			if !sameBytes(before, after) {
				t.Fatal("state changed after restore")
			}
			optReplayPair(t, r)
		})
	}
}
func optBatchFixture(t *testing.T, kind string) (string, string, GrantView, []AdoptRef) {
	t.Helper()
	r, a := anchorRoot(t, authSettings("a"))
	var p1, p2 AuthorityPlan
	fail := "2"
	want := 2
	if kind == "prime" {
		p1 = primeAuth(t, "a", "old", 1, 128, 4, 1)
		p2 = primeAuth(t, "a", "new", 2, 128, 4, 1)
	} else {
		p1 = dagAuth(t, "a", "old", 1)
		p2 = dagAuth(t, "a", "new", 2)
		fail = "d"
		want = 5
	}
	g := mustJournalReserve(t, r, p1, nil)
	v, e := runJournalTest(t, r, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL="+fail), nil)
	if e == nil || v.State != "FAILED" {
		t.Fatal(v, e)
	}
	ad, e := suggestJournal(r, p2)
	if e != nil || len(ad) != want {
		t.Fatal(ad, e)
	}
	return r, a, mustJournalReserve(t, r, p2, ad), ad
}
func optAdoptEvents(e *AuthorityEntry, ad []AdoptRef) []AttemptEvent {
	xs := []AttemptEvent{}
	for _, x := range ad {
		v := x
		xs = append(xs, AttemptEvent{Index: x.Index, ID: e.Attempts[x.Index].ID, Source: &v})
	}
	return xs
}
func TestOptBatchAtomic(t *testing.T) {
	r, a, g, ad := optBatchFixture(t, "dag")
	ss, err := startFencedFor(r, g.Grant, journalAuthorityProtocol, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.file.Close()
	before := mustStatus(t, r)
	if err = withAuthority(r, func(s *authorityState) error {
		e := s.entry(g.Grant)
		xs := optAdoptEvents(e, ad)
		valid := AuthorityEvent{Kind: "ADOPT_BATCH", Grant: g.Grant, Fence: e.Fence, Batch: xs}
		for _, name := range []string{"bad-last-source", "duplicate", "reorder", "bad-id", "wrong-pid", "mixed", "one", "wrong-token", "wrong-kind", "noncontiguous", "foreign-grant", "v3"} {
			bad := copyJSON(valid)
			snap := canonical(s)
			switch name {
			case "bad-last-source":
				bad.Batch[len(xs)-1].Source.EvidenceSHA = "bad"
			case "duplicate":
				bad.Batch[1] = bad.Batch[0]
			case "reorder":
				bad.Batch[0], bad.Batch[1] = bad.Batch[1], bad.Batch[0]
			case "bad-id":
				bad.Batch[2].ID = "bad"
			case "wrong-pid":
				bad.Batch[0].PID = 5
			case "mixed":
				bad.Attempt = &bad.Batch[0]
			case "one":
				bad.Batch = bad.Batch[:1]
			case "wrong-token":
				bad.Fence.Token = "bad"
			case "wrong-kind":
				bad.Kind = "INTENT"
			case "noncontiguous":
				bad.Batch[1].Index += 1
			case "foreign-grant":
				bad.Grant = "bad"
			case "v3":
				c := *s
				c.Config.Protocol = journalAuthorityProtocol
				if applyAuthority(&c, bad) == nil {
					return fmt.Errorf("v3 batch accepted")
				}
				continue
			}
			if er := applyAuthority(s, bad); er == nil || !bytes.Equal(snap, canonical(s)) {
				return fmt.Errorf("non-atomic invalid %s", name)
			}
		}
		// Pure reducer equivalence on same starting state; one durable batch is separate.
		separate := copyJSON(*s)
		for _, x := range xs {
			v := x
			if er := applyAuthority(&separate, AuthorityEvent{Kind: "ADOPT", Grant: g.Grant, Fence: e.Fence, Attempt: &v}); er != nil {
				return er
			}
		}
		combined := copyJSON(*s)
		if er := applyAuthority(&combined, valid); er != nil {
			return er
		}
		if !sameBytes(separate, combined) {
			return fmt.Errorf("batch reducer != individual")
		}
		return appendAuthority(r, s, valid, nil)
	}); err != nil {
		t.Fatal(err)
	}
	after := mustStatus(t, r)
	if after.Seq != before.Seq+1 || after.Held != before.Held || after.Spent != before.Spent {
		t.Fatal("batch accounting")
	}
	x := journalEntry(t, r, g.Grant)
	for i, row := range x.Attempts {
		if (i < len(ad)) != (row.State == "ADOPTED") {
			t.Fatal(row.State)
		}
	}
	optReplayPair(t, r)
	anchorConsistent(t, r, a, after.Seq)
	ss.file.Close()
	if _, err = fenceAuthority(r, g.Grant); err != nil {
		t.Fatal(err)
	}
	if _, err = recoverFenced(r, g.Grant, nil); err != nil {
		t.Fatal(err)
	}
	t.Log("12 invalid batch controls, atomic state equivalence, one committed event, unchanged held/spent")
}
func TestOptBatchReal(t *testing.T) {
	if !batchEnabled {
		t.Skip("batch writer build")
	}
	for _, kind := range []string{"prime", "dag"} {
		t.Run(kind, func(t *testing.T) {
			r, a, g, ad := optBatchFixture(t, kind)
			before := mustStatus(t, r).Seq
			v, e := runJournalTest(t, r, g.Grant, journalBackend(t), nil)
			if e != nil || v.State != "SUCCEEDED" {
				t.Fatal(v, e)
			}
			n := 4
			if kind == "dag" {
				n = 8
			}
			verifyJournalResult(t, r, g.Grant, kind, len(ad), n-len(ad))
			after := mustStatus(t, r)
			if after.Seq-before != 3+3*(n-len(ad)) {
				t.Fatal("batch count", after.Seq-before)
			}
			anchorConsistent(t, r, a, after.Seq)
			optReplayPair(t, r)
			t.Logf("%s adopted=%d fresh=%d batch_saves_records=%d", kind, len(ad), n-len(ad), len(ad)-1)
		})
	}
}
func TestOptBatchCrashWindows(t *testing.T) {
	if !batchEnabled {
		t.Skip("batch writer build")
	}
	for _, part := range []string{"PREPARE", "LEDGER", "COMMIT"} {
		for _, boundary := range []string{"BEFORE_LINK", "AFTER_LINK", "AFTER_SYNC"} {
			stage := "ADOPT_BATCH-" + part + "-" + boundary
			t.Run(stage, func(t *testing.T) {
				r, a, g, ad := optBatchFixture(t, "prime")
				cmd := journalCoordinator(t, r, g.Grant, stage, "")
				out, e := cmd.CombinedOutput()
				ee, ok := e.(*exec.ExitError)
				if !ok || ee.ExitCode() != 47 {
					t.Fatal(e, string(out))
				}
				// PREPARE before link leaves no event. COMMIT after link exposes full committed batch.
				committed := part != "PREPARE" || boundary != "BEFORE_LINK"
				pending := committed && !(part == "COMMIT" && boundary != "BEFORE_LINK")
				if _, e = statusAuthority(r); (e != nil) != pending {
					t.Fatal("pending", pending, e)
				}
				if e = reconcileAnchor(r); e != nil {
					t.Fatal(e)
				}
				v := journalEntry(t, r, g.Grant)
				got := 0
				for _, row := range v.Attempts {
					if row.State == "ADOPTED" {
						got++
					} else if row.State != "PENDING" {
						t.Fatal("worker dispatched", row.State)
					}
				}
				want := 0
				if committed {
					want = len(ad)
				}
				if got != want || v.State != "ACTIVE" {
					t.Fatal(got, want, v.State)
				}
				if _, e = fenceAuthority(r, g.Grant); e != nil {
					t.Fatal(e)
				}
				if _, e = recoverFenced(r, g.Grant, nil); e != nil {
					t.Fatal(e)
				}
				anchorConsistent(t, r, a, mustStatus(t, r).Seq)
				optReplayPair(t, r)
				if mustStatus(t, r).Held != (Units{}) {
					t.Fatal("held")
				}
				t.Logf("atomic adopted=%d no child dispatched", got)
			})
		}
	}
}
