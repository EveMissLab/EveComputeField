package main

import "fmt"

const intentProtocol = "hdscf-bounded-intent/v1"
const intentDecisionProtocol = "hdscf-intent-decision/v1"

// A controlled, typed intent interface. Null payloads/limits and designated zero
// identity/constraint fields request clarification; zero seeds/budget are valid.
// No executable text, arbitrary commands, guessed defaults, or model calls.
type PrimeIntent struct {
	N int `json:"n"`
}
type MatrixIntent struct {
	N     int  `json:"n"`
	SeedA *int `json:"seed_a"`
	SeedB *int `json:"seed_b"`
}
type IntentLimits struct {
	MaxWorkers int   `json:"max_workers"`
	MaxPhases  int   `json:"max_phases"`
	MaxItems   int   `json:"max_items_per_attempt"`
	Budget     *int  `json:"all_in_budget"`
	Until      int   `json:"until_tick"`
	MaxWallNS  int64 `json:"max_wall_ns"`
	MaxCPUNS   int64 `json:"max_cpu_ns"`
}
type ComputeIntent struct {
	Protocol  string        `json:"protocol"`
	Field     string        `json:"field"`
	Epoch     int           `json:"epoch"`
	Execution string        `json:"execution"`
	Kind      string        `json:"kind"`
	Output    string        `json:"output"`
	Prime     *PrimeIntent  `json:"prime"`
	DAG       *DAGGraph     `json:"dag"`
	Matrix    *MatrixIntent `json:"matrix"`
	Limits    *IntentLimits `json:"limits"`
	Reuse     string        `json:"reuse"`
}
type IntentCandidate struct {
	Items    int    `json:"attempts"`
	MaxItems int    `json:"max_items_per_attempt"`
	Envelope string `json:"envelope_digest"`
	Charge   int    `json:"charge"`
	Phases   int    `json:"logical_phases"`
	Peak     Units  `json:"peak"`
	Adopted  int    `json:"adopted"`
	Evidence string `json:"evidence"`
	Reason   string `json:"reason"`
}
type IntentDecisionBody struct {
	Protocol   string            `json:"protocol"`
	IntentSHA  string            `json:"intent_sha256"`
	Authority  string            `json:"authority"`
	ConfigSHA  string            `json:"config_sha256"`
	Seq        int               `json:"seq"`
	Head       string            `json:"head"`
	Tick       int               `json:"tick"`
	Status     string            `json:"status"`
	Next       string            `json:"next"`
	Missing    []string          `json:"missing"`
	Reason     string            `json:"reason"`
	Candidates []IntentCandidate `json:"candidates"`
	Proposed   *Reservation      `json:"proposed_reservation"`
}
type IntentDecision struct {
	Body   IntentDecisionBody `json:"body"`
	Digest string             `json:"digest"`
}

func sealIntent(b IntentDecisionBody) IntentDecision { return IntentDecision{b, digest(canonical(b))} }

