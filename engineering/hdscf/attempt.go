package main

import (
	"bytes"
	"fmt"
)

// Explicit references to FRESH evidence in the immediately preceding closed grant.
// Neither a reference nor a digest grants execution rights or authenticates remote workers.
type AdoptRef struct {
	Grant       string `json:"grant"`
	Index       int    `json:"index"`
	EvidenceSHA string `json:"evidence_sha256"`
}
type AttemptEvent struct {
	Index  int            `json:"index"`
	ID     string         `json:"id"`
	PID    int            `json:"pid"`
	Prime  *Reply         `json:"prime"`
	DAG    *DAGReceipt    `json:"dag"`
	Matrix *MatrixReceipt `json:"matrix,omitempty"`
	Source *AdoptRef      `json:"source"`
	Reason string         `json:"reason"`
}
type AttemptEntry struct {
	Index  int            `json:"index"`
	ID     string         `json:"id"`
	State  string         `json:"state"`
	PID    int            `json:"pid"`
	Prime  *Reply         `json:"prime"`
	DAG    *DAGReceipt    `json:"dag"`
	Matrix *MatrixReceipt `json:"matrix,omitempty"`
	Source *AdoptRef      `json:"source"`
	Reason string         `json:"reason"`
}
type JournalProof struct {
	Index       int       `json:"index"`
	Attempt     string    `json:"attempt"`
	Kind        string    `json:"kind"`
	EvidenceSHA string    `json:"evidence_sha256"`
	Source      *AdoptRef `json:"source"`
}
type JournalResultBody struct {
	Grant      string         `json:"grant"`
	Envelope   string         `json:"envelope_digest"`
	Fence      ExecutionFence `json:"fence"`
	Field      string         `json:"field"`
	Epoch      int            `json:"epoch"`
	Execution  string         `json:"execution"`
	Kind       string         `json:"kind"`
	Evidence   string         `json:"evidence"`
	Bitmap     []byte         `json:"bitmap"`
	BitmapSHA  string         `json:"bitmap_sha256"`
	Count      int            `json:"count"`
	Sum        int64          `json:"sum"`
	Outputs    []DAGOutput    `json:"outputs"`
	Proofs     []JournalProof `json:"proofs"`
	MatrixN    int            `json:"matrix_n,omitempty"`
	MatrixData []byte         `json:"matrix_data,omitempty"`
	MatrixSHA  string         `json:"matrix_sha256,omitempty"`
}
type JournalResult struct {
	Body   JournalResultBody `json:"body"`
	Digest string            `json:"digest"`
}

func initialAttempts(r Reservation) []AttemptEntry {
	a := []AttemptEntry{}
	if r.Plan.Kind == "prime" {
		for i, j := range r.Plan.Prime.Envelope.Body.Jobs {
			a = append(a, AttemptEntry{Index: i, ID: j.Attempt, State: "PENDING"})
		}
	} else if r.Plan.Kind == "matrix" {
		for i, j := range r.Plan.Matrix.Envelope.Body.Jobs {
			a = append(a, AttemptEntry{Index: i, ID: j.Attempt, State: "PENDING"})
		}
	} else {
		for i, j := range r.Plan.DAG.Envelope.Body.Jobs {
			a = append(a, AttemptEntry{Index: i, ID: j.Attempt, State: "PENDING"})
		}
	}
	return a
}
func acceptedAttempt(a AttemptEntry) bool { return a.State == "VERIFIED" || a.State == "ADOPTED" }
func attemptDigest(e *AuthorityEntry, a AttemptEntry) string {
	return digest(canonical(struct {
		Grant, Envelope string
		Fence           *ExecutionFence
		Row             AttemptEntry
	}{e.Reservation.Grant, e.Reservation.EnvelopeDigest, e.Fence, a}))
}
func adoptionFor(r Reservation, i int) *AdoptRef {
	for _, a := range r.Adopt {
		if a.Index == i {
			v := a
			return &v
		}
	}
	return nil
}
func previousGrant(s *authorityState, r Reservation) *AuthorityEntry {
	for i := len(s.Entries) - 1; i >= 0; i-- {
		e := &s.Entries[i]
		if e.Reservation.Field == r.Field && e.Reservation.Epoch == r.Epoch-1 {
			return e
		}
	}
	return nil
}

