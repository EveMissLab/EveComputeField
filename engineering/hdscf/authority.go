package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// G2-01: single trusted local authority. All units are logical, all charges synthetic.
const authorityProtocol = "hdscf-local-authority/v1"
const fencedAuthorityProtocol = "hdscf-local-authority/v2"
const journalAuthorityProtocol = "hdscf-local-authority/v3"
const anchoredAuthorityProtocol = "hdscf-local-authority/v4"

func isJournalProtocol(p string) bool {
	return p == journalAuthorityProtocol || p == anchoredAuthorityProtocol
}
func matchesProtocol(actual, requested string) bool {
	return actual == requested || requested == journalAuthorityProtocol && actual == anchoredAuthorityProtocol
}

func isFencedProtocol(p string) bool {
	return p == fencedAuthorityProtocol || isJournalProtocol(p)
}

const maxAuthorityRecords = 512
const maxAuthorityGrants = 64
const maxAuthorityWire = 3 * maxWire

type Units struct {
	Workers       int `json:"workers"`
	IPC           int `json:"ipc"`
	Ports         int `json:"ports"`
	RetainedBytes int `json:"retained_bytes"`
}

func (u Units) add(v Units) Units {
	return Units{u.Workers + v.Workers, u.IPC + v.IPC, u.Ports + v.Ports, u.RetainedBytes + v.RetainedBytes}
}
func (u Units) fits(v Units) bool {
	return u.Workers <= v.Workers && u.IPC <= v.IPC && u.Ports <= v.Ports && u.RetainedBytes <= v.RetainedBytes
}

type FieldAllowance struct {
	Field  string `json:"field"`
	Budget int    `json:"budget"`
}
type AuthoritySettings struct {
	Capacity Units            `json:"capacity"`
	Budget   int              `json:"budget"`
	Fields   []FieldAllowance `json:"fields"`
}
type AuthorityConfig struct {
	Protocol string            `json:"protocol"`
	ID       string            `json:"id"`
	Settings AuthoritySettings `json:"settings"`
	Anchor   *AnchorBinding    `json:"anchor,omitempty"`
}

type PrimePlan struct {
	Request  Request  `json:"request"`
	Envelope Envelope `json:"envelope"`
}
type IntegerDAGPlan struct {
	Request  DAGRequest  `json:"request"`
	Envelope DAGEnvelope `json:"envelope"`
}
type AuthorityPlan struct {
	Kind   string          `json:"kind"`
	Prime  *PrimePlan      `json:"prime"`
	DAG    *IntegerDAGPlan `json:"dag"`
	Matrix *MatrixPlan     `json:"matrix,omitempty"`
}
type Reservation struct {
	Grant          string        `json:"grant"`
	Plan           AuthorityPlan `json:"plan"`
	Field          string        `json:"field"`
	Epoch          int           `json:"epoch"`
	Execution      string        `json:"execution"`
	Semantic       string        `json:"semantic"`
	EnvelopeDigest string        `json:"envelope_digest"`
	Vectors        []Claim       `json:"vectors"`
	Peak           Units         `json:"peak"`
	Charge         int           `json:"charge"`
	Until          int           `json:"until"`
	Adopt          []AdoptRef    `json:"adopt,omitempty"`
}

