//go:build linux

package main

// G3-01 benchmark harness. No production execution entry is added or modified.
import (
	"bytes"
	"context"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type g3CPU struct{ SelfUser, SelfSystem, ChildUser, ChildSystem int64 }
type g3Stamp struct {
	CPU               g3CPU
	SelfRSS, ChildRSS int64
}

func g3Usage(t *testing.T) g3Stamp {
	var s, c syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &s); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Getrusage(syscall.RUSAGE_CHILDREN, &c); err != nil {
		t.Fatal(err)
	}
	ns := func(v syscall.Timeval) int64 { return v.Sec*1000000000 + v.Usec*1000 }
	return g3Stamp{g3CPU{ns(s.Utime), ns(s.Stime), ns(c.Utime), ns(c.Stime)}, s.Maxrss, c.Maxrss}
}

type g3Stage struct {
	Name   string `json:"name"`
	WallNS int64  `json:"wall_ns"`
	CPU    g3CPU  `json:"cpu_ns"`
}
type g3Disk struct{ Files, Bytes, AllocatedBytes, LedgerRecords, AnchorRecords, AnchorCommits int64 }
type g3IPC struct {
	RequestBytes, ReplyBytes int64
	FreshReplies             int
}
type g3Value struct{ Node, Value string }
type g3Delivery struct {
	Kind      string
	Bitmap    []byte
	BitmapSHA string
	Count     int
	Sum       int64
	Values    []g3Value
	Outputs   []g3Value
}
type g3Row struct {
	Protocol                                                        string
	Kind                                                            string
	Mode                                                            string
	N, Shards, Workers, Block                                       int
	Stages                                                          []g3Stage
	WallNS                                                          int64
	CPU                                                             g3CPU
	SelfMaxRSSKiB, ChildMaxRSSKiB                                   int64
	IPC                                                             g3IPC
	PrefixSuccessfulIPC                                             g3IPC
	Disk, PrefixDisk                                                g3Disk
	Launched, Reaped, Adopted, PrefixLaunched, PrefixReaped, Charge int
	ResultSHA                                                       string
	Verified                                                        bool
}

