//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func proposalPolicy() ProposalPolicy { return ProposalPolicy{proposalProtocol, 1, 2000} }
func proposalExample(kind, field, x string) ComputeIntent {
	i := intentExample(kind, field, x)
	i.Output = ""
	i.Reuse = ""
	i.Limits.MaxWorkers = 0
	i.Limits.MaxPhases = 0
	i.Limits.MaxItems = 0
	return i
}
func proposalRouteTest(t *testing.T, r string, i ComputeIntent, p ProposalPolicy) ProposalReport {
	t.Helper()
	v, e := previewProposal(r, i, p)
	if e != nil {
		t.Fatal(e)
	}
	if v.Digest != digest(canonical(v.Body)) {
		t.Fatal("report digest")
	}
	return v
}
func proposalTicketTest(t *testing.T, r string, i ComputeIntent, p ProposalPolicy) ProposalTicket {
	t.Helper()
	v := proposalRouteTest(t, r, i, p)
	if v.Body.Status != "W1_ALLOWED" || v.Body.Ticket == nil {
		t.Fatal(v.Body.Status, v.Body.Reason)
	}
	return *v.Body.Ticket
}
func proposalReviewTest(t *testing.T, r string, i ComputeIntent, p ProposalPolicy) ProposalReport {
	t.Helper()
	ticket := proposalTicketTest(t, r, i, p)
	reply, e := stubProposal(ticket)
	if e != nil {
		t.Fatal(e)
	}
	v, e := reviewProposalAt(r, i, p, ticket, reply)
	if e != nil || v.Body.Status != "REVIEW_REQUIRED" {
		t.Fatal(v.Body.Status, v.Body.Reason, e)
	}
	return v
}
func proofFor(i ComputeIntent, p ProposalPolicy, d ProposalReport) ProposalProof {
	return ProposalProof{i, p, d, ProposalApproval{proposalApprovalProtocol, d.Digest, digest(canonical(*d.Body.Candidate)), d.Body.Decision.Digest, true}}
}
func copyProof(t *testing.T, p ProposalProof) ProposalProof {
	t.Helper()
	var q ProposalProof
	if e := json.Unmarshal(canonical(p), &q); e != nil {
		t.Fatal(e)
	}
	return q
}
func TestProposalRouteNoInvocation(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	p := proposalPolicy()
	for _, tc := range []struct {
		name, want string
		edit       func(*ComputeIntent, *ProposalPolicy)
	}{
		{"complete", "W0_READY", func(i *ComputeIntent, p *ProposalPolicy) {}},
		{"complete-disabled", "W0_READY", func(i *ComputeIntent, p *ProposalPolicy) { p.MaxCalls = 0; p.TimeoutMS = 0 }},
		{"missing-budget", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Output = ""; i.Limits.Budget = nil }},
		{"missing-problem", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Prime = nil }},
		{"missing-identity", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Field = "" }},
		{"missing-epoch", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Epoch = 0 }},
		{"missing-deadline", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Limits.Until = 0 }},
		{"missing-limits", "USER_INPUT_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Limits = nil }},
		{"unknown-contract", "CONTRACT_REVIEW_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Kind = "unknown" }},
		{"physical-wall", "BOUND_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Limits.MaxWallNS = 1 }},
		{"physical-cpu-missing", "BOUND_REQUIRED", func(i *ComputeIntent, p *ProposalPolicy) { i.Output = ""; i.Limits.MaxCPUNS = 1 }},
		{"no-budget", "STOP", func(i *ComputeIntent, p *ProposalPolicy) { i.Limits.Budget = intentInt(0) }},
		{"invalid-range", "STOP", func(i *ComputeIntent, p *ProposalPolicy) { i.Prime.N = -1 }},
		{"disabled", "W1_DISABLED", func(i *ComputeIntent, p *ProposalPolicy) { i.Output = ""; p.MaxCalls = 0; p.TimeoutMS = 0 }},
		{"invalid-call-cap", "INVALID_POLICY", func(i *ComputeIntent, p *ProposalPolicy) { p.MaxCalls = 2 }},
		{"invalid-timeout", "INVALID_POLICY", func(i *ComputeIntent, p *ProposalPolicy) { p.TimeoutMS = 2001 }},
		{"invalid-policy-version", "INVALID_POLICY", func(i *ComputeIntent, p *ProposalPolicy) { p.Protocol = "other" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			i := intentExample("prime", "a", "x")
			q := p
			tc.edit(&i, &q)
			before := canonical(i)
			v, e := evaluateProposal(context.Background(), r, i, q, proposalChildSpec{Exe: "/does-not-exist-hdscf"})
			if e != nil || v.Body.Status != tc.want || v.Body.Ticket != nil || v.Body.Reply != nil || v.Body.Candidate != nil || v.Body.Decision != nil || !bytes.Equal(before, canonical(i)) {
				t.Fatal(v.Body.Status, v.Body.Reason, e)
			}
			if s := mustStatus(t, r); s.Seq != 0 || s.Spent != 0 {
				t.Fatal(s)
			}
		})
	}
	// No v4 authority: no planner regardless of apparent clarification.
	v3 := journalRoot(t, authSettings("a"))
	v, e := evaluateProposal(context.Background(), v3, proposalExample("prime", "a", "x"), p, proposalChildSpec{Exe: "/does-not-exist-hdscf"})
	if e != nil || v.Body.Status != "STOP" || v.Body.Base.Body.Status != "AUTHORITY_BLOCKED" {
		t.Fatal(v, e)
	}
	anchorConsistent(t, r, a, 0)
}

// Real supervised helper; stdout is the protocol only, never Go test text.
func TestProposalWorkerHelper(t *testing.T) {
	pos := -1
	for j, x := range os.Args {
		if x == "--proposal-test" {
			pos = j
			break
		}
	}
	if pos < 0 {
		t.Skip("subprocess entry")
	}
	mode := os.Args[pos+1]
	if os.Getenv("HDSCF_TEST_PRIVATE_ENV") != "" {
		os.Exit(92)
	}
	var ticket ProposalTicket
	if readCanonical(os.Stdin, &ticket, maxProposalWire) != nil {
		os.Exit(93)
	}
	if mode == "exit" {
		os.Exit(17)
	}
	if mode == "timeout" {
		time.Sleep(5 * time.Second)
		os.Exit(94)
	}
	if mode == "overflow" {
		_, _ = os.Stdout.Write(bytes.Repeat([]byte{'a'}, maxProposalWire+1))
		os.Exit(0)
	}
	if mode == "malformed" {
		fmt.Print("{")
		os.Exit(0)
	}
	if mode == "gate" {
		gate := os.Args[pos+2]
		if os.WriteFile(gate+".ready", []byte("ready"), 0600) != nil {
			os.Exit(95)
		}
		for j := 0; j < 1000; j++ {
			if _, e := os.Stat(gate + ".release"); e == nil {
				break
			}
			time.Sleep(time.Millisecond)
		}
	}
	r, e := stubProposal(ticket)
	if e != nil {
		os.Exit(96)
	}
	if mode == "wrong-ticket" {
		r.TicketSHA = strings.Repeat("0", 64)
	}
	if mode == "extra" {
		r.Patch.MaxItems = intentInt(1)
		r.Patch.Output = nil
	}
	b := canonical(r)
	if mode == "unknown" {
		b = append(append([]byte(nil), b[:len(b)-1]...), []byte(`,"grant":"fake"}`)...)
	}
	if mode == "whitespace" {
		b = append(b, '\n')
	}
	_, _ = os.Stdout.Write(b)
	os.Exit(0)
}
func proposalBackend(t *testing.T, mode string, extra ...string) proposalChildSpec {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	return proposalChildSpec{exe, append([]string{"-test.run=^TestProposalWorkerHelper$", "--", "--proposal-test", mode}, extra...)}
}
func TestProposalRealChildAndFailures(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	p := proposalPolicy()
	i := proposalExample("prime", "a", "x")
	t.Setenv("HDSCF_TEST_PRIVATE_ENV", "not-for-child")
	for _, tc := range []struct{ name, want string }{{"valid", "REVIEW_REQUIRED"}, {"exit", "W1_FAILED"}, {"timeout", "W1_FAILED"}, {"overflow", "W1_FAILED"}, {"malformed", "W1_FAILED"}, {"unknown", "W1_FAILED"}, {"whitespace", "W1_FAILED"}, {"wrong-ticket", "PROPOSAL_REJECTED"}, {"extra", "PROPOSAL_REJECTED"}} {
		t.Run(tc.name, func(t *testing.T) {
			q := p
			if tc.name == "timeout" {
				q.TimeoutMS = 50
			}
			before := canonical(i)
			v, e := evaluateProposal(context.Background(), r, i, q, proposalBackend(t, tc.name))
			if e != nil || v.Body.Status != tc.want || !bytes.Equal(before, canonical(i)) {
				t.Fatal(v.Body.Status, v.Body.Reason, e)
			}
			if tc.want != "REVIEW_REQUIRED" && (v.Body.Candidate != nil || v.Body.Decision != nil) {
				t.Fatal("candidate escaped")
			}
			anchorConsistent(t, r, a, 0)
		})
	}
}
func TestProposalTicketAndPatchNegatives(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := intentExample("prime", "a", "x")
	i.Output = ""
	p := proposalPolicy()
	ticket := proposalTicketTest(t, r, i, p)
	reply, _ := stubProposal(ticket)
	for _, tc := range []struct {
		name   string
		change func(*ProposalTicket, *ProposalReply)
	}{
		{"ticket-hash", func(t *ProposalTicket, r *ProposalReply) { t.Digest = strings.Repeat("0", 64) }},
		{"ticket-base", func(t *ProposalTicket, r *ProposalReply) {
			t.Body.BaseDecisionSHA = strings.Repeat("0", 64)
			t.Digest = digest(canonical(t.Body))
			r.TicketSHA = t.Digest
		}},
		{"ticket-policy", func(t *ProposalTicket, r *ProposalReply) {
			t.Body.PolicySHA = strings.Repeat("0", 64)
			t.Digest = digest(canonical(t.Body))
			r.TicketSHA = t.Digest
		}},
		{"ticket-size", func(t *ProposalTicket, r *ProposalReply) {
			t.Body.ProblemSize++
			t.Digest = digest(canonical(t.Body))
			r.TicketSHA = t.Digest
		}},
		{"ticket-missing", func(t *ProposalTicket, r *ProposalReply) {
			t.Body.Missing = []string{"reuse"}
			t.Digest = digest(canonical(t.Body))
			r.TicketSHA = t.Digest
		}},
		{"reply-version", func(t *ProposalTicket, r *ProposalReply) { r.Protocol = "bad" }},
		{"reply-id", func(t *ProposalTicket, r *ProposalReply) { r.TicketSHA = strings.Repeat("1", 64) }},
		{"extra-reuse", func(t *ProposalTicket, r *ProposalReply) { v := "none"; r.Patch.Reuse = &v }},
		{"extra-worker", func(t *ProposalTicket, r *ProposalReply) { r.Patch.MaxWorkers = intentInt(1) }},
		{"extra-phase", func(t *ProposalTicket, r *ProposalReply) { r.Patch.MaxPhases = intentInt(4) }},
		{"extra-items", func(t *ProposalTicket, r *ProposalReply) { r.Patch.MaxItems = intentInt(1000) }},
		{"missing", func(t *ProposalTicket, r *ProposalReply) { r.Patch.Output = nil }},
		{"wrong-output", func(t *ProposalTicket, r *ProposalReply) { v := "summary-only"; r.Patch.Output = &v }},
		{"oversized", func(t *ProposalTicket, r *ProposalReply) {
			v := strings.Repeat("x", maxProposalWire)
			r.Patch.Output = &v
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, rr := ticket, reply
			tc.change(&tt, &rr)
			v, e := reviewProposalAt(r, i, p, tt, rr)
			if e != nil || v.Body.Status == "REVIEW_REQUIRED" || v.Body.Candidate != nil || v.Body.Decision != nil {
				t.Fatal(v, e)
			}
			anchorConsistent(t, r, a, 0)
		})
	}
	// Even a legal patch cannot overcome a denied authoritative budget.
	i.Limits.Budget = intentInt(0)
	tt := proposalTicketTest(t, r, i, p)
	rr, _ := stubProposal(tt)
	v, e := reviewProposalAt(r, i, p, tt, rr)
	if e != nil || v.Body.Status != "PROPOSAL_REJECTED" || v.Body.Reason != "CANDIDATE_NO_FEASIBLE_PLAN" {
		t.Fatal(v, e)
	}
	// Canonical input rejects arbitrary code / grants / duplicate or unknown keys.
	for _, field := range []string{`"budget":100`, `"grant":"x"`, `"root":"/tmp"`, `"command":"echo hi"`, `"protocol":"hdscf-proposal-reply/v1"`} {
		t.Run(field, func(t *testing.T) {
			b := canonical(reply)
			b = append(append(append([]byte(nil), b[:len(b)-1]...), ','), []byte(field+"}")...)
			var q ProposalReply
			if readCanonical(bytes.NewReader(b), &q, maxProposalWire) == nil {
				t.Fatal("wire accepted")
			}
		})
	}
}
func TestProposalStaleDuringChild(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := proposalExample("prime", "a", "x")
	p := proposalPolicy()
	gate := filepath.Join(t.TempDir(), "gate")
	type response struct {
		v ProposalReport
		e error
	}
	ch := make(chan response, 1)
	go func() {
		v, e := evaluateProposal(context.Background(), r, i, p, proposalBackend(t, "gate", gate))
		ch <- response{v, e}
	}()
	deadline := time.Now().Add(time.Second)
	for {
		if _, e := os.Stat(gate + ".ready"); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not start")
		}
		time.Sleep(time.Millisecond)
	}
	// If planner held authority lock this operation would block until timeout.
	if e := tickAuthority(r, 1); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(gate+".release", []byte("go"), 0600); e != nil {
		t.Fatal(e)
	}
	x := <-ch
	if x.e != nil || x.v.Body.Status != "PROPOSAL_STALE_OR_INELIGIBLE" || x.v.Body.Candidate != nil {
		t.Fatal(x.v.Body.Status, x.e)
	}
	anchorConsistent(t, r, a, 1)
	if s := mustStatus(t, r); s.Spent != 0 {
		t.Fatal(s)
	}
}
func TestProposalProofAndThreeContracts(t *testing.T) {
	r, a := anchorRoot(t, authSettings("dag", "matrix", "prime"))
	p := proposalPolicy()
	seq := 0
	spent := 0
	for _, kind := range []string{"prime", "dag", "matrix"} {
		t.Run(kind, func(t *testing.T) {
			i := proposalExample(kind, kind, kind+"-x")
			before := canonical(i)
			d, e := evaluateProposal(context.Background(), r, i, p, proposalBackend(t, "valid"))
			if e != nil || d.Body.Status != "REVIEW_REQUIRED" || d.Body.Candidate == nil || !bytes.Equal(before, canonical(i)) {
				t.Fatal(d.Body.Status, e)
			}
			proof := proofFor(i, p, d)
			want := d.Body.Decision.Body.Proposed
			// No preview side-effect; approval is separately submitted.
			if s := mustStatus(t, r); s.Seq != seq || s.Spent != spent {
				t.Fatal(s)
			}
			g, e := reserveProposal(r, proof, nil)
			if e != nil || g.State != "RESERVED" || g.Grant != want.Grant {
				t.Fatal(g, e)
			}
			seq++
			spent += g.Charge
			entry := journalEntry(t, r, g.Grant)
			if entry.Proposal == nil || !sameBytes(*entry.Proposal, proof) {
				t.Fatal("proof lost")
			}
			if _, e = reserveProposal(r, proof, nil); e == nil {
				t.Fatal("double reserve")
			}
			backend := journalBackend(t)
			if kind == "matrix" {
				backend = matrixAuthBackend(t)
			}
			v, e := runJournalTest(t, r, g.Grant, backend, nil)
			if e != nil || v.State != "SUCCEEDED" || v.Launched != v.Reaped || v.Launched < 1 {
				t.Fatal(v, e)
			}
			seq += 2 + 3*v.Launched
			anchorConsistent(t, r, a, seq)
			if s := mustStatus(t, r); s.Spent != spent || s.Held != (Units{}) {
				t.Fatal(s)
			}
			// Full replay, independent of cache, must reconstruct original approval.
			full, e := replayAuthorityFull(r)
			if e != nil || full.entry(g.Grant).Proposal == nil || !sameBytes(*full.entry(g.Grant).Proposal, proof) {
				t.Fatal("replay proof", e)
			}
		})
	}
}
func TestProposalProofNegatives(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := proposalExample("prime", "a", "x")
	p := proposalPolicy()
	d := proposalReviewTest(t, r, i, p)
	proof := proofFor(i, p, d)
	for _, tc := range []struct {
		name   string
		change func(*ProposalProof)
	}{
		{"approval-false", func(p *ProposalProof) { p.Approval.Approved = false }},
		{"approval-report", func(p *ProposalProof) { p.Approval.ReportSHA = "wrong" }},
		{"approval-intent", func(p *ProposalProof) { p.Approval.IntentSHA = "wrong" }},
		{"approval-decision", func(p *ProposalProof) { p.Approval.DecisionSHA = "wrong" }},
		{"approval-protocol", func(p *ProposalProof) { p.Approval.Protocol = "wrong" }},
		{"original-budget", func(p *ProposalProof) { p.Original.Limits.Budget = intentInt(999) }},
		{"original-range", func(p *ProposalProof) { p.Original.Prime.N++ }},
		{"original-deadline", func(p *ProposalProof) { p.Original.Limits.Until++ }},
		{"policy", func(p *ProposalProof) { p.Policy.TimeoutMS-- }},
		{"candidate-budget", func(p *ProposalProof) { p.Report.Body.Candidate.Limits.Budget = intentInt(999) }},
		{"candidate-source", func(p *ProposalProof) { p.Report.Body.Candidate.Prime.N++ }},
		{"candidate-decision", func(p *ProposalProof) { p.Report.Body.Decision.Body.Proposed.Charge-- }},
		{"candidate-claim", func(p *ProposalProof) { p.Report.Body.Decision.Body.Proposed.Peak.Workers++ }},
		{"fake-status", func(p *ProposalProof) { p.Report.Body.Status = "READY_W0" }},
		{"missing-reply", func(p *ProposalProof) { p.Report.Body.Reply = nil }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := copyProof(t, proof)
			tc.change(&q)
			if q.Report.Body.Decision != nil {
				q.Report.Body.Decision.Digest = digest(canonical(q.Report.Body.Decision.Body))
			}
			q.Report.Digest = digest(canonical(q.Report.Body))
			if tc.name != "approval-false" && tc.name != "approval-report" && tc.name != "approval-intent" && tc.name != "approval-decision" && tc.name != "approval-protocol" {
				q.Approval.ReportSHA = q.Report.Digest
				q.Approval.IntentSHA = digest(canonical(*q.Report.Body.Candidate))
				q.Approval.DecisionSHA = q.Report.Body.Decision.Digest
			}
			if _, e := reserveProposal(r, q, nil); e == nil {
				t.Fatal("tamper accepted")
			}
			anchorConsistent(t, r, a, 0)
		})
	}
	if e := withAuthority(r, func(s *authorityState) error {
		q := copyProof(t, proof)
		if applyAuthority(s, AuthorityEvent{Kind: "TICK", Tick: 1, Proposal: &q}) == nil {
			return fmt.Errorf("proposal on other event")
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
	// Exact same approval competed by twelve goroutines, one write.
	var wg sync.WaitGroup
	ch := make(chan bool, 12)
	for j := 0; j < 12; j++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, e := reserveProposal(r, proof, nil); ch <- e == nil }()
	}
	wg.Wait()
	close(ch)
	n := 0
	for v := range ch {
		if v {
			n++
		}
	}
	if n != 1 {
		t.Fatal(n)
	}
	anchorConsistent(t, r, a, 1)
	if s := mustStatus(t, r); s.Spent != proof.Report.Body.Decision.Body.Proposed.Charge {
		t.Fatal(s)
	}
	// Rehashed *both* copies: malformed approval must fail the reducer, not just
	// the mirror or digest check. A fully removed optional proof remains a known
	// trusted-storage boundary, tested separately below.
	path := filepath.Join(r, recordName(1))
	var rec AuthorityRecord
	if e := readAuthorityFile(path, &rec); e != nil {
		t.Fatal(e)
	}
	rec.Body.Event.Proposal.Approval.Approved = false
	rec.Digest = digest(canonical(rec.Body))
	for _, dir := range []string{r, a} {
		if e := os.WriteFile(filepath.Join(dir, recordName(1)), canonical(rec), 0600); e != nil {
			t.Fatal(e)
		}
	}
	var c AuthorityConfig
	if e := readAuthorityFile(filepath.Join(r, "config.json"), &c); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(a, commitName(1)), canonical(anchorCommit(c, rec)), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := statusAuthority(r); e == nil || !strings.Contains(e.Error(), "PROPOSAL") {
		t.Fatal(e)
	}
}
func TestProposalCrashHelper(t *testing.T) {
	stage := os.Getenv("HDSCF_PROPOSAL_CRASH")
	if stage == "" {
		t.Skip("subprocess entry")
	}
	root := os.Getenv("HDSCF_PROPOSAL_ROOT")
	var p ProposalProof
	if readFile(os.Getenv("HDSCF_PROPOSAL_PROOF"), &p) != nil {
		os.Exit(98)
	}
	_, e := reserveProposal(root, p, func(x string) {
		if x == stage {
			os.Exit(59)
		}
	})
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(99)
	}
	os.Exit(97)
}
func TestProposalNineCrashWindows(t *testing.T) {
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	for _, phase := range []string{"PREPARE", "LEDGER", "COMMIT"} {
		for _, point := range []string{"BEFORE_LINK", "AFTER_LINK", "AFTER_SYNC"} {
			stage := phase + "-" + point
			t.Run(stage, func(t *testing.T) {
				r, a := anchorRoot(t, authSettings("a"))
				i := proposalExample("prime", "a", "x")
				p := proposalPolicy()
				proof := proofFor(i, p, proposalReviewTest(t, r, i, p))
				pp := filepath.Join(t.TempDir(), "proof.json")
				if e := writeNew(pp, proof); e != nil {
					t.Fatal(e)
				}
				cmd := exec.Command(exe, "-test.run=^TestProposalCrashHelper$")
				cmd.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=0", "HDSCF_PROPOSAL_CRASH="+stage, "HDSCF_PROPOSAL_ROOT="+r, "HDSCF_PROPOSAL_PROOF="+pp)
				out, e := cmd.CombinedOutput()
				ee, ok := e.(*exec.ExitError)
				if !ok || ee.ExitCode() != 59 {
					t.Fatal(e, string(out))
				}
				if stage == "PREPARE-BEFORE_LINK" {
					anchorConsistent(t, r, a, 0)
					if _, e = reserveProposal(r, proof, nil); e != nil {
						t.Fatal(e)
					}
				} else {
					if stage != "COMMIT-AFTER_LINK" && stage != "COMMIT-AFTER_SYNC" {
						if _, e = statusAuthority(r); e == nil || !strings.Contains(e.Error(), "ANCHOR_PENDING") {
							t.Fatal(e)
						}
					}
					if e = reconcileAnchor(r); e != nil {
						t.Fatal(e)
					}
				}
				anchorConsistent(t, r, a, 1)
				s := mustStatus(t, r)
				if s.Spent != proof.Report.Body.Decision.Body.Proposed.Charge || len(s.Grants) != 1 || s.Grants[0].State != "RESERVED" {
					t.Fatal(s)
				}
				entry := journalEntry(t, r, s.Grants[0].Grant)
				if entry.Proposal == nil || !sameBytes(*entry.Proposal, proof) {
					t.Fatal("proof lost")
				}
				if _, e = reserveProposal(r, proof, nil); e == nil {
					t.Fatal("repeated approval")
				}
			})
		}
	}
}
func TestProposalOptionalProofBoundary(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := proposalExample("prime", "a", "x")
	p := proposalPolicy()
	proof := proofFor(i, p, proposalReviewTest(t, r, i, p))
	if _, e := reserveProposal(r, proof, nil); e != nil {
		t.Fatal(e)
	}
	// A trusted administrator can use the old direct RESERVE path. Consequently
	// even a complete paired rewrite can remove an optional proof. Documented
	// negative control; not claimed to be an authenticated mandatory gate.
	var rec AuthorityRecord
	if e := readAuthorityFile(filepath.Join(r, recordName(1)), &rec); e != nil {
		t.Fatal(e)
	}
	rec.Body.Event.Proposal = nil
	rec.Digest = digest(canonical(rec.Body))
	for _, dir := range []string{r, a} {
		if e := os.WriteFile(filepath.Join(dir, recordName(1)), canonical(rec), 0600); e != nil {
			t.Fatal(e)
		}
	}
	var c AuthorityConfig
	if e := readAuthorityFile(filepath.Join(r, "config.json"), &c); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(filepath.Join(a, commitName(1)), canonical(anchorCommit(c, rec)), 0600); e != nil {
		t.Fatal(e)
	}
	s, e := statusAuthority(r)
	if e != nil || s.Seq != 1 || s.Spent != proof.Report.Body.Decision.Body.Proposed.Charge {
		t.Fatal(s, e)
	}
	if journalEntry(t, r, s.Grants[0].Grant).Proposal != nil {
		t.Fatal("unexpected proof")
	}
}
func TestProposalWorkerIO(t *testing.T) {
	r, _ := anchorRoot(t, authSettings("a"))
	ticket := proposalTicketTest(t, r, proposalExample("prime", "a", "x"), proposalPolicy())
	var out bytes.Buffer
	if e := proposalWorkerIO(bytes.NewReader(canonical(ticket)), &out); e != nil {
		t.Fatal(e)
	}
	var v ProposalReply
	if e := readCanonical(&out, &v, maxProposalWire); e != nil {
		t.Fatal(e)
	}
	for _, b := range [][]byte{nil, []byte("{}"), bytes.Repeat([]byte{'x'}, maxProposalWire+1), append(canonical(ticket), '\n')} {
		if proposalWorkerIO(bytes.NewReader(b), io.Discard) == nil {
			t.Fatal("bad ticket wire")
		}
	}
}

