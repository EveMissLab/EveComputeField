package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

// G1-02 is a trusted local, single-field checkpoint protocol. It deliberately
// refuses abandoned generations. Neither disk hashes nor a PID authenticate peers.
type FieldPolicy struct {
	Field     string `json:"field"`
	N         int    `json:"n"`
	Shards    int    `json:"shards"`
	MaxEpochs int    `json:"max_epochs"`
	Budget    int    `json:"budget"`
}
type ArtifactRef struct {
	Shard  int    `json:"shard"`
	Digest string `json:"digest"`
}
type Adoption struct {
	Parent string        `json:"parent"`
	Target string        `json:"target"`
	Items  []ArtifactRef `json:"items"`
}
type GenerationBody struct {
	PolicyDigest string   `json:"policy_digest"`
	Envelope     Envelope `json:"envelope"`
	Adopt        Adoption `json:"adopt"`
	Reserved     int      `json:"reserved"`
}
type Generation struct {
	Body   GenerationBody `json:"body"`
	Digest string         `json:"digest"`
}
type ArtifactBody struct {
	Generation string `json:"generation"`
	Envelope   string `json:"envelope"`
	Job        Job    `json:"job"`
	Verifier   string `json:"verifier"`
	PID        int    `json:"pid"`
	Bitmap     []byte `json:"bitmap"`
	BitmapSHA  string `json:"bitmap_sha256"`
}
type Artifact struct {
	Body   ArtifactBody `json:"body"`
	Digest string       `json:"digest"`
}
type AttemptRow struct {
	Shard int    `json:"shard"`
	PID   int    `json:"pid"`
	State string `json:"state"`
}
type Lineage struct {
	Kind      string `json:"kind"`
	Target    Job    `json:"target"`
	Source    Job    `json:"source"`
	SourcePID int    `json:"source_pid"`
	Artifact  string `json:"artifact"`
	BitmapSHA string `json:"bitmap_sha256"`
}
type RecoveredBody struct {
	Generation string    `json:"generation"`
	Evidence   string    `json:"evidence"`
	Bitmap     []byte    `json:"bitmap"`
	BitmapSHA  string    `json:"bitmap_sha256"`
	Count      int       `json:"count"`
	Sum        int64     `json:"sum"`
	Rows       []Lineage `json:"rows"`
}
type Recovered struct {
	Body   RecoveredBody `json:"body"`
	Digest string        `json:"digest"`
}
type ClosedBody struct {
	Generation string        `json:"generation"`
	State      string        `json:"state"`
	Attempts   []AttemptRow  `json:"attempts"`
	Fresh      []ArtifactRef `json:"fresh"`
	Result     string        `json:"result"`
}
type Closed struct {
	Body   ClosedBody `json:"body"`
	Digest string     `json:"digest"`
}
type HistoryEntry struct {
	Plan  Generation
	End   Closed
	Fresh map[int]Artifact
}

func validPolicy(p FieldPolicy) bool {
	return identifier.MatchString(p.Field) && p.N >= 2 && p.N <= maxN && p.Shards >= 1 && p.Shards <= 8 && p.Shards <= p.N && p.MaxEpochs >= 1 && p.MaxEpochs <= 4 && p.Budget >= 0 && p.Budget <= 1000000
}
func sameBytes(a, b any) bool { return bytes.Equal(canonical(a), canonical(b)) }
func syncDir(p string) error {
	f, err := os.Open(p)
	if err != nil {
		return err
	}
	defer f.Close()
	return f.Sync()
}

