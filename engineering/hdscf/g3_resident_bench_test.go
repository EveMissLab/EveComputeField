//go:build linux && !hdscf_managed

package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

type residentTrialRow struct {
	Kind, Mode                                          string
	N, Jobs, Block, Launched, Reaped, Exchanges, Charge int
	WallNS, ExecuteNS, ColdReplayNS, WarmReplayNS       int64
	CPU                                                 g3CPU
	IPC                                                 g3IPC
	FrameBytes                                          int64
	Disk                                                g3Disk
	ResultSHA                                           string
	Verified                                            bool
}

func TestG3ResidentTrial(t *testing.T) {
	dir := os.Getenv("HDSCF_RESIDENT_BENCH_DIR")
	if dir == "" {
		t.Skip("explicit resident benchmark")
	}
	bin := os.Getenv("HDSCF_G3_BIN")
	kind, mode := os.Getenv("HDSCF_G3_KIND"), os.Getenv("HDSCF_RESIDENT_MODE")
	block, e := strconv.Atoi(os.Getenv("HDSCF_G3_BLOCK"))
	if e != nil || !filepath.IsAbs(dir) || !filepath.IsAbs(bin) || !incrementalEnabled || !batchEnabled || (kind != "prime" && kind != "dag") || (mode != "cold" && mode != "resident") {
		t.Fatal("scope", e)
	}
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	r, a := filepath.Join(dir, "ledger"), filepath.Join(dir, "anchor")
	row := residentTrialRow{Kind: kind, Mode: mode, N: 100000, Jobs: 4, Block: block}
	initial := g3Usage(t)
	start := time.Now()
	p := primeAuth(t, "bench", "exec-1", 1, 100000, 4, 4)
	if kind == "dag" {
		p = dagAuth(t, "bench", "exec-1", 1)
		row.N = 8
		row.Jobs = 8
	}
	if e = initAnchored(r, a, authSettings("bench")); e != nil {
		t.Fatal(e)
	}
	g := mustJournalReserve(t, r, p, nil)
	command := "authority-journal-worker"
	if mode == "resident" {
		command = "authority-journal-resident-worker"
	}
	backend := authorityChildSpec{Exe: bin, PrimeArgs: []string{command}, DAGArgs: []string{command}}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	s := time.Now()
	var v GrantView
	if mode == "resident" {
		v, e = runResident(ctx, r, g.Grant, backend, nil)
	} else {
		v, e = runJournal(ctx, r, g.Grant, backend, nil)
	}
	row.ExecuteNS = time.Since(s).Nanoseconds()
	if e != nil || v.State != "SUCCEEDED" {
		t.Fatal(v, e)
	}
	row.Launched, row.Reaped = v.Launched, v.Reaped
	if mode == "resident" {
		if v.Resident == nil || v.Launched != 1 || v.Reaped != 1 || v.Resident.Exchanges != row.Jobs {
			t.Fatal(v)
		}
		row.Exchanges = v.Resident.Exchanges
		row.FrameBytes = int64(8 * row.Jobs)
	} else {
		if v.Resident != nil || v.Launched != row.Jobs || v.Reaped != row.Jobs {
			t.Fatal(v)
		}
		row.Exchanges = row.Jobs
	}
	raw, e := authorityResult(r, g.Grant)
	if e != nil {
		t.Fatal(e)
	}
	native := raw.(JournalResult)
	if native.Digest != digest(canonical(native.Body)) || native.Body.Evidence != "EXACT_IN_SCOPE" || len(native.Body.Proofs) != row.Jobs {
		t.Fatal("result identity")
	}
	for _, p := range native.Body.Proofs {
		if p.Kind != "FRESH" {
			t.Fatal("proof")
		}
	}
	if e = writeNew(filepath.Join(dir, "native.json"), native); e != nil {
		t.Fatal(e)
	}
	var back JournalResult
	if e = readFile(filepath.Join(dir, "native.json"), &back); e != nil || !sameBytes(back, native) {
		t.Fatal(e)
	}
	d := g3PrimeDelivery(native.Body.Bitmap)
	if kind == "dag" {
		en := journalEntry(t, r, g.Grant)
		d = g3DAGDelivery(p.DAG.Request.Graph, journalValues(&en))
	}
	g3Check(t, p, d)
	if e = writeNew(filepath.Join(dir, "numeric.json"), d); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(dir, "numeric.json"))
	if e != nil || !bytes.Equal(b, canonical(d)) {
		t.Fatal(e)
	}
	row.ResultSHA = digest(b)
	state := mustStatus(t, r)
	if state.Held != (Units{}) || state.Seq != 3+3*row.Jobs {
		t.Fatal(state)
	}
	row.Charge = state.Spent
	row.Verified = true
	row.WallNS = time.Since(start).Nanoseconds()
	row.CPU = g3Delta(initial.CPU, g3Usage(t).CPU)
	// Separate post-delivery replay diagnostic. Cold memo, not cold OS page cache.
	replayCache.Lock()
	replayCache.memo = replayMemo{}
	replayCache.Unlock()
	s = time.Now()
	cold, e := statusAuthority(r)
	row.ColdReplayNS = time.Since(s).Nanoseconds()
	if e != nil || !sameBytes(state, cold) {
		t.Fatal(e)
	}
	s = time.Now()
	warm, e := statusAuthority(r)
	row.WarmReplayNS = time.Since(s).Nanoseconds()
	if e != nil || !sameBytes(cold, warm) {
		t.Fatal(e)
	}
	row.IPC = g3IPCFor(t, r, g.Grant)
	row.Disk = g3DiskUsage(t, dir)
	if row.Disk.LedgerRecords != int64(state.Seq) || row.Disk.AnchorRecords != int64(state.Seq) || row.Disk.AnchorCommits != int64(state.Seq) {
		t.Fatal("record counts")
	}
	if e = writeNew(filepath.Join(dir, "trial.json"), row); e != nil {
		t.Fatal(e)
	}
	fmt.Println("RESIDENT_BENCH_VERIFIED", kind, mode, block)
}
