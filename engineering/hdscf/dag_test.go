package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func mustDAG(t *testing.T, q DAGRequest) DAGEnvelope {
	t.Helper()
	e, err := BuildDAG(q)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func stubDAG(_ context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
	r, err := dagWorker(w)
	return r, r.PID, err
}
func TestDAGWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_DAG_TEST_CHILD") != "1" {
		t.Skip("DAG subprocess entry")
	}
	var w DAGWorkerRequest
	if err := readCanonical(os.Stdin, &w, maxWire); err != nil {
		os.Exit(18)
	}
	r, err := dagWorker(w)
	if err != nil {
		os.Exit(19)
	}
	if w.Job.Node == os.Getenv("HDSCF_DAG_TEST_FAIL") {
		os.Exit(17)
	}
	_, _ = os.Stdout.Write(canonical(r))
	os.Exit(0)
}
func realDAG(t *testing.T, fail string) dagLaunchFunc {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return dagChild(exe, []string{"-test.run=^TestDAGWorkerHelper$"}, append(os.Environ(), "HDSCF_DAG_TEST_CHILD=1", "HDSCF_DAG_TEST_FAIL="+fail, "GORACE=atexit_sleep_ms=0"))
}
func TestDAGRealExecution(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	if e.Body.Workers != 3 || e.Body.Phases != 8 || len(e.Body.Edges) != 12 || e.Body.Charges.Total != 41 {
		t.Fatal("plan")
	}
	if e.Body.Jobs[0].Node != "a" || q.Graph.Nodes[0].ID != "h" {
		t.Fatal("topological lowering")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	launch := realDAG(t, "")
	var n, live, peak atomic.Int32
	r, err := executeDAG(ctx, q, e, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
		n.Add(1)
		v := live.Add(1)
		for {
			old := peak.Load()
			if old >= v || peak.CompareAndSwap(old, v) {
				break
			}
		}
		defer live.Add(-1)
		return launch(c, w)
	})
	if err != nil {
		t.Fatal(err)
	}
	if n.Load() != 8 || live.Load() != 0 || peak.Load() > 3 {
		t.Fatal("worker bounds")
	}
	out := []string{}
	for _, a := range r.Body.Outputs {
		out = append(out, a.Value)
	}
	if strings.Join(out, ",") != "21,5,0,21" {
		t.Fatal(out)
	}
	if err = CheckDAGResult(q, e, *r); err != nil {
		t.Fatal(err)
	}
	t.Logf("DAG actual_children=%d peak_supervised=%d outputs=%s workers=%d phases=%d ports=%d budget=%d", n.Load(), peak.Load(), strings.Join(out, ","), e.Body.Workers, e.Body.Phases, len(e.Body.Edges), e.Body.Charges.Total)
}
func TestDAGRealFailure(t *testing.T) {
	q := sampleDAG()
	q.MaxWorkers = 1
	e := mustDAG(t, q)
	launch := realDAG(t, "b")
	var n atomic.Int32
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := executeDAG(ctx, q, e, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) { n.Add(1); return launch(c, w) })
	if err == nil || r != nil || !strings.Contains(err.Error(), "exit status 17") || n.Load() != 2 {
		t.Fatalf("result=%v err=%v launches=%d", r != nil, err, n.Load())
	}
	t.Log("DAG actual_exit=17 launches=2 no result; no dependent wave")
}
func TestDAGConfigSelection(t *testing.T) {
	for w, want := range map[int]int{1: 11, 2: 9, 3: 8, 4: 8} {
		q := sampleDAG()
		q.MaxWorkers = w
		e := mustDAG(t, q)
		if e.Body.Phases != want || e.Body.Workers != min(w, 3) {
			t.Fatal(w, e.Body.Phases, e.Body.Workers)
		}
	}
	q := sampleDAG()
	q.AllInBudget = 40
	if _, err := BuildDAG(q); err == nil || err.Error() != "DAG_ALL_IN_BUDGET" {
		t.Fatal(err)
	}
	q = sampleDAG()
	q.MaxPhases = 7
	if _, err := BuildDAG(q); err == nil {
		t.Fatal("phase limit")
	}
	q = sampleDAG()
	q.MaxPhases = 8
	q.MaxWorkers = 2
	if _, err := BuildDAG(q); err == nil {
		t.Fatal("worker limit")
	}
}
func TestDAGInvalidGraphs(t *testing.T) {
	cases := []struct {
		name string
		f    func(*DAGRequest)
	}{
		{"cycle", func(q *DAGRequest) { q.Graph.Nodes[0].Args[0] = "h" }}, {"unknown-input", func(q *DAGRequest) { q.Graph.Nodes[0].Args[0] = "missing" }}, {"unknown-output", func(q *DAGRequest) { q.Graph.Outputs[0] = "missing" }}, {"duplicate-node", func(q *DAGRequest) { q.Graph.Nodes[0] = q.Graph.Nodes[1] }}, {"operation", func(q *DAGRequest) { q.Graph.Nodes[0].Op = "exec" }}, {"arity", func(q *DAGRequest) { q.Graph.Nodes[0].Args = q.Graph.Nodes[0].Args[:1] }}, {"constant-leading-zero", func(q *DAGRequest) { q.Graph.Nodes[4].Value = "08" }}, {"constant-negative-zero", func(q *DAGRequest) { q.Graph.Nodes[4].Value = "-0" }}, {"constant-bound", func(q *DAGRequest) { q.Graph.Nodes[4].Value = "101" }}, {"constant-nil-args", func(q *DAGRequest) { q.Graph.Nodes[4].Args = nil }}, {"constant-with-input", func(q *DAGRequest) { q.Graph.Nodes[4].Args = []string{"b"} }}, {"operator-value", func(q *DAGRequest) { q.Graph.Nodes[0].Value = "0" }}, {"empty-output", func(q *DAGRequest) { q.Graph.Outputs = []string{} }}, {"too-many-nodes", func(q *DAGRequest) { q.Graph.Nodes = append(q.Graph.Nodes, DAGNode{"z", "const", "0", []string{}}) }}, {"bad-epoch", func(q *DAGRequest) { q.Epoch = 0 }}, {"unsupported-contract", func(q *DAGRequest) { q.Contract = "other" }}, {"worker-bound", func(q *DAGRequest) { q.MaxWorkers = 5 }}, {"graph-revision", func(q *DAGRequest) { q.Graph.Revision = 0 }}, {"missing-input-version", func(q *DAGRequest) { q.Graph.Input = "" }}, {"invalid-id", func(q *DAGRequest) { q.Execution = "../x" }},
	}
	for _, x := range cases {
		t.Run(x.name, func(t *testing.T) {
			q := sampleDAG()
			x.f(&q)
			if _, err := BuildDAG(q); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
func TestDAGEnvelopeMutations(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	cases := []struct {
		name string
		f    func(*DAGBody)
	}{
		{"protocol", func(b *DAGBody) { b.Protocol = "other" }}, {"field", func(b *DAGBody) { b.Request.Field = "other" }}, {"epoch", func(b *DAGBody) { b.Request.Epoch++ }}, {"execution", func(b *DAGBody) { b.Request.Execution = "other" }}, {"input", func(b *DAGBody) { b.Request.Graph.Input = "changed" }}, {"revision", func(b *DAGBody) { b.Request.Graph.Revision++ }}, {"constant", func(b *DAGBody) { b.Request.Graph.Nodes[4].Value = "9" }}, {"graph-sha", func(b *DAGBody) { b.GraphSHA = "bad" }}, {"output-order", func(b *DAGBody) {
			b.Request.Graph.Outputs[0], b.Request.Graph.Outputs[1] = b.Request.Graph.Outputs[1], b.Request.Graph.Outputs[0]
		}}, {"graph-order", func(b *DAGBody) {
			b.Request.Graph.Nodes[0], b.Request.Graph.Nodes[1] = b.Request.Graph.Nodes[1], b.Request.Graph.Nodes[0]
		}}, {"catalog", func(b *DAGBody) { b.Catalog.Revision++ }}, {"capacity", func(b *DAGBody) { b.Catalog.Ports++ }}, {"policy", func(b *DAGBody) { b.Policy = "other" }}, {"backend", func(b *DAGBody) { b.Backend = "other" }}, {"verifier", func(b *DAGBody) { b.Verifier = "other" }}, {"workers", func(b *DAGBody) { b.Workers++ }}, {"phase-count", func(b *DAGBody) { b.Phases++ }}, {"job-missing", func(b *DAGBody) { b.Jobs = b.Jobs[:7] }}, {"job-duplicate", func(b *DAGBody) { b.Jobs[1] = b.Jobs[0] }}, {"job-epoch", func(b *DAGBody) { b.Jobs[0].Epoch++ }}, {"job-grant", func(b *DAGBody) { b.Jobs[0].Grant = "other" }}, {"job-attempt", func(b *DAGBody) { b.Jobs[0].Attempt = "other" }}, {"job-slot", func(b *DAGBody) { b.Jobs[0].Slot++ }}, {"job-causality", func(b *DAGBody) { b.Jobs[2].Phase = 1 }}, {"edge-missing", func(b *DAGBody) { b.Edges = b.Edges[1:] }}, {"edge-duplicate", func(b *DAGBody) { b.Edges[1] = b.Edges[0] }}, {"port-order", func(b *DAGBody) { b.Edges[0].Port = 1 }}, {"edge-attempt", func(b *DAGBody) { b.Edges[0].FromAttempt = "old" }}, {"edge-payload", func(b *DAGBody) { b.Edges[0].MaxValueBytes-- }}, {"claim-missing", func(b *DAGBody) { b.Claims = b.Claims[:3] }}, {"claim-owner", func(b *DAGBody) { b.Claims[0].Owner = "other" }}, {"claim-vector-shift", func(b *DAGBody) {
			b.Claims[2].Slots[0], b.Claims[2].Slots[2] = b.Claims[2].Slots[2], b.Claims[2].Slots[0]
		}}, {"claim-payload", func(b *DAGBody) { b.Claims[3].Slots[0]-- }}, {"undercharge", func(b *DAGBody) { b.Charges.Total -= b.Charges.Transfer; b.Charges.Transfer = 0 }}, {"planning-omitted", func(b *DAGBody) { b.Charges.Total -= b.Charges.Planning; b.Charges.Planning = 0 }}, {"cleanup-omitted", func(b *DAGBody) { b.Charges.Total -= b.Charges.Cleanup; b.Charges.Cleanup = 0 }},
	}
	for _, x := range cases {
		t.Run(x.name, func(t *testing.T) {
			v := copyJSON(e)
			x.f(&v.Body)
			v.Digest = digest(canonical(v.Body))
			calls := 0
			r, err := executeDAG(context.Background(), q, v, func(context.Context, DAGWorkerRequest) (DAGReceipt, int, error) {
				calls++
				return DAGReceipt{}, 0, fmt.Errorf("unexpected launch")
			})
			if err == nil || r != nil || calls != 0 {
				t.Fatal("accepted")
			}
		})
	}
	t.Logf("DAG rehashed envelope mutations rejected before launch=%d", len(cases))
}
func TestDAGWorkerInputMutations(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	j := dagJobs(e)["c"]
	v, err := dagOracle(q.Graph)
	if err != nil {
		t.Fatal(err)
	}
	p, err := dagPorts(e, j, v)
	if err != nil {
		t.Fatal(err)
	}
	w := DAGWorkerRequest{e, j, p}
	if r, err := dagWorker(w); err != nil || r.Value != "5" {
		t.Fatal(err)
	}
	for _, x := range []struct {
		name string
		f    func(*DAGWorkerRequest)
	}{{"old-job", func(w *DAGWorkerRequest) { w.Job.Epoch++ }}, {"old-source", func(w *DAGWorkerRequest) {
		w.Inputs[0].Source.Attempt = "old"
		w.Inputs[0].ContentSHA = dagContent(e, w.Inputs[0].Source, w.Inputs[0].Value)
	}}, {"rehashed-value", func(w *DAGWorkerRequest) {
		w.Inputs[0].Value = "9"
		w.Inputs[0].ContentSHA = dagContent(e, w.Inputs[0].Source, "9")
	}}, {"swapped", func(w *DAGWorkerRequest) { w.Inputs[0], w.Inputs[1] = w.Inputs[1], w.Inputs[0] }}, {"missing", func(w *DAGWorkerRequest) { w.Inputs = w.Inputs[:1] }}, {"duplicate-port", func(w *DAGWorkerRequest) { w.Inputs[1] = w.Inputs[0] }}, {"wrong-port-index", func(w *DAGWorkerRequest) { w.Inputs[0].Port = 1 }}} {
		t.Run(x.name, func(t *testing.T) {
			b := copyJSON(w)
			x.f(&b)
			if _, err := dagWorker(b); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
func TestDAGResultMutations(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	r, err := executeDAG(context.Background(), q, e, stubDAG)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		name string
		f    func(*DAGResultBody)
	}{{"epoch", func(b *DAGResultBody) { b.Epoch++ }}, {"envelope", func(b *DAGResultBody) { b.EnvelopeDigest = "old" }}, {"evidence", func(b *DAGResultBody) { b.Evidence = "AUDITED" }}, {"missing-node", func(b *DAGResultBody) { b.Receipts = b.Receipts[:7] }}, {"duplicate-node", func(b *DAGResultBody) { b.Receipts[1] = b.Receipts[0] }}, {"old-job", func(b *DAGResultBody) { b.Receipts[1].Job.Epoch++ }}, {"wrong-value-rehashed", func(b *DAGResultBody) {
		a := &b.Receipts[2]
		a.Value = "-5"
		a.ContentSHA = dagContent(e, a.Job, a.Value)
	}}, {"missing-repeated-port", func(b *DAGResultBody) { b.Receipts[3].Inputs = b.Receipts[3].Inputs[:1] }}, {"rehashed-input", func(b *DAGResultBody) {
		p := &b.Receipts[2].Inputs[0]
		p.Value = "9"
		p.ContentSHA = dagContent(e, p.Source, p.Value)
	}}, {"wrong-output-order", func(b *DAGResultBody) { b.Outputs[0], b.Outputs[1] = b.Outputs[1], b.Outputs[0] }}, {"missing-repeated-output", func(b *DAGResultBody) { b.Outputs = b.Outputs[:3] }}, {"wrong-output-value", func(b *DAGResultBody) { b.Outputs[0].Value = "20" }}} {
		t.Run(x.name, func(t *testing.T) {
			v := copyJSON(*r)
			x.f(&v.Body)
			v.Digest = digest(canonical(v.Body))
			if CheckDAGResult(q, e, v) == nil {
				t.Fatal("accepted")
			}
		})
	}
	// A historical PID is not authenticated by recomputing a hash. Explicit negative control.
	v := copyJSON(*r)
	v.Body.Receipts[0].PID++
	v.Digest = digest(canonical(v.Body))
	if CheckDAGResult(q, e, v) != nil {
		t.Fatal("offline PID is not authority")
	}
	t.Log("DAG offline PID provenance NOT established")
}
func TestDAGLiveReplyFailure(t *testing.T) {
	q := sampleDAG()
	q.MaxWorkers = 1
	e := mustDAG(t, q)
	for _, kind := range []string{"pid", "value", "port"} {
		t.Run(kind, func(t *testing.T) {
			calls := 0
			r, err := executeDAG(context.Background(), q, e, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
				calls++
				r, pid, err := stubDAG(c, w)
				if w.Job.Node == "c" {
					switch kind {
					case "pid":
						r.PID++
					case "value":
						r.Value = "9"
						r.ContentSHA = dagContent(e, r.Job, r.Value)
					case "port":
						r.Inputs = r.Inputs[:1]
					}
				}
				return r, pid, err
			})
			if err == nil || r != nil || calls != 3 {
				t.Fatal("accepted", calls)
			}
		})
	}
}
func TestDAGCancelled(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	n := 0
	r, err := executeDAG(ctx, q, e, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) { n++; return stubDAG(c, w) })
	if err == nil || r != nil || n != 0 {
		t.Fatal("cancel")
	}
}
func TestDAGExtreme(t *testing.T) {
	q := sampleDAG()
	q.Graph.Nodes = []DAGNode{{"n0", "const", "100", []string{}}}
	for i := 1; i < 8; i++ {
		prev := fmt.Sprintf("n%d", i-1)
		q.Graph.Nodes = append(q.Graph.Nodes, DAGNode{fmt.Sprintf("n%d", i), "mul", "", []string{prev, prev}})
	}
	q.Graph.Outputs = []string{"n7"}
	q.AllInBudget = 43
	e := mustDAG(t, q)
	if e.Body.Workers != 1 || e.Body.Phases != 11 || len(e.Body.Edges) != 14 {
		t.Fatal("chain")
	}
	r, err := executeDAG(context.Background(), q, e, stubDAG)
	if err != nil || r.Body.Outputs[0].Value != "1"+strings.Repeat("0", 256) {
		t.Fatal("257-digit result", err)
	}
	t.Log("DAG 257-digit repeated-square exact result")
}
func TestDAGFiniteMenu(t *testing.T) {
	// 52 topologically labeled 3-node graphs: root const; second const or one of 3 ops;
	// third const or one of 3 ops x 2 x 2 ordered predecessors. Two source orders and 4 worker limits.
	// Independent scalar int64 oracle is sufficient for these small values.
	count := 0
	ops := []string{"add", "sub", "mul"}
	for b := 0; b < 4; b++ {
		for c := 0; c < 13; c++ {
			nodes := []DAGNode{{"a", "const", "-3", []string{}}, {"b", "const", "2", []string{}}, {"c", "const", "-1", []string{}}}
			if b > 0 {
				nodes[1] = DAGNode{"b", ops[b-1], "", []string{"a", "a"}}
			}
			if c > 0 {
				k := c - 1
				nodes[2] = DAGNode{"c", ops[k/4], "", []string{[]string{"a", "b"}[(k%4)/2], []string{"a", "b"}[k%2]}}
			}
			vals := map[string]int64{}
			levels := map[string]int{}
			sizes := map[int]int{}
			for _, n := range nodes {
				if n.Op == "const" {
					v, _ := dagDecimal(n.Value)
					vals[n.ID] = v.Int64()
					levels[n.ID] = 0
				} else {
					a, b := vals[n.Args[0]], vals[n.Args[1]]
					switch n.Op {
					case "add":
						vals[n.ID] = a + b
					case "sub":
						vals[n.ID] = a - b
					case "mul":
						vals[n.ID] = a * b
					}
					levels[n.ID] = 1 + max(levels[n.Args[0]], levels[n.Args[1]])
				}
				sizes[levels[n.ID]]++
			}
			for order := 0; order < 2; order++ {
				for w := 1; w <= 4; w++ {
					q := sampleDAG()
					q.Graph.Nodes = append([]DAGNode(nil), nodes...)
					if order == 1 {
						q.Graph.Nodes[0], q.Graph.Nodes[2] = q.Graph.Nodes[2], q.Graph.Nodes[0]
					}
					q.Graph.Outputs = []string{"c", "b", "c"}
					q.MaxWorkers = w
					e := mustDAG(t, q)
					wantPhases, wantWorkers := 100, 0
					for k := 1; k <= w; k++ {
						p := 3
						for _, size := range sizes {
							p += (size + k - 1) / k
						}
						if p < wantPhases {
							wantPhases = p
							wantWorkers = k
						}
					}
					if e.Body.Phases != wantPhases || e.Body.Workers != wantWorkers {
						t.Fatal("menu")
					}
					r, err := executeDAG(context.Background(), q, e, stubDAG)
					if err != nil {
						t.Fatal(err)
					}
					for i, o := range r.Body.Outputs {
						if o.Value != fmt.Sprint(vals[q.Graph.Outputs[i]]) {
							t.Fatal("oracle")
						}
					}
					count++
				}
			}
		}
	}
	t.Logf("DAG finite graph/order/worker cases=%d", count)
}
func TestDAGCanonicalWire(t *testing.T) {
	q := sampleDAG()
	e := mustDAG(t, q)
	b := canonical(e)
	var got DAGEnvelope
	if err := readCanonical(bytes.NewReader(b), &got, maxWire); err != nil {
		t.Fatal(err)
	}
	if err := BindDAG(q, got); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{string(b) + "\n", strings.Replace(string(b), `"epoch":1`, `"epoch":1,"epoch":1`, 1), strings.Replace(string(b), `"epoch":1`, `"epoch":1,"unknown":0`, 1)} {
		if readCanonical(strings.NewReader(v), &got, maxWire) == nil {
			t.Fatal("noncanonical")
		}
	}
}