// A synced temporary file is published by create-only hard link. Failure after
// publication is ambiguous: the caller leaves its lock and refuses recovery.
func immutable(path string, v any) error {
	d := filepath.Dir(path)
	f, err := os.CreateTemp(d, ".pending-")
	if err != nil {
		return err
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	b := canonical(v)
	n, err := f.Write(b)
	if err == nil && n != len(b) {
		err = fmt.Errorf("SHORT_WRITE")
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		return err
	}
	if err = os.Link(tmp, path); err != nil {
		return err
	}
	if err = os.Remove(tmp); err != nil {
		return err
	}
	return syncDir(d)
}
func epochDir(root string, n int) string { return filepath.Join(root, fmt.Sprintf("epoch-%06d", n)) }
func artifactPath(dir string, n int) string {
	return filepath.Join(dir, fmt.Sprintf("fresh-%02d.json", n))
}
func acquire(root string) error {
	if err := os.Mkdir(filepath.Join(root, "LOCK"), 0700); err != nil {
		return fmt.Errorf("FIELD_LOCKED_OR_UNAVAILABLE: %w", err)
	}
	return syncDir(root)
}
func release(root string) error {
	if err := os.Remove(filepath.Join(root, "LOCK")); err != nil {
		return err
	}
	return syncDir(root)
}
func readStored(path string, v any) error {
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return fmt.Errorf("NOT_REGULAR_FILE")
	}
	return readFile(path, v)
}
func last(h []HistoryEntry) *HistoryEntry {
	if len(h) == 0 {
		return nil
	}
	return &h[len(h)-1]
}
func buildGeneration(p FieldPolicy, h []HistoryEntry, q Request, e Envelope, a Adoption) (Generation, error) {
	bad := func(s string) (Generation, error) { return Generation{}, fmt.Errorf("%s", s) }
	if !validPolicy(p) || q.Field != p.Field || q.N != p.N || q.Shards != p.Shards || q.Epoch != len(h)+1 || q.Epoch > p.MaxEpochs {
		return bad("FIELD_SCOPE")
	}
	if err := Bind(q, e); err != nil {
		return Generation{}, err
	}
	if a.Target != e.Digest || a.Items == nil || len(a.Items) > q.Shards {
		return bad("ADOPT_TARGET")
	}
	reserved := e.Body.Charges.Total
	prev := last(h)
	if prev == nil {
		if a.Parent != "" || len(a.Items) != 0 {
			return bad("FIRST_EPOCH_ADOPT")
		}
	} else {
		if prev.End.Body.State != "FAILED" || a.Parent != prev.End.Digest {
			return bad("PARENT_NOT_FAILED_CLOSED")
		}
		reserved += prev.Plan.Body.Reserved
	}
	for _, old := range h {
		if old.Plan.Body.Envelope.Body.Request.Execution == q.Execution {
			return bad("EXECUTION_REUSE")
		}
	}
	if reserved > p.Budget {
		return bad("FIELD_BUDGET")
	}
	prevShard := -1
	for _, r := range a.Items {
		if prev == nil || r.Shard <= prevShard || r.Shard < 0 || r.Shard >= q.Shards {
			return bad("ADOPT_ORDER_OR_DUPLICATE")
		}
		old, ok := prev.Fresh[r.Shard]
		if !ok || old.Digest != r.Digest {
			return bad("ADOPT_SOURCE")
		}
		j := e.Body.Jobs[r.Shard]
		o := old.Body.Job
		if o.Field != j.Field || o.Epoch != q.Epoch-1 || o.Lo != j.Lo || o.Hi != j.Hi || o.Shard != j.Shard {
			return bad("ADOPT_SEMANTIC")
		}
		prevShard = r.Shard
	}
	b := GenerationBody{digest(canonical(p)), e, a, reserved}
	return Generation{b, digest(canonical(b))}, nil
}
func verifyArtifact(g Generation, i int, a Artifact, ref []byte) error {
	e := g.Body.Envelope
	j := e.Body.Jobs[i]
	b := a.Body
	if a.Digest != digest(canonical(b)) || b.Generation != g.Digest || b.Envelope != e.Digest || b.Job != j || b.Verifier != verifier || b.PID <= 0 {
		return fmt.Errorf("ARTIFACT_IDENTITY")
	}
	if b.BitmapSHA != digest(b.Bitmap) || !bytes.Equal(b.Bitmap, ref[j.Lo:j.Hi]) {
		return fmt.Errorf("ARTIFACT_CONTENT")
	}
	return nil
}
func adopted(g Generation, h []HistoryEntry) map[int]Artifact {
	m := map[int]Artifact{}
	for _, r := range g.Body.Adopt.Items {
		m[r.Shard] = last(h).Fresh[r.Shard]
	}
	return m
}
func compose(g Generation, old, fresh map[int]Artifact, ref []byte) (Recovered, error) {
	e := g.Body.Envelope
	b := RecoveredBody{Generation: g.Digest, Evidence: "EXACT_IN_SCOPE", Bitmap: make([]byte, len(ref)), Rows: []Lineage{}}
	for i, j := range e.Body.Jobs {
		a, ok := old[i]
		kind := "ADOPT"
		if !ok {
			a, ok = fresh[i]
			kind = "FRESH"
		} else if _, dup := fresh[i]; dup {
			return Recovered{}, fmt.Errorf("DUPLICATE_OBLIGATION")
		}
		if !ok {
			return Recovered{}, fmt.Errorf("INCOMPLETE")
		}
		copy(b.Bitmap[j.Lo:j.Hi], a.Body.Bitmap)
		b.Rows = append(b.Rows, Lineage{kind, j, a.Body.Job, a.Body.PID, a.Digest, a.Body.BitmapSHA})
	}
	if !bytes.Equal(b.Bitmap, ref) {
		return Recovered{}, fmt.Errorf("GLOBAL_BITMAP")
	}
	b.BitmapSHA = digest(b.Bitmap)
	b.Count, b.Sum = totals(b.Bitmap)
	return Recovered{b, digest(canonical(b))}, nil
}

