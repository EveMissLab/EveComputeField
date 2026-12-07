package main

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"os/exec"
	"time"
)

const proposalProtocol = "hdscf-proposal/v1"
const proposalTicketProtocol = "hdscf-proposal-ticket/v1"
const proposalReplyProtocol = "hdscf-proposal-reply/v1"
const proposalApprovalProtocol = "hdscf-proposal-approval/v1"
const maxProposalWire = 8192

// This is an explicitly allowed, one-shot *suggestion* policy, not a grant or
// a physical cost bound. No global/durable model quota is implied.
type ProposalPolicy struct {
	Protocol  string `json:"protocol"`
	MaxCalls  int    `json:"max_calls"`
	TimeoutMS int    `json:"timeout_ms"`
}

func validProposalPolicy(p ProposalPolicy) bool {
	return p.Protocol == proposalProtocol && (p.MaxCalls == 0 && p.TimeoutMS == 0 || p.MaxCalls == 1 && p.TimeoutMS >= 1 && p.TimeoutMS <= 2000)
}

type ProposalTicketBody struct {
	Protocol        string   `json:"protocol"`
	BaseDecisionSHA string   `json:"base_decision_sha256"`
	PolicySHA       string   `json:"policy_sha256"`
	Kind            string   `json:"kind"`
	ProblemSize     int      `json:"problem_size"`
	Missing         []string `json:"missing"`
}
type ProposalTicket struct {
	Body   ProposalTicketBody `json:"body"`
	Digest string             `json:"digest"`
}

// A tiny, closed patch language. It has no plan, root, grant, executable,
// physical bound, input seed, identity, budget, deadline, or arbitrary text.
type ProposalPatch struct {
	Output     *string `json:"output"`
	Reuse      *string `json:"reuse"`
	MaxWorkers *int    `json:"max_workers"`
	MaxPhases  *int    `json:"max_phases"`
	MaxItems   *int    `json:"max_items_per_attempt"`
}
type ProposalReply struct {
	Protocol  string        `json:"protocol"`
	TicketSHA string        `json:"ticket_sha256"`
	Patch     ProposalPatch `json:"patch"`
}
type ProposalReportBody struct {
	Protocol  string          `json:"protocol"`
	Status    string          `json:"status"`
	Reason    string          `json:"reason"`
	Base      IntentDecision  `json:"base"`
	PolicySHA string          `json:"policy_sha256"`
	Ticket    *ProposalTicket `json:"ticket"`
	Reply     *ProposalReply  `json:"reply"`
	Candidate *ComputeIntent  `json:"candidate_intent"`
	Decision  *IntentDecision `json:"candidate_decision"`
}
type ProposalReport struct {
	Body   ProposalReportBody `json:"body"`
	Digest string             `json:"digest"`
}
type ProposalApproval struct {
	Protocol    string `json:"protocol"`
	ReportSHA   string `json:"report_sha256"`
	IntentSHA   string `json:"candidate_intent_sha256"`
	DecisionSHA string `json:"candidate_decision_sha256"`
	Approved    bool   `json:"approved"`
}

// Optional durable evidence attached ONLY to RESERVE. Old event bytes remain
// unchanged. Presence does not authenticate the operator or the planner.
type ProposalProof struct {
	Original ComputeIntent    `json:"original_intent"`
	Policy   ProposalPolicy   `json:"policy"`
	Report   ProposalReport   `json:"report"`
	Approval ProposalApproval `json:"approval"`
}

