//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func matrixReq(field, execution string, epoch, n, shards int) MatrixRequest {
	return MatrixRequest{field, epoch, execution, matrixContract, n, 101, 901, shards, 11, 100}
}
func matrixPlan(t *testing.T, q MatrixRequest) AuthorityPlan {
	t.Helper()
	e, err := BuildMatrix(q)
	if err != nil {
		t.Fatal(err)
	}
	return AuthorityPlan{Kind: "matrix", Matrix: &MatrixPlan{q, e}}
}
func TestMatrixContractFinite(t *testing.T) {
	count := 0
	for n := 2; n <= 16; n++ {
		for sh := 1; sh <= 8 && sh <= n; sh++ {
			for _, seed := range []int{0, 101, 999999} {
				q := matrixReq("a", "x", 1, n, sh)
				q.SeedA = seed
				e, err := BuildMatrix(q)
				if err != nil || BindMatrix(q, e) != nil {
					t.Fatal(err)
				}
				var got []byte
				end := 0
				for i, j := range e.Body.Jobs {
					if j.Lo != end || j.Hi <= j.Lo || j.Shard != i || j.Phase != i+1 {
						t.Fatal("partition")
					}
					end = j.Hi
					got = append(got, matrixAuthorityRows(q, j.Lo, j.Hi, false)...)
				}
				if end != n || len(got) != 8*n*n || !bytes.Equal(got, matrixAuthorityRows(q, 0, n, true)) {
					t.Fatal("oracle")
				}
				// Independent direct scalar loop and original G3-03 generation function.
				for i := 0; i < n; i++ {
					for j := 0; j < n; j++ {
						var sum int64
						for k := 0; k < n; k++ {
							sum += matrixEntry(i*n+k, seed) * matrixEntry(k*n+j, 901)
						}
						if int64(binary.LittleEndian.Uint64(got[8*(i*n+j):])) != sum {
							t.Fatal("independent scalar oracle")
						}
					}
				}
				count++
			}
		}
	}
	t.Logf("finite_matrix_cases=%d", count)
}
func TestMatrixEnvelopeControls(t *testing.T) {
	q := matrixReq("a", "x", 1, 128, 4)
	p := matrixPlan(t, q)
	e := p.Matrix.Envelope
	for _, tc := range []struct {
		name   string
		mutate func(*MatrixBody)
	}{
		{"protocol", func(b *MatrixBody) { b.Protocol = "bad" }}, {"input", func(b *MatrixBody) { b.Input = "bad" }}, {"generator", func(b *MatrixBody) { b.Generator = "bad" }}, {"seed", func(b *MatrixBody) { b.Request.SeedA++ }}, {"n", func(b *MatrixBody) { b.Request.N++ }}, {"verifier", func(b *MatrixBody) { b.Verifier = "bad" }}, {"backend", func(b *MatrixBody) { b.Backend = "bad" }}, {"policy", func(b *MatrixBody) { b.Policy = "bad" }}, {"catalog", func(b *MatrixBody) { b.Catalog.Revision++ }}, {"epoch", func(b *MatrixBody) { b.Jobs[0].Epoch++ }}, {"grant", func(b *MatrixBody) { b.Jobs[0].Grant = "old" }}, {"attempt", func(b *MatrixBody) { b.Jobs[0].Attempt = "old" }}, {"range", func(b *MatrixBody) { b.Jobs[0].Hi-- }}, {"order", func(b *MatrixBody) { b.Jobs[0], b.Jobs[1] = b.Jobs[1], b.Jobs[0] }}, {"phase", func(b *MatrixBody) { b.Jobs[0].Phase++ }}, {"omitted-job", func(b *MatrixBody) { b.Jobs = b.Jobs[1:] }}, {"omitted-claim", func(b *MatrixBody) { b.Claims = b.Claims[1:] }}, {"retained", func(b *MatrixBody) { b.Claims[3].Slots[0]-- }}, {"ipc", func(b *MatrixBody) { b.Claims[1].Slots[1] = 0 }}, {"owner", func(b *MatrixBody) { b.Claims[0].Owner = "bad" }}, {"charge", func(b *MatrixBody) { b.Charges.Execution--; b.Charges.Total-- }}, {"phase-count", func(b *MatrixBody) { b.Phases++ }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := copyJSON(e)
			tc.mutate(&bad.Body)
			bad.Digest = digest(canonical(bad.Body))
			if BindMatrix(q, bad) == nil {
				t.Fatal("rehash accepted")
			}
			r, _ := anchorRoot(t, authSettings("a"))
			if _, err := reserveJournal(r, AuthorityPlan{Kind: "matrix", Matrix: &MatrixPlan{q, bad}}, 10, nil); err == nil || mustStatus(t, r).Seq != 0 {
				t.Fatal("admitted")
			}
		})
	}
	for _, tc := range []struct {
		name   string
		mutate func(*MatrixRequest)
	}{{"too-large", func(q *MatrixRequest) { q.N = 321 }}, {"small", func(q *MatrixRequest) { q.N = 1 }}, {"negative-seed", func(q *MatrixRequest) { q.SeedA = -1 }}, {"over-seed", func(q *MatrixRequest) { q.SeedB = 1000001 }}, {"too-many-shards", func(q *MatrixRequest) { q.Shards = 9 }}, {"empty-shard", func(q *MatrixRequest) { q.N = 2 }}, {"zero-shard", func(q *MatrixRequest) { q.Shards = 0 }}, {"budget", func(q *MatrixRequest) { q.AllInBudget = e.Body.Charges.Total - 1 }}, {"phases", func(q *MatrixRequest) { q.MaxPhases = e.Body.Phases - 1 }}} {
		t.Run(tc.name, func(t *testing.T) {
			bad := q
			tc.mutate(&bad)
			if _, err := BuildMatrix(bad); err == nil {
				t.Fatal("accepted")
			}
		})
	}
	for _, proto := range []string{authorityProtocol, fencedAuthorityProtocol, journalAuthorityProtocol} {
		c := AuthorityConfig{Protocol: proto}
		if _, err := authorityReservation(c, 1, p, 10); err == nil {
			t.Fatal("legacy matrix accepted")
		}
	}
	r, _ := anchorRoot(t, authSettings("a"))
	bad := copyJSON(p)
	bad.Prime = primeAuth(t, "a", "x", 1, 128, 4, 1).Prime
	if _, err := reserveJournal(r, bad, 10, nil); err == nil {
		t.Fatal("mixed kind")
	}
}
func TestMatrixWorkerReceiptControls(t *testing.T) {
	p := matrixPlan(t, matrixReq("a", "x", 1, 16, 4)).Matrix
	j := p.Envelope.Body.Jobs[0]
	r, err := matrixAuthorityWorker(MatrixWork{p.Envelope, j})
	if err != nil || checkMatrixReceipt(p, j, r, r.PID) != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		mutate func(*MatrixReceipt)
	}{{"pid", func(r *MatrixReceipt) { r.PID++ }}, {"epoch", func(r *MatrixReceipt) { r.Job.Epoch++ }}, {"range", func(r *MatrixReceipt) { r.Job.Hi++ }}, {"attempt", func(r *MatrixReceipt) { r.Job.Attempt = "old" }}, {"envelope", func(r *MatrixReceipt) { r.EnvelopeDigest = "old" }}, {"truncated", func(r *MatrixReceipt) { r.Data = r.Data[1:]; r.DataSHA = digest(r.Data) }}, {"wrong-data-rehashed", func(r *MatrixReceipt) { r.Data[0] ^= 1; r.DataSHA = digest(r.Data) }}, {"digest", func(r *MatrixReceipt) { r.DataSHA = "bad" }}} {
		t.Run(tc.name, func(t *testing.T) {
			bad := copyJSON(r)
			tc.mutate(&bad)
			if checkMatrixReceipt(p, j, bad, r.PID) == nil {
				t.Fatal("accepted")
			}
		})
	}
	j.Attempt = "old"
	if _, err := matrixAuthorityWorker(MatrixWork{p.Envelope, j}); err == nil {
		t.Fatal("worker scope")
	}
}
func TestMatrixChoice(t *testing.T) {
	q := matrixReq("a", "x", 1, 128, 0)
	base := MatrixChoice{Base: q, Available: Units{4, 4, 8, maxN}, MaxRowsPerAttempt: 128, Bounds: []MatrixBound{}}
	for _, tc := range []struct{ limit, want int }{{128, 1}, {64, 2}, {43, 3}, {32, 4}, {26, 5}, {22, 6}, {19, 7}, {16, 8}, {15, 0}} {
		t.Run(strconv.Itoa(tc.limit), func(t *testing.T) {
			c := copyJSON(base)
			c.MaxRowsPerAttempt = tc.limit
			v, e := ChooseMatrix(c)
			if e != nil {
				t.Fatal(e)
			}
			if tc.want == 0 {
				if v.Selected != nil || v.Status != "NO_CERTIFIED_PLAN" {
					t.Fatal(v)
				}
			} else if v.Selected == nil || v.Selected.Matrix.Request.Shards != tc.want {
				t.Fatal(v)
			}
		})
	}
	c := copyJSON(base)
	c.MaxWallNS = 100
	v, e := ChooseMatrix(c)
	if e != nil || v.Status != "UNRESOLVED" || v.Selected != nil {
		t.Fatal(v, e)
	}
	// Explicit synthetic bounds: cheaper candidate unknown, second known too slow,
	// third fits. These are not real timing certificates or automatically accepted samples.
	q.Shards = 2
	e2, _ := BuildMatrix(q)
	q.Shards = 3
	e3, _ := BuildMatrix(q)
	c.Bounds = []MatrixBound{{e2.Digest, "P", "synthetic-test", 101, 0}, {e3.Digest, "P", "synthetic-test", 90, 70}}
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected == nil || v.Selected.Matrix.Request.Shards != 3 || v.Candidates[0].Status != "U" || v.Candidates[1].Status != "F" {
		t.Fatal(v, e)
	}
	c.MaxCPUNS = 60
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil || v.Candidates[2].Status != "F" {
		t.Fatal(v, e)
	}
	c = copyJSON(base)
	c.Available.RetainedBytes = 8*q.N*q.N - 1
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil {
		t.Fatal(v, e)
	}
	c = copyJSON(base)
	c.MaxRowsPerAttempt = 32
	c.Base.AllInBudget = 19
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil {
		t.Fatal(v, e)
	}
	c = copyJSON(base)
	c.MaxRowsPerAttempt = 32
	c.Base.MaxPhases = 6
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil {
		t.Fatal(v, e)
	}
	c = copyJSON(base)
	c.MaxWallNS = 100
	c.Bounds = []MatrixBound{{e3.Digest, "U", "synthetic-test", 90, 70}}
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil {
		t.Fatal(v, e)
	}
	c.Bounds = append(c.Bounds, c.Bounds[0])
	if _, e = ChooseMatrix(c); e == nil {
		t.Fatal("duplicate bound")
	}
	// New request identity cannot inherit old timing assertions.
	c = copyJSON(base)
	c.MaxWallNS = 100
	c.Bounds = []MatrixBound{{e3.Digest, "P", "synthetic-test", 90, 70}}
	c.Base.Execution = "new"
	v, e = ChooseMatrix(c)
	if e != nil || v.Selected != nil || v.Status != "UNRESOLVED" {
		t.Fatal(v, e)
	}
}
func TestMatrixAuthorityWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_MAT_AUTH_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	f := os.NewFile(3, "matrix-fence")
	inheritedFence = f
	var w FencedWork
	if readCanonical(os.Stdin, &w, maxWire) != nil || w.Matrix == nil {
		os.Exit(80)
	}
	r, e := journalWorkerFor(w, f, nil, anchoredAuthorityProtocol)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(81)
	}
	if os.Getenv("HDSCF_MAT_AUTH_FAIL") == strconv.Itoa(w.Matrix.Job.Shard) {
		os.Exit(17)
	}
	if os.Getenv("HDSCF_MAT_AUTH_BAD") == "value" {
		r.Matrix.Data[0] ^= 1
		r.Matrix.DataSHA = digest(r.Matrix.Data)
	}
	if os.Getenv("HDSCF_MAT_AUTH_BAD") == "pid" {
		r.Matrix.PID++
	}
	if _, e = os.Stdout.Write(canonical(r)); e != nil {
		os.Exit(82)
	}
	os.Exit(0)
}
func matrixAuthBackend(t *testing.T, extra ...string) authorityChildSpec {
	t.Helper()
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	a := []string{"-test.run=^TestMatrixAuthorityWorkerHelper$"}
	env := append(os.Environ(), "HDSCF_MAT_AUTH_CHILD=1", "GORACE=atexit_sleep_ms=0")
	env = append(env, extra...)
	return authorityChildSpec{exe, a, env, a, env}
}
func verifyMatrixJournal(t *testing.T, root, g string, q MatrixRequest, adopt int) JournalResult {
	t.Helper()
	v, e := authorityResult(root, g)
	if e != nil {
		t.Fatal(e)
	}
	r, ok := v.(JournalResult)
	if !ok || r.Body.Kind != "matrix" || r.Body.MatrixN != q.N || !bytes.Equal(r.Body.MatrixData, matrixAuthorityRows(q, 0, q.N, true)) || r.Body.MatrixSHA != digest(r.Body.MatrixData) || r.Digest != digest(canonical(r.Body)) || len(r.Body.Proofs) != q.Shards {
		t.Fatal("matrix result")
	}
	k := 0
	for i, p := range r.Body.Proofs {
		if p.Index != i || p.Kind != "FRESH" && p.Kind != "ADOPT" {
			t.Fatal("proof")
		}
		if p.Kind == "ADOPT" {
			k++
			if p.Source == nil {
				t.Fatal("source")
			}
		}
	}
	if k != adopt {
		t.Fatal(k, adopt)
	}
	return r
}
func TestMatrixAuthorityComplete(t *testing.T) {
	for _, resident := range []bool{false, true} {
		t.Run(fmt.Sprint(resident), func(t *testing.T) {
			r, a := anchorRoot(t, authSettings("a"))
			q := matrixReq("a", "one", 1, 128, 4)
			p := matrixPlan(t, q)
			g := mustJournalReserve(t, r, p, nil)
			if g.Peak != (Units{1, 1, 0, 131072}) || g.Charge != 20 {
				t.Fatal(g)
			}
			var v GrantView
			var e error
			if resident {
				v, e = runResidentTest(t, r, g.Grant, residentBackend(t), nil)
			} else {
				v, e = runJournalTest(t, r, g.Grant, matrixAuthBackend(t), nil)
			}
			want := 4
			if resident {
				want = 1
			}
			if e != nil || v.State != "SUCCEEDED" || v.Launched != want || v.Reaped != want {
				t.Fatal(v, e)
			}
			if resident && (v.Resident == nil || v.Resident.Exchanges != 4) {
				t.Fatal("resident count")
			}
			verifyMatrixJournal(t, r, g.Grant, q, 0)
			optReplayPair(t, r)
			anchorConsistent(t, r, a, 15)
			if mustStatus(t, r).Held != (Units{}) {
				t.Fatal("held")
			}
		})
	}
}
func TestMatrixSharedAuthorityAndBudget(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a", "b", "c"))
	q := matrixReq("a", "one", 1, 320, 1)
	g := mustJournalReserve(t, r, matrixPlan(t, q), nil)
	if g.Peak.RetainedBytes != 819200 {
		t.Fatal(g.Peak)
	}
	// Matrix and prime share the same backing logical retention dimension.
	if _, e := reserveJournal(r, primeAuth(t, "b", "prime", 1, 200000, 4, 1), 10, nil); e == nil {
		t.Fatal("overcommit")
	}
	if _, e := reserveJournal(r, dagAuth(t, "c", "dag", 1), 10, nil); e != nil {
		t.Fatal(e)
	}
	if e := cancelAuthority(r, g.Grant); e != nil {
		t.Fatal(e)
	}
	if _, e := reserveJournal(r, primeAuth(t, "b", "prime", 1, 200000, 4, 1), 10, nil); e != nil {
		t.Fatal(e)
	}
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
	s := authSettings("a")
	s.Budget = 19
	s.Fields[0].Budget = 19
	root, _ := anchorRoot(t, s)
	if _, e := reserveJournal(root, matrixPlan(t, matrixReq("a", "x", 1, 128, 4)), 10, nil); e == nil {
		t.Fatal("budget")
	}
}
func TestMatrixFailureAdopt(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	q := matrixReq("a", "old", 1, 128, 4)
	g := mustJournalReserve(t, r, matrixPlan(t, q), nil)
	v, e := runJournalTest(t, r, g.Grant, matrixAuthBackend(t, "HDSCF_MAT_AUTH_FAIL=2"), nil)
	if e == nil || v.State != "FAILED" || v.Launched != 3 || v.Reaped != 3 {
		t.Fatal(v, e)
	}
	old := journalEntry(t, r, g.Grant)
	if old.Attempts[0].State != "VERIFIED" || old.Attempts[1].State != "VERIFIED" || old.Attempts[2].State != "FAILED" || old.Attempts[3].State != "PENDING" {
		t.Fatal("old coverage")
	}
	q.Epoch = 2
	q.Execution = "new"
	p := matrixPlan(t, q)
	ad, e := suggestJournal(r, p)
	if e != nil || len(ad) != 2 {
		t.Fatal(ad, e)
	}
	for _, kind := range []string{"seed", "size", "split", "epoch", "evidence", "duplicate"} {
		t.Run(kind, func(t *testing.T) {
			bad := q
			b := copyJSON(ad)
			switch kind {
			case "seed":
				bad.SeedB++
			case "size":
				bad.N++
			case "split":
				bad.Shards++
			case "epoch":
				bad.Epoch++
			case "evidence":
				b[0].EvidenceSHA = "bad"
			case "duplicate":
				b[1] = b[0]
			}
			if _, e := reserveJournal(r, matrixPlan(t, bad), 10, b); e == nil {
				t.Fatal("bad adoption")
			}
		})
	}
	g2 := mustJournalReserve(t, r, p, ad)
	v, e = runJournalTest(t, r, g2.Grant, matrixAuthBackend(t), nil)
	if e != nil || v.State != "SUCCEEDED" || v.Launched != 2 || v.Reaped != 2 {
		t.Fatal(v, e)
	}
	rr := verifyMatrixJournal(t, r, g2.Grant, q, 2)
	t.Logf("matrix_adopt=%d fresh=%d digest=%s", 2, v.Launched, rr.Body.MatrixSHA)
	if mustStatus(t, r).Spent != 40 || mustStatus(t, r).Held != (Units{}) {
		t.Fatal("budget or held")
	}
	optReplayPair(t, r)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
}
func TestMatrixBadWorker(t *testing.T) {
	for _, k := range []string{"pid", "value"} {
		t.Run(k, func(t *testing.T) {
			r, _ := anchorRoot(t, authSettings("a"))
			g := mustJournalReserve(t, r, matrixPlan(t, matrixReq("a", "one", 1, 16, 4)), nil)
			v, e := runJournalTest(t, r, g.Grant, matrixAuthBackend(t, "HDSCF_MAT_AUTH_BAD="+k), nil)
			if e == nil || v.State != "FAILED" || v.Launched != 1 || v.Reaped != 1 {
				t.Fatal(v, e)
			}
			if _, e = authorityResult(r, g.Grant); e == nil {
				t.Fatal("false success")
			}
		})
	}
}
func TestMatrixCoordinatorHelper(t *testing.T) {
	if os.Getenv("HDSCF_MAT_AUTH_COORD") != "1" {
		t.Skip("subprocess entry")
	}
	r, g := os.Getenv("HDSCF_MAT_AUTH_ROOT"), os.Getenv("HDSCF_MAT_AUTH_GRANT")
	_, e := runJournalTest(t, r, g, matrixAuthBackend(t), func(stage string) {
		if stage == "AFTER_VERIFIED_0" {
			os.Exit(47)
		}
	})
	fmt.Fprintln(os.Stderr, e)
	os.Exit(48)
}
func TestMatrixCoordinatorRecovery(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	q := matrixReq("a", "old", 1, 32, 4)
	g := mustJournalReserve(t, r, matrixPlan(t, q), nil)
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	c := exec.Command(exe, "-test.run=^TestMatrixCoordinatorHelper$")
	c.Env = append(os.Environ(), "HDSCF_MAT_AUTH_COORD=1", "HDSCF_MAT_AUTH_ROOT="+r, "HDSCF_MAT_AUTH_GRANT="+g.Grant, "GORACE=atexit_sleep_ms=0")
	out, e := c.CombinedOutput()
	ee, ok := e.(*exec.ExitError)
	if !ok || ee.ExitCode() != 47 {
		t.Fatal(e, string(out))
	}
	if mustStatus(t, r).Held.Workers != 1 {
		t.Fatal("premature release")
	}
	if _, e = fenceAuthority(r, g.Grant); e != nil {
		t.Fatal(e)
	}
	if v, e := recoverFenced(r, g.Grant, nil); e != nil || v.State != "RECOVERED" {
		t.Fatal(v, e)
	}
	q.Epoch = 2
	q.Execution = "new"
	p := matrixPlan(t, q)
	ad, e := suggestJournal(r, p)
	if e != nil || len(ad) != 1 {
		t.Fatal(ad, e)
	}
	ng := mustJournalReserve(t, r, p, ad)
	if _, e = runJournalTest(t, r, ng.Grant, matrixAuthBackend(t), nil); e != nil {
		t.Fatal(e)
	}
	verifyMatrixJournal(t, r, ng.Grant, q, 1)
	anchorConsistent(t, r, a, mustStatus(t, r).Seq)
}

