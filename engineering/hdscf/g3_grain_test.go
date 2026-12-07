//go:build linux && !hdscf_managed

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// Same full v4 proof path for each grain; only the approved partition size changes.
func TestOptGrainTrial(t *testing.T) {
	dir := os.Getenv("HDSCF_GRAIN_DIR")
	if dir == "" {
		t.Skip("explicit isolated grain benchmark")
	}
	if !incrementalEnabled || !batchEnabled {
		t.Fatal("grain candidate build required")
	}
	bin := os.Getenv("HDSCF_G3_BIN")
	if !filepath.IsAbs(dir) || !filepath.IsAbs(bin) {
		t.Fatal("paths")
	}
	shards, err := strconv.Atoi(os.Getenv("HDSCF_GRAIN_SHARDS"))
	if err != nil || shards != 1 && shards != 2 && shards != 4 && shards != 8 {
		t.Fatal("shards")
	}
	block, err := strconv.Atoi(os.Getenv("HDSCF_G3_BLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	r, a := filepath.Join(dir, "ledger"), filepath.Join(dir, "anchor")
	workers := shards
	if workers > 4 {
		workers = 4
	}
	row := g3Row{Protocol: "hdscf-g3-grain/v1", Kind: "prime", Mode: "v4-grain", N: 100000, Shards: shards, Workers: workers, Block: block, Stages: []g3Stage{}}
	initial := g3Usage(t)
	overall := time.Now()
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	stage := func(name string, f func()) {
		a := g3Usage(t)
		start := time.Now()
		f()
		elapsed := time.Since(start).Nanoseconds()
		b := g3Usage(t)
		row.Stages = append(row.Stages, g3Stage{name, elapsed, g3Delta(a.CPU, b.CPU)})
	}
	var p AuthorityPlan
	var g GrantView
	var result JournalResult
	var d g3Delivery
	stage("plan", func() { p = primeAuth(t, "bench", "exec-1", 1, row.N, shards, workers) })
	stage("init", func() { must(initAnchored(r, a, authSettings("bench"))) })
	stage("reserve", func() { g, err = reserveJournal(r, p, 10, nil); must(err) })
	stage("execute", func() {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, e := runJournal(ctx, r, g.Grant, authorityChildSpec{Exe: bin, PrimeArgs: []string{"authority-journal-worker"}, DAGArgs: []string{"authority-journal-worker"}}, nil)
		must(e)
		if v.State != "SUCCEEDED" || v.Launched != shards || v.Reaped != shards {
			t.Fatal(v)
		}
		row.Launched, row.Reaped = v.Launched, v.Reaped
	})
	stage("export_verify", func() {
		v, e := authorityResult(r, g.Grant)
		must(e)
		result = v.(JournalResult)
		if result.Digest != digest(canonical(result.Body)) || result.Body.Evidence != "EXACT_IN_SCOPE" || len(result.Body.Proofs) != shards {
			t.Fatal("result")
		}
		native := filepath.Join(dir, "native.json")
		must(writeNew(native, result))
		var back JournalResult
		must(readFile(native, &back))
		if !sameBytes(back, result) {
			t.Fatal("readback")
		}
		v2, e := statusAuthority(r)
		must(e)
		if v2.Held != (Units{}) {
			t.Fatal("held")
		}
		row.Charge = v2.Spent
		d = g3PrimeDelivery(result.Body.Bitmap)
	})
	stage("delivery", func() {
		g3Check(t, p, d)
		numeric := filepath.Join(dir, "numeric.json")
		must(writeNew(numeric, d))
		var back g3Delivery
		must(readFile(numeric, &back))
		if !sameBytes(back, d) {
			t.Fatal("readback")
		}
		row.ResultSHA = digest(canonical(d))
		row.Verified = true
	})
	row.WallNS = time.Since(overall).Nanoseconds()
	end := g3Usage(t)
	row.CPU = g3Delta(initial.CPU, end.CPU)
	row.SelfMaxRSSKiB, row.ChildMaxRSSKiB = end.SelfRSS, end.ChildRSS
	row.IPC = g3IPCFor(t, r, g.Grant)
	row.Disk = g3DiskUsage(t, dir)
	must(writeNew(filepath.Join(dir, "trial.json"), row))
	fmt.Printf("GRAIN_VERIFIED %d %d %s\n", shards, block, row.ResultSHA)
}
