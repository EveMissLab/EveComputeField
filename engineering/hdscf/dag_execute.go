package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/big"
	"os"
	"os/exec"
	"sync"
	"time"
)

type DAGPort struct {
	Port       int    `json:"port"`
	Source     DAGJob `json:"source"`
	Value      string `json:"value"`
	ContentSHA string `json:"content_sha256"`
}
type DAGWorkerRequest struct {
	Envelope DAGEnvelope `json:"envelope"`
	Job      DAGJob      `json:"job"`
	Inputs   []DAGPort   `json:"inputs"`
}
type DAGReceipt struct {
	EnvelopeDigest string    `json:"envelope_digest"`
	Job            DAGJob    `json:"job"`
	PID            int       `json:"pid"`
	Inputs         []DAGPort `json:"inputs"`
	Value          string    `json:"value"`
	ContentSHA     string    `json:"content_sha256"`
}
type DAGOutput struct {
	Node       string `json:"node"`
	Value      string `json:"value"`
	ContentSHA string `json:"content_sha256"`
}
type DAGResultBody struct {
	EnvelopeDigest string       `json:"envelope_digest"`
	Field          string       `json:"field"`
	Epoch          int          `json:"epoch"`
	Execution      string       `json:"execution"`
	Verifier       string       `json:"verifier"`
	Evidence       string       `json:"evidence"`
	Receipts       []DAGReceipt `json:"receipts"`
	Outputs        []DAGOutput  `json:"outputs"`
}
type DAGResult struct {
	Body   DAGResultBody `json:"body"`
	Digest string        `json:"digest"`
}

func dagContent(e DAGEnvelope, j DAGJob, v string) string {
	return digest(canonical(struct {
		Envelope string `json:"envelope"`
		Job      DAGJob `json:"job"`
		Value    string `json:"value"`
	}{e.Digest, j, v}))
}
func dagJobs(e DAGEnvelope) map[string]DAGJob {
	m := map[string]DAGJob{}
	for _, j := range e.Body.Jobs {
		m[j.Node] = j
	}
	return m
}

