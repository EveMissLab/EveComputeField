package main

import (
	"bytes"
	"fmt"
	"math/big"
	"sort"
)

const dagProtocol = "hdscf-local-dag-envelope/v1"
const dagContract = "ordered-pure-integer-dag/v1"
const dagVerifier = "recursive-bigint/v1"
const dagBackend = "go-local-dag-child/v1"
const dagPolicy = "local-fixed-catalog/v1"
const dagValueBytes = 258

// Source node order is part of the approved snapshot, not an execution order.
type DAGNode struct {
	ID    string   `json:"id"`
	Op    string   `json:"op"`
	Value string   `json:"value"`
	Args  []string `json:"args"`
}
type DAGGraph struct {
	ID       string    `json:"id"`
	Revision int       `json:"revision"`
	Input    string    `json:"input"`
	Nodes    []DAGNode `json:"nodes"`
	Outputs  []string  `json:"outputs"`
}
type DAGRequest struct {
	Field       string   `json:"field"`
	Epoch       int      `json:"epoch"`
	Execution   string   `json:"execution"`
	Contract    string   `json:"contract"`
	Graph       DAGGraph `json:"graph"`
	MaxWorkers  int      `json:"max_workers"`
	MaxPhases   int      `json:"max_phases"`
	AllInBudget int      `json:"all_in_budget"`
}
type DAGCatalog struct {
	Revision int    `json:"revision"`
	Owner    string `json:"owner"`
	Workers  int    `json:"worker_slots"`
	IPC      int    `json:"ipc_slots"`
	Ports    int    `json:"operand_ports"`
	Values   int    `json:"logical_value_bytes"`
}
type DAGJob struct {
	Field     string `json:"field"`
	Epoch     int    `json:"epoch"`
	Execution string `json:"execution"`
	Grant     string `json:"grant"`
	Attempt   string `json:"attempt"`
	Node      string `json:"node"`
	Phase     int    `json:"phase"`
	Slot      int    `json:"slot"`
}
type DAGEdge struct {
	From          string `json:"from"`
	To            string `json:"to"`
	Port          int    `json:"port"`
	FromAttempt   string `json:"from_attempt"`
	ToAttempt     string `json:"to_attempt"`
	Phase         int    `json:"phase"`
	MaxValueBytes int    `json:"max_value_bytes"`
}
type DAGCharges struct {
	Planning     int `json:"planning"`
	Execution    int `json:"execution"`
	Transfer     int `json:"transfer"`
	Verification int `json:"verification"`
	Cleanup      int `json:"cleanup"`
	Total        int `json:"total"`
}
type DAGBody struct {
	Protocol string     `json:"protocol"`
	Request  DAGRequest `json:"request"`
	GraphSHA string     `json:"graph_sha256"`
	Catalog  DAGCatalog `json:"catalog"`
	Policy   string     `json:"policy"`
	Verifier string     `json:"verifier"`
	Backend  string     `json:"backend"`
	Workers  int        `json:"workers"`
	Phases   int        `json:"phases"`
	Jobs     []DAGJob   `json:"jobs"`
	Edges    []DAGEdge  `json:"edges"`
	Claims   []Claim    `json:"claims"`
	Charges  DAGCharges `json:"charges"`
}
type DAGEnvelope struct {
	Body   DAGBody `json:"body"`
	Digest string  `json:"digest"`
}

func dagDecimal(s string) (*big.Int, bool) {
	if len(s) == 0 || len(s) > dagValueBytes {
		return nil, false
	}
	n, ok := new(big.Int).SetString(s, 10)
	return n, ok && n.String() == s
}
func dagNodes(g DAGGraph) map[string]DAGNode {
	m := map[string]DAGNode{}
	for _, n := range g.Nodes {
		m[n.ID] = n
	}
	return m
}

