//go:build linux && !hdscf_managed

package main

// Independent bounded local compute experiment. This is NOT an authority contract.
import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"sync"
	"testing"
	"time"
)

type matrixJob struct{ N, Lo, Hi int }
type matrixReply struct {
	Job  matrixJob
	PID  int
	Data []byte
	SHA  string
}

func validMatrix(j matrixJob) bool {
	return j.N >= 2 && j.N <= 640 && j.Lo >= 0 && j.Lo < j.Hi && j.Hi <= j.N
}
func matrixEntry(i, seed int) int64 {
	x := uint64(i) + uint64(seed)
	x = (x ^ (x >> 16)) * 0x7feb352d
	x = (x ^ (x >> 15)) * 0x846ca68b
	x ^= x >> 16
	return int64(x%33) - 16
}
func matrixInputs(n int) ([]int64, []int64) {
	a, bt := make([]int64, n*n), make([]int64, n*n)
	for i := 0; i < n; i++ {
		for k := 0; k < n; k++ {
			a[i*n+k] = matrixEntry(i*n+k, 101)
			bt[i*n+k] = matrixEntry(k*n+i, 901)
		}
	}
	return a, bt
}
func matrixRows(j matrixJob, a, bt []int64) []int64 {
	n := j.N
	out := make([]int64, (j.Hi-j.Lo)*n)
	for i := j.Lo; i < j.Hi; i++ {
		for k := 0; k < n; k++ {
			var v int64
			for h := 0; h < n; h++ {
				v += a[i*n+h] * bt[k*n+h]
			}
			out[(i-j.Lo)*n+k] = v
		}
	}
	return out
}
func matrixBytes(x []int64) []byte {
	b := make([]byte, 8*len(x))
	for i, v := range x {
		binary.LittleEndian.PutUint64(b[i*8:], uint64(v))
	}
	return b
}
func matrixReference(n int) []byte {
	a, b := make([]int64, n*n), make([]int64, n*n)
	for i := range a {
		a[i] = matrixEntry(i, 101)
		b[i] = matrixEntry(i, 901)
	}
	c := make([]int64, n*n)
	for i := 0; i < n; i++ {
		for k := 0; k < n; k++ {
			for j := 0; j < n; j++ {
				c[i*n+j] += a[i*n+k] * b[k*n+j]
			}
		}
	}
	return matrixBytes(c)
}
func TestMatrixWorkerHelper(t *testing.T) {
	if os.Getenv("HDSCF_MATRIX_CHILD") != "1" {
		t.Skip("subprocess entry")
	}
	var j matrixJob
	if readCanonical(os.Stdin, &j, 1024) != nil || !validMatrix(j) {
		os.Exit(82)
	}
	a, b := matrixInputs(j.N)
	d := matrixBytes(matrixRows(j, a, b))
	if len(d) > maxWire {
		os.Exit(83)
	}
	r := matrixReply{j, os.Getpid(), d, digest(d)}
	if len(canonical(r)) > maxWire {
		os.Exit(84)
	}
	if _, e := os.Stdout.Write(canonical(r)); e != nil {
		os.Exit(85)
	}
	os.Exit(0)
}
func matrixChild(ctx context.Context, exe string, j matrixJob) (matrixReply, int, int64, int64, error) {
	var r matrixReply
	c := exec.CommandContext(ctx, exe, "-test.run=^TestMatrixWorkerHelper$")
	c.Env = append(os.Environ(), "HDSCF_MATRIX_CHILD=1", "GORACE=atexit_sleep_ms=0")
	req := canonical(j)
	c.Stdin = bytes.NewReader(req)
	out := limitBuffer{max: maxWire}
	c.Stdout = &out
	c.Stderr = &limitBuffer{max: 8192}
	c.WaitDelay = 2 * time.Second
	if e := c.Start(); e != nil {
		return r, 0, 0, 0, e
	}
	pid := c.Process.Pid
	e := c.Wait()
	if e != nil {
		return r, pid, int64(len(req)), int64(out.b.Len()), e
	}
	if c.ProcessState == nil {
		return r, pid, 0, 0, fmt.Errorf("matrix unreaped")
	}
	rn := int64(out.b.Len())
	if e = readCanonical(&out.b, &r, maxWire); e != nil {
		return r, pid, 0, rn, e
	}
	if r.Job != j || r.PID != pid || len(r.Data) != 8*j.N*(j.Hi-j.Lo) || r.SHA != digest(r.Data) {
		return r, pid, 0, rn, fmt.Errorf("matrix receipt")
	}
	return r, pid, int64(len(req)), rn, nil
}
func TestMatrixBoundedOracle(t *testing.T) {
	for n := 2; n <= 16; n++ {
		a, b := matrixInputs(n)
		ref := matrixReference(n)
		for split := 1; split <= 4 && split <= n; split++ {
			out := []byte{}
			for i := 0; i < split; i++ {
				out = append(out, matrixBytes(matrixRows(matrixJob{n, i * n / split, (i + 1) * n / split}, a, b))...)
			}
			if !bytes.Equal(out, ref) {
				t.Fatal(n, split)
			}
		}
	}
	if validMatrix(matrixJob{641, 0, 1}) || validMatrix(matrixJob{8, 2, 2}) {
		t.Fatal("bad job")
	}
}

