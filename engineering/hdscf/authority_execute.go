package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"sync/atomic"
	"time"
)

// Only the controlled direct child executable is supported. No descendant
// process/GPU/DMA/network quiescence is inferred from these counters.
type authorityChildSpec struct {
	Exe                                  string
	PrimeArgs, PrimeEnv, DAGArgs, DAGEnv []string
}
type childAccounting struct{ launched, reaped atomic.Int32 }

func trackedChild[W, R any](ctx context.Context, w W, exe string, args, env []string, a *childAccounting) (R, int, error) {
	var r R
	cmd := exec.CommandContext(ctx, exe, args...)
	if env != nil {
		cmd.Env = env
	}
	cmd.Stdin = bytes.NewReader(canonical(w))
	out := limitBuffer{max: maxWire}
	stderr := limitBuffer{max: 8192}
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	cmd.WaitDelay = 2 * time.Second
	if err := cmd.Start(); err != nil {
		return r, 0, err
	}
	a.launched.Add(1)
	pid := cmd.Process.Pid
	err := cmd.Wait()
	if cmd.ProcessState != nil {
		a.reaped.Add(1)
	}
	if err != nil {
		return r, pid, fmt.Errorf("AUTH_CHILD_WAIT: %w", err)
	}
	if cmd.ProcessState == nil {
		return r, pid, fmt.Errorf("AUTH_CHILD_UNCERTAIN")
	}
	if err = readCanonical(&out.b, &r, maxWire); err != nil {
		return r, pid, err
	}
	return r, pid, nil
}

// START must be durably published BEFORE any launch. A coordinator crash after
// START leaves the grant ACTIVE indefinitely; no CLI can assert quiet/release.
func runAuthority(ctx context.Context, root, g string, b authorityChildSpec) (GrantView, error) {
	if err := ctx.Err(); err != nil {
		return GrantView{}, err
	}
	r, err := startAuthority(root, g)
	if err != nil {
		return GrantView{}, err
	}
	a := &childAccounting{}
	c := AuthorityCompletion{Outcome: "SUCCEEDED"}
	switch r.Plan.Kind {
	case "prime":
		p := r.Plan.Prime
		c.Prime, err = execute(ctx, p.Request, p.Envelope, func(c context.Context, w WorkerRequest) (Reply, int, error) {
			return trackedChild[WorkerRequest, Reply](c, w, b.Exe, b.PrimeArgs, b.PrimeEnv, a)
		})
	case "dag":
		p := r.Plan.DAG
		c.DAG, err = executeDAG(ctx, p.Request, p.Envelope, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
			return trackedChild[DAGWorkerRequest, DAGReceipt](c, w, b.Exe, b.DAGArgs, b.DAGEnv, a)
		})
	}
	c.Launched, c.Reaped = int(a.launched.Load()), int(a.reaped.Load())
	if c.Launched != c.Reaped {
		return GrantView{}, fmt.Errorf("AUTH_QUARANTINE_UNREAPED")
	}
	if err != nil {
		c.Outcome = "FAILED"
		c.Reason = "EXECUTION_FAILED"
		c.Prime = nil
		c.DAG = nil
	}
	v, fe := finishAuthority(root, g, c)
	if fe != nil {
		return GrantView{}, fmt.Errorf("AUTH_FINISH_UNCERTAIN: %w", fe)
	}
	if err != nil {
		return v, err
	}
	if v.State != "SUCCEEDED" {
		return v, fmt.Errorf("AUTH_DELIVERY_EXPIRED")
	}
	return v, nil
}
func productionAuthorityChild() (authorityChildSpec, error) {
	exe, err := os.Executable()
	return authorityChildSpec{Exe: exe, PrimeArgs: []string{"worker"}, DAGArgs: []string{"dag-worker"}}, err
}