// Validate all source nodes, all ports and all outputs, including unreachable nodes.
// Kahn-style whole layers: repeated predecessor ports are NOT deduplicated in Edges.
func dagLayers(q DAGRequest) ([][]string, error) {
	g := q.Graph
	if !identifier.MatchString(q.Field) || !identifier.MatchString(q.Execution) || q.Epoch < 1 || q.Epoch > 1000000 || q.Contract != dagContract || !identifier.MatchString(g.ID) || g.Revision < 1 || g.Revision > 1000000 || !identifier.MatchString(g.Input) || len(g.Nodes) < 1 || len(g.Nodes) > 8 || len(g.Outputs) < 1 || len(g.Outputs) > 8 || q.MaxWorkers < 1 || q.MaxWorkers > 4 || q.MaxPhases < 4 || q.MaxPhases > 11 || q.AllInBudget < 0 || q.AllInBudget > 1000000 {
		return nil, fmt.Errorf("DAG_REQUEST_INVALID")
	}
	m := map[string]DAGNode{}
	for _, n := range g.Nodes {
		if !identifier.MatchString(n.ID) {
			return nil, fmt.Errorf("DAG_NODE_ID")
		}
		if _, ok := m[n.ID]; ok {
			return nil, fmt.Errorf("DAG_DUPLICATE_NODE")
		}
		m[n.ID] = n
		switch n.Op {
		case "const":
			v, ok := dagDecimal(n.Value)
			if !ok || !v.IsInt64() || v.Int64() < -100 || v.Int64() > 100 || n.Args == nil || len(n.Args) != 0 {
				return nil, fmt.Errorf("DAG_CONST")
			}
		case "add", "sub", "mul":
			if n.Value != "" || len(n.Args) != 2 {
				return nil, fmt.Errorf("DAG_ARITY")
			}
		default:
			return nil, fmt.Errorf("DAG_OPERATOR")
		}
	}
	for _, n := range g.Nodes {
		for _, a := range n.Args {
			if _, ok := m[a]; !ok {
				return nil, fmt.Errorf("DAG_UNKNOWN_PORT")
			}
		}
	}
	for _, o := range g.Outputs {
		if _, ok := m[o]; !ok {
			return nil, fmt.Errorf("DAG_UNKNOWN_OUTPUT")
		}
	}
	done := map[string]bool{}
	layers := [][]string{}
	for len(done) < len(m) {
		layer := []string{}
		for id, n := range m {
			if done[id] {
				continue
			}
			ready := true
			for _, a := range n.Args {
				if !done[a] {
					ready = false
				}
			}
			if ready {
				layer = append(layer, id)
			}
		}
		if len(layer) == 0 {
			return nil, fmt.Errorf("DAG_CYCLE")
		}
		sort.Strings(layer)
		layers = append(layers, layer)
		for _, id := range layer {
			done[id] = true
		}
	}
	return layers, nil
}
func dagCatalog() DAGCatalog { return DAGCatalog{1, owner, 4, 4, 8, 8 * dagValueBytes} }
func dagCandidate(q DAGRequest, layers [][]string, workers int) (DAGEnvelope, error) {
	c := dagCatalog()
	m := dagNodes(q.Graph)
	b := DAGBody{Protocol: dagProtocol, Request: q, GraphSHA: digest(canonical(q.Graph)), Catalog: c, Policy: dagPolicy, Verifier: dagVerifier, Backend: dagBackend, Workers: workers, Jobs: []DAGJob{}, Edges: []DAGEdge{}}
	phase := 1
	byID := map[string]DAGJob{}
	grant := fmt.Sprintf("%s:%d:%s:dag-local", q.Field, q.Epoch, q.Execution)
	for _, layer := range layers {
		for start := 0; start < len(layer); start += workers {
			end := start + workers
			if end > len(layer) {
				end = len(layer)
			}
			for i, id := range layer[start:end] {
				j := DAGJob{q.Field, q.Epoch, q.Execution, grant, grant + ":" + id + ":1", id, phase, i}
				b.Jobs = append(b.Jobs, j)
				byID[id] = j
			}
			phase++
		}
	}
	b.Phases = phase + 2 // 0 planning; 1..phase-1 worker waves; phase verify; phase+1 cleanup
	if b.Phases > q.MaxPhases {
		return DAGEnvelope{}, fmt.Errorf("DAG_PHASE_LIMIT")
	}
	work, ipc, ports, payload := make([]int, b.Phases), make([]int, b.Phases), make([]int, b.Phases), make([]int, b.Phases)
	for t := range payload {
		payload[t] = len(b.Jobs) * dagValueBytes
	}
	for _, j := range b.Jobs {
		work[j.Phase]++
		ipc[j.Phase]++
		for p, a := range m[j.Node].Args {
			src := byID[a]
			if src.Phase >= j.Phase {
				return DAGEnvelope{}, fmt.Errorf("DAG_CAUSALITY")
			}
			ports[j.Phase]++
			b.Edges = append(b.Edges, DAGEdge{a, j.Node, p, src.Attempt, j.Attempt, j.Phase, dagValueBytes})
		}
	}
	for t := range work {
		if work[t] > c.Workers || ipc[t] > c.IPC || ports[t] > c.Ports || payload[t] > c.Values {
			return DAGEnvelope{}, fmt.Errorf("DAG_CAPACITY")
		}
	}
	b.Claims = []Claim{{"worker-slots", c.Owner, work}, {"ipc-slots", c.Owner, ipc}, {"operand-ports", c.Owner, ports}, {"logical-value-bytes", c.Owner, payload}}
	b.Charges = DAGCharges{2, 3 * len(b.Jobs), len(b.Edges), 2, 1, 5 + 3*len(b.Jobs) + len(b.Edges)}
	if b.Charges.Total > q.AllInBudget {
		return DAGEnvelope{}, fmt.Errorf("DAG_ALL_IN_BUDGET")
	}
	return DAGEnvelope{b, digest(canonical(b))}, nil
}