// Verify full result replay rejects an independently rehashed incorrect terminal payload.
func TestMatrixFinishTamper(t *testing.T) {
	r, a := anchorRoot(t, authSettings("a"))
	q := matrixReq("a", "one", 1, 16, 1)
	g := mustJournalReserve(t, r, matrixPlan(t, q), nil)
	if _, e := runJournalTest(t, r, g.Grant, matrixAuthBackend(t), nil); e != nil {
		t.Fatal(e)
	}
	s := mustStatus(t, r)
	var rec AuthorityRecord
	if e := readAuthorityFile(filepath.Join(r, recordName(s.Seq)), &rec); e != nil {
		t.Fatal(e)
	}
	rec.Body.Event.Completion.Journal.Body.MatrixData[0] ^= 1
	rr := rec.Body.Event.Completion.Journal
	rr.Body.MatrixSHA = digest(rr.Body.MatrixData)
	rr.Digest = digest(canonical(rr.Body))
	rec.Digest = digest(canonical(rec.Body))
	cfgSHA := rec.Body.Authority
	for _, p := range []string{filepath.Join(r, recordName(s.Seq)), filepath.Join(a, recordName(s.Seq))} {
		if e := os.WriteFile(p, canonical(rec), 0600); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(a, commitName(s.Seq)), canonical(AnchorCommit{cfgSHA, s.Seq, rec.Digest}), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := statusAuthority(r); e == nil {
		t.Fatal("rehashed wrong result accepted")
	}
}

// Bounded integration benchmark entry: opt-in, not part of regression timing.
func TestMatrixAuthorityBench(t *testing.T) {
	if os.Getenv("HDSCF_MATRIX_AUTH_BENCH") != "1" {
		t.Skip("explicit benchmark")
	}
	// The standalone CLI benchmark uses the exact same contract; this test is a small integration smoke.
	q := matrixReq("a", "x", 1, 64, 2)
	r, _ := anchorRoot(t, authSettings("a"))
	g := mustJournalReserve(t, r, matrixPlan(t, q), nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	if _, e := runJournal(ctx, r, g.Grant, matrixAuthBackend(t), nil); e != nil {
		t.Fatal(e)
	}
	verifyMatrixJournal(t, r, g.Grant, q, 0)
}