// An orderly failed generation records a prefix of complete non-adopted
// waves. A failed wave is terminal even if other children in that wave verified.
func attemptPrefix(e Envelope, old map[int]Artifact, rows []AttemptRow) bool {
	q := e.Body.Request
	at := 0
	for start := 0; start < q.Shards; start += q.Workers {
		end := start + q.Workers
		if end > q.Shards {
			end = q.Shards
		}
		if at == len(rows) {
			return true
		}
		failed := false
		for i := start; i < end; i++ {
			if _, ok := old[i]; ok {
				continue
			}
			if at >= len(rows) || rows[at].Shard != i {
				return false
			}
			failed = failed || rows[at].State == "FAILED"
			at++
		}
		if failed {
			return at == len(rows)
		}
	}
	return at == len(rows)
}

func readHistory(root string) (FieldPolicy, []HistoryEntry, error) {
	var p FieldPolicy
	bad := func(e error) (FieldPolicy, []HistoryEntry, error) { return p, nil, e }
	if err := readStored(filepath.Join(root, "field.json"), &p); err != nil {
		return bad(err)
	}
	if !validPolicy(p) {
		return bad(fmt.Errorf("POLICY_INVALID"))
	}
	es, err := os.ReadDir(root)
	if err != nil {
		return bad(err)
	}
	dirs := []string{}
	for _, x := range es {
		if x.Name() == "field.json" || x.Name() == "LOCK" {
			continue
		}
		if !x.IsDir() {
			return bad(fmt.Errorf("UNEXPECTED_FIELD_ENTRY"))
		}
		dirs = append(dirs, x.Name())
	}
	sort.Strings(dirs)
	if len(dirs) == 0 || len(dirs) > p.MaxEpochs {
		return bad(fmt.Errorf("HISTORY_LENGTH"))
	}
	h := []HistoryEntry{}
	ref := reference(p.N)
	for i, name := range dirs {
		dir := epochDir(root, i+1)
		if filepath.Base(dir) != name {
			return bad(fmt.Errorf("HISTORY_GAP"))
		}
		var g Generation
		var c Closed
		if err = readStored(filepath.Join(dir, "plan.json"), &g); err != nil {
			return bad(err)
		}
		e := g.Body.Envelope
		want, err := buildGeneration(p, h, e.Body.Request, e, g.Body.Adopt)
		if err != nil || !sameBytes(g, want) {
			return bad(fmt.Errorf("GENERATION_BINDING"))
		}
		if err = readStored(filepath.Join(dir, "closed.json"), &c); err != nil {
			return bad(fmt.Errorf("UNCONFIRMED_GENERATION: %w", err))
		}
		b := c.Body
		if c.Digest != digest(canonical(b)) || b.Generation != g.Digest || b.Attempts == nil || b.Fresh == nil || len(b.Attempts) > p.Shards || len(b.Fresh) > p.Shards || (b.State != "FAILED" && b.State != "SUCCESS") {
			return bad(fmt.Errorf("CLOSURE_BINDING"))
		}
		old := adopted(g, h)
		if !attemptPrefix(e, old, b.Attempts) {
			return bad(fmt.Errorf("ATTEMPT_WAVE_PREFIX"))
		}
		fresh := map[int]Artifact{}
		attempts := map[int]AttemptRow{}
		prev := -1
		for _, a := range b.Attempts {
			if a.Shard <= prev || a.Shard < 0 || a.Shard >= p.Shards || a.PID < 0 || (a.State != "VERIFIED" && a.State != "FAILED") || a.State == "VERIFIED" && a.PID == 0 {
				return bad(fmt.Errorf("ATTEMPT_ORDER"))
			}
			if _, ok := old[a.Shard]; ok {
				return bad(fmt.Errorf("ATTEMPT_ADOPT_CONFLICT"))
			}
			attempts[a.Shard] = a
			prev = a.Shard
		}
		prev = -1
		allowed := map[string]bool{"plan.json": true, "closed.json": true}
		for _, r := range b.Fresh {
			a, ok := attempts[r.Shard]
			if r.Shard <= prev || !ok || a.State != "VERIFIED" {
				return bad(fmt.Errorf("ARTIFACT_COVERAGE"))
			}
			var x Artifact
			if err = readStored(artifactPath(dir, r.Shard), &x); err != nil {
				return bad(err)
			}
			if x.Digest != r.Digest || x.Body.PID != a.PID || verifyArtifact(g, r.Shard, x, ref) != nil {
				return bad(fmt.Errorf("ARTIFACT_BINDING"))
			}
			fresh[r.Shard] = x
			allowed[filepath.Base(artifactPath(dir, r.Shard))] = true
			prev = r.Shard
		}
		for i, a := range attempts {
			if _, ok := fresh[i]; ok != (a.State == "VERIFIED") {
				return bad(fmt.Errorf("ATTEMPT_COVERAGE"))
			}
		}
		if b.State == "SUCCESS" {
			r, err := compose(g, old, fresh, ref)
			if err != nil || b.Result != r.Digest {
				return bad(fmt.Errorf("RESULT_BINDING"))
			}
			var stored Recovered
			if err = readStored(filepath.Join(dir, "result.json"), &stored); err != nil || !sameBytes(r, stored) {
				return bad(fmt.Errorf("RESULT_FILE"))
			}
			allowed["result.json"] = true
		} else if b.Result != "" {
			return bad(fmt.Errorf("FAILED_HAS_RESULT"))
		}
		fs, err := os.ReadDir(dir)
		if err != nil {
			return bad(err)
		}
		for _, f := range fs {
			if !allowed[f.Name()] || f.IsDir() {
				return bad(fmt.Errorf("UNEXPECTED_GENERATION_ENTRY"))
			}
		}
		h = append(h, HistoryEntry{g, c, fresh})
	}
	return p, h, nil
}

