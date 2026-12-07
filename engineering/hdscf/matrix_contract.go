package main

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
)

const matrixContract = "dense-int64-matmul/v1"
const matrixProtocol = "hdscf-local-matrix-envelope/v1"
const matrixGenerator = "mix64-signed33/v1"
const matrixVerifier = "matrix-ikj-int64/v1"
const maxMatrixN = 320 // 819200 output bytes, within the v4 logical retained-byte limit.

type MatrixRequest struct {
	Field       string `json:"field"`
	Epoch       int    `json:"epoch"`
	Execution   string `json:"execution"`
	Contract    string `json:"contract"`
	N           int    `json:"n"`
	SeedA       int    `json:"seed_a"`
	SeedB       int    `json:"seed_b"`
	Shards      int    `json:"shards"`
	MaxPhases   int    `json:"max_phases"`
	AllInBudget int    `json:"all_in_budget"`
}
type MatrixJob struct {
	Field     string `json:"field"`
	Epoch     int    `json:"epoch"`
	Execution string `json:"execution"`
	Grant     string `json:"grant"`
	Attempt   string `json:"attempt"`
	Shard     int    `json:"shard"`
	Lo        int    `json:"lo"`
	Hi        int    `json:"hi"`
	Phase     int    `json:"phase"`
}
type MatrixBody struct {
	Protocol  string        `json:"protocol"`
	Request   MatrixRequest `json:"request"`
	Generator string        `json:"generator"`
	Input     string        `json:"input_sha256"`
	Verifier  string        `json:"verifier"`
	Backend   string        `json:"backend"`
	Policy    string        `json:"policy"`
	Catalog   Catalog       `json:"catalog"`
	Phases    int           `json:"phases"`
	Jobs      []MatrixJob   `json:"jobs"`
	Claims    []Claim       `json:"claims"`
	Charges   Charges       `json:"charges"`
}
type MatrixEnvelope struct {
	Body   MatrixBody `json:"body"`
	Digest string     `json:"digest"`
}
type MatrixPlan struct {
	Request  MatrixRequest  `json:"request"`
	Envelope MatrixEnvelope `json:"envelope"`
}
type MatrixWork struct {
	Envelope MatrixEnvelope `json:"envelope"`
	Job      MatrixJob      `json:"job"`
}
type MatrixReceipt struct {
	EnvelopeDigest string    `json:"envelope_digest"`
	Job            MatrixJob `json:"job"`
	PID            int       `json:"pid"`
	Data           []byte    `json:"data"`
	DataSHA        string    `json:"data_sha256"`
}

func validMatrixRequest(q MatrixRequest) bool {
	return identifier.MatchString(q.Field) && identifier.MatchString(q.Execution) && q.Epoch >= 1 && q.Epoch <= 1000000 && q.Contract == matrixContract && q.N >= 2 && q.N <= maxMatrixN && q.SeedA >= 0 && q.SeedA <= 1000000 && q.SeedB >= 0 && q.SeedB <= 1000000 && q.Shards >= 1 && q.Shards <= 8 && q.Shards <= q.N && q.MaxPhases >= 4 && q.MaxPhases <= 11 && q.AllInBudget >= 0 && q.AllInBudget <= 1000000
}
func matrixSemantic(q MatrixRequest) string {
	return digest(canonical(struct {
		Contract, Generator     string
		N, SeedA, SeedB, Shards int
	}{q.Contract, matrixGenerator, q.N, q.SeedA, q.SeedB, q.Shards}))
}
func BuildMatrix(q MatrixRequest) (MatrixEnvelope, error) {
	if !validMatrixRequest(q) {
		return MatrixEnvelope{}, fmt.Errorf("MATRIX_REQUEST_INVALID")
	}
	phases := q.Shards + 3
	if phases > q.MaxPhases {
		return MatrixEnvelope{}, fmt.Errorf("MATRIX_PHASE_LIMIT")
	}
	c := Charges{Planning: 2, Execution: 3*q.Shards + (q.N*q.N*q.N+999999)/1000000, Verification: 2, Cleanup: 1}
	c.Total = c.Planning + c.Execution + c.Verification + c.Cleanup
	if c.Total > q.AllInBudget {
		return MatrixEnvelope{}, fmt.Errorf("MATRIX_ALL_IN_BUDGET")
	}
	b := MatrixBody{Protocol: matrixProtocol, Request: q, Generator: matrixGenerator, Input: digest(canonical(struct {
		Generator       string
		N, SeedA, SeedB int
	}{matrixGenerator, q.N, q.SeedA, q.SeedB})), Verifier: matrixVerifier, Backend: "go-local-matrix-child/v1", Policy: "local-v4-matrix/v1", Catalog: catalog(), Phases: phases, Charges: c}
	work, ipc, ports, retained := make([]int, phases), make([]int, phases), make([]int, phases), make([]int, phases)
	for t := range retained {
		retained[t] = 8 * q.N * q.N
	}
	g := fmt.Sprintf("%s:%d:%s:matrix-local", q.Field, q.Epoch, q.Execution)
	for i := 0; i < q.Shards; i++ {
		b.Jobs = append(b.Jobs, MatrixJob{q.Field, q.Epoch, q.Execution, g, fmt.Sprintf("%s:%d:1", g, i), i, i * q.N / q.Shards, (i + 1) * q.N / q.Shards, 1 + i})
		work[i+1] = 1
		ipc[i+1] = 1
	}
	b.Claims = []Claim{{"worker-slots", owner, work}, {"ipc-slots", owner, ipc}, {"operand-ports", owner, ports}, {"logical-retained-bytes", owner, retained}}
	return MatrixEnvelope{b, digest(canonical(b))}, nil
}
func BindMatrix(q MatrixRequest, e MatrixEnvelope) error {
	want, err := BuildMatrix(q)
	if err != nil {
		return err
	}
	if e.Digest != digest(canonical(e.Body)) || !sameBytes(want, e) {
		return fmt.Errorf("MATRIX_ENVELOPE_MISMATCH")
	}
	return nil
}
func matrixAuthorityEntry(i, seed int) int64 {
	x := uint64(i) + uint64(seed)
	x = (x ^ (x >> 16)) * 0x7feb352d
	x = (x ^ (x >> 15)) * 0x846ca68b
	x ^= x >> 16
	return int64(x%33) - 16
}
func matrixAuthorityEncode(v []int64) []byte {
	b := make([]byte, 8*len(v))
	for i, x := range v {
		binary.LittleEndian.PutUint64(b[8*i:], uint64(x))
	}
	return b
}