// Validate the complete typed payload, without using capacity or budgets as a
// substitute for checking semantic validity. No external model can override it.
func checkIntent(i ComputeIntent) (string, string, []string) {
	missing := []string{}
	invalid := func(reason string) (string, string, []string) { return "INVALID_INTENT", reason, []string{} }
	if i.Protocol != intentProtocol {
		return invalid("INTENT_PROTOCOL")
	}
	if i.Kind == "" {
		missing = append(missing, "kind")
	} else if i.Kind != "prime" && i.Kind != "dag" && i.Kind != "matrix" {
		return "UNSUPPORTED_CONTRACT", "CONTRACT_NOT_IN_MENU", missing
	}
	if i.Field == "" {
		missing = append(missing, "field")
	} else if !identifier.MatchString(i.Field) {
		return invalid("FIELD")
	}
	if i.Execution == "" {
		missing = append(missing, "execution")
	} else if !identifier.MatchString(i.Execution) {
		return invalid("EXECUTION")
	}
	if i.Epoch == 0 {
		missing = append(missing, "epoch")
	} else if i.Epoch < 1 || i.Epoch > 1000000 {
		return invalid("EPOCH")
	}
	if i.Reuse == "" {
		missing = append(missing, "reuse")
	} else if i.Reuse != "none" && i.Reuse != "previous-fresh" {
		return invalid("REUSE_POLICY")
	}
	if i.Kind != "" {
		output := map[string]string{"prime": "full-bitmap", "dag": "ordered-values-and-all-nodes", "matrix": "full-int64-le-matrix"}[i.Kind]
		if i.Output == "" {
			missing = append(missing, "output")
		} else if i.Output != output {
			return invalid("OUTPUT_CONTRACT")
		}
		if (i.Kind != "prime" && i.Prime != nil) || (i.Kind != "dag" && i.DAG != nil) || (i.Kind != "matrix" && i.Matrix != nil) {
			return invalid("MIXED_PAYLOAD")
		}
		switch i.Kind {
		case "prime":
			if i.Prime == nil {
				missing = append(missing, "prime")
			} else if i.Prime.N == 0 {
				missing = append(missing, "prime.n")
			} else if i.Prime.N < 2 || i.Prime.N > maxN {
				return invalid("PRIME_RANGE")
			}
		case "matrix":
			if i.Matrix == nil {
				missing = append(missing, "matrix")
			} else {
				m := i.Matrix
				if m.N == 0 {
					missing = append(missing, "matrix.n")
				} else if m.N < 2 || m.N > maxMatrixN {
					return invalid("MATRIX_RANGE")
				}
				if m.SeedA == nil {
					missing = append(missing, "matrix.seed_a")
				} else if *m.SeedA < 0 || *m.SeedA > 1000000 {
					return invalid("MATRIX_SEED_A")
				}
				if m.SeedB == nil {
					missing = append(missing, "matrix.seed_b")
				} else if *m.SeedB < 0 || *m.SeedB > 1000000 {
					return invalid("MATRIX_SEED_B")
				}
			}
		case "dag":
			if i.DAG == nil {
				missing = append(missing, "dag")
			} else {
				q := DAGRequest{Field: "validation", Epoch: 1, Execution: "validation", Contract: dagContract, Graph: *i.DAG, MaxWorkers: 1, MaxPhases: 11, AllInBudget: 1000000}
				if _, err := dagLayers(q); err != nil {
					return invalid(err.Error())
				}
			}
		}
	}
	l := i.Limits
	if l == nil {
		missing = append(missing, "limits")
	} else {
		if l.MaxWorkers == 0 {
			missing = append(missing, "limits.max_workers")
		} else if l.MaxWorkers < 1 || l.MaxWorkers > 4 {
			return invalid("WORKER_LIMIT")
		}
		if l.MaxPhases == 0 {
			missing = append(missing, "limits.max_phases")
		} else if l.MaxPhases < 1 || l.MaxPhases > 11 {
			return invalid("PHASE_LIMIT")
		}
		if l.MaxItems == 0 {
			missing = append(missing, "limits.max_items_per_attempt")
		} else if l.MaxItems < 1 || l.MaxItems > maxN {
			return invalid("ITEM_LIMIT")
		}
		if l.Budget == nil {
			missing = append(missing, "limits.all_in_budget")
		} else if *l.Budget < 0 || *l.Budget > 1000000 {
			return invalid("BUDGET_LIMIT")
		}
		if l.Until == 0 {
			missing = append(missing, "limits.until_tick")
		} else if l.Until < 1 || l.Until > 1000000 {
			return invalid("TICK_LIMIT")
		}
		if l.MaxWallNS < 0 || l.MaxCPUNS < 0 {
			return invalid("PHYSICAL_LIMIT")
		}
	}
	if len(missing) > 0 {
		return "NEEDS_CLARIFICATION", "MISSING_EXPLICIT_FIELDS", missing
	}
	return "", "", missing
}