// ResidentEvidence is local cooperative process accounting, not remote attestation.
type ResidentEvidence struct {
	PID       int `json:"pid"`
	Exchanges int `json:"exchanges"`
}
type AuthorityCompletion struct {
	Outcome  string            `json:"outcome"`
	Reason   string            `json:"reason"`
	Launched int               `json:"launched"`
	Reaped   int               `json:"reaped"`
	Prime    *Result           `json:"prime"`
	DAG      *DAGResult        `json:"dag"`
	Journal  *JournalResult    `json:"journal,omitempty"`
	Resident *ResidentEvidence `json:"resident,omitempty"`
}
type AuthorityEvent struct {
	Kind       string               `json:"kind"`
	Grant      string               `json:"grant"`
	Reserve    *Reservation         `json:"reserve"`
	Tick       int                  `json:"tick"`
	Completion *AuthorityCompletion `json:"completion"`
	Fence      *ExecutionFence      `json:"fence,omitempty"`
	Attempt    *AttemptEvent        `json:"attempt,omitempty"`
	Batch      []AttemptEvent       `json:"adopt_batch,omitempty"`
	Proposal   *ProposalProof       `json:"proposal_approval,omitempty"`
}
type AuthorityRecordBody struct {
	Authority string         `json:"authority"`
	Seq       int            `json:"seq"`
	Previous  string         `json:"previous"`
	Event     AuthorityEvent `json:"event"`
}
type AuthorityRecord struct {
	Body   AuthorityRecordBody `json:"body"`
	Digest string              `json:"digest"`
}
type AuthorityEntry struct {
	Reservation Reservation          `json:"reservation"`
	State       string               `json:"state"`
	Completion  *AuthorityCompletion `json:"completion"`
	Fence       *ExecutionFence      `json:"fence,omitempty"`
	Attempts    []AttemptEntry       `json:"attempts,omitempty"`
	Proposal    *ProposalProof       `json:"proposal_approval,omitempty"`
}
type authorityState struct {
	Config           AuthorityConfig
	Tick, Seq, Spent int
	Head             string
	Entries          []AuthorityEntry
	verifiedPrefix   []verifiedRecord // ephemeral, never serialized
}
type GrantView struct {
	Grant        string            `json:"grant"`
	Field        string            `json:"field"`
	Epoch        int               `json:"epoch"`
	Execution    string            `json:"execution"`
	Kind         string            `json:"kind"`
	State        string            `json:"state"`
	Peak         Units             `json:"peak"`
	Charge       int               `json:"charge"`
	Until        int               `json:"until"`
	ResultDigest string            `json:"result_digest"`
	Reason       string            `json:"reason"`
	Launched     int               `json:"launched"`
	Reaped       int               `json:"reaped"`
	Resident     *ResidentEvidence `json:"resident,omitempty"`
	Fence        *ExecutionFence   `json:"fence,omitempty"`
}
type FieldSpend struct {
	Field string `json:"field"`
	Spent int    `json:"spent"`
	Limit int    `json:"limit"`
}
type AuthorityView struct {
	Authority string       `json:"authority"`
	Seq       int          `json:"seq"`
	Head      string       `json:"head"`
	Tick      int          `json:"tick"`
	Capacity  Units        `json:"capacity"`
	Held      Units        `json:"held"`
	Budget    int          `json:"budget"`
	Spent     int          `json:"spent"`
	Fields    []FieldSpend `json:"field_spent"`
	Grants    []GrantView  `json:"grants"`
}

func goodAuthorityConfig(c AuthorityConfig) bool {
	b, err := hex.DecodeString(c.ID)
	if err != nil || len(b) != 16 || hex.EncodeToString(b) != c.ID || (c.Protocol != authorityProtocol && !isFencedProtocol(c.Protocol)) {
		return false
	}
	if (c.Protocol == anchoredAuthorityProtocol) != (c.Anchor != nil) || c.Anchor != nil && !validAnchorBinding(*c.Anchor) {
		return false
	}
	s := c.Settings
	u := s.Capacity
	if u.Workers < 1 || u.Workers > 4 || u.IPC < 1 || u.IPC > 4 || u.Ports < 0 || u.Ports > 8 || u.RetainedBytes < 1 || u.RetainedBytes > maxN || s.Budget < 0 || s.Budget > 1000000 || len(s.Fields) < 1 || len(s.Fields) > maxAuthorityGrants {
		return false
	}
	prev := ""
	for _, f := range s.Fields {
		if !identifier.MatchString(f.Field) || f.Field <= prev || f.Budget < 0 || f.Budget > 1000000 {
			return false
		}
		prev = f.Field
	}
	return true
}
func initAuthority(root string, settings AuthoritySettings) error {
	return initAuthorityProtocol(root, settings, authorityProtocol)
}
func initAuthorityProtocol(root string, settings AuthoritySettings, proto string) error {
	if err := authoritySupported(); err != nil {
		return err
	}
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return err
	}
	c := AuthorityConfig{Protocol: proto, ID: hex.EncodeToString(nonce[:]), Settings: settings}
	return createAuthorityRoot(root, c)
}
func createAuthorityRoot(root string, c AuthorityConfig) error {
	if !goodAuthorityConfig(c) {
		return fmt.Errorf("AUTH_CONFIG_INVALID")
	}
	if err := os.Mkdir(root, 0700); err != nil {
		return err
	}
	if err := syncDir(filepath.Dir(root)); err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(root, "AUTHORITY.LOCK"), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return immutable(filepath.Join(root, "config.json"), c)
}

