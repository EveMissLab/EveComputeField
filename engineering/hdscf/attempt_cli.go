package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"time"
)

func journalCLI(args []string) error {
	switch {
	case len(args) == 1 && args[0] == "authority-journal-proposal-stub":
		return proposalWorkerIO(os.Stdin, os.Stdout)
	case len(args) == 5 && (args[0] == "authority-journal-proposal-route" || args[0] == "authority-journal-proposal-evaluate"):
		var i ComputeIntent
		var p ProposalPolicy
		if err := readFile(args[2], &i); err != nil {
			return err
		}
		if err := readFile(args[3], &p); err != nil {
			return err
		}
		var r ProposalReport
		var err error
		if args[0] == "authority-journal-proposal-route" {
			r, err = previewProposal(args[1], i, p)
		} else {
			b, e := productionProposalChild()
			if e != nil {
				return e
			}
			r, err = evaluateProposal(context.Background(), args[1], i, p, b)
		}
		if err != nil {
			return err
		}
		return writeNew(args[4], r)
	case len(args) == 7 && args[0] == "authority-journal-proposal-review":
		var i ComputeIntent
		var p ProposalPolicy
		var t ProposalTicket
		var r ProposalReply
		for j, v := range []any{&i, &p, &t, &r} {
			if err := readFile(args[j+2], v); err != nil {
				return err
			}
		}
		out, err := reviewProposalAt(args[1], i, p, t, r)
		if err != nil {
			return err
		}
		return writeNew(args[6], out)
	case len(args) == 6 && args[0] == "authority-journal-proposal-reserve":
		var p ProposalProof
		for j, v := range []any{&p.Original, &p.Policy, &p.Report, &p.Approval} {
			if err := readFile(args[j+2], v); err != nil {
				return err
			}
		}
		v, err := reserveProposal(args[1], p, nil)
		if err == nil {
			fmt.Println(string(canonical(v)))
		}
		return err

	case len(args) == 4 && args[0] == "authority-journal-intent-preview":
		var i ComputeIntent
		if err := readFile(args[2], &i); err != nil {
			return err
		}
		d, err := previewIntent(args[1], i)
		if err != nil {
			return err
		}
		return writeNew(args[3], d)
	case len(args) == 4 && args[0] == "authority-journal-intent-reserve":
		var i ComputeIntent
		var d IntentDecision
		if err := readFile(args[2], &i); err != nil {
			return err
		}
		if err := readFile(args[3], &d); err != nil {
			return err
		}
		v, err := reserveIntent(args[1], i, d)
		if err == nil {
			fmt.Println(string(canonical(v)))
		}
		return err
	case len(args) == 3 && args[0] == "authority-journal-plan-matrix":
		var q MatrixRequest
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		e, err := BuildMatrix(q)
		if err != nil {
			return err
		}
		return writeNew(args[2], AuthorityPlan{Kind: "matrix", Matrix: &MatrixPlan{q, e}})
	case len(args) == 3 && args[0] == "authority-journal-choose-matrix":
		var q MatrixChoice
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		r, err := ChooseMatrix(q)
		if err != nil {
			return err
		}
		return writeNew(args[2], r)

	case len(args) == 1 && args[0] == "authority-journal-resident-worker":
		if managedOnly {
			return fmt.Errorf("MANAGED_ENTRY_DENIED")
		}
		return residentWorkerIO(os.Stdin, os.Stdout)
	case len(args) == 3 && args[0] == "authority-journal-run-resident":
		if managedOnly {
			return fmt.Errorf("MANAGED_ENTRY_DENIED")
		}
		b, err := productionResidentChild()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, err := runResident(ctx, args[1], args[2], b, nil)
		if v.Grant != "" {
			fmt.Println(string(canonical(v)))
		}
		return err

	case len(args) == 1 && args[0] == "authority-journal-worker":
		return journalWorkerIO(os.Stdin, os.Stdout)
	case len(args) == 3 && args[0] == "authority-init-journal":
		var s AuthoritySettings
		if err := readFile(args[2], &s); err != nil {
			return err
		}
		return initAuthorityProtocol(args[1], s, journalAuthorityProtocol)
	case len(args) == 3 && (args[0] == "authority-journal-plan-prime" || args[0] == "authority-journal-plan-dag"):
		var p AuthorityPlan
		if args[0] == "authority-journal-plan-prime" {
			var q Request
			if err := readFile(args[1], &q); err != nil {
				return err
			}
			e, err := Build(q)
			if err != nil {
				return err
			}
			p = AuthorityPlan{Kind: "prime", Prime: &PrimePlan{q, e}}
		} else {
			var q DAGRequest
			if err := readFile(args[1], &q); err != nil {
				return err
			}
			e, err := BuildDAG(q)
			if err != nil {
				return err
			}
			p = AuthorityPlan{Kind: "dag", DAG: &IntegerDAGPlan{q, e}}
		}
		return writeNew(args[2], p)
	case len(args) == 5 && args[0] == "authority-journal-reserve":
		var p AuthorityPlan
		var ad []AdoptRef
		if err := readFile(args[2], &p); err != nil {
			return err
		}
		if err := readFile(args[3], &ad); err != nil {
			return err
		}
		if ad == nil {
			return fmt.Errorf("JOURNAL_ADOPT_LIST")
		}
		until, err := strconv.Atoi(args[4])
		if err != nil || strconv.Itoa(until) != args[4] {
			return fmt.Errorf("JOURNAL_UNTIL")
		}
		v, err := reserveJournal(args[1], p, until, ad)
		if err == nil {
			fmt.Println(string(canonical(v)))
		}
		return err
	case len(args) == 4 && args[0] == "authority-journal-suggest":
		var p AuthorityPlan
		if err := readFile(args[2], &p); err != nil {
			return err
		}
		ad, err := suggestJournal(args[1], p)
		if err != nil {
			return err
		}
		return writeNew(args[3], ad)
	case len(args) == 3 && args[0] == "authority-journal-run":
		b, err := productionJournalChild()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, err := runJournal(ctx, args[1], args[2], b, nil)
		if v.Grant != "" {
			fmt.Println(string(canonical(v)))
		}
		return err
	case len(args) == 4 && args[0] == "authority-journal-inspect":
		return withAuthority(args[1], func(s *authorityState) error {
			e := s.entry(args[2])
			if !isJournalProtocol(s.Config.Protocol) || e == nil {
				return fmt.Errorf("JOURNAL_GRANT")
			}
			return writeNew(args[3], e)
		})
	case len(args) == 4 && args[0] == "authority-journal-verify":
		var got JournalResult
		if err := readFile(args[3], &got); err != nil {
			return err
		}
		want, err := authorityResult(args[1], args[2])
		if err != nil {
			return err
		}
		if _, ok := want.(JournalResult); !ok || !sameBytes(got, want) {
			return fmt.Errorf("JOURNAL_RESULT_MISMATCH")
		}
		fmt.Println("VERIFIED_JOURNAL_CONTENT")
		return nil
	}
	return fmt.Errorf("usage: authority-init-journal ROOT SETTINGS | authority-journal-plan-prime/dag REQUEST NEW_PLAN | authority-journal-suggest ROOT PLAN NEW_ADOPTIONS | authority-journal-reserve ROOT PLAN ADOPTIONS UNTIL | authority-journal-run ROOT GRANT | authority-journal-inspect ROOT GRANT NEW_FILE | authority-journal-verify ROOT GRANT RESULT")
}