// Finite menu only: minimize logical phase count, then total declared units,
// then the chosen worker bound. This is not arbitrary scheduling optimality.
func BuildDAG(q DAGRequest) (DAGEnvelope, error) {
	layers, err := dagLayers(q)
	if err != nil {
		return DAGEnvelope{}, err
	}
	var best DAGEnvelope
	var last error
	for w := 1; w <= q.MaxWorkers; w++ {
		e, err := dagCandidate(q, layers, w)
		if err != nil {
			last = err
			continue
		}
		if best.Digest == "" || e.Body.Phases < best.Body.Phases || e.Body.Phases == best.Body.Phases && e.Body.Charges.Total < best.Body.Charges.Total {
			best = e
		}
	}
	if best.Digest == "" {
		return DAGEnvelope{}, last
	}
	return best, nil
}
func BindDAG(q DAGRequest, e DAGEnvelope) error {
	want, err := BuildDAG(q)
	if err != nil {
		return err
	}
	if e.Digest != digest(canonical(e.Body)) {
		return fmt.Errorf("DAG_DIGEST_MISMATCH")
	}
	if !bytes.Equal(canonical(want), canonical(e)) {
		return fmt.Errorf("DAG_ENVELOPE_MISMATCH")
	}
	return nil
}
func sampleDAG() DAGRequest {
	return DAGRequest{"dag-demo", 1, "dag-exec-1", dagContract, DAGGraph{"example", 1, "snapshot-v1", []DAGNode{
		{"h", "mul", "", []string{"f", "g"}}, {"f", "add", "", []string{"d", "e"}}, {"d", "mul", "", []string{"c", "b"}}, {"c", "sub", "", []string{"a", "b"}}, {"a", "const", "8", []string{}}, {"e", "add", "", []string{"b", "b"}}, {"b", "const", "3", []string{}}, {"g", "sub", "", []string{"a", "a"}},
	}, []string{"f", "c", "h", "f"}}, 4, 11, 41}
}