func TestProposalAdoptAfterFailure(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	i := intentExample("prime", "a", "first")
	i.Reuse = "none"
	g := intentReserveTest(t, r, i, intentReadyTest(t, r, i))
	v, e := runJournalTest(t, r, g.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL=1"), nil)
	if e == nil || v.State != "FAILED" {
		t.Fatal(v, e)
	}
	i.Epoch = 2
	i.Execution = "second"
	i.Reuse = ""
	i.Limits.MaxItems = 1000
	p := proposalPolicy()
	ticket := proposalTicketTest(t, r, i, p)
	reply, _ := stubProposal(ticket)
	without, e := reviewProposalAt(r, i, p, ticket, reply)
	if e != nil || without.Body.Status != "REVIEW_REQUIRED" || len(without.Body.Decision.Body.Proposed.Adopt) != 0 || len(initialAttempts(*without.Body.Decision.Body.Proposed)) != 4 {
		t.Fatal(without.Body.Status, e)
	}
	// An external candidate may propose a different *missing* preference. The
	// operator's approved reuse choice is independently recompiled from history.
	yes := "previous-fresh"
	reply.Patch.Reuse = &yes
	with, e := reviewProposalAt(r, i, p, ticket, reply)
	if e != nil || with.Body.Status != "REVIEW_REQUIRED" || len(with.Body.Decision.Body.Proposed.Adopt) != 1 || len(initialAttempts(*with.Body.Decision.Body.Proposed)) != 4 {
		t.Fatal(with.Body.Status, e)
	}
	proof := proofFor(i, p, with)
	g, e = reserveProposal(r, proof, nil)
	if e != nil {
		t.Fatal(e)
	}
	v, e = runJournalTest(t, r, g.Grant, journalBackend(t), nil)
	if e != nil || v.State != "SUCCEEDED" || v.Launched != 3 || v.Reaped != 3 {
		t.Fatal(v, e)
	}
	verifyJournalResult(t, r, g.Grant, "prime", 1, 3)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
	if !sameBytes(*journalEntry(t, r, g.Grant).Proposal, proof) {
		t.Fatal("adopt proof")
	}
}