// Independent recursive reference; no receipt, worker schedule, or worker output is its input.
// Caller must validate the graph first. Both kernels use math/big, not independent bigint libraries.
func dagOracle(g DAGGraph) (map[string]string, error) {
	m := dagNodes(g)
	values := map[string]*big.Int{}
	visiting := map[string]bool{}
	var visit func(string) (*big.Int, error)
	visit = func(id string) (*big.Int, error) {
		if v, ok := values[id]; ok {
			return v, nil
		}
		if visiting[id] {
			return nil, fmt.Errorf("ORACLE_CYCLE")
		}
		n, ok := m[id]
		if !ok {
			return nil, fmt.Errorf("ORACLE_NODE")
		}
		visiting[id] = true
		var v *big.Int
		if n.Op == "const" {
			v, ok = dagDecimal(n.Value)
			if !ok {
				return nil, fmt.Errorf("ORACLE_CONST")
			}
		} else {
			if len(n.Args) != 2 {
				return nil, fmt.Errorf("ORACLE_ARITY")
			}
			a, err := visit(n.Args[0])
			if err != nil {
				return nil, err
			}
			b, err := visit(n.Args[1])
			if err != nil {
				return nil, err
			}
			v = new(big.Int)
			switch n.Op {
			case "add":
				v.Add(a, b)
			case "sub":
				v.Add(a, new(big.Int).Neg(b))
			case "mul":
				v.Mul(a, b)
			default:
				return nil, fmt.Errorf("ORACLE_OPERATOR")
			}
		}
		if len(v.String()) > dagValueBytes {
			return nil, fmt.Errorf("ORACLE_LIMIT")
		}
		values[id] = v
		delete(visiting, id)
		return v, nil
	}
	out := map[string]string{}
	for _, n := range g.Nodes {
		v, err := visit(n.ID)
		if err != nil {
			return nil, err
		}
		out[n.ID] = v.String()
	}
	return out, nil
}
func dagPorts(e DAGEnvelope, j DAGJob, values map[string]string) ([]DAGPort, error) {
	m := dagNodes(e.Body.Request.Graph)
	jobs := dagJobs(e)
	n, ok := m[j.Node]
	if !ok {
		return nil, fmt.Errorf("DAG_JOB_NODE")
	}
	out := []DAGPort{}
	for i, a := range n.Args {
		v, ok := values[a]
		src := jobs[a]
		if !ok || src.Node != a || src.Phase >= j.Phase {
			return nil, fmt.Errorf("DAG_DEPENDENCY_NOT_READY")
		}
		out = append(out, DAGPort{i, src, v, dagContent(e, src, v)})
	}
	return out, nil
}
func dagWorker(w DAGWorkerRequest) (DAGReceipt, error) {
	e, j := w.Envelope, w.Job
	if err := BindDAG(e.Body.Request, e); err != nil {
		return DAGReceipt{}, err
	}
	if dagJobs(e)[j.Node] != j {
		return DAGReceipt{}, fmt.Errorf("DAG_WORKER_JOB")
	}
	ref, err := dagOracle(e.Body.Request.Graph)
	if err != nil {
		return DAGReceipt{}, err
	}
	expected, err := dagPorts(e, j, ref)
	if err != nil {
		return DAGReceipt{}, err
	}
	if !bytes.Equal(canonical(expected), canonical(w.Inputs)) {
		return DAGReceipt{}, fmt.Errorf("DAG_WORKER_INPUT")
	}
	n := dagNodes(e.Body.Request.Graph)[j.Node]
	v := n.Value
	if n.Op != "const" {
		a, ok := dagDecimal(w.Inputs[0].Value)
		if !ok {
			return DAGReceipt{}, fmt.Errorf("DAG_VALUE")
		}
		b, ok := dagDecimal(w.Inputs[1].Value)
		if !ok {
			return DAGReceipt{}, fmt.Errorf("DAG_VALUE")
		}
		switch n.Op {
		case "add":
			a.Add(a, b)
		case "sub":
			a.Sub(a, b)
		case "mul":
			a.Mul(a, b)
		}
		v = a.String()
	}
	if len(v) > dagValueBytes {
		return DAGReceipt{}, fmt.Errorf("DAG_VALUE_LIMIT")
	}
	return DAGReceipt{e.Digest, j, os.Getpid(), w.Inputs, v, dagContent(e, j, v)}, nil
}
func dagWorkerIO(in io.Reader, out io.Writer) error {
	var w DAGWorkerRequest
	if err := readCanonical(in, &w, maxWire); err != nil {
		return err
	}
	r, err := dagWorker(w)
	if err != nil {
		return err
	}
	_, err = out.Write(canonical(r))
	return err
}

type dagLaunchFunc func(context.Context, DAGWorkerRequest) (DAGReceipt, int, error)