// Both contracts share exactly the same four authority resource identities.
// The retained-byte dimension is conservative logical storage, NOT measured RAM.
func authorityReservation(c AuthorityConfig, seq int, p AuthorityPlan, until int) (Reservation, error) {
	r := Reservation{Grant: fmt.Sprintf("%s:%06d", c.ID, seq), Plan: p, Until: until}
	var claims []Claim
	var phases int
	switch p.Kind {
	case "prime":
		if p.Prime == nil || p.DAG != nil || p.Matrix != nil {
			return r, fmt.Errorf("AUTH_PLAN_KIND")
		}
		q, e := p.Prime.Request, p.Prime.Envelope
		if err := Bind(q, e); err != nil {
			return r, err
		}
		r.Field, r.Epoch, r.Execution, r.EnvelopeDigest, r.Charge = q.Field, q.Epoch, q.Execution, e.Digest, e.Body.Charges.Total
		r.Semantic = digest(canonical(struct {
			Contract  string
			N, Shards int
		}{q.Contract, q.N, q.Shards}))
		claims = e.Body.Claims
		phases = e.Body.Phases
	case "dag":
		if p.DAG == nil || p.Prime != nil || p.Matrix != nil {
			return r, fmt.Errorf("AUTH_PLAN_KIND")
		}
		q, e := p.DAG.Request, p.DAG.Envelope
		if err := BindDAG(q, e); err != nil {
			return r, err
		}
		r.Field, r.Epoch, r.Execution, r.EnvelopeDigest, r.Charge = q.Field, q.Epoch, q.Execution, e.Digest, e.Body.Charges.Total
		r.Semantic = digest(canonical(struct {
			Contract string
			Graph    DAGGraph
		}{q.Contract, q.Graph}))
		claims = e.Body.Claims
		phases = e.Body.Phases
	case "matrix":
		if c.Protocol != anchoredAuthorityProtocol || p.Matrix == nil || p.Prime != nil || p.DAG != nil {
			return r, fmt.Errorf("AUTH_MATRIX_V4_REQUIRED")
		}
		q, e := p.Matrix.Request, p.Matrix.Envelope
		if err := BindMatrix(q, e); err != nil {
			return r, err
		}
		r.Field, r.Epoch, r.Execution, r.EnvelopeDigest, r.Charge = q.Field, q.Epoch, q.Execution, e.Digest, e.Body.Charges.Total
		r.Semantic = matrixSemantic(q)
		claims = e.Body.Claims
		phases = e.Body.Phases
	default:
		return r, fmt.Errorf("AUTH_PLAN_KIND")
	}
	names := []string{"worker-slots", "ipc-slots", "operand-ports", "logical-retained-bytes"}
	for _, k := range names {
		r.Vectors = append(r.Vectors, Claim{k, owner, make([]int, phases)})
	}
	seen := map[string]bool{}
	for _, x := range claims {
		k := x.Resource
		if k == "logical-payload-bytes" || k == "logical-value-bytes" {
			k = "logical-retained-bytes"
		}
		i := -1
		for j, n := range names {
			if k == n {
				i = j
			}
		}
		if i < 0 || seen[k] || x.Owner != owner || len(x.Slots) != phases {
			return r, fmt.Errorf("AUTH_VECTOR")
		}
		seen[k] = true
		r.Vectors[i].Slots = append([]int(nil), x.Slots...)
	}
	for _, k := range names {
		if !seen[k] && (k != "operand-ports" || p.Kind != "prime") {
			return r, fmt.Errorf("AUTH_MISSING_VECTOR")
		}
	}
	peaks := [4]int{}
	for i, x := range r.Vectors {
		for _, n := range x.Slots {
			if n < 0 {
				return r, fmt.Errorf("AUTH_NEGATIVE_VECTOR")
			}
			if n > peaks[i] {
				peaks[i] = n
			}
		}
	}
	r.Peak = Units{peaks[0], peaks[1], peaks[2], peaks[3]}
	return r, nil
}
func heldEntry(e AuthorityEntry) bool {
	return e.State == "RESERVED" || e.State == "ACTIVE" || e.State == "STOPPING"
}
func (s *authorityState) held() Units {
	u := Units{}
	for _, e := range s.Entries {
		if heldEntry(e) {
			u = u.add(e.Reservation.Peak)
		}
	}
	return u
}
func (s *authorityState) entry(g string) *AuthorityEntry {
	for i := range s.Entries {
		if s.Entries[i].Reservation.Grant == g {
			return &s.Entries[i]
		}
	}
	return nil
}
func (s *authorityState) execEntry(id string) *AuthorityEntry {
	for i := range s.Entries {
		if s.Entries[i].Reservation.Execution == id {
			return &s.Entries[i]
		}
	}
	return nil
}
func (s *authorityState) fieldSpent(f string) int {
	n := 0
	for _, e := range s.Entries {
		if e.Reservation.Field == f {
			n += e.Reservation.Charge
		}
	}
	return n
}
func (s *authorityState) fieldLast(f string) *AuthorityEntry {
	for i := len(s.Entries) - 1; i >= 0; i-- {
		if s.Entries[i].Reservation.Field == f {
			return &s.Entries[i]
		}
	}
	return nil
}
func grantView(e AuthorityEntry) GrantView {
	r := e.Reservation
	v := GrantView{Grant: r.Grant, Field: r.Field, Epoch: r.Epoch, Execution: r.Execution, Kind: r.Plan.Kind, State: e.State, Peak: r.Peak, Charge: r.Charge, Until: r.Until}
	v.Fence = e.Fence
	if e.State == "RECOVERED" {
		v.Reason = "COOPERATIVE_LOCK_QUIET"
	}
	if c := e.Completion; c != nil {
		v.Launched, v.Reaped = c.Launched, c.Reaped
		v.Resident = c.Resident
		v.Reason = c.Reason
		if c.Prime != nil {
			v.ResultDigest = c.Prime.Digest
		}
		if c.DAG != nil {
			v.ResultDigest = c.DAG.Digest
		}
		if c.Journal != nil {
			v.ResultDigest = c.Journal.Digest
		}
	}
	return v
}
func viewAuthority(s *authorityState) AuthorityView {
	v := AuthorityView{Authority: s.Config.ID, Seq: s.Seq, Head: s.Head, Tick: s.Tick, Capacity: s.Config.Settings.Capacity, Held: s.held(), Budget: s.Config.Settings.Budget, Spent: s.Spent, Fields: []FieldSpend{}, Grants: []GrantView{}}
	for _, f := range s.Config.Settings.Fields {
		v.Fields = append(v.Fields, FieldSpend{f.Field, s.fieldSpent(f.Field), f.Budget})
	}
	for _, e := range s.Entries {
		v.Grants = append(v.Grants, grantView(e))
	}
	return v
}
func validateCompletion(e *AuthorityEntry, c *AuthorityCompletion, now int) error {
	if c == nil || c.Journal != nil || c.Resident != nil {
		return fmt.Errorf("AUTH_COMPLETION")
	}
	r := e.Reservation
	n := 0
	if r.Plan.Kind == "prime" {
		n = len(r.Plan.Prime.Envelope.Body.Jobs)
	} else {
		n = len(r.Plan.DAG.Envelope.Body.Jobs)
	}
	if c.Launched < 0 || c.Launched > n || c.Reaped != c.Launched {
		return fmt.Errorf("AUTH_NOT_QUIET")
	}
	if c.Outcome == "FAILED" {
		if c.Prime != nil || c.DAG != nil || (c.Reason != "EXECUTION_FAILED" && c.Reason != "EXPIRED" && !(c.Reason == "FENCED" && e.State == "STOPPING")) {
			return fmt.Errorf("AUTH_FAILURE_RECORD")
		}
		if c.Reason == "EXPIRED" && now < r.Until {
			return fmt.Errorf("AUTH_PREMATURE_EXPIRY")
		}
		return nil
	}
	if c.Outcome != "SUCCEEDED" || c.Reason != "" || c.Launched != n || now >= r.Until {
		return fmt.Errorf("AUTH_SUCCESS_RECORD")
	}
	if r.Plan.Kind == "prime" && c.Prime != nil && c.DAG == nil {
		return CheckResult(r.Plan.Prime.Request, r.Plan.Prime.Envelope, *c.Prime)
	}
	if r.Plan.Kind == "dag" && c.DAG != nil && c.Prime == nil {
		return CheckDAGResult(r.Plan.DAG.Request, r.Plan.DAG.Envelope, *c.DAG)
	}
	return fmt.Errorf("AUTH_RESULT_KIND")
}