func sealProposal(b ProposalReportBody) ProposalReport {
	return ProposalReport{b, digest(canonical(b))}
}
func proposalField(k string) bool {
	switch k {
	case "output", "reuse", "limits.max_workers", "limits.max_phases", "limits.max_items_per_attempt":
		return true
	}
	return false
}
func proposalSize(i ComputeIntent) int {
	switch i.Kind {
	case "prime":
		return i.Prime.N
	case "matrix":
		return i.Matrix.N
	case "dag":
		return len(i.DAG.Nodes)
	}
	return 0
}
func proposalHash(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s
}
func validTicket(t ProposalTicket) bool {
	b := t.Body
	if t.Digest != digest(canonical(b)) || b.Protocol != proposalTicketProtocol || !proposalHash(b.BaseDecisionSHA) || !proposalHash(b.PolicySHA) || len(b.Missing) < 1 || len(b.Missing) > 5 || b.ProblemSize < 1 || b.ProblemSize > maxN {
		return false
	}
	if b.Kind != "prime" && b.Kind != "matrix" && b.Kind != "dag" {
		return false
	}
	if b.Kind == "matrix" && b.ProblemSize > maxMatrixN || b.Kind == "dag" && b.ProblemSize > 8 {
		return false
	}
	seen := map[string]bool{}
	for _, k := range b.Missing {
		if !proposalField(k) || seen[k] {
			return false
		}
		seen[k] = true
	}
	return true
}
func routeProposal(s *authorityState, i ComputeIntent, p ProposalPolicy) ProposalReport {
	d := compileIntent(s, i)
	b := ProposalReportBody{Protocol: proposalProtocol, Base: d, PolicySHA: digest(canonical(p)), Status: "STOP", Reason: d.Body.Reason}
	if !validProposalPolicy(p) {
		b.Status = "INVALID_POLICY"
		b.Reason = "PROPOSAL_POLICY"
		return sealProposal(b)
	}
	switch d.Body.Status {
	case "READY_W0":
		b.Status = "W0_READY"
		b.Reason = "NO_PLANNER_NEEDED"
	case "NEEDS_CLARIFICATION":
		b.Status = "USER_INPUT_REQUIRED"
		b.Reason = "MISSING_NONDELEGABLE_FIELDS"
		if len(d.Body.Missing) == 0 {
			return sealProposal(b)
		}
		for _, k := range d.Body.Missing {
			if !proposalField(k) {
				return sealProposal(b)
			}
		}
		if i.Limits == nil || i.Limits.MaxWallNS > 0 || i.Limits.MaxCPUNS > 0 {
			b.Status = "BOUND_REQUIRED"
			b.Reason = "NO_ENFORCEABLE_PHYSICAL_BOUND"
			return sealProposal(b)
		}
		if p.MaxCalls == 0 {
			b.Status = "W1_DISABLED"
			b.Reason = "NO_PLANNER_CONSENT"
			return sealProposal(b)
		}
		tb := ProposalTicketBody{proposalTicketProtocol, d.Digest, b.PolicySHA, i.Kind, proposalSize(i), append([]string(nil), d.Body.Missing...)}
		t := ProposalTicket{tb, digest(canonical(tb))}
		if !validTicket(t) {
			b.Status = "STOP"
			b.Reason = "PROPOSAL_TICKET"
			return sealProposal(b)
		}
		b.Status = "W1_ALLOWED"
		b.Reason = "MISSING_CONFIGURATION_PREFERENCES"
		b.Ticket = &t
	case "UNSUPPORTED_CONTRACT":
		b.Status = "CONTRACT_REVIEW_REQUIRED"
	case "UNRESOLVED":
		b.Status = "BOUND_REQUIRED"
	}
	return sealProposal(b)
}
func patchProposal(i ComputeIntent, t ProposalTicket, r ProposalReply) (ComputeIntent, error) {
	if !validTicket(t) || r.Protocol != proposalReplyProtocol || r.TicketSHA != t.Digest || i.Limits == nil {
		return i, fmt.Errorf("PROPOSAL_REPLY_ID")
	}
	// Exact patch coverage: no extra fields and no partial suggestion. Copy limits
	// before writing so neither the approved original nor cached state is mutated.
	m := map[string]bool{}
	for _, k := range t.Body.Missing {
		m[k] = true
	}
	x := r.Patch
	for k, present := range map[string]bool{"output": x.Output != nil, "reuse": x.Reuse != nil, "limits.max_workers": x.MaxWorkers != nil, "limits.max_phases": x.MaxPhases != nil, "limits.max_items_per_attempt": x.MaxItems != nil} {
		if present != m[k] {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
	}
	l := *i.Limits
	i.Limits = &l
	if x.Output != nil {
		if i.Output != "" {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
		i.Output = *x.Output
	}
	if x.Reuse != nil {
		if i.Reuse != "" {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
		i.Reuse = *x.Reuse
	}
	if x.MaxWorkers != nil {
		if l.MaxWorkers != 0 {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
		l.MaxWorkers = *x.MaxWorkers
	}
	if x.MaxPhases != nil {
		if l.MaxPhases != 0 {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
		l.MaxPhases = *x.MaxPhases
	}
	if x.MaxItems != nil {
		if l.MaxItems != 0 {
			return i, fmt.Errorf("PROPOSAL_PATCH_SCOPE")
		}
		l.MaxItems = *x.MaxItems
	}
	if st, _, _ := checkIntent(i); st != "" {
		return i, fmt.Errorf("PROPOSAL_PATCH_INVALID")
	}
	return i, nil
}
func reviewProposal(s *authorityState, i ComputeIntent, p ProposalPolicy, t ProposalTicket, r ProposalReply) ProposalReport {
	b := routeProposal(s, i, p).Body
	if b.Status != "W1_ALLOWED" || b.Ticket == nil || !sameBytes(*b.Ticket, t) {
		b.Status = "PROPOSAL_STALE_OR_INELIGIBLE"
		b.Reason = "PROPOSAL_SNAPSHOT"
		b.Ticket = nil
		return sealProposal(b)
	}
	// A rejected response is not allowed to populate candidate/decision. The
	// response is still retained as bounded diagnostic data, never an instruction.
	if len(canonical(r)) > maxProposalWire {
		b.Status = "PROPOSAL_REJECTED"
		b.Reason = "PROPOSAL_WIRE_LIMIT"
		return sealProposal(b)
	}
	b.Reply = &r
	candidate, err := patchProposal(i, t, r)
	if err != nil {
		b.Status = "PROPOSAL_REJECTED"
		b.Reason = err.Error()
		return sealProposal(b)
	}
	d := compileIntent(s, candidate)
	if d.Body.Status != "READY_W0" || d.Body.Proposed == nil {
		b.Status = "PROPOSAL_REJECTED"
		b.Reason = "CANDIDATE_" + d.Body.Status
		return sealProposal(b)
	}
	b.Status = "REVIEW_REQUIRED"
	b.Reason = "EXPLICIT_OPERATOR_APPROVAL_REQUIRED"
	b.Candidate = &candidate
	b.Decision = &d
	return sealProposal(b)
}
func previewProposal(root string, i ComputeIntent, p ProposalPolicy) (ProposalReport, error) {
	var r ProposalReport
	err := withAuthority(root, func(s *authorityState) error { r = routeProposal(s, i, p); return nil })
	return r, err
}
func reviewProposalAt(root string, i ComputeIntent, p ProposalPolicy, t ProposalTicket, r ProposalReply) (ProposalReport, error) {
	var out ProposalReport
	err := withAuthority(root, func(s *authorityState) error { out = reviewProposal(s, i, p, t, r); return nil })
	return out, err
}

// Production adapter is a fixed local stub, not a model or untrusted binary.
// It receives only a minimized ticket, no root/ledger paths or inherited env.
func stubProposal(t ProposalTicket) (ProposalReply, error) {
	if !validTicket(t) {
		return ProposalReply{}, fmt.Errorf("PROPOSAL_TICKET")
	}
	r := ProposalReply{Protocol: proposalReplyProtocol, TicketSHA: t.Digest}
	for _, k := range t.Body.Missing {
		switch k {
		case "output":
			v := map[string]string{"prime": "full-bitmap", "dag": "ordered-values-and-all-nodes", "matrix": "full-int64-le-matrix"}[t.Body.Kind]
			r.Patch.Output = &v
		case "reuse":
			v := "none"
			r.Patch.Reuse = &v
		case "limits.max_workers":
			v := 1
			r.Patch.MaxWorkers = &v
		case "limits.max_phases":
			v := 11
			r.Patch.MaxPhases = &v
		case "limits.max_items_per_attempt":
			v := t.Body.ProblemSize
			if t.Body.Kind == "dag" {
				v = 1
			}
			r.Patch.MaxItems = &v
		}
	}
	return r, nil
}
func proposalWorkerIO(in io.Reader, out io.Writer) error {
	var t ProposalTicket
	if err := readCanonical(in, &t, maxProposalWire); err != nil {
		return err
	}
	r, err := stubProposal(t)
	if err != nil {
		return err
	}
	_, err = out.Write(canonical(r))
	return err
}

type proposalChildSpec struct {
	Exe  string
	Args []string
}

func productionProposalChild() (proposalChildSpec, error) {
	exe, err := os.Executable()
	return proposalChildSpec{exe, []string{"authority-journal-proposal-stub"}}, err
}
func launchProposal(ctx context.Context, t ProposalTicket, b proposalChildSpec) (ProposalReply, error) {
	var r ProposalReply
	if !validTicket(t) || len(canonical(t)) > maxProposalWire {
		return r, fmt.Errorf("PROPOSAL_TICKET")
	}
	cmd := exec.CommandContext(ctx, b.Exe, b.Args...)
	cmd.Env = []string{"GOMAXPROCS=1", "GORACE=atexit_sleep_ms=0"}
	cmd.Stdin = bytes.NewReader(canonical(t))
	cmd.WaitDelay = 100 * time.Millisecond
	stdout, stderr := limitBuffer{max: maxProposalWire}, limitBuffer{max: 4096}
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return r, fmt.Errorf("PROPOSAL_TIMEOUT_OR_CANCEL")
		}
		return r, fmt.Errorf("PROPOSAL_CHILD_FAILED")
	}
	if ctx.Err() != nil {
		return r, fmt.Errorf("PROPOSAL_TIMEOUT_OR_CANCEL")
	}
	if err := readCanonical(&stdout.b, &r, maxProposalWire); err != nil {
		return r, fmt.Errorf("PROPOSAL_WIRE_REJECTED")
	}
	return r, nil
}

// At most one supervised child per invocation. Never hold authority locks
// during proposal generation; reacquire and recompute afterward. No retries.
func evaluateProposal(ctx context.Context, root string, i ComputeIntent, p ProposalPolicy, b proposalChildSpec) (ProposalReport, error) {
	d, err := previewProposal(root, i, p)
	if err != nil || d.Body.Status != "W1_ALLOWED" {
		return d, err
	}
	c, cancel := context.WithTimeout(ctx, time.Duration(p.TimeoutMS)*time.Millisecond)
	defer cancel()
	r, err := launchProposal(c, *d.Body.Ticket, b)
	if err != nil {
		out := d.Body
		out.Status = "W1_FAILED"
		out.Reason = err.Error()
		return sealProposal(out), nil
	}
	return reviewProposalAt(root, i, p, *d.Body.Ticket, r)
}
func checkProposalProof(s *authorityState, p ProposalProof, r Reservation) error {
	d := p.Report
	if d.Body.Ticket == nil || d.Body.Reply == nil {
		return fmt.Errorf("PROPOSAL_NOT_REVIEWED")
	}
	want := reviewProposal(s, p.Original, p.Policy, *d.Body.Ticket, *d.Body.Reply)
	if !sameBytes(want, d) || want.Body.Status != "REVIEW_REQUIRED" || want.Body.Candidate == nil || want.Body.Decision == nil || want.Body.Decision.Body.Proposed == nil {
		return fmt.Errorf("PROPOSAL_STALE_OR_MISMATCH")
	}
	approval := ProposalApproval{proposalApprovalProtocol, want.Digest, digest(canonical(*want.Body.Candidate)), want.Body.Decision.Digest, true}
	if !sameBytes(approval, p.Approval) || !sameBytes(*want.Body.Decision.Body.Proposed, r) {
		return fmt.Errorf("PROPOSAL_APPROVAL_OR_RESERVATION")
	}
	return nil
}
func reserveProposal(root string, p ProposalProof, hook func(string)) (GrantView, error) {
	var v GrantView
	err := withAuthority(root, func(s *authorityState) error {
		if p.Report.Body.Decision == nil || p.Report.Body.Decision.Body.Proposed == nil {
			return fmt.Errorf("PROPOSAL_NOT_REVIEWED")
		}
		r := p.Report.Body.Decision.Body.Proposed
		if err := checkProposalProof(s, p, *r); err != nil {
			return err
		}
		if err := appendAuthority(root, s, AuthorityEvent{Kind: "RESERVE", Reserve: r, Proposal: &p}, hook); err != nil {
			return err
		}
		v = grantView(*s.entry(r.Grant))
		return nil
	})
	return v, err
}