// Worker: dot-product order with transposed B. Reference: independent i-k-j accumulation.
// Both use the same fixed input generator and int64 arithmetic, not independent generator implementations.
func matrixAuthorityRows(q MatrixRequest, lo, hi int, oracle bool) []byte {
	n := q.N
	a, b := make([]int64, n*n), make([]int64, n*n)
	for i := range a {
		a[i] = matrixAuthorityEntry(i, q.SeedA)
		if oracle {
			b[i] = matrixAuthorityEntry(i, q.SeedB)
		} else {
			b[i] = matrixAuthorityEntry((i%n)*n+i/n, q.SeedB)
		}
	}
	v := make([]int64, (hi-lo)*n)
	if oracle {
		for i := lo; i < hi; i++ {
			for k := 0; k < n; k++ {
				for j := 0; j < n; j++ {
					v[(i-lo)*n+j] += a[i*n+k] * b[k*n+j]
				}
			}
		}
	} else {
		for i := lo; i < hi; i++ {
			for j := 0; j < n; j++ {
				var s int64
				for k := 0; k < n; k++ {
					s += a[i*n+k] * b[j*n+k]
				}
				v[(i-lo)*n+j] = s
			}
		}
	}
	return matrixAuthorityEncode(v)
}
func matrixAuthorityWorker(w MatrixWork) (MatrixReceipt, error) {
	e, j := w.Envelope, w.Job
	q := e.Body.Request
	if err := BindMatrix(q, e); err != nil {
		return MatrixReceipt{}, err
	}
	if j.Shard < 0 || j.Shard >= len(e.Body.Jobs) || j != e.Body.Jobs[j.Shard] {
		return MatrixReceipt{}, fmt.Errorf("MATRIX_JOB_MISMATCH")
	}
	d := matrixAuthorityRows(q, j.Lo, j.Hi, false)
	return MatrixReceipt{e.Digest, j, os.Getpid(), d, digest(d)}, nil
}
func checkMatrixReceipt(p *MatrixPlan, j MatrixJob, r MatrixReceipt, pid int) error {
	if pid <= 0 || r.PID != pid || r.Job != j || r.EnvelopeDigest != p.Envelope.Digest {
		return fmt.Errorf("MATRIX_RECEIPT_IDENTITY")
	}
	if len(r.Data) != 8*p.Request.N*(j.Hi-j.Lo) || r.DataSHA != digest(r.Data) || !bytes.Equal(r.Data, matrixAuthorityRows(p.Request, j.Lo, j.Hi, true)) {
		return fmt.Errorf("MATRIX_RECEIPT_CONTENT")
	}
	return nil
}