// joined is true only when no child was started or OS Wait returned a process state.
// The local worker is trusted not to spawn descendants; no remote quiescence proof.
type observedLaunch func(context.Context, WorkerRequest) (Reply, int, bool, error)

func observeChild(exe string, args, env []string) observedLaunch {
	return func(ctx context.Context, w WorkerRequest) (Reply, int, bool, error) {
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
			return Reply{}, 0, cmd.Process == nil, err
		}
		pid := cmd.Process.Pid
		err := cmd.Wait()
		joined := cmd.ProcessState != nil
		if err != nil {
			return Reply{}, pid, joined, fmt.Errorf("CHILD_WAIT: %w", err)
		}
		var r Reply
		if err = readCanonical(&out.b, &r, maxWire); err != nil {
			return Reply{}, pid, joined, err
		}
		return r, pid, joined, nil
	}
}

// closed=true means a durable logical closure exists, including an orderly failed run.
func runGeneration(ctx context.Context, root string, g Generation, h []HistoryEntry, launch observedLaunch) (bool, error) {
	e := g.Body.Envelope
	q := e.Body.Request
	dir := epochDir(root, q.Epoch)
	if err := os.Mkdir(dir, 0700); err != nil {
		return false, err
	}
	if err := syncDir(root); err != nil {
		return false, err
	}
	if err := immutable(filepath.Join(dir, "plan.json"), g); err != nil {
		return false, err
	}
	ref := reference(q.N)
	old := adopted(g, h)
	fresh := map[int]Artifact{}
	b := ClosedBody{Generation: g.Digest, State: "FAILED", Attempts: []AttemptRow{}, Fresh: []ArtifactRef{}}
	var failed error
	for start := 0; start < q.Shards; start += q.Workers {
		if failed = ctx.Err(); failed != nil {
			break
		}
		end := start + q.Workers
		if end > q.Shards {
			end = q.Shards
		}
		type observation struct {
			used, joined bool
			r            Reply
			pid          int
			err          error
		}
		obs := make([]observation, end-start)
		var wg sync.WaitGroup
		for i := start; i < end; i++ {
			if _, ok := old[i]; ok {
				continue
			}
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				r, pid, joined, err := launch(ctx, WorkerRequest{e, e.Body.Jobs[i]})
				obs[i-start] = observation{true, joined, r, pid, err}
			}(i)
		}
		wg.Wait()
		for _, o := range obs {
			if o.used && !o.joined {
				return false, fmt.Errorf("UNCONFIRMED_CHILD_TERMINATION")
			}
		}
		for k, o := range obs {
			if !o.used {
				continue
			}
			i := start + k
			j := e.Body.Jobs[i]
			err := o.err
			if err == nil {
				err = checkReply(e, j, o.r, o.pid, ref)
			}
			row := AttemptRow{i, o.pid, "FAILED"}
			if err != nil {
				if failed == nil {
					failed = err
				}
			} else {
				ab := ArtifactBody{g.Digest, e.Digest, j, verifier, o.pid, o.r.Bitmap, o.r.BitmapSHA}
				a := Artifact{ab, digest(canonical(ab))}
				if err = immutable(artifactPath(dir, i), a); err != nil {
					return false, err
				}
				fresh[i] = a
				b.Fresh = append(b.Fresh, ArtifactRef{i, a.Digest})
				row.State = "VERIFIED"
			}
			b.Attempts = append(b.Attempts, row)
		}
		if failed != nil {
			break
		}
	}
	if failed == nil {
		failed = ctx.Err()
	}
	if failed == nil {
		r, err := compose(g, old, fresh, ref)
		if err != nil {
			return false, err
		}
		if err = immutable(filepath.Join(dir, "result.json"), r); err != nil {
			return false, err
		}
		b.State = "SUCCESS"
		b.Result = r.Digest
	}
	c := Closed{b, digest(canonical(b))}
	if err := immutable(filepath.Join(dir, "closed.json"), c); err != nil {
		return false, err
	}
	return true, failed
}
func fieldStart(ctx context.Context, root string, p FieldPolicy, q Request, e Envelope, launch observedLaunch) error {
	g, err := buildGeneration(p, nil, q, e, Adoption{"", e.Digest, []ArtifactRef{}})
	if err != nil {
		return err
	}
	if err = os.Mkdir(root, 0700); err != nil {
		return err
	}
	if err = acquire(root); err != nil {
		return err
	}
	if err = syncDir(filepath.Dir(root)); err != nil {
		return err
	}
	if err = immutable(filepath.Join(root, "field.json"), p); err != nil {
		return err
	}
	closed, err := runGeneration(ctx, root, g, nil, launch)
	if closed {
		if x := release(root); x != nil {
			return x
		}
	}
	return err
}
func fieldNext(ctx context.Context, root string, q Request, e Envelope, a Adoption, launch observedLaunch) error {
	if err := acquire(root); err != nil {
		return err
	}
	p, h, err := readHistory(root)
	if err != nil {
		_ = release(root)
		return err
	}
	g, err := buildGeneration(p, h, q, e, a)
	if err != nil {
		_ = release(root)
		return err
	}
	closed, err := runGeneration(ctx, root, g, h, launch)
	if closed {
		if x := release(root); x != nil {
			return x
		}
	}
	return err
}
func fieldRead(root string) (FieldPolicy, []HistoryEntry, error) {
	if err := acquire(root); err != nil {
		return FieldPolicy{}, nil, err
	}
	p, h, err := readHistory(root)
	if x := release(root); x != nil {
		return p, nil, x
	}
	return p, h, err
}
func suggest(root string, q Request, e Envelope) (Adoption, error) {
	p, h, err := fieldRead(root)
	if err != nil {
		return Adoption{}, err
	}
	a := Adoption{last(h).End.Digest, e.Digest, append([]ArtifactRef{}, last(h).End.Body.Fresh...)}
	_, err = buildGeneration(p, h, q, e, a)
	return a, err
}
