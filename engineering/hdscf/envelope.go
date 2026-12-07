// Package main is an isolated, local-only engineering reference for HDSCF.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"regexp"
)

const (
	protocol = "hdscf-local-envelope/v1"
	contract = "prime-bitmap-exact/v1"
	verifier = "euler-sieve/v1"
	backend  = "go-local-child/v1"
	policy   = "local-only/v1"
	owner    = "local-supervisor"
	maxN     = 1000000
	maxWire  = 2*maxN + 65536
)

var identifier = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

type Request struct {
	Field       string `json:"field"`
	Epoch       int    `json:"epoch"`
	Execution   string `json:"execution"`
	Contract    string `json:"contract"`
	N           int    `json:"n"`
	Shards      int    `json:"shards"`
	Workers     int    `json:"workers"`
	MaxPhases   int    `json:"max_phases"`
	AllInBudget int    `json:"all_in_budget"`
}
type Catalog struct {
	Revision     int    `json:"revision"`
	Owner        string `json:"owner"`
	WorkerSlots  int    `json:"worker_slots"`
	IPCSlots     int    `json:"ipc_slots"`
	PayloadBytes int    `json:"payload_bytes"`
}
type Job struct {
	Field     string `json:"field"`
	Epoch     int    `json:"epoch"`
	Execution string `json:"execution"`
	Grant     string `json:"grant"`
	Attempt   string `json:"attempt"`
	Shard     int    `json:"shard"`
	Lo        int    `json:"lo"`
	Hi        int    `json:"hi"`
	Phase     int    `json:"phase"`
	Slot      int    `json:"slot"`
}
type Claim struct {
	Resource string `json:"resource"`
	Owner    string `json:"owner"`
	Slots    []int  `json:"slots"`
}
type Charges struct {
	Planning     int `json:"planning"`
	Execution    int `json:"execution"`
	Verification int `json:"verification"`
	Cleanup      int `json:"cleanup"`
	Total        int `json:"total"`
}
type Body struct {
	Protocol string  `json:"protocol"`
	Request  Request `json:"request"`
	Catalog  Catalog `json:"catalog"`
	Policy   string  `json:"policy"`
	Verifier string  `json:"verifier"`
	Backend  string  `json:"backend"`
	Input    string  `json:"input"`
	Phases   int     `json:"phases"`
	Jobs     []Job   `json:"jobs"`
	Claims   []Claim `json:"claims"`
	Charges  Charges `json:"charges"`
}
type Envelope struct {
	Body   Body   `json:"body"`
	Digest string `json:"digest"`
}

func canonical(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func readCanonical(r io.Reader, v any, max int) error {
	b, err := io.ReadAll(io.LimitReader(r, int64(max)+1))
	if err != nil {
		return err
	}
	if len(b) > max {
		return fmt.Errorf("WIRE_LIMIT")
	}
	if err = json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("JSON: %w", err)
	}
	if !bytes.Equal(b, canonical(v)) {
		return fmt.Errorf("NONCANONICAL_JSON")
	}
	return nil
}
func catalog() Catalog { return Catalog{1, owner, 4, 4, maxN} }
func sampleRequest() Request {
	return Request{"prime-demo", 1, "exec-1", contract, 100000, 8, 4, 6, 40}
}
func validRequest(q Request) bool {
	return identifier.MatchString(q.Field) && identifier.MatchString(q.Execution) && q.Epoch >= 1 && q.Epoch <= 1000000 && q.Contract == contract && q.N >= 2 && q.N <= maxN && q.Shards >= 1 && q.Shards <= 8 && q.Shards <= q.N && q.Workers >= 1 && q.Workers <= 4 && q.Workers <= q.Shards && q.MaxPhases >= 1 && q.MaxPhases <= 11 && q.AllInBudget >= 0 && q.AllInBudget <= 1000000
}

// Build derives the entire candidate from a trusted request and the fixed local policy.
// The phase schedule is logical, not a measured wall-clock reservation.
func Build(q Request) (Envelope, error) {
	if !validRequest(q) {
		return Envelope{}, fmt.Errorf("REQUEST_INVALID")
	}
	c := catalog()
	waves := (q.Shards + q.Workers - 1) / q.Workers
	phases := waves + 3
	if phases > q.MaxPhases {
		return Envelope{}, fmt.Errorf("PHASE_LIMIT")
	}
	charges := Charges{Planning: 2, Execution: 3 * q.Shards, Verification: 2, Cleanup: 1}
	charges.Total = charges.Planning + charges.Execution + charges.Verification + charges.Cleanup
	if charges.Total > q.AllInBudget {
		return Envelope{}, fmt.Errorf("ALL_IN_BUDGET")
	}
	b := Body{Protocol: protocol, Request: q, Catalog: c, Policy: policy, Verifier: verifier, Backend: backend, Input: fmt.Sprintf("integers/[0,%d)", q.N), Phases: phases, Charges: charges}
	work, ipc, payload := make([]int, phases), make([]int, phases), make([]int, phases)
	for t := range payload {
		payload[t] = q.N
	}
	for i := 0; i < q.Shards; i++ {
		phase := 1 + i/q.Workers
		slot := i % q.Workers
		j := Job{q.Field, q.Epoch, q.Execution, fmt.Sprintf("%s:%d:%s:local", q.Field, q.Epoch, q.Execution), fmt.Sprintf("%s:%d:%s:%d:1", q.Field, q.Epoch, q.Execution, i), i, i * q.N / q.Shards, (i + 1) * q.N / q.Shards, phase, slot}
		b.Jobs = append(b.Jobs, j)
		work[phase]++
		ipc[phase]++
	}
	for t := range work {
		if work[t] > c.WorkerSlots || ipc[t] > c.IPCSlots || payload[t] > c.PayloadBytes {
			return Envelope{}, fmt.Errorf("CAPACITY")
		}
	}
	b.Claims = []Claim{{"worker-slots", c.Owner, work}, {"ipc-slots", c.Owner, ipc}, {"logical-payload-bytes", c.Owner, payload}}
	return Envelope{b, digest(canonical(b))}, nil
}

// Bind never trusts caller-provided claims or a self-consistent digest. It rederives the plan.
func Bind(q Request, e Envelope) error {
	want, err := Build(q)
	if err != nil {
		return err
	}
	if e.Digest != digest(canonical(e.Body)) {
		return fmt.Errorf("DIGEST_MISMATCH")
	}
	if !bytes.Equal(canonical(want), canonical(e)) {
		return fmt.Errorf("ENVELOPE_MISMATCH")
	}
	return nil
}