// A DAG configuration may change worker count and therefore the job array order.
// v3 deliberately requires matching logical node order; reject rather than infer a mapping.
func adoptionSource(s *authorityState, r Reservation, a AdoptRef) (*AttemptEntry, error) {
	old := previousGrant(s, r)
	if old == nil || (old.State != "FAILED" && old.State != "RECOVERED") || old.Reservation.Grant != a.Grant || old.Reservation.Semantic != r.Semantic || old.Reservation.Plan.Kind != r.Plan.Kind || a.Index < 0 || a.Index >= len(old.Attempts) || a.Index >= len(initialAttempts(r)) {
		return nil, fmt.Errorf("ADOPT_SCOPE")
	}
	src := &old.Attempts[a.Index]
	if src.State != "VERIFIED" || attemptDigest(old, *src) != a.EvidenceSHA {
		return nil, fmt.Errorf("ADOPT_EVIDENCE")
	}
	if r.Plan.Kind == "prime" {
		j := r.Plan.Prime.Envelope.Body.Jobs[a.Index]
		if src.Prime == nil || src.Prime.Job.Lo != j.Lo || src.Prime.Job.Hi != j.Hi || src.Prime.Job.Shard != j.Shard {
			return nil, fmt.Errorf("ADOPT_RANGE")
		}
	} else if r.Plan.Kind == "matrix" {
		j := r.Plan.Matrix.Envelope.Body.Jobs[a.Index]
		if src.Matrix == nil || src.Matrix.Job.Lo != j.Lo || src.Matrix.Job.Hi != j.Hi || src.Matrix.Job.Shard != j.Shard {
			return nil, fmt.Errorf("ADOPT_MATRIX_RANGE")
		}
	} else {
		j := r.Plan.DAG.Envelope.Body.Jobs[a.Index]
		if src.DAG == nil || src.DAG.Job.Node != j.Node {
			return nil, fmt.Errorf("ADOPT_NODE")
		}
	}
	return src, nil
}
func validateAdopt(s *authorityState, r Reservation) error {
	if len(r.Adopt) > len(initialAttempts(r)) {
		return fmt.Errorf("ADOPT_COUNT")
	}
	seen := map[string]bool{}
	last := -1
	for _, a := range r.Adopt {
		if a.Index <= last {
			return fmt.Errorf("ADOPT_ORDER")
		}
		last = a.Index
		if _, err := adoptionSource(s, r, a); err != nil {
			return err
		}
		if r.Plan.Kind == "dag" {
			j := r.Plan.DAG.Envelope.Body.Jobs[a.Index]
			for _, n := range dagNodes(r.Plan.DAG.Request.Graph)[j.Node].Args {
				if !seen[n] {
					return fmt.Errorf("ADOPT_DEPENDENCY")
				}
			}
			seen[j.Node] = true
		}
	}
	return nil
}
func journalValues(e *AuthorityEntry) map[string]string {
	v := map[string]string{}
	for i, a := range e.Attempts {
		if acceptedAttempt(a) && a.DAG != nil {
			v[e.Reservation.Plan.DAG.Envelope.Body.Jobs[i].Node] = a.DAG.Value
		}
	}
	return v
}
func firstPending(e *AuthorityEntry) int {
	for i, a := range e.Attempts {
		if !acceptedAttempt(a) {
			return i
		}
	}
	return len(e.Attempts)
}
func applyAttempt(s *authorityState, a AuthorityEvent) error {
	x := a.Attempt
	e := s.entry(a.Grant)
	if a.Reserve != nil || a.Tick != 0 || a.Completion != nil || !validFence(a.Fence) || e == nil || e.Fence == nil || *e.Fence != *a.Fence || e.State != "ACTIVE" || s.Tick >= e.Reservation.Until {
		return fmt.Errorf("ATTEMPT_NOT_ACTIVE")
	}
	if x.Index < 0 || x.Index >= len(e.Attempts) || x.Index != firstPending(e) {
		return fmt.Errorf("ATTEMPT_ORDER")
	}
	row := &e.Attempts[x.Index]
	r := e.Reservation
	if x.ID != row.ID {
		return fmt.Errorf("ATTEMPT_ID")
	}
	target := adoptionFor(r, x.Index)
	empty := x.Prime == nil && x.DAG == nil && x.Matrix == nil && x.Source == nil && x.Reason == ""
	switch a.Kind {
	case "INTENT":
		if target != nil || row.State != "PENDING" || x.PID != 0 || !empty {
			return fmt.Errorf("ATTEMPT_INTENT")
		}
		row.State = "INTENT"
	case "CLAIM":
		if target != nil || row.State != "INTENT" || x.PID <= 0 || !empty {
			return fmt.Errorf("ATTEMPT_CLAIM")
		}
		row.State = "CLAIMED"
		row.PID = x.PID
	case "VERIFIED":
		if target != nil || row.State != "CLAIMED" || x.PID != row.PID || x.Source != nil || x.Reason != "" {
			return fmt.Errorf("ATTEMPT_VERIFY_STATE")
		}
		if r.Plan.Kind == "prime" {
			p := r.Plan.Prime
			if x.Prime == nil || x.DAG != nil || x.Matrix != nil {
				return fmt.Errorf("ATTEMPT_KIND")
			}
			if err := checkReply(p.Envelope, p.Envelope.Body.Jobs[x.Index], *x.Prime, x.PID, reference(p.Request.N)); err != nil {
				return err
			}
		} else if r.Plan.Kind == "matrix" {
			p := r.Plan.Matrix
			if x.Matrix == nil || x.Prime != nil || x.DAG != nil {
				return fmt.Errorf("ATTEMPT_KIND")
			}
			if err := checkMatrixReceipt(p, p.Envelope.Body.Jobs[x.Index], *x.Matrix, x.PID); err != nil {
				return err
			}
		} else {
			p := r.Plan.DAG
			if x.DAG == nil || x.Prime != nil || x.Matrix != nil {
				return fmt.Errorf("ATTEMPT_KIND")
			}
			j := p.Envelope.Body.Jobs[x.Index]
			ports, err := dagPorts(p.Envelope, j, journalValues(e))
			if err != nil {
				return err
			}
			ref, err := dagOracle(p.Request.Graph)
			if err != nil {
				return err
			}
			if err = checkDAGReceipt(p.Envelope, j, *x.DAG, x.PID, ports, ref[j.Node]); err != nil {
				return err
			}
		}
		row.State = "VERIFIED"
		row.Prime = x.Prime
		row.DAG = x.DAG
		row.Matrix = x.Matrix
	case "ATTEMPT_FAILED":
		if target != nil || (row.State != "INTENT" && row.State != "CLAIMED") || x.Prime != nil || x.DAG != nil || x.Matrix != nil || x.Source != nil || x.Reason != "SUPERVISED_FAILURE" || x.PID < 0 || (row.PID > 0 && x.PID != row.PID) {
			return fmt.Errorf("ATTEMPT_FAILURE")
		}
		row.State = "FAILED"
		row.PID = x.PID
		row.Reason = x.Reason
	case "ADOPT":
		if target == nil || row.State != "PENDING" || x.Source == nil || *x.Source != *target || x.PID != 0 || x.Prime != nil || x.DAG != nil || x.Matrix != nil || x.Reason != "" {
			return fmt.Errorf("ATTEMPT_ADOPT")
		}
		src, err := adoptionSource(s, r, *target)
		if err != nil {
			return err
		}
		if r.Plan.Kind == "prime" {
			j := r.Plan.Prime.Envelope.Body.Jobs[x.Index]
			if !bytes.Equal(src.Prime.Bitmap, reference(r.Plan.Prime.Request.N)[j.Lo:j.Hi]) {
				return fmt.Errorf("ADOPT_VALUE")
			}
		} else if r.Plan.Kind == "matrix" {
			p := r.Plan.Matrix
			j := p.Envelope.Body.Jobs[x.Index]
			if src.Matrix == nil || src.Matrix.DataSHA != digest(src.Matrix.Data) || !bytes.Equal(src.Matrix.Data, matrixAuthorityRows(p.Request, j.Lo, j.Hi, true)) {
				return fmt.Errorf("ADOPT_MATRIX_VALUE")
			}
		} else {
			p := r.Plan.DAG
			j := p.Envelope.Body.Jobs[x.Index]
			ports, err := dagPorts(p.Envelope, j, journalValues(e))
			if err != nil {
				return err
			}
			if len(ports) != len(src.DAG.Inputs) {
				return fmt.Errorf("ADOPT_PORTS")
			}
			for i, v := range ports {
				if v.Port != src.DAG.Inputs[i].Port || v.Source.Node != src.DAG.Inputs[i].Source.Node || v.Value != src.DAG.Inputs[i].Value {
					return fmt.Errorf("ADOPT_PORTS")
				}
			}
			ref, err := dagOracle(p.Request.Graph)
			if err != nil || ref[j.Node] != src.DAG.Value {
				return fmt.Errorf("ADOPT_VALUE")
			}
		}
		row.State = "ADOPTED"
		row.Source = x.Source
		row.Prime = src.Prime
		row.DAG = src.DAG // original receipt, never a new PID/receipt
		row.Matrix = src.Matrix
	default:
		return fmt.Errorf("ATTEMPT_EVENT_KIND")
	}
	return nil
}
func makeJournalResult(e *AuthorityEntry) (*JournalResult, error) {
	if e.Fence == nil || firstPending(e) != len(e.Attempts) {
		return nil, fmt.Errorf("JOURNAL_INCOMPLETE")
	}
	r := e.Reservation
	b := JournalResultBody{Grant: r.Grant, Envelope: r.EnvelopeDigest, Fence: *e.Fence, Field: r.Field, Epoch: r.Epoch, Execution: r.Execution, Kind: r.Plan.Kind, Evidence: "EXACT_IN_SCOPE", Proofs: []JournalProof{}}
	if r.Plan.Kind == "prime" {
		b.Bitmap = make([]byte, r.Plan.Prime.Request.N)
		for i, a := range e.Attempts {
			j := r.Plan.Prime.Envelope.Body.Jobs[i]
			if a.Prime == nil || len(a.Prime.Bitmap) != j.Hi-j.Lo {
				return nil, fmt.Errorf("JOURNAL_BITMAP")
			}
			copy(b.Bitmap[j.Lo:j.Hi], a.Prime.Bitmap)
		}
		if !bytes.Equal(b.Bitmap, reference(r.Plan.Prime.Request.N)) {
			return nil, fmt.Errorf("JOURNAL_BITMAP")
		}
		b.BitmapSHA = digest(b.Bitmap)
		b.Count, b.Sum = totals(b.Bitmap)
	} else if r.Plan.Kind == "matrix" {
		p := r.Plan.Matrix
		b.MatrixN = p.Request.N
		b.MatrixData = make([]byte, 8*p.Request.N*p.Request.N)
		for i, a := range e.Attempts {
			j := p.Envelope.Body.Jobs[i]
			if a.Matrix == nil || len(a.Matrix.Data) != 8*p.Request.N*(j.Hi-j.Lo) {
				return nil, fmt.Errorf("JOURNAL_MATRIX_COVERAGE")
			}
			copy(b.MatrixData[8*p.Request.N*j.Lo:8*p.Request.N*j.Hi], a.Matrix.Data)
		}
		if !bytes.Equal(b.MatrixData, matrixAuthorityRows(p.Request, 0, p.Request.N, true)) {
			return nil, fmt.Errorf("JOURNAL_MATRIX_CONTENT")
		}
		b.MatrixSHA = digest(b.MatrixData)
	} else {
		v := journalValues(e)
		ref, err := dagOracle(r.Plan.DAG.Request.Graph)
		if err != nil || !sameBytes(v, ref) {
			return nil, fmt.Errorf("JOURNAL_DAG")
		}
		b.Outputs = dagOutputs(r.Plan.DAG.Envelope, v)
	}
	for _, a := range e.Attempts {
		kind := "FRESH"
		if a.State == "ADOPTED" {
			kind = "ADOPT"
		}
		b.Proofs = append(b.Proofs, JournalProof{a.Index, a.ID, kind, attemptDigest(e, a), a.Source})
	}
	return &JournalResult{b, digest(canonical(b))}, nil
}
func validateJournalCompletion(e *AuthorityEntry, c *AuthorityCompletion, now int) error {
	if c == nil || c.Prime != nil || c.DAG != nil || c.Launched < 0 || c.Reaped != c.Launched || c.Launched > len(e.Attempts)-len(e.Reservation.Adopt) {
		return fmt.Errorf("JOURNAL_COMPLETION")
	}
	known := 0
	for _, a := range e.Attempts {
		if a.State != "ADOPTED" && a.PID > 0 {
			known++
		}
	}
	fresh := len(e.Attempts) - len(e.Reservation.Adopt)
	if c.Resident == nil {
		if c.Launched < known {
			return fmt.Errorf("JOURNAL_LAUNCH_COUNT")
		}
	} else {
		x := c.Resident
		if c.Launched > 1 || (c.Launched == 0 && (x.PID != 0 || x.Exchanges != 0)) || (c.Launched == 1 && x.PID <= 0) || x.Exchanges < known || x.Exchanges > fresh {
			return fmt.Errorf("RESIDENT_ACCOUNTING")
		}
		for _, a := range e.Attempts {
			if a.State != "ADOPTED" && a.PID > 0 && a.PID != x.PID {
				return fmt.Errorf("RESIDENT_PID")
			}
		}
		if c.Outcome == "SUCCEEDED" && (x.Exchanges != fresh || c.Launched != boolInt(fresh > 0)) {
			return fmt.Errorf("RESIDENT_SUCCESS_COUNT")
		}
	}
	if c.Outcome == "FAILED" {
		if c.Journal != nil || (c.Reason != "EXECUTION_FAILED" && !(c.Reason == "EXPIRED" && now >= e.Reservation.Until) && !(c.Reason == "FENCED" && e.State == "STOPPING")) {
			return fmt.Errorf("JOURNAL_FAILED")
		}
		return nil
	}
	if c.Outcome != "SUCCEEDED" || c.Reason != "" || now >= e.Reservation.Until || (c.Resident == nil && c.Launched != fresh) {
		return fmt.Errorf("JOURNAL_SUCCESS")
	}
	want, err := makeJournalResult(e)
	if err != nil {
		return err
	}
	if !sameBytes(want, c.Journal) {
		return fmt.Errorf("JOURNAL_RESULT_MISMATCH")
	}
	return nil
}

