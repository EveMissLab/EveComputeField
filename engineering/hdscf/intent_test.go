//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func intentInt(n int) *int { return &n }
func intentExample(kind, field, execution string) ComputeIntent {
	i := ComputeIntent{Protocol: intentProtocol, Field: field, Execution: execution, Epoch: 1, Kind: kind, Reuse: "previous-fresh", Limits: &IntentLimits{MaxWorkers: 4, MaxPhases: 11, MaxItems: 1000000, Budget: intentInt(100), Until: 100}}
	switch kind {
	case "prime":
		i.Prime = &PrimeIntent{1000}
		i.Output = "full-bitmap"
		i.Limits.MaxItems = 250
	case "dag":
		g := sampleDAG().Graph
		i.DAG = &g
		i.Output = "ordered-values-and-all-nodes"
		i.Limits.MaxItems = 1
	case "matrix":
		i.Matrix = &MatrixIntent{32, intentInt(0), intentInt(901)}
		i.Output = "full-int64-le-matrix"
		i.Limits.MaxItems = 8
	}
	return i
}
func intentPreviewTest(t *testing.T, r string, i ComputeIntent) IntentDecision {
	t.Helper()
	d, e := previewIntent(r, i)
	if e != nil {
		t.Fatal(e)
	}
	if d.Digest != digest(canonical(d.Body)) {
		t.Fatal("decision digest")
	}
	return d
}
func intentReadyTest(t *testing.T, r string, i ComputeIntent) IntentDecision {
	t.Helper()
	d := intentPreviewTest(t, r, i)
	if d.Body.Status != "READY_W0" || d.Body.Proposed == nil {
		t.Fatalf("not ready: %+v", d.Body)
	}
	return d
}
func intentReserveTest(t *testing.T, r string, i ComputeIntent, d IntentDecision) GrantView {
	t.Helper()
	v, e := reserveIntent(r, i, d)
	if e != nil || v.State != "RESERVED" {
		t.Fatal(v, e)
	}
	return v
}
func TestIntentFiniteMenu(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	count := 0
	if e := withAuthority(r, func(s *authorityState) error {
		for _, kind := range []string{"prime", "matrix"} {
			for n := 2; n <= 16; n++ {
				for limit := 1; limit <= n; limit++ {
					for _, budget := range []int{0, 8, 15, 32, 100} {
						for _, phases := range []int{4, 7, 11} {
							i := intentExample(kind, "a", "x")
							i.Limits.MaxItems = limit
							i.Limits.Budget = intentInt(budget)
							i.Limits.MaxPhases = phases
							if kind == "prime" {
								i.Prime.N = n
							} else {
								i.Matrix.N = n
							}
							want := 0
							wantCharge := 0
							for k := 1; k <= 8 && k <= n; k++ {
								// Independent integer enumeration: actual partition lengths, no Build/Bind.
								biggest := 0
								for j := 0; j < k; j++ {
									sz := (j+1)*n/k - j*n/k
									if sz > biggest {
										biggest = sz
									}
								}
								fee := 5 + 3*k
								if kind == "matrix" {
									fee += (n*n*n + 999999) / 1000000
								}
								if biggest <= limit && k+3 <= phases && fee <= budget {
									want = k
									wantCharge = fee
									break
								}
							}
							d := compileIntent(s, i)
							got := 0
							if d.Body.Proposed != nil {
								got = len(initialAttempts(*d.Body.Proposed))
								if d.Body.Proposed.Charge != wantCharge {
									t.Fatal("fee")
								}
							}
							if got != want || want == 0 && d.Body.Status != "NO_FEASIBLE_PLAN" || want > 0 && d.Body.Status != "READY_W0" {
								t.Fatalf("%s n=%d limit=%d budget=%d phases=%d want=%d got=%d %s", kind, n, limit, budget, phases, want, got, d.Body.Status)
							}
							count++
						}
					}
				}
			}
		}
		if s.Seq != 0 || s.Spent != 0 || len(s.Entries) != 0 {
			t.Fatal("preview mutated state")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	t.Logf("independent finite menu cases=%d", count)
}
func TestIntentClarificationAndInvalid(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	for _, tc := range []struct {
		name, status, reason string
		mutate               func(*ComputeIntent)
	}{
		{"missing-payload", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Prime = nil }},
		{"missing-budget", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Limits.Budget = nil }},
		{"missing-output", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Output = "" }},
		{"missing-window", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Limits.Until = 0 }},
		{"missing-identity", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Field = ""; i.Epoch = 0; i.Execution = "" }},
		{"missing-limits", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Limits = nil }},
		{"missing-kind", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Kind = "" }},
		{"missing-reuse", "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", func(i *ComputeIntent) { i.Reuse = "" }},
		{"unsupported", "UNSUPPORTED_CONTRACT", "CONTRACT_NOT_IN_MENU", func(i *ComputeIntent) { i.Kind = "external-program" }},
		{"bad-protocol", "INVALID_INTENT", "INTENT_PROTOCOL", func(i *ComputeIntent) { i.Protocol = "v99" }},
		{"bad-epoch", "INVALID_INTENT", "EPOCH", func(i *ComputeIntent) { i.Epoch = -1 }},
		{"bad-field", "INVALID_INTENT", "FIELD", func(i *ComputeIntent) { i.Field = "../a" }},
		{"bad-execution", "INVALID_INTENT", "EXECUTION", func(i *ComputeIntent) { i.Execution = "x;echo" }},
		{"mixed", "INVALID_INTENT", "MIXED_PAYLOAD", func(i *ComputeIntent) { i.Matrix = &MatrixIntent{2, intentInt(0), intentInt(0)} }},
		{"wrong-output", "INVALID_INTENT", "OUTPUT_CONTRACT", func(i *ComputeIntent) { i.Output = "summary-only" }},
		{"bad-reuse", "INVALID_INTENT", "REUSE_POLICY", func(i *ComputeIntent) { i.Reuse = "trust-any" }},
		{"bad-range", "INVALID_INTENT", "PRIME_RANGE", func(i *ComputeIntent) { i.Prime.N = maxN + 1 }},
		{"bad-worker", "INVALID_INTENT", "WORKER_LIMIT", func(i *ComputeIntent) { i.Limits.MaxWorkers = 5 }},
		{"bad-phases", "INVALID_INTENT", "PHASE_LIMIT", func(i *ComputeIntent) { i.Limits.MaxPhases = 12 }},
		{"bad-items", "INVALID_INTENT", "ITEM_LIMIT", func(i *ComputeIntent) { i.Limits.MaxItems = -1 }},
		{"bad-budget", "INVALID_INTENT", "BUDGET_LIMIT", func(i *ComputeIntent) { i.Limits.Budget = intentInt(-1) }},
		{"bad-time", "INVALID_INTENT", "PHYSICAL_LIMIT", func(i *ComputeIntent) { i.Limits.MaxWallNS = -1 }},
		{"bad-until", "INVALID_INTENT", "TICK_LIMIT", func(i *ComputeIntent) { i.Limits.Until = 1000001 }},
		{"zero-budget", "NO_FEASIBLE_PLAN", "FINITE_MENU_REJECTED", func(i *ComputeIntent) { i.Limits.Budget = intentInt(0) }},
		{"physical-wall", "UNRESOLVED", "NO_ENFORCEABLE_PHYSICAL_BOUND", func(i *ComputeIntent) { i.Limits.MaxWallNS = 100000000000 }},
		{"physical-cpu", "UNRESOLVED", "NO_ENFORCEABLE_PHYSICAL_BOUND", func(i *ComputeIntent) { i.Limits.MaxCPUNS = 100000000000 }},
		{"physical-plus-infeasible", "NO_FEASIBLE_PLAN", "FINITE_MENU_REJECTED", func(i *ComputeIntent) { i.Limits.MaxWallNS = 1; i.Limits.Budget = intentInt(0) }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := intentExample("prime", "a", "x")
			tc.mutate(&i)
			d := intentPreviewTest(t, r, i)
			if d.Body.Status != tc.status || d.Body.Reason != tc.reason || d.Body.Proposed != nil {
				t.Fatalf("%+v", d.Body)
			}
			if _, e := reserveIntent(r, i, d); e == nil || !strings.Contains(e.Error(), "INTENT_NOT_READY") {
				t.Fatal(e)
			}
		})
	}
	i := intentExample("matrix", "a", "x")
	i.Matrix.SeedA = nil
	d := intentPreviewTest(t, r, i)
	if d.Body.Status != "NEEDS_CLARIFICATION" || !sameBytes(d.Body.Missing, []string{"matrix.seed_a"}) {
		t.Fatal(d.Body)
	}
	i.Matrix.SeedA = intentInt(0)
	intentReadyTest(t, r, i)
	i = intentExample("dag", "a", "x")
	i.DAG.Nodes[0].Args[0] = i.DAG.Nodes[0].ID
	d = intentPreviewTest(t, r, i)
	if d.Body.Status != "INVALID_INTENT" {
		t.Fatal(d.Body)
	}
	anchorConsistent(t, r, a, 0)
}
func TestIntentDecisionTamper(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := intentExample("prime", "a", "x")
	d := intentReadyTest(t, r, i)
	for _, tc := range []struct {
		name   string
		mutate func(*IntentDecisionBody)
	}{
		{"intent", func(b *IntentDecisionBody) { b.IntentSHA = "other" }}, {"config", func(b *IntentDecisionBody) { b.ConfigSHA = "other" }}, {"authority", func(b *IntentDecisionBody) { b.Authority = "other" }}, {"head", func(b *IntentDecisionBody) { b.Head = "other" }}, {"seq", func(b *IntentDecisionBody) { b.Seq++ }}, {"tick", func(b *IntentDecisionBody) { b.Tick++ }}, {"status", func(b *IntentDecisionBody) { b.Status = "UNRESOLVED" }}, {"next", func(b *IntentDecisionBody) { b.Next = "RUN_NOW" }}, {"omit-candidate", func(b *IntentDecisionBody) { b.Candidates = b.Candidates[1:] }}, {"candidate-evidence", func(b *IntentDecisionBody) { b.Candidates[0].Evidence = "P" }}, {"omit-plan", func(b *IntentDecisionBody) { b.Proposed = nil }}, {"cost", func(b *IntentDecisionBody) { b.Proposed.Charge-- }}, {"grant", func(b *IntentDecisionBody) { b.Proposed.Grant = "new" }}, {"range", func(b *IntentDecisionBody) {
			b.Proposed.Plan.Prime.Envelope.Body.Jobs[0].Hi--
			b.Proposed.Plan.Prime.Envelope.Digest = digest(canonical(b.Proposed.Plan.Prime.Envelope.Body))
		}}, {"claim", func(b *IntentDecisionBody) { b.Proposed.Vectors[0].Slots[1] = 0 }}, {"until", func(b *IntentDecisionBody) { b.Proposed.Until++ }}, {"adopt", func(b *IntentDecisionBody) { b.Proposed.Adopt = []AdoptRef{{"old", 0, "bad"}} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var x IntentDecision
			if e := json.Unmarshal(canonical(d), &x); e != nil {
				t.Fatal(e)
			}
			tc.mutate(&x.Body)
			x.Digest = digest(canonical(x.Body))
			if _, e := reserveIntent(r, i, x); e == nil || !strings.Contains(e.Error(), "STALE_OR_MISMATCH") {
				t.Fatal(e)
			}
		})
	}
	changed := i
	changed.Prime = &PrimeIntent{999}
	if _, e := reserveIntent(r, changed, d); e == nil {
		t.Fatal("changed original")
	}
	anchorConsistent(t, r, a, 0)
}
func TestIntentAuthorityPreflight(t *testing.T) {
	for _, tc := range []struct {
		name, reason string
		setup        func(*AuthoritySettings, *ComputeIntent)
	}{
		{"field", "AUTH_FIELD_NOT_APPROVED", func(s *AuthoritySettings, i *ComputeIntent) { i.Field = "b" }},
		{"global-budget", "AUTH_BUDGET", func(s *AuthoritySettings, i *ComputeIntent) { s.Budget = 16 }},
		{"field-budget", "AUTH_BUDGET", func(s *AuthoritySettings, i *ComputeIntent) { s.Fields[0].Budget = 16 }},
		{"capacity", "AUTH_CAPACITY", func(s *AuthoritySettings, i *ComputeIntent) { s.Capacity.RetainedBytes = 999 }},
		{"epoch", "AUTH_EPOCH", func(s *AuthoritySettings, i *ComputeIntent) { i.Epoch = 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := authSettings("a")
			i := intentExample("prime", "a", "x")
			tc.setup(&s, &i)
			r, a := anchorRoot(t, s)
			d := intentPreviewTest(t, r, i)
			if d.Body.Status != "NO_FEASIBLE_PLAN" || d.Body.Candidates[3].Reason != tc.reason {
				t.Fatal(d.Body)
			}
			anchorConsistent(t, r, a, 0)
		})
	}
	t.Run("legacy-v3", func(t *testing.T) {
		r := journalRoot(t, authSettings("a"))
		d := intentPreviewTest(t, r, intentExample("prime", "a", "x"))
		if d.Body.Status != "AUTHORITY_BLOCKED" {
			t.Fatal(d.Body)
		}
	})
	t.Run("tick-and-stale", func(t *testing.T) {
		r, a := anchorRoot(t, authSettings("a"))
		i := intentExample("prime", "a", "x")
		d := intentReadyTest(t, r, i)
		if e := tickAuthority(r, 100); e != nil {
			t.Fatal(e)
		}
		if _, e := reserveIntent(r, i, d); e == nil {
			t.Fatal("stale")
		}
		d = intentPreviewTest(t, r, i)
		if d.Body.Status != "NO_FEASIBLE_PLAN" || d.Body.Candidates[3].Reason != "AUTH_EXECUTION_OR_WINDOW" {
			t.Fatal(d.Body)
		}
		anchorConsistent(t, r, a, 1)
	})
	t.Run("competing-capacity", func(t *testing.T) {
		s := authSettings("a", "b")
		s.Capacity.Workers = 1
		s.Capacity.IPC = 1
		r, a := anchorRoot(t, s)
		i := intentExample("prime", "a", "x")
		j := intentExample("matrix", "b", "y")
		d := intentReadyTest(t, r, i)
		other := intentReadyTest(t, r, j)
		v := intentReserveTest(t, r, i, d)
		if _, e := reserveIntent(r, j, other); e == nil {
			t.Fatal("stale")
		}
		other = intentPreviewTest(t, r, j)
		if other.Body.Status != "NO_FEASIBLE_PLAN" || other.Body.Candidates[3].Reason != "AUTH_CAPACITY" {
			t.Fatal(other.Body)
		}
		if e := cancelAuthority(r, v.Grant); e != nil {
			t.Fatal(e)
		}
		intentReadyTest(t, r, j)
		anchorConsistent(t, r, a, 2)
	})
	t.Run("headroom", func(t *testing.T) {
		r, _ := anchorRoot(t, authSettings("a"))
		if e := withAuthority(r, func(s *authorityState) error {
			s.Seq = maxAuthorityRecords - 5
			d := compileIntent(s, intentExample("prime", "a", "x"))
			if d.Body.Status != "NO_FEASIBLE_PLAN" || d.Body.Candidates[3].Reason != "JOURNAL_HEADROOM" {
				t.Fatal(d.Body)
			}
			return nil
		}); e != nil {
			t.Fatal(e)
		}
	})
	t.Run("different-authority", func(t *testing.T) {
		r, _ := anchorRoot(t, authSettings("a"))
		q, a := anchorRoot(t, authSettings("a"))
		i := intentExample("prime", "a", "x")
		d := intentReadyTest(t, r, i)
		if _, e := reserveIntent(q, i, d); e == nil {
			t.Fatal("authority mismatch")
		}
		anchorConsistent(t, q, a, 0)
	})
}
func TestIntentConcurrentApproval(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := intentExample("prime", "a", "x")
	d := intentReadyTest(t, r, i)
	var wg sync.WaitGroup
	results := make(chan error, 12)
	for k := 0; k < 12; k++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := reserveIntent(r, i, d); results <- e }()
	}
	wg.Wait()
	close(results)
	pass := 0
	for e := range results {
		if e == nil {
			pass++
		} else if !strings.Contains(e.Error(), "STALE_OR_MISMATCH") {
			t.Fatal(e)
		}
	}
	if pass != 1 {
		t.Fatal(pass)
	}
	anchorConsistent(t, r, a, 1)
	if mustStatus(t, r).Spent != 17 {
		t.Fatal("double charge")
	}
}
func TestIntentRealThreeContracts(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a", "b", "c"))
	for k, kind := range []string{"prime", "dag", "matrix"} {
		t.Run(kind, func(t *testing.T) {
			i := intentExample(kind, string(rune('a'+k)), fmt.Sprintf("exec-%d", k))
			d := intentReadyTest(t, r, i)
			before := mustStatus(t, r)
			g := intentReserveTest(t, r, i, d)
			p := d.Body.Proposed.Plan
			backend := journalBackend(t)
			if kind == "matrix" {
				backend = matrixAuthBackend(t)
			}
			v, e := runJournalTest(t, r, g.Grant, backend, nil)
			if e != nil || v.State != "SUCCEEDED" {
				t.Fatal(v, e)
			}
			if kind == "matrix" {
				verifyMatrixJournal(t, r, g.Grant, p.Matrix.Request, 0)
			} else {
				verifyJournalResult(t, r, g.Grant, kind, 0, len(initialAttempts(*d.Body.Proposed)))
			}
			if mustStatus(t, r).Spent != before.Spent+g.Charge {
				t.Fatal("budget")
			}
			if _, e = reserveIntent(r, i, d); e == nil {
				t.Fatal("old approval")
			}
		})
	}
	anchorConsistent(t, r, a, 57)
}
func TestIntentFailureAndAdoption(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := intentExample("prime", "a", "first")
	d := intentReadyTest(t, r, i)
	g := intentReserveTest(t, r, i, d)
	v, e := runJournalTest(t, r, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=1"), nil)
	if e == nil || v.State != "FAILED" {
		t.Fatal(v, e)
	}
	i.Epoch = 2
	i.Execution = "second"
	i.Limits.MaxItems = 1000
	d = intentReadyTest(t, r, i)
	if len(initialAttempts(*d.Body.Proposed)) != 4 || len(d.Body.Proposed.Adopt) != 1 {
		t.Fatal("partition continuity / adopt", d.Body)
	}
	i.Reuse = "none"
	without := intentReadyTest(t, r, i)
	if len(without.Body.Proposed.Adopt) != 0 {
		t.Fatal("implicit adopt")
	}
	i.Reuse = "previous-fresh"
	i.Limits.MaxItems = 125
	tight := intentPreviewTest(t, r, i)
	if tight.Body.Status != "NO_FEASIBLE_PLAN" {
		t.Fatal("silently repartitioned old field")
	}
	i.Limits.MaxItems = 1000
	g = intentReserveTest(t, r, i, d)
	v, e = runJournalTest(t, r, g.Grant, journalBackend(t), nil)
	if e != nil || v.Launched != 3 {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, g.Grant, "prime", 1, 3)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
}
func TestIntentCanonicalAndManaged(t *testing.T) {
	i := intentExample("prime", "a", "x")
	b := canonical(i)
	for _, tc := range []struct {
		name string
		data []byte
	}{{"unknown", append(append([]byte{}, b[:len(b)-1]...), []byte(`,"shell":"true"}`)...)}, {"duplicate", append(append([]byte{}, b[:len(b)-1]...), []byte(`,"kind":"prime"}`)...)}, {"whitespace", append(append([]byte{}, b...), 10)}, {"truncated", b[:len(b)-1]}} {
		t.Run(tc.name, func(t *testing.T) {
			var got ComputeIntent
			if readCanonical(bytes.NewReader(tc.data), &got, maxWire) == nil {
				t.Fatal("accepted noncanonical")
			}
		})
	}
	for _, x := range []string{"authority-journal-intent-preview", "authority-journal-intent-reserve"} {
		if !managedCommand(x) {
			t.Fatal(x)
		}
	}
	if managedCommand("authority-journal-intent-run") {
		t.Fatal("new execution bypass")
	}
}