func g3Delta(a, b g3CPU) g3CPU {
	return g3CPU{b.SelfUser - a.SelfUser, b.SelfSystem - a.SelfSystem, b.ChildUser - a.ChildUser, b.ChildSystem - a.ChildSystem}
}
func g3DiskUsage(t *testing.T, dir string) g3Disk {
	var d g3Disk
	err := filepath.WalkDir(dir, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() {
			return nil
		}
		st, err := e.Info()
		if err != nil {
			return err
		}
		if !st.Mode().IsRegular() {
			return fmt.Errorf("nonregular %s", p)
		}
		d.Files++
		d.Bytes += st.Size()
		d.AllocatedBytes += st.Sys().(*syscall.Stat_t).Blocks * 512
		if strings.HasPrefix(e.Name(), "txn-") {
			if filepath.Base(filepath.Dir(p)) == "anchor" {
				d.AnchorRecords++
			} else {
				d.LedgerRecords++
			}
		}
		if strings.HasPrefix(e.Name(), "commit-") {
			d.AnchorCommits++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return d
}
func g3IPCFor(t *testing.T, root, g string) g3IPC {
	// These are the canonical application payload sizes of successful VERIFIED
	// worker round trips, reconstructed from durable receipts. No claim about
	// pipe framing, kernel copying, failed replies or actual network traffic.
	var out g3IPC
	if err := withAuthority(root, func(s *authorityState) error {
		e := s.entry(g)
		if e == nil {
			return fmt.Errorf("missing grant")
		}
		for i, a := range e.Attempts {
			if a.State != "VERIFIED" {
				continue
			}
			w, err := journalWork(root, e, i)
			if err != nil {
				return err
			}
			r := FencedReply{Grant: g, Fence: *e.Fence, Prime: a.Prime, DAG: a.DAG}
			out.RequestBytes += int64(len(canonical(w)))
			out.ReplyBytes += int64(len(canonical(r)))
			out.FreshReplies++
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}
func g3PrimeDelivery(b []byte) g3Delivery {
	c, s := totals(b)
	return g3Delivery{Kind: "prime", Bitmap: b, BitmapSHA: digest(b), Count: c, Sum: s}
}
func g3DAGDelivery(g DAGGraph, v map[string]string) g3Delivery {
	d := g3Delivery{Kind: "dag", Values: []g3Value{}, Outputs: []g3Value{}}
	for _, n := range g.Nodes {
		d.Values = append(d.Values, g3Value{n.ID, v[n.ID]})
	}
	for _, n := range g.Outputs {
		d.Outputs = append(d.Outputs, g3Value{n, v[n]})
	}
	return d
}
func g3DirectDAG(t *testing.T, q DAGRequest) map[string]string {
	layers, err := dagLayers(q)
	if err != nil {
		t.Fatal(err)
	}
	nodes := dagNodes(q.Graph)
	v := map[string]string{}
	for _, layer := range layers {
		for _, id := range layer {
			n := nodes[id]
			if n.Op == "const" {
				v[id] = n.Value
				continue
			}
			a, ok := new(big.Int).SetString(v[n.Args[0]], 10)
			if !ok {
				t.Fatal("a")
			}
			b, ok := new(big.Int).SetString(v[n.Args[1]], 10)
			if !ok {
				t.Fatal("b")
			}
			switch n.Op {
			case "add":
				a.Add(a, b)
			case "sub":
				a.Sub(a, b)
			case "mul":
				a.Mul(a, b)
			default:
				t.Fatal("op")
			}
			v[id] = a.String()
		}
	}
	return v
}
func g3Check(t *testing.T, p AuthorityPlan, d g3Delivery) {
	if p.Kind == "prime" {
		b := reference(p.Prime.Request.N)
		if !bytes.Equal(d.Bitmap, b) || !sameBytes(d, g3PrimeDelivery(b)) {
			t.Fatal("numeric prime mismatch")
		}
	}
	if p.Kind == "dag" {
		v, err := dagOracle(p.DAG.Request.Graph)
		if err != nil {
			t.Fatal(err)
		}
		if !sameBytes(d, g3DAGDelivery(p.DAG.Request.Graph, v)) {
			t.Fatal("numeric DAG mismatch")
		}
	}
}
func TestG3Trial(t *testing.T) {
	dir := os.Getenv("HDSCF_G3_DIR")
	if dir == "" {
		t.Skip("explicit isolated benchmark entry")
	}
	kind, mode := os.Getenv("HDSCF_G3_KIND"), os.Getenv("HDSCF_G3_MODE")
	n, err := strconv.Atoi(os.Getenv("HDSCF_G3_N"))
	if err != nil {
		t.Fatal(err)
	}
	block, err := strconv.Atoi(os.Getenv("HDSCF_G3_BLOCK"))
	if err != nil {
		t.Fatal(err)
	}
	bin := os.Getenv("HDSCF_G3_BIN")
	if !filepath.IsAbs(dir) || !filepath.IsAbs(bin) {
		t.Fatal("absolute paths required")
	}
	if (kind != "prime" && kind != "dag") || n < 2 || n > maxN {
		t.Fatal("domain")
	}
	allowed := map[string]bool{"direct": true, "serial": true, "parallel": true, "child": true, "child-serial": true, "v3": true, "v4": true, "v3-recompute": true, "v3-adopt": true, "v4-recompute": true, "v4-adopt": true}
	if !allowed[mode] {
		t.Fatal("mode")
	}
	if kind == "dag" && (mode == "serial" || mode == "parallel") {
		t.Fatal("DAG mode")
	}
	if err = os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	row := g3Row{Protocol: "hdscf-g3-bench/v1", Kind: kind, Mode: mode, N: n, Block: block, Shards: 4, Workers: 4, Stages: []g3Stage{}}
	if kind == "dag" {
		row.Shards = 8
		row.Workers = 3
	}
	initial := g3Usage(t)
	overall := time.Now()
	stage := func(name string, f func()) {
		a := g3Usage(t)
		start := time.Now()
		f()
		elapsed := time.Since(start).Nanoseconds()
		b := g3Usage(t)
		row.Stages = append(row.Stages, g3Stage{name, elapsed, g3Delta(a.CPU, b.CPU)})
	}
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	root, anchor := filepath.Join(dir, "ledger"), filepath.Join(dir, "anchor")
	native := filepath.Join(dir, "native.json")
	numeric := filepath.Join(dir, "numeric.json")
	journal := strings.HasPrefix(mode, "v3") || strings.HasPrefix(mode, "v4")
	retry := strings.HasSuffix(mode, "-recompute") || strings.HasSuffix(mode, "-adopt")
	var p AuthorityPlan
	var d g3Delivery
	var oldGrant, g string
	var v GrantView
	var oldView GrantView
	var adoption []AdoptRef
	var nativeValue any
	plan := func(epoch int) AuthorityPlan {
		if kind == "prime" {
			w := 4
			if mode == "child-serial" {
				w = 1
			}
			return primeAuth(t, "bench", fmt.Sprintf("exec-%d", epoch), epoch, n, 4, w)
		}
		p := dagAuth(t, "bench", fmt.Sprintf("exec-%d", epoch), epoch)
		if mode == "child-serial" {
			p.DAG.Request.MaxWorkers = 1
			e, err := BuildDAG(p.DAG.Request)
			must(err)
			p.DAG.Envelope = e
		}
		return p
	}
	stage("plan", func() { p = plan(1) })
	if mode == "child-serial" {
		row.Workers = 1
	}
	if journal {
		stage("init", func() {
			if strings.HasPrefix(mode, "v4") {
				must(initAnchored(root, anchor, authSettings("bench")))
			} else {
				must(initAuthorityProtocol(root, authSettings("bench"), journalAuthorityProtocol))
			}
		})
		b := authorityChildSpec{Exe: bin, PrimeArgs: []string{"authority-journal-worker"}, DAGArgs: []string{"authority-journal-worker"}}
		if retry {
			stage("failed_prefix", func() {
				x, e := reserveJournal(root, p, 10, []AdoptRef{})
				must(e)
				oldGrant = x.Grant
				fail := "2"
				if kind == "dag" {
					fail = "d"
				}
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				oldView, e = runJournal(ctx, root, x.Grant, journalBackend(t, "HDSCF_JOURNAL_FAIL="+fail), nil)
				if e == nil || !strings.Contains(e.Error(), "exit status 17") || oldView.State != "FAILED" || oldView.Launched != oldView.Reaped {
					t.Fatal("expected controlled failure", oldView, e)
				}
				row.PrefixLaunched, row.PrefixReaped = oldView.Launched, oldView.Reaped
			})
			// Measure prefix file inventory and IPC diagnostics outside the measured retry.
			// Disk inventory is a snapshot of logical files, not physical bytes written.
			stage("prefix_snapshot", func() { row.PrefixDisk = g3DiskUsage(t, dir) })
			stage("retry_plan", func() {
				p = plan(2)
				adoption = []AdoptRef{}
				if strings.HasSuffix(mode, "-adopt") {
					var e error
					adoption, e = suggestJournal(root, p)
					must(e)
					want := 2
					if kind == "dag" {
						want = 5
					}
					if len(adoption) != want {
						t.Fatal("unexpected adoption", len(adoption))
					}
				}
			})
		} else {
			adoption = []AdoptRef{}
		}
		stage("reserve", func() { x, e := reserveJournal(root, p, 10, adoption); must(e); g = x.Grant })
		stage("execute", func() {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			var e error
			v, e = runJournal(ctx, root, g, b, nil)
			must(e)
			if v.State != "SUCCEEDED" || v.Launched != v.Reaped || v.Launched != row.Shards-len(adoption) {
				t.Fatal("completion", v)
			}
			row.Launched, row.Reaped, row.Adopted = v.Launched, v.Reaped, len(adoption)
		})
		stage("export_verify", func() {
			r, e := authorityResult(root, g)
			must(e)
			jr, ok := r.(JournalResult)
			if !ok || jr.Body.Evidence != "EXACT_IN_SCOPE" || jr.Digest != digest(canonical(jr.Body)) {
				t.Fatal("journal result")
			}
			nativeValue = jr
			must(writeNew(native, jr))
			var back JournalResult
			must(readFile(native, &back))
			if !sameBytes(back, jr) {
				t.Fatal("native readback")
			}
			if kind == "prime" {
				d = g3PrimeDelivery(jr.Body.Bitmap)
			}
			s, e := statusAuthority(root)
			must(e)
			if s.Held != (Units{}) {
				t.Fatal("held")
			}
			row.Charge = s.Spent
			if kind == "dag" {
				must(withAuthority(root, func(s *authorityState) error {
					e := s.entry(g)
					if e == nil {
						return fmt.Errorf("entry")
					}
					d = g3DAGDelivery(p.DAG.Request.Graph, journalValues(e))
					for i, o := range jr.Body.Outputs {
						if d.Outputs[i] != (g3Value{o.Node, o.Value}) {
							return fmt.Errorf("projection")
						}
					}
					return nil
				}))
			}
		})
	} else {
		stage("execute", func() {
			if mode == "child" || mode == "child-serial" {
				ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
				defer cancel()
				var tx, rx, calls atomic.Int64
				if kind == "prime" {
					launch := childLaunch(bin, []string{"worker"}, nil)
					r, e := execute(ctx, p.Prime.Request, p.Prime.Envelope, func(c context.Context, w WorkerRequest) (Reply, int, error) {
						tx.Add(int64(len(canonical(w))))
						a, pid, e := launch(c, w)
						if e == nil {
							rx.Add(int64(len(canonical(a))))
							calls.Add(1)
						}
						return a, pid, e
					})
					must(e)
					nativeValue = *r
					d = g3PrimeDelivery(r.Body.Bitmap)
				} else {
					launch := dagChild(bin, []string{"dag-worker"}, nil)
					r, e := executeDAG(ctx, p.DAG.Request, p.DAG.Envelope, func(c context.Context, w DAGWorkerRequest) (DAGReceipt, int, error) {
						tx.Add(int64(len(canonical(w))))
						a, pid, e := launch(c, w)
						if e == nil {
							rx.Add(int64(len(canonical(a))))
							calls.Add(1)
						}
						return a, pid, e
					})
					must(e)
					nativeValue = *r
					values := map[string]string{}
					for _, a := range r.Body.Receipts {
						values[a.Job.Node] = a.Value
					}
					d = g3DAGDelivery(p.DAG.Request.Graph, values)
					for i, o := range r.Body.Outputs {
						if d.Outputs[i] != (g3Value{o.Node, o.Value}) {
							t.Fatal("projection")
						}
					}
				}
				row.Launched, row.Reaped = int(calls.Load()), int(calls.Load())
				if row.Launched != row.Shards {
					t.Fatal("children")
				}
				row.IPC = g3IPC{tx.Load(), rx.Load(), row.Launched}
			} else if kind == "dag" {
				d = g3DAGDelivery(p.DAG.Request.Graph, g3DirectDAG(t, p.DAG.Request))
			} else if mode == "direct" {
				d = g3PrimeDelivery(segment(Job{Lo: 0, Hi: n}))
			} else {
				out := make([]byte, n)
				var wg sync.WaitGroup
				for _, j := range p.Prime.Envelope.Body.Jobs {
					if mode == "serial" {
						copy(out[j.Lo:j.Hi], segment(j))
					} else {
						wg.Add(1)
						go func(j Job) { defer wg.Done(); copy(out[j.Lo:j.Hi], segment(j)) }(j)
					}
				}
				wg.Wait()
				d = g3PrimeDelivery(out)
			}
		})
		if mode == "child" || mode == "child-serial" {
			stage("export_verify", func() {
				must(writeNew(native, nativeValue))
				if kind == "prime" {
					var r Result
					must(readFile(native, &r))
					must(CheckResult(p.Prime.Request, p.Prime.Envelope, r))
				} else {
					var r DAGResult
					must(readFile(native, &r))
					must(CheckDAGResult(p.DAG.Request, p.DAG.Envelope, r))
				}
			})
		}
	}
	stage("delivery", func() {
		g3Check(t, p, d)
		must(writeNew(numeric, d))
		var back g3Delivery
		must(readFile(numeric, &back))
		if !sameBytes(d, back) {
			t.Fatal("delivery readback")
		}
		row.ResultSHA = digest(canonical(d))
		row.Verified = true
	})
	row.WallNS = time.Since(overall).Nanoseconds()
	end := g3Usage(t)
	row.CPU = g3Delta(initial.CPU, end.CPU)
	row.SelfMaxRSSKiB, row.ChildMaxRSSKiB = end.SelfRSS, end.ChildRSS
	// Post-timing diagnostics, not part of the timed execution path.
	if journal {
		row.IPC = g3IPCFor(t, root, g)
		if oldGrant != "" {
			row.PrefixSuccessfulIPC = g3IPCFor(t, root, oldGrant)
		}
		if row.IPC.FreshReplies != row.Launched {
			t.Fatal("IPC count")
		}
	}
	row.Disk = g3DiskUsage(t, dir)
	must(writeNew(filepath.Join(dir, "trial.json"), row))
	fmt.Printf("G3_VERIFIED %s %s %d %d %s\n", kind, mode, n, block, row.ResultSHA)
}