// applyAuthority validates an entire event before mutating state. Replay uses the same reducer.
func applyAuthority(s *authorityState, a AuthorityEvent) error {
	if a.Proposal != nil {
		if s.Config.Protocol != anchoredAuthorityProtocol || a.Kind != "RESERVE" || a.Reserve == nil || a.Attempt != nil || a.Batch != nil || a.Fence != nil {
			return fmt.Errorf("PROPOSAL_EVENT_SCOPE")
		}
		if err := checkProposalProof(s, *a.Proposal, *a.Reserve); err != nil {
			return err
		}
	}
	if a.Kind == "ADOPT_BATCH" || a.Batch != nil {
		return applyAdoptBatch(s, a)
	}
	if isJournalProtocol(s.Config.Protocol) && a.Attempt != nil {
		return applyAttempt(s, a)
	}
	if a.Attempt != nil {
		return fmt.Errorf("AUTH_UNEXPECTED_ATTEMPT")
	}
	if isFencedProtocol(s.Config.Protocol) && (a.Kind == "START" || a.Kind == "FINISH" || a.Kind == "FENCE" || a.Kind == "RECOVER") {
		return applyFenced(s, a)
	}
	if a.Fence != nil {
		return fmt.Errorf("AUTH_UNEXPECTED_FENCE")
	}
	switch a.Kind {
	case "RESERVE":
		if a.Reserve == nil || a.Grant != "" || a.Tick != 0 || a.Completion != nil || len(s.Entries) >= maxAuthorityGrants {
			return fmt.Errorf("AUTH_RESERVE_SHAPE")
		}
		r := a.Reserve
		want, err := authorityReservation(s.Config, s.Seq+1, r.Plan, r.Until)
		if err != nil {
			return err
		}
		if isJournalProtocol(s.Config.Protocol) {
			if err := validateAdopt(s, *r); err != nil {
				return err
			}
			want.Adopt = r.Adopt
		}
		if !sameBytes(want, *r) {
			return fmt.Errorf("AUTH_RESERVATION_MISMATCH")
		}
		if r.Until <= s.Tick || r.Until > 1000000 || s.execEntry(r.Execution) != nil {
			return fmt.Errorf("AUTH_EXECUTION_OR_WINDOW")
		}
		prev := s.fieldLast(r.Field)
		if prev == nil {
			if r.Epoch != 1 {
				return fmt.Errorf("AUTH_EPOCH")
			}
		} else {
			p := prev.Reservation
			if heldEntry(*prev) || prev.State == "SUCCEEDED" || r.Epoch != p.Epoch+1 || r.Semantic != p.Semantic {
				return fmt.Errorf("AUTH_FIELD_CONTINUITY")
			}
		}
		cap := -1
		for _, f := range s.Config.Settings.Fields {
			if f.Field == r.Field {
				cap = f.Budget
				break
			}
		}
		if cap < 0 {
			return fmt.Errorf("AUTH_FIELD_NOT_APPROVED")
		}
		if s.Spent+r.Charge > s.Config.Settings.Budget || s.fieldSpent(r.Field)+r.Charge > cap {
			return fmt.Errorf("AUTH_BUDGET")
		}
		if !s.held().add(r.Peak).fits(s.Config.Settings.Capacity) {
			return fmt.Errorf("AUTH_CAPACITY")
		}
		s.Spent += r.Charge
		v := AuthorityEntry{Reservation: *r, State: "RESERVED", Proposal: a.Proposal}
		if isJournalProtocol(s.Config.Protocol) {
			v.Attempts = initialAttempts(*r)
		}
		s.Entries = append(s.Entries, v)
		return nil
	case "TICK":
		if a.Grant != "" || a.Reserve != nil || a.Completion != nil || a.Tick <= s.Tick || a.Tick > 1000000 {
			return fmt.Errorf("AUTH_TICK")
		}
		s.Tick = a.Tick
		return nil
	case "START", "CANCEL", "FINISH":
		if a.Reserve != nil || a.Tick != 0 || (a.Kind != "FINISH" && a.Completion != nil) {
			return fmt.Errorf("AUTH_EVENT_SHAPE")
		}
		e := s.entry(a.Grant)
		if e == nil {
			return fmt.Errorf("AUTH_GRANT")
		}
		switch a.Kind {
		case "START":
			if e.State != "RESERVED" || s.Tick >= e.Reservation.Until {
				return fmt.Errorf("AUTH_START_STATE")
			}
			e.State = "ACTIVE"
		case "CANCEL":
			if e.State != "RESERVED" {
				return fmt.Errorf("AUTH_CANCEL_STATE")
			}
			e.State = "CANCELLED"
		case "FINISH":
			if e.State != "ACTIVE" {
				return fmt.Errorf("AUTH_FINISH_STATE")
			}
			if err := validateCompletion(e, a.Completion, s.Tick); err != nil {
				return err
			}
			e.State = a.Completion.Outcome
			e.Completion = a.Completion
		}
		return nil
	default:
		return fmt.Errorf("AUTH_EVENT_KIND")
	}
}
func authorityRecord(s *authorityState, a AuthorityEvent) AuthorityRecord {
	b := AuthorityRecordBody{digest(canonical(s.Config)), s.Seq + 1, s.Head, a}
	return AuthorityRecord{b, digest(canonical(b))}
}
func recordName(n int) string { return fmt.Sprintf("txn-%06d.json", n) }
func readAuthorityFile(p string, v any) error {
	st, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("AUTH_NOT_REGULAR")
	}
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return readCanonical(f, v, maxAuthorityWire)
}
func replayAuthority(root string) (*authorityState, error) {
	if incrementalEnabled {
		return replayIncremental(root)
	}
	return replayAuthorityFull(root)
}
func replayAuthorityFull(root string) (*authorityState, error) {
	var c AuthorityConfig
	if err := readAuthorityFile(filepath.Join(root, "config.json"), &c); err != nil {
		return nil, err
	}
	if !goodAuthorityConfig(c) {
		return nil, fmt.Errorf("AUTH_CONFIG_INVALID")
	}
	s := &authorityState{Config: c, Head: digest(canonical(c)), Entries: []AuthorityEntry{}}
	names, err := authorityNames(root, c)
	if err != nil {
		return nil, err
	}
	for i, n := range names {
		if n != recordName(i+1) {
			return nil, fmt.Errorf("AUTH_JOURNAL_GAP")
		}
		var r AuthorityRecord
		if err = readAuthorityFile(filepath.Join(root, n), &r); err != nil {
			return nil, err
		}
		if !sameBytes(r, authorityRecord(s, r.Body.Event)) {
			return nil, fmt.Errorf("AUTH_CHAIN")
		}
		if err = applyAuthority(s, r.Body.Event); err != nil {
			return nil, fmt.Errorf("AUTH_REPLAY %d: %w", i+1, err)
		}
		s.Seq = r.Body.Seq
		s.Head = r.Digest
		if isJournalProtocol(c.Protocol) && s.Seq+journalHeadroom(s) > maxAuthorityRecords {
			return nil, fmt.Errorf("JOURNAL_HEADROOM")
		}
	}
	return s, nil
}

