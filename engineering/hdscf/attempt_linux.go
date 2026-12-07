//go:build linux

package main

import (
	"context"
	"fmt"
	"io"
	"os"
)

func journalWork(root string, e *AuthorityEntry, i int) (FencedWork, error) {
	w := FencedWork{Root: root, Grant: e.Reservation.Grant, Fence: *e.Fence}
	r := e.Reservation
	if i < 0 || i >= len(e.Attempts) {
		return w, fmt.Errorf("JOURNAL_INDEX")
	}
	if r.Plan.Kind == "prime" {
		p := r.Plan.Prime
		w.Prime = &WorkerRequest{p.Envelope, p.Envelope.Body.Jobs[i]}
	} else if r.Plan.Kind == "matrix" {
		p := r.Plan.Matrix
		w.Matrix = &MatrixWork{p.Envelope, p.Envelope.Body.Jobs[i]}
	} else {
		p := r.Plan.DAG
		j := p.Envelope.Body.Jobs[i]
		ports, err := dagPorts(p.Envelope, j, journalValues(e))
		if err != nil {
			return w, err
		}
		w.DAG = &DAGWorkerRequest{p.Envelope, j, ports}
	}
	return w, nil
}
func journalClaim(w FencedWork, f *os.File, hook func(string)) error {
	return journalClaimFor(w, f, hook, journalAuthorityProtocol)
}
func journalClaimFor(w FencedWork, f *os.File, hook func(string), proto string) error {
	return withAuthority(w.Root, func(s *authorityState) error {
		e, err := permitLocked(s, w.Root, w.Grant, w.Fence, f, proto)
		if err != nil {
			return err
		}
		i := firstPending(e)
		if i >= len(e.Attempts) || e.Attempts[i].State != "INTENT" {
			return fmt.Errorf("JOURNAL_NO_INTENT")
		}
		want, err := journalWork(w.Root, e, i)
		if err != nil {
			return err
		}
		if !sameBytes(want, w) {
			return fmt.Errorf("JOURNAL_WORK_SCOPE")
		}
		return appendAuthority(w.Root, s, AuthorityEvent{Kind: "CLAIM", Grant: w.Grant, Fence: e.Fence, Attempt: &AttemptEvent{Index: i, ID: e.Attempts[i].ID, PID: os.Getpid()}}, hook)
	})
}
func journalWorker(w FencedWork, f *os.File, hook func(string)) (FencedReply, error) {
	return journalWorkerFor(w, f, hook, journalAuthorityProtocol)
}
func journalWorkerFor(w FencedWork, f *os.File, hook func(string), proto string) (FencedReply, error) {
	out := FencedReply{Grant: w.Grant, Fence: w.Fence}
	if err := journalClaimFor(w, f, hook, proto); err != nil {
		return out, err
	}
	if w.Prime != nil {
		r, err := worker(*w.Prime)
		if err != nil {
			return out, err
		}
		out.Prime = &r
	} else if w.Matrix != nil {
		r, err := matrixAuthorityWorker(*w.Matrix)
		if err != nil {
			return out, err
		}
		out.Matrix = &r
	} else {
		r, err := dagWorker(*w.DAG)
		if err != nil {
			return out, err
		}
		out.DAG = &r
	}
	return out, nil
}
func journalWorkerIO(in io.Reader, out io.Writer) error {
	f := os.NewFile(3, "journal-fence")
	if f == nil {
		return fmt.Errorf("JOURNAL_FD")
	}
	inheritedFence = f
	var w FencedWork
	if err := readCanonical(in, &w, maxWire); err != nil {
		return err
	}
	v, err := journalWorker(w, f, nil)
	if err != nil {
		return err
	}
	_, err = out.Write(canonical(v))
	return err
}
func journalEvent(ss *fenceSession, kind string, x AttemptEvent, hook func(string)) error {
	return withAuthority(ss.root, func(s *authorityState) error {
		e, err := permitLocked(s, ss.root, ss.reservation.Grant, ss.fence, ss.file, journalAuthorityProtocol)
		if err != nil {
			return err
		}
		return appendAuthority(ss.root, s, AuthorityEvent{Kind: kind, Grant: e.Reservation.Grant, Fence: e.Fence, Attempt: &x}, hook)
	})
}

