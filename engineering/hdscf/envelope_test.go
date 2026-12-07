package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func mustPlan(t *testing.T, q Request) Envelope {
	t.Helper()
	e, err := Build(q)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
func copyJSON[T any](x T) T {
	var y T
	if err := json.Unmarshal(canonical(x), &y); err != nil {
		panic(err)
	}
	return y
}
func TestEnvelopeMutations(t *testing.T) {
	q := sampleRequest()
	e := mustPlan(t, q)
	cases := []struct {
		name   string
		change func(*Body)
	}{
		{"protocol", func(b *Body) { b.Protocol = "other" }}, {"contract", func(b *Body) { b.Request.Contract = "other" }},
		{"input", func(b *Body) { b.Input = "other" }}, {"field", func(b *Body) { b.Request.Field = "other" }},
		{"epoch", func(b *Body) { b.Request.Epoch++ }}, {"execution", func(b *Body) { b.Request.Execution = "other" }},
		{"range", func(b *Body) { b.Request.N++ }}, {"shard-count", func(b *Body) { b.Request.Shards-- }},
		{"workers", func(b *Body) { b.Request.Workers-- }}, {"deadline", func(b *Body) { b.Request.MaxPhases++ }},
		{"budget", func(b *Body) { b.Request.AllInBudget++ }}, {"catalog", func(b *Body) { b.Catalog.Revision++ }},
		{"catalog-capacity", func(b *Body) { b.Catalog.WorkerSlots++ }}, {"policy", func(b *Body) { b.Policy = "other" }},
		{"verifier", func(b *Body) { b.Verifier = "other" }}, {"backend", func(b *Body) { b.Backend = "other" }},
		{"phases", func(b *Body) { b.Phases++ }}, {"omitted-job", func(b *Body) { b.Jobs = b.Jobs[1:] }},
		{"duplicate-job", func(b *Body) { b.Jobs[1] = b.Jobs[0] }}, {"job-execution", func(b *Body) { b.Jobs[1].Execution = "other" }},
		{"job-epoch", func(b *Body) { b.Jobs[1].Epoch++ }}, {"job-attempt", func(b *Body) { b.Jobs[1].Attempt = "old" }},
		{"job-grant", func(b *Body) { b.Jobs[1].Grant = "old" }}, {"job-range", func(b *Body) { b.Jobs[1].Lo++ }},
		{"job-phase", func(b *Body) { b.Jobs[1].Phase++ }}, {"job-slot", func(b *Body) { b.Jobs[1].Slot++ }},
		{"omitted-claim", func(b *Body) { b.Claims = b.Claims[1:] }}, {"duplicate-claim", func(b *Body) { b.Claims[1] = b.Claims[0] }},
		{"owner", func(b *Body) { b.Claims[0].Owner = "other" }}, {"shifted-vector", func(b *Body) { v := b.Claims[0].Slots; v[0], v[1] = v[1], v[0] }},
		{"understated-charge", func(b *Body) {
			b.Charges.Execution = 0
			b.Charges.Total = b.Charges.Planning + b.Charges.Verification + b.Charges.Cleanup
		}},
		{"planning-omitted", func(b *Body) { b.Charges.Total -= b.Charges.Planning; b.Charges.Planning = 0 }},
		{"cleanup-omitted", func(b *Body) { b.Charges.Total -= b.Charges.Cleanup; b.Charges.Cleanup = 0 }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			bad := copyJSON(e)
			c.change(&bad.Body)
			bad.Digest = digest(canonical(bad.Body))
			calls := 0
			r, err := execute(context.Background(), q, bad, func(context.Context, WorkerRequest) (Reply, int, error) {
				calls++
				return Reply{}, 0, fmt.Errorf("SHOULD_NOT_LAUNCH")
			})
			if err == nil || r != nil || calls != 0 {
				t.Fatalf("accepted or launched: %v %d", err, calls)
			}
		})
	}
	t.Run("bad-digest", func(t *testing.T) {
		bad := copyJSON(e)
		bad.Digest = "0"
		if Bind(q, bad) == nil {
			t.Fatal("accepted")
		}
	})
}
func TestBudgetAndDomain(t *testing.T) {
	q := sampleRequest()
	q.AllInBudget = 29
	if _, err := Build(q); err != nil {
		t.Fatal(err)
	}
	q.AllInBudget = 28
	if _, err := Build(q); err == nil || err.Error() != "ALL_IN_BUDGET" {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name   string
		change func(*Request)
	}{
		{"zero-epoch", func(q *Request) { q.Epoch = 0 }}, {"bad-id", func(q *Request) { q.Execution = "../bad" }}, {"unsupported-contract", func(q *Request) { q.Contract = "float" }}, {"n-over-limit", func(q *Request) { q.N = maxN + 1 }}, {"empty-shard", func(q *Request) { q.N = 2 }}, {"zero-worker", func(q *Request) { q.Workers = 0 }}, {"worker-over-limit", func(q *Request) { q.Workers = 5 }}, {"deadline-too-short", func(q *Request) { q.MaxPhases = 4 }}, {"negative-budget", func(q *Request) { q.AllInBudget = -1 }},
	} {
		t.Run(c.name, func(t *testing.T) {
			q := sampleRequest()
			c.change(&q)
			if _, err := Build(q); err == nil {
				t.Fatal("accepted")
			}
		})
	}
}
func TestCanonicalWire(t *testing.T) {
	q := sampleRequest()
	b := canonical(q)
	var got Request
	if err := readCanonical(bytes.NewReader(b), &got, maxWire); err != nil || got != q {
		t.Fatal(err)
	}
	for _, c := range []struct{ name, data string }{{"duplicate", strings.Replace(string(b), `"epoch":1`, `"epoch":1,"epoch":1`, 1)}, {"unknown", strings.Replace(string(b), `"epoch":1`, `"epoch":1,"extra":0`, 1)}, {"trailing", string(b) + "{}"}, {"whitespace", string(b) + "\n"}, {"null", "null"}, {"float", strings.Replace(string(b), `"epoch":1`, `"epoch":1.0`, 1)}} {
		t.Run(c.name, func(t *testing.T) {
			var x Request
			if readCanonical(strings.NewReader(c.data), &x, maxWire) == nil {
				t.Fatal("accepted")
			}
		})
	}
	if readCanonical(bytes.NewReader(b), &got, len(b)-1) == nil {
		t.Fatal("limit")
	}
}
func TestFinitePartitions(t *testing.T) {
	count := 0
	for n := 2; n <= 64; n++ {
		for shards := 1; shards <= 8 && shards <= n; shards++ {
			for workers := 1; workers <= 4 && workers <= shards; workers++ {
				q := sampleRequest()
				q.N = n
				q.Shards = shards
				q.Workers = workers
				q.MaxPhases = 11
				q.AllInBudget = 100
				e := mustPlan(t, q)
				if err := Bind(q, e); err != nil {
					t.Fatal(err)
				}
				last := 0
				out := []byte{}
				for i, j := range e.Body.Jobs {
					if j.Lo != last || j.Hi <= j.Lo || j.Shard != i {
						t.Fatal("coverage")
					}
					last = j.Hi
					out = append(out, segment(j)...)
				}
				if last != n || len(out) != n {
					t.Fatal("length")
				}
				for i, b := range out {
					prime := i >= 2
					for d := 2; d*d <= i; d++ {
						if i%d == 0 {
							prime = false
							break
						}
					}
					if (b == 0) != prime {
						t.Fatalf("n=%d i=%d", n, i)
					}
				}
				if !bytes.Equal(out, reference(n)) {
					t.Fatal("reference")
				}
				count++
			}
		}
	}
	t.Logf("finite_partition_cases=%d", count)
}