func authorityNames(root string, c AuthorityConfig) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	names := []string{}
	for _, e := range entries {
		n := e.Name()
		if n == "config.json" || n == "AUTHORITY.LOCK" {
			continue
		}
		if isFencedProtocol(c.Protocol) && validFenceName(n, c.ID) && e.Type().IsRegular() {
			continue
		}
		if strings.HasPrefix(n, ".pending-") && e.Type().IsRegular() {
			continue
		}
		if e.Type().IsRegular() && strings.HasPrefix(n, "txn-") && strings.HasSuffix(n, ".json") {
			names = append(names, n)
			continue
		}
		return nil, fmt.Errorf("AUTH_UNKNOWN_ENTRY: %s", n)
	}
	sort.Strings(names)
	if len(names) > maxAuthorityRecords {
		return nil, fmt.Errorf("AUTH_JOURNAL_LIMIT")
	}
	return names, nil
}

// Publication uses a synced temp file, create-only link, then directory fsync.
// Hooks exist only for internal fault-injection tests. A pending temp is not a commit.
func publishAuthority(root string, r AuthorityRecord, hook func(string)) error {
	return publishValue(root, recordName(r.Body.Seq), r, hook)
}
func publishValue(root, name string, value any, hook func(string)) error {
	f, err := os.CreateTemp(root, ".pending-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	b := canonical(value)
	n, err := f.Write(b)
	if err == nil && n != len(b) {
		err = io.ErrShortWrite
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	if hook != nil {
		hook("BEFORE_LINK")
	}
	if err = os.Link(tmp, filepath.Join(root, name)); err != nil {
		return err
	}
	if hook != nil {
		hook("AFTER_LINK")
	}
	if err = syncDir(root); err != nil {
		return err
	}
	if hook != nil {
		hook("AFTER_SYNC")
	}
	return nil
}
func appendAuthority(root string, s *authorityState, a AuthorityEvent, hook func(string)) error {
	if isJournalProtocol(s.Config.Protocol) {
		return appendJournalAuthority(root, s, a, hook)
	}
	if s.Seq >= maxAuthorityRecords {
		return fmt.Errorf("AUTH_JOURNAL_LIMIT")
	}
	// Leave room for every outstanding grant to finish/cancel, plus START where necessary.
	need := 0
	for _, e := range s.Entries {
		switch e.State {
		case "RESERVED":
			need += 2
			if s.Config.Protocol == fencedAuthorityProtocol {
				need++
			}
		case "ACTIVE":
			need++
			if s.Config.Protocol == fencedAuthorityProtocol {
				need++
			}
		case "STOPPING":
			need++
		}
	}
	extra := 2
	if s.Config.Protocol == fencedAuthorityProtocol {
		extra = 3
	}
	if (a.Kind == "RESERVE" && s.Seq+1+need+extra > maxAuthorityRecords) || (a.Kind == "TICK" && s.Seq+1+need > maxAuthorityRecords) {
		return fmt.Errorf("AUTH_JOURNAL_HEADROOM")
	}
	r := authorityRecord(s, a)
	if err := applyAuthority(s, a); err != nil {
		return err
	}
	if err := publishAuthority(root, r, hook); err != nil {
		return err
	}
	s.Seq = r.Body.Seq
	s.Head = r.Digest
	return nil
}
func withAuthority(root string, f func(*authorityState) error) error {
	return withAuthorityMode(root, false, f)
}
func withAuthorityMode(root string, repair bool, f func(*authorityState) error) error {
	unlock, err := lockAuthority(root)
	if err != nil {
		return err
	}
	defer unlock()
	s, err := replayAuthority(root)
	if err != nil {
		return err
	}
	if managedOnly {
		if err = managedScope(root, s.Config); err != nil {
			return err
		}
	}
	if s.Config.Protocol == anchoredAuthorityProtocol {
		unlockAnchor, err := lockBoundAnchor(root, s.Config)
		if err != nil {
			return err
		}
		defer unlockAnchor()
		s, err = checkAnchor(root, s, repair)
		if err != nil {
			return err
		}
	} else if repair {
		return fmt.Errorf("ANCHOR_V4_REQUIRED")
	}
	// A previous caller may have died after link but before directory sync.
	// Make the visible, valid journal durable before returning its state or using it.
	if err = syncDir(root); err != nil {
		return err
	}
	s.verifiedPrefix = nil // do not expose internal byte witnesses to callbacks
	return f(s)
}
func reserveAuthority(root string, p AuthorityPlan, until int, hook func(string)) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		if isJournalProtocol(s.Config.Protocol) {
			return fmt.Errorf("JOURNAL_USE_RESERVE")
		}
		r, err := authorityReservation(s.Config, s.Seq+1, p, until)
		if err != nil {
			return err
		}
		if old := s.execEntry(r.Execution); old != nil {
			if old.Reservation.Until != until || !sameBytes(old.Reservation.Plan, p) {
				return fmt.Errorf("AUTH_EXECUTION_REUSE")
			}
			v = grantView(*old)
			return nil
		}
		if err = appendAuthority(root, s, AuthorityEvent{Kind: "RESERVE", Reserve: &r}, hook); err != nil {
			return err
		}
		v = grantView(*s.entry(r.Grant))
		return nil
	})
	return v, err
}
func startAuthority(root, g string) (Reservation, error) {
	var r Reservation
	err := withAuthority(root, func(s *authorityState) error {
		if err := appendAuthority(root, s, AuthorityEvent{Kind: "START", Grant: g}, nil); err != nil {
			return err
		}
		r = s.entry(g).Reservation
		return nil
	})
	return r, err
}
func cancelAuthority(root, g string) error {
	return withAuthority(root, func(s *authorityState) error {
		if e := s.entry(g); e != nil && e.State == "CANCELLED" {
			return nil
		}
		return appendAuthority(root, s, AuthorityEvent{Kind: "CANCEL", Grant: g}, nil)
	})
}
func tickAuthority(root string, n int) error {
	return withAuthority(root, func(s *authorityState) error {
		return appendAuthority(root, s, AuthorityEvent{Kind: "TICK", Tick: n}, nil)
	})
}
func statusAuthority(root string) (AuthorityView, error) {
	var v AuthorityView
	err := withAuthority(root, func(s *authorityState) error { v = viewAuthority(s); return nil })
	return v, err
}
func finishAuthority(root, g string, c AuthorityCompletion) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if e == nil || e.State != "ACTIVE" {
			return fmt.Errorf("AUTH_FINISH_STATE")
		}
		if s.Tick >= e.Reservation.Until && c.Outcome == "SUCCEEDED" {
			c.Outcome = "FAILED"
			c.Reason = "EXPIRED"
			c.Prime = nil
			c.DAG = nil
		}
		if err := appendAuthority(root, s, AuthorityEvent{Kind: "FINISH", Grant: g, Completion: &c}, nil); err != nil {
			return err
		}
		v = grantView(*s.entry(g))
		return nil
	})
	return v, err
}
func authorityResult(root, g string) (any, error) {
	var v any
	err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if e == nil || e.State != "SUCCEEDED" || e.Completion == nil {
			return fmt.Errorf("AUTH_NO_RESULT")
		}
		if e.Completion.Journal != nil {
			v = *e.Completion.Journal
		} else if e.Completion.Prime != nil {
			v = *e.Completion.Prime
		} else {
			v = *e.Completion.DAG
		}
		return nil
	})
	return v, err
}
