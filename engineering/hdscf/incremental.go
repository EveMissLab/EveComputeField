package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// Experimental process-local acceleration. No trusted disk snapshot, metadata-only
// cache hit, or skipping a record. The caller holds the original authority lock.
// Only ONE root's most recent prefix is retained, within fixed memory bounds.
const maxReplayCacheBytes = 8 << 20

type verifiedRecord struct {
	raw  []byte
	head string
}
type replayMemo struct {
	root    string
	config  []byte
	records []verifiedRecord
	state   []byte
}

var replayCache struct {
	sync.Mutex
	memo          replayMemo
	hits, applied int64
}

func rawAuthorityFile(p string) ([]byte, error) {
	st, err := os.Lstat(p)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, fmt.Errorf("AUTH_NOT_REGULAR")
	}
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxAuthorityWire+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxAuthorityWire {
		return nil, fmt.Errorf("WIRE_LIMIT")
	}
	return b, nil
}

func replayIncremental(root string) (*authorityState, error) {
	return replayIncrementalLimit(root, maxReplayCacheBytes)
}

func replayIncrementalLimit(root string, limit int) (*authorityState, error) {
	replayCache.Lock()
	defer replayCache.Unlock()
	// A failed primary validation discards the memo. Never persist cached trust.
	old := replayCache.memo
	replayCache.memo = replayMemo{}
	raw, err := rawAuthorityFile(filepath.Join(root, "config.json"))
	if err != nil {
		return nil, err
	}
	var c AuthorityConfig
	if err = readCanonical(bytes.NewReader(raw), &c, maxAuthorityWire); err != nil {
		return nil, err
	}
	if !goodAuthorityConfig(c) {
		return nil, fmt.Errorf("AUTH_CONFIG_INVALID")
	}
	names, err := authorityNames(root, c)
	if err != nil {
		return nil, err
	}
	// Large histories use the unmodified full verifier, not an incomplete proof.
	// Bound before retaining records; the per-file read itself is bounded as before.
	total := len(raw)
	records := make([]verifiedRecord, 0, len(names))
	for i, n := range names {
		if n != recordName(i+1) {
			return nil, fmt.Errorf("AUTH_JOURNAL_GAP")
		}
		b, e := rawAuthorityFile(filepath.Join(root, n))
		if e != nil {
			return nil, e
		}
		total += len(b)
		if total > limit {
			return replayAuthorityFull(root)
		}
		records = append(records, verifiedRecord{raw: b})
	}
	s := &authorityState{Config: c, Head: digest(raw), Entries: []AuthorityEntry{}}
	start := 0
	matched := false
	if old.root == root && bytes.Equal(old.config, raw) && len(old.records) <= len(records) && old.state != nil {
		match := true
		for i, r := range old.records {
			if !bytes.Equal(r.raw, records[i].raw) {
				match = false
				break
			}
		}
		if match {
			// The snapshot is produced only from a successful full/suffix replay; decode
			// into a fresh state so callback mutations cannot alias cached state.
			var v authorityState
			if err = json.Unmarshal(old.state, &v); err != nil {
				return nil, err
			}
			if v.Seq != len(old.records) || !sameBytes(v.Config, c) {
				return nil, fmt.Errorf("CACHE_INTERNAL_STATE")
			}
			s = &v
			start = v.Seq
			replayCache.hits++
			matched = true
			for i, r := range old.records {
				records[i].head = r.head
			}
		}
	}
	for i := start; i < len(records); i++ {
		var r AuthorityRecord
		if err = readCanonical(bytes.NewReader(records[i].raw), &r, maxAuthorityWire); err != nil {
			return nil, err
		}
		if !sameBytes(r, authorityRecord(s, r.Body.Event)) {
			return nil, fmt.Errorf("AUTH_CHAIN")
		}
		if err = applyAuthority(s, r.Body.Event); err != nil {
			return nil, fmt.Errorf("AUTH_REPLAY %d: %w", i+1, err)
		}
		replayCache.applied++
		s.Seq = r.Body.Seq
		s.Head = r.Digest
		records[i].head = r.Digest
		if isJournalProtocol(c.Protocol) && s.Seq+journalHeadroom(s) > maxAuthorityRecords {
			return nil, fmt.Errorf("JOURNAL_HEADROOM")
		}
	}
	// Keep raw witnesses for this locked anchor comparison. The callback receives
	// neither these nor any cached pointers. A separate snapshot owns its bytes.
	s.verifiedPrefix = records
	if matched && start == len(records) {
		if total+len(old.state) <= limit {
			replayCache.memo = old
		}
		return s, nil
	}
	state := canonical(s)
	if total+len(state) <= limit {
		keep := make([]verifiedRecord, len(records))
		for i, r := range records {
			keep[i] = verifiedRecord{bytes.Clone(r.raw), r.head}
		}
		replayCache.memo = replayMemo{root, bytes.Clone(raw), keep, state}
	}
	return s, nil
}

func compareAnchorPrefix(path string, s *authorityState) error {
	// checkAnchor has already checked complete inventories and both locks.
	configSHA := digest(canonical(s.Config))
	for i, r := range s.verifiedPrefix {
		b, err := rawAuthorityFile(filepath.Join(path, recordName(i+1)))
		if err != nil {
			return err
		}
		if !bytes.Equal(b, r.raw) {
			return fmt.Errorf("ANCHOR_FORK")
		}
		b, err = rawAuthorityFile(filepath.Join(path, commitName(i+1)))
		if err != nil {
			return err
		}
		want := AnchorCommit{configSHA, i + 1, r.head}
		if !bytes.Equal(b, canonical(want)) {
			return fmt.Errorf("ANCHOR_COMMIT_MISMATCH")
		}
	}
	return nil
}