func dagChild(exe string, args, env []string) dagLaunchFunc {
	return func(ctx context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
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
			return DAGReceipt{}, 0, err
		}
		pid := cmd.Process.Pid
		if err := cmd.Wait(); err != nil {
			return DAGReceipt{}, pid, fmt.Errorf("DAG_CHILD_WAIT: %w", err)
		}
		var r DAGReceipt
		if err := readCanonical(&out.b, &r, maxWire); err != nil {
			return DAGReceipt{}, pid, err
		}
		return r, pid, nil
	}
}
func checkDAGReceipt(e DAGEnvelope, j DAGJob, r DAGReceipt, pid int, inputs []DAGPort, value string) error {
	if pid <= 0 || r.PID != pid || r.Job != j || r.EnvelopeDigest != e.Digest {
		return fmt.Errorf("DAG_RECEIPT_IDENTITY")
	}
	if !bytes.Equal(canonical(r.Inputs), canonical(inputs)) {
		return fmt.Errorf("DAG_RECEIPT_PORTS")
	}
	if r.Value != value || r.ContentSHA != dagContent(e, j, r.Value) {
		return fmt.Errorf("DAG_RECEIPT_VALUE")
	}
	return nil
}
func dagOutputs(e DAGEnvelope, values map[string]string) []DAGOutput {
	out := []DAGOutput{}
	jobs := dagJobs(e)
	for _, id := range e.Body.Request.Graph.Outputs {
		v := values[id]
		out = append(out, DAGOutput{id, v, dagContent(e, jobs[id], v)})
	}
	return out
}
func executeDAG(ctx context.Context, q DAGRequest, e DAGEnvelope, launch dagLaunchFunc) (*DAGResult, error) {
	if err := BindDAG(q, e); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	ref, err := dagOracle(q.Graph)
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	rows := []DAGReceipt{}
	for start := 0; start < len(e.Body.Jobs); {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		end := start + 1
		for end < len(e.Body.Jobs) && e.Body.Jobs[end].Phase == e.Body.Jobs[start].Phase {
			end++
		}
		// Freeze all ordered inputs before launching the wave; no partial wave publication.
		ws := make([]DAGWorkerRequest, end-start)
		for i, j := range e.Body.Jobs[start:end] {
			ports, err := dagPorts(e, j, values)
			if err != nil {
				return nil, err
			}
			ws[i] = DAGWorkerRequest{e, j, ports}
		}
		wave, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		replies := make([]DAGReceipt, len(ws))
		errs := make([]error, len(ws))
		for i, w := range ws {
			wg.Add(1)
			go func(i int, w DAGWorkerRequest) {
				defer wg.Done()
				r, pid, err := launch(wave, w)
				if err == nil {
					err = checkDAGReceipt(e, w.Job, r, pid, w.Inputs, ref[w.Job.Node])
				}
				if err != nil {
					errs[i] = err
					cancel()
					return
				}
				replies[i] = r
			}(i, w)
		}
		wg.Wait()
		cancel()
		for _, err := range errs {
			if err != nil {
				return nil, err
			}
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for _, r := range replies {
			values[r.Job.Node] = r.Value
			rows = append(rows, r)
		}
		start = end
	}
	b := DAGResultBody{e.Digest, q.Field, q.Epoch, q.Execution, dagVerifier, "EXACT_IN_SCOPE", rows, dagOutputs(e, values)}
	r := &DAGResult{b, digest(canonical(b))}
	if err := CheckDAGResult(q, e, *r); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return r, nil
}

// Offline verification proves values, ordered dependencies, and complete coverage,
// NOT historical PID provenance, grant authority, or actual remote execution.
func CheckDAGResult(q DAGRequest, e DAGEnvelope, r DAGResult) error {
	if err := BindDAG(q, e); err != nil {
		return err
	}
	b := r.Body
	if r.Digest != digest(canonical(b)) || b.EnvelopeDigest != e.Digest || b.Field != q.Field || b.Epoch != q.Epoch || b.Execution != q.Execution || b.Verifier != dagVerifier || b.Evidence != "EXACT_IN_SCOPE" {
		return fmt.Errorf("DAG_RESULT_IDENTITY")
	}
	if len(b.Receipts) != len(e.Body.Jobs) {
		return fmt.Errorf("DAG_RESULT_COVERAGE")
	}
	ref, err := dagOracle(q.Graph)
	if err != nil {
		return err
	}
	for i, j := range e.Body.Jobs {
		ports, err := dagPorts(e, j, ref)
		if err != nil {
			return err
		}
		a := b.Receipts[i]
		if err := checkDAGReceipt(e, j, a, a.PID, ports, ref[j.Node]); err != nil {
			return err
		}
	}
	if !bytes.Equal(canonical(b.Outputs), canonical(dagOutputs(e, ref))) {
		return fmt.Errorf("DAG_RESULT_PROJECTION")
	}
	return nil
}