// A deterministic preview, not an authority grant or calibrated prediction.
// MaxRowsPerAttempt constrains the row quantum, not guaranteed recoverable work.
// Optional externally established time/CPU bounds bind the exact envelope digest.
type MatrixBound struct {
	EnvelopeDigest string `json:"envelope_digest"`
	Evidence       string `json:"evidence"`
	Source         string `json:"source"`
	WallUpperNS    int64  `json:"wall_upper_ns"`
	CPUUpperNS     int64  `json:"cpu_upper_ns"`
}
type MatrixChoice struct {
	Base              MatrixRequest `json:"base"` // shards must be zero: enumerate the menu
	Available         Units         `json:"available"`
	MaxRowsPerAttempt int           `json:"max_rows_per_attempt"`
	MaxWallNS         int64         `json:"max_wall_ns"`
	MaxCPUNS          int64         `json:"max_cpu_ns"`
	Bounds            []MatrixBound `json:"bounds"`
}
type MatrixCandidate struct {
	Shards int    `json:"shards"`
	Digest string `json:"digest"`
	Charge int    `json:"charge"`
	Rows   int    `json:"max_rows"`
	Status string `json:"status"`
}
type MatrixChoiceResult struct {
	Status     string            `json:"status"`
	Candidates []MatrixCandidate `json:"candidates"`
	Selected   *AuthorityPlan    `json:"selected"`
}

func ChooseMatrix(c MatrixChoice) (MatrixChoiceResult, error) {
	out := MatrixChoiceResult{Status: "NO_CERTIFIED_PLAN", Candidates: []MatrixCandidate{}}
	q := c.Base
	if q.Shards != 0 || c.MaxRowsPerAttempt < 1 || c.MaxRowsPerAttempt > q.N || c.MaxWallNS < 0 || c.MaxCPUNS < 0 || c.Bounds == nil || len(c.Bounds) > 8 || c.Available.Workers < 0 || c.Available.Workers > 4 || c.Available.IPC < 0 || c.Available.IPC > 4 || c.Available.Ports < 0 || c.Available.Ports > 8 || c.Available.RetainedBytes < 0 || c.Available.RetainedBytes > maxN {
		return out, fmt.Errorf("MATRIX_CHOICE_INVALID")
	}
	q.Shards = 1
	if !validMatrixRequest(q) {
		return out, fmt.Errorf("MATRIX_CHOICE_INVALID")
	}
	bounds := map[string]MatrixBound{}
	for _, b := range c.Bounds {
		db, de := hex.DecodeString(b.EnvelopeDigest)
		if de != nil || len(db) != 32 || hex.EncodeToString(db) != b.EnvelopeDigest || !identifier.MatchString(b.Source) || (b.Evidence != "P" && b.Evidence != "F" && b.Evidence != "U") || b.WallUpperNS < 0 || b.CPUUpperNS < 0 {
			return out, fmt.Errorf("MATRIX_BOUND_INVALID")
		}
		if _, ok := bounds[b.EnvelopeDigest]; ok {
			return out, fmt.Errorf("MATRIX_BOUND_DUPLICATE")
		}
		bounds[b.EnvelopeDigest] = b
	}
	unknown := false
	for s := 1; s <= 8 && s <= q.N; s++ {
		q.Shards = s
		e, err := BuildMatrix(q)
		r := MatrixCandidate{Shards: s, Rows: (q.N + s - 1) / s, Status: "F"}
		if err != nil {
			out.Candidates = append(out.Candidates, r)
			continue
		}
		r.Digest = e.Digest
		r.Charge = e.Body.Charges.Total
		if r.Rows <= c.MaxRowsPerAttempt && (Units{1, 1, 0, 8 * q.N * q.N}).fits(c.Available) {
			r.Status = "P"
			if c.MaxWallNS > 0 || c.MaxCPUNS > 0 {
				b, ok := bounds[e.Digest]
				switch {
				case !ok || b.Evidence == "U":
					r.Status = "U"
				case b.Evidence == "F":
					r.Status = "F"
				case c.MaxWallNS > 0 && b.WallUpperNS > c.MaxWallNS || c.MaxCPUNS > 0 && b.CPUUpperNS > c.MaxCPUNS:
					r.Status = "F"
				case c.MaxWallNS > 0 && b.WallUpperNS == 0 || c.MaxCPUNS > 0 && b.CPUUpperNS == 0:
					r.Status = "U"
				}
			}
			if r.Status == "U" {
				unknown = true
			}
			if r.Status == "P" && out.Selected == nil {
				out.Selected = &AuthorityPlan{Kind: "matrix", Matrix: &MatrixPlan{q, e}}
				out.Status = "SELECTED_IN_MODEL"
			}
		}
		out.Candidates = append(out.Candidates, r)
	}
	// Ascending shards have strictly increasing synthetic charge and phase count.
	// An unknown cheaper candidate never becomes a certified winner; report menu scope.
	if out.Selected == nil && unknown {
		out.Status = "UNRESOLVED"
	}
	return out, nil
}