// Serialize jobs in the already approved topological plan. The v3 reservation
// retains the full v1/v2 peak vector and charge; it does not claim speedup or refunds.
func runJournal(ctx context.Context, root, g string, b authorityChildSpec, hook func(string)) (GrantView, error) {
	return runJournalMode(ctx, root, g, b, hook, false)
}
func runJournalMode(ctx context.Context, root, g string, b authorityChildSpec, hook func(string), resident bool) (GrantView, error) {
	if err := ctx.Err(); err != nil {
		return GrantView{}, err
	}
	proto := journalAuthorityProtocol
	if resident {
		proto = anchoredAuthorityProtocol
	}
	ss, err := startFencedFor(root, g, proto, nil)
	if err != nil {
		return GrantView{}, err
	}
	defer ss.file.Close()
	stage := func(name string) func(string) {
		if hook == nil {
			return nil
		}
		return func(p string) { hook(name + "-" + p) }
	}
	a := &childAccounting{}
	c := AuthorityCompletion{Outcome: "SUCCEEDED"}
	var session *residentProcess
	if resident {
		session = &residentProcess{ctx: ctx, ss: ss, backend: b, accounting: a}
		c.Resident = &ResidentEvidence{}
	}

	if hook != nil {
		hook("AFTER_START")
	}
	rows := initialAttempts(ss.reservation)
	for i := 0; i < len(rows); i++ {
		row := rows[i]
		if err = ctx.Err(); err != nil {
			break
		}
		if ad := adoptionFor(ss.reservation, i); ad != nil {
			if batchEnabled {
				xs := []AttemptEvent{}
				for j := i; j < len(rows); j++ {
					src := adoptionFor(ss.reservation, j)
					if src == nil {
						break
					}
					xs = append(xs, AttemptEvent{Index: j, ID: rows[j].ID, Source: src})
				}
				if len(xs) > 1 {
					used, e := journalAdoptBatch(ss, xs, stage("ADOPT_BATCH"))
					if e != nil {
						err = e
						break
					}
					if used {
						if hook != nil {
							hook(fmt.Sprintf("AFTER_ADOPT_BATCH_%d_%d", i, i+len(xs)-1))
						}
						i += len(xs) - 1
						continue
					}
				}
			}
			err = journalEvent(ss, "ADOPT", AttemptEvent{Index: i, ID: row.ID, Source: ad}, stage("ADOPT"))
			if err != nil {
				break
			}
			if hook != nil {
				hook(fmt.Sprintf("AFTER_ADOPT_%d", i))
			}
			continue
		}
		err = journalEvent(ss, "INTENT", AttemptEvent{Index: i, ID: row.ID}, stage("INTENT"))
		if err != nil {
			break
		}
		if hook != nil {
			hook(fmt.Sprintf("AFTER_INTENT_%d", i))
		}
		var w FencedWork
		err = withAuthority(root, func(s *authorityState) error {
			e, err := permitLocked(s, root, g, ss.fence, ss.file, journalAuthorityProtocol)
			if err != nil {
				return err
			}
			w, err = journalWork(root, e, i)
			return err
		})
		if err != nil {
			break
		}
		var v FencedReply
		var pid int
		var le error
		if resident {
			v, pid, le = session.exchange(w)
			if hook != nil {
				hook(fmt.Sprintf("AFTER_REPLY_%d", i))
			}
		} else {
			v, pid, le = launchFencedFor(ctx, ss, w, b, a, journalAuthorityProtocol)
			if hook != nil {
				hook(fmt.Sprintf("AFTER_WAIT_%d", i))
			}
		}
		if le == nil {
			// Bind reply to actual OS child PID; reducer also compares to durable CLAIM.
			le = journalEvent(ss, "VERIFIED", AttemptEvent{Index: i, ID: row.ID, PID: pid, Prime: v.Prime, DAG: v.DAG, Matrix: v.Matrix}, stage("VERIFIED"))
		}
		if le != nil {
			// Do not invent a failed-attempt record if Wait is uncertain or the authority has fenced it.
			if resident {
				_ = session.close(true)
			}
			if a.launched.Load() == a.reaped.Load() {
				_ = journalEvent(ss, "ATTEMPT_FAILED", AttemptEvent{Index: i, ID: row.ID, PID: pid, Reason: "SUPERVISED_FAILURE"}, nil)
			}
			err = le
			break
		}
		if hook != nil {
			hook(fmt.Sprintf("AFTER_VERIFIED_%d", i))
		}
	}
	if resident {
		e := session.close(err != nil)
		if err == nil {
			err = e
		}
		c.Resident.PID, c.Resident.Exchanges = session.pid, session.exchanges
	}
	c.Launched, c.Reaped = int(a.launched.Load()), int(a.reaped.Load())
	if c.Launched != c.Reaped {
		return GrantView{}, fmt.Errorf("JOURNAL_UNREAPED")
	}
	if err == nil {
		err = ctx.Err()
	}
	if err == nil {
		err = withAuthority(root, func(s *authorityState) error {
			e, err := permitLocked(s, root, g, ss.fence, ss.file, journalAuthorityProtocol)
			if err != nil {
				return err
			}
			c.Journal, err = makeJournalResult(e)
			return err
		})
	}
	if err != nil {
		c.Outcome = "FAILED"
		c.Reason = "EXECUTION_FAILED"
		c.Journal = nil
	}
	v, fe := finishFenced(ss, c, stage("FINISH"))
	if fe != nil {
		return GrantView{}, fe
	}
	if err != nil {
		return v, err
	}
	if v.State != "SUCCEEDED" {
		return v, fmt.Errorf("JOURNAL_NOT_DELIVERED")
	}
	return v, nil
}
func productionJournalChild() (authorityChildSpec, error) {
	exe, err := os.Executable()
	return authorityChildSpec{Exe: exe, PrimeArgs: []string{"authority-journal-worker"}, DAGArgs: []string{"authority-journal-worker"}}, err
}