// The current v4 journal is serial, so every emitted prime/DAG envelope has
// worker bound one. Matrix already implements serial rows. No fictional speedup.
func intentPlan(i ComputeIntent, n int) (AuthorityPlan, int, int, error) {
	l := i.Limits
	p := AuthorityPlan{Kind: i.Kind}
	switch i.Kind {
	case "prime":
		q := Request{i.Field, i.Epoch, i.Execution, contract, i.Prime.N, n, 1, l.MaxPhases, *l.Budget}
		e, err := Build(q)
		if err != nil {
			return p, 0, 0, err
		}
		p.Prime = &PrimePlan{q, e}
		return p, (q.N + n - 1) / n, e.Body.Phases, nil
	case "matrix":
		m := i.Matrix
		q := MatrixRequest{i.Field, i.Epoch, i.Execution, matrixContract, m.N, *m.SeedA, *m.SeedB, n, l.MaxPhases, *l.Budget}
		e, err := BuildMatrix(q)
		if err != nil {
			return p, 0, 0, err
		}
		p.Matrix = &MatrixPlan{q, e}
		return p, (q.N + n - 1) / n, e.Body.Phases, nil
	case "dag":
		q := DAGRequest{i.Field, i.Epoch, i.Execution, dagContract, *i.DAG, 1, l.MaxPhases, *l.Budget}
		e, err := BuildDAG(q)
		if err != nil {
			return p, 0, 0, err
		}
		p.DAG = &IntegerDAGPlan{q, e}
		return p, 1, e.Body.Phases, nil
	}
	return p, 0, 0, fmt.Errorf("INTENT_KIND")
}
func intentAdopt(s *authorityState, r *Reservation) {
	old := previousGrant(s, *r)
	if old == nil {
		return
	}
	for j, a := range old.Attempts {
		if a.State != "VERIFIED" {
			continue
		}
		x := AdoptRef{old.Reservation.Grant, j, attemptDigest(old, a)}
		proposal := *r
		proposal.Adopt = append(append([]AdoptRef(nil), r.Adopt...), x)
		if validateAdopt(s, proposal) == nil {
			r.Adopt = proposal.Adopt
		}
	}
}