type matrixRow struct {
	N, Block, Workers, Launched, Reaped     int
	Mode                                    string
	WallNS, ComputeNS, OracleNS, DeliveryNS int64
	CPU                                     g3CPU
	RequestBytes, ReplyBytes, OutputBytes   int64
	SHA                                     string
	Verified                                bool
}

func TestG3MatrixTrial(t *testing.T) {
	dir := os.Getenv("HDSCF_MATRIX_DIR")
	if dir == "" {
		t.Skip("explicit matrix benchmark")
	}
	n, e := strconv.Atoi(os.Getenv("HDSCF_MATRIX_N"))
	mode := os.Getenv("HDSCF_MATRIX_MODE")
	block, e2 := strconv.Atoi(os.Getenv("HDSCF_G3_BLOCK"))
	if e != nil || e2 != nil || (n != 128 && n != 384 && n != 640) || (mode != "serial" && mode != "parallel" && mode != "child") || !filepath.IsAbs(dir) {
		t.Fatal("scope")
	}
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	row := matrixRow{N: n, Block: block, Mode: mode, Workers: 4}
	if mode == "serial" {
		row.Workers = 1
	}
	stamp := g3Usage(t)
	start := time.Now()
	cstart := time.Now()
	out := make([]byte, 8*n*n)
	if mode == "serial" || mode == "parallel" {
		a, b := matrixInputs(n)
		var wg sync.WaitGroup
		for i := 0; i < row.Workers; i++ {
			j := matrixJob{n, i * n / row.Workers, (i + 1) * n / row.Workers}
			if mode == "serial" {
				copy(out, matrixBytes(matrixRows(j, a, b)))
				continue
			}
			wg.Add(1)
			go func() { defer wg.Done(); copy(out[8*j.Lo*n:8*j.Hi*n], matrixBytes(matrixRows(j, a, b))) }()
		}
		wg.Wait()
	} else {
		exe, er := os.Executable()
		if er != nil {
			t.Fatal(er)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		type part struct {
			r        matrixReply
			pid      int
			req, rep int64
			err      error
		}
		parts := make([]part, 4)
		var wg sync.WaitGroup
		for i := range parts {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				r, p, req, rep, er := matrixChild(ctx, exe, matrixJob{n, i * n / 4, (i + 1) * n / 4})
				parts[i] = part{r, p, req, rep, er}
			}(i)
		}
		wg.Wait()
		for _, p := range parts {
			if p.err != nil {
				t.Fatal(p.err)
			}
			row.Launched++
			row.Reaped++
			row.RequestBytes += p.req
			row.ReplyBytes += p.rep
			copy(out[p.r.Job.Lo*n*8:p.r.Job.Hi*n*8], p.r.Data)
		}
	}
	row.ComputeNS = time.Since(cstart).Nanoseconds()
	s := time.Now()
	ref := matrixReference(n)
	if !bytes.Equal(out, ref) {
		t.Fatal("oracle mismatch")
	}
	row.OracleNS = time.Since(s).Nanoseconds()
	s = time.Now()
	f, er := os.OpenFile(filepath.Join(dir, "numeric.bin"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if er != nil {
		t.Fatal(er)
	}
	if m, er := f.Write(out); er != nil || m != len(out) {
		t.Fatal(m, er)
	}
	if er = f.Sync(); er != nil {
		t.Fatal(er)
	}
	if er = f.Close(); er != nil {
		t.Fatal(er)
	}
	got, er := os.ReadFile(filepath.Join(dir, "numeric.bin"))
	if er != nil || !bytes.Equal(got, ref) {
		t.Fatal(er)
	}
	row.SHA = digest(got)
	row.OutputBytes = int64(len(got))
	row.Verified = true
	row.DeliveryNS = time.Since(s).Nanoseconds()
	row.WallNS = time.Since(start).Nanoseconds()
	row.CPU = g3Delta(stamp.CPU, g3Usage(t).CPU)
	if e = writeNew(filepath.Join(dir, "trial.json"), row); e != nil {
		t.Fatal(e)
	}
	fmt.Println("MATRIX_VERIFIED", n, mode, block)
}