// Preserve enough records for each outstanding grant to be fenced and recovered,
// and for every remaining intent/claim/verification or adoption.
func journalHeadroom(s *authorityState) int {
	n := 0
	for _, e := range s.Entries {
		switch e.State {
		case "RESERVED":
			n += 3
		case "ACTIVE":
			n += 2
		case "STOPPING":
			n++
			continue
		default:
			continue
		}
		for _, a := range e.Attempts {
			switch a.State {
			case "PENDING":
				if adoptionFor(e.Reservation, a.Index) != nil {
					n++
				} else {
					n += 3
				}
			case "INTENT":
				n += 2
			case "CLAIMED":
				n++
			}
		}
	}
	return n
}
func appendJournalAuthority(root string, s *authorityState, a AuthorityEvent, hook func(string)) error {
	next := *s
	next.Entries = append([]AuthorityEntry(nil), s.Entries...)
	for i := range next.Entries {
		next.Entries[i].Attempts = append([]AttemptEntry(nil), s.Entries[i].Attempts...)
	}
	r := authorityRecord(s, a)
	if err := applyAuthority(&next, a); err != nil {
		return err
	}
	if s.Seq+1+journalHeadroom(&next) > maxAuthorityRecords {
		return fmt.Errorf("JOURNAL_HEADROOM")
	}
	publish := publishAuthority
	if s.Config.Protocol == anchoredAuthorityProtocol {
		publish = func(root string, r AuthorityRecord, hook func(string)) error {
			return publishAnchored(root, s.Config, r, hook)
		}
	}
	if err := publish(root, r, hook); err != nil {
		return err
	}
	next.Seq = r.Body.Seq
	next.Head = r.Digest
	*s = next
	return nil
}
func reserveJournal(root string, p AuthorityPlan, until int, ad []AdoptRef) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		if !isJournalProtocol(s.Config.Protocol) {
			return fmt.Errorf("JOURNAL_PROTOCOL")
		}
		r, err := authorityReservation(s.Config, s.Seq+1, p, until)
		if err != nil {
			return err
		}
		if len(ad) > 0 {
			r.Adopt = ad
		}
		if old := s.execEntry(r.Execution); old != nil {
			if old.Reservation.Until != until || !sameBytes(old.Reservation.Plan, p) || !sameBytes(old.Reservation.Adopt, r.Adopt) {
				return fmt.Errorf("AUTH_EXECUTION_REUSE")
			}
			v = grantView(*old)
			return nil
		}
		if err = appendAuthority(root, s, AuthorityEvent{Kind: "RESERVE", Reserve: &r}, nil); err != nil {
			return err
		}
		v = grantView(*s.entry(r.Grant))
		return nil
	})
	return v, err
}
func suggestJournal(root string, p AuthorityPlan) ([]AdoptRef, error) {
	ad := []AdoptRef{}
	err := withAuthority(root, func(s *authorityState) error {
		if !isJournalProtocol(s.Config.Protocol) {
			return fmt.Errorf("JOURNAL_PROTOCOL")
		}
		r, err := authorityReservation(s.Config, s.Seq+1, p, s.Tick+1)
		if err != nil {
			return err
		}
		old := previousGrant(s, r)
		if old == nil {
			return nil
		}
		for i, a := range old.Attempts {
			if a.State != "VERIFIED" {
				continue
			}
			x := AdoptRef{old.Reservation.Grant, i, attemptDigest(old, a)}
			r.Adopt = append(append([]AdoptRef{}, ad...), x)
			if validateAdopt(s, r) == nil {
				ad = append(ad, x)
			}
		}
		return nil
	})
	return ad, err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