// Same reducer and journal headroom as live RESERVE, on a detached entry slice.
// This is a read-only preview. Existing attempt arrays are never changed by RESERVE.
func intentPreflight(s *authorityState, r Reservation) error {
	next := *s
	next.Entries = append([]AuthorityEntry(nil), s.Entries...)
	if err := applyAuthority(&next, AuthorityEvent{Kind: "RESERVE", Reserve: &r}); err != nil {
		return err
	}
	if s.Seq+1+journalHeadroom(&next) > maxAuthorityRecords {
		return fmt.Errorf("JOURNAL_HEADROOM")
	}
	return nil
}
func compileIntent(s *authorityState, i ComputeIntent) IntentDecision {
	b := IntentDecisionBody{Protocol: intentDecisionProtocol, IntentSHA: digest(canonical(i)), Authority: s.Config.ID, ConfigSHA: digest(canonical(s.Config)), Seq: s.Seq, Head: s.Head, Tick: s.Tick, Missing: []string{}, Candidates: []IntentCandidate{}}
	if s.Config.Protocol != anchoredAuthorityProtocol {
		b.Status = "AUTHORITY_BLOCKED"
		b.Next = "REQUIRE_V4"
		b.Reason = "ANCHOR_V4_REQUIRED"
		return sealIntent(b)
	}
	st, why, missing := checkIntent(i)
	if st != "" {
		b.Status = st
		b.Reason = why
		b.Missing = missing
		b.Next = "STOP"
		if st == "NEEDS_CLARIFICATION" {
			b.Next = "REQUEST_EXPLICIT_FIELDS"
		}
		if st == "UNSUPPORTED_CONTRACT" {
			b.Next = "REQUEST_CONTRACT_REVIEW"
		}
		return sealIntent(b)
	}
	// Enumerate a finite menu. Epoch/semantic continuity, actual capacity, global
	// and field spend, uniqueness, and future journal headroom are all rechecked.
	max := 1
	if i.Kind == "prime" {
		max = i.Prime.N
	}
	if i.Kind == "matrix" {
		max = i.Matrix.N
	}
	if max > 8 {
		max = 8
	}
	b.Status = "NO_FEASIBLE_PLAN"
	b.Next = "STOP"
	b.Reason = "FINITE_MENU_REJECTED"
	unknown := false
	for n := 1; n <= max; n++ {
		c := IntentCandidate{Items: n, Evidence: "F"}
		if i.Kind == "dag" {
			c.Items = len(i.DAG.Nodes)
		}
		p, items, phases, err := intentPlan(i, n)
		if err != nil {
			c.Reason = err.Error()
			b.Candidates = append(b.Candidates, c)
			continue
		}
		r, err := authorityReservation(s.Config, s.Seq+1, p, i.Limits.Until)
		if err != nil {
			c.Reason = err.Error()
			b.Candidates = append(b.Candidates, c)
			continue
		}
		c.MaxItems = items
		c.Phases = phases
		c.Envelope = r.EnvelopeDigest
		c.Charge = r.Charge
		c.Peak = r.Peak
		if items > i.Limits.MaxItems || r.Peak.Workers > i.Limits.MaxWorkers {
			c.Reason = "ATTEMPT_OR_WORKER_LIMIT"
			b.Candidates = append(b.Candidates, c)
			continue
		}
		if i.Reuse == "previous-fresh" {
			intentAdopt(s, &r)
		}
		c.Adopted = len(r.Adopt)
		if err = intentPreflight(s, r); err != nil {
			c.Reason = err.Error()
			b.Candidates = append(b.Candidates, c)
			continue
		}
		if i.Limits.MaxWallNS > 0 || i.Limits.MaxCPUNS > 0 {
			c.Evidence = "U"
			c.Reason = "NO_ENFORCEABLE_PHYSICAL_BOUND"
			unknown = true
			b.Candidates = append(b.Candidates, c)
			continue
		}
		c.Evidence = "P"
		c.Reason = "STRUCTURAL_AND_AUTHORITY_PASS"
		// Cost increases strictly with shards in these two menus; DAG is singleton.
		// No timing claim and no hidden preference for more workers.
		if b.Proposed == nil {
			b.Proposed = &r
			b.Status = "READY_W0"
			b.Next = "EXPLICIT_APPROVAL"
			b.Reason = "MINIMUM_CHARGE_IN_SERIAL_MENU"
		}
		b.Candidates = append(b.Candidates, c)
	}
	if b.Proposed == nil && unknown {
		b.Status = "UNRESOLVED"
		b.Next = "REQUEST_ENFORCEABLE_BOUND"
		b.Reason = "NO_ENFORCEABLE_PHYSICAL_BOUND"
	}
	return sealIntent(b)
}
func previewIntent(root string, i ComputeIntent) (IntentDecision, error) {
	var d IntentDecision
	err := withAuthority(root, func(s *authorityState) error { d = compileIntent(s, i); return nil })
	return d, err
}

// Do not trust a proposal or a caller's rehashed candidate. Recompile from the
// explicit approved intent under both authority locks, compare ALL bytes and
// append the ordinary reservation atomically. A stale approval is never reused.
func reserveIntent(root string, i ComputeIntent, d IntentDecision) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		want := compileIntent(s, i)
		if !sameBytes(want, d) {
			return fmt.Errorf("INTENT_DECISION_STALE_OR_MISMATCH")
		}
		if want.Body.Status != "READY_W0" || want.Body.Proposed == nil {
			return fmt.Errorf("INTENT_NOT_READY")
		}
		r := want.Body.Proposed
		if err := appendAuthority(root, s, AuthorityEvent{Kind: "RESERVE", Reserve: r}, nil); err != nil {
			return err
		}
		v = grantView(*s.entry(r.Grant))
		return nil
	})
	return v, err
}
