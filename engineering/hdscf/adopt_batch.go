package main

import "fmt"

// v4 extension: consecutive pre-approved ADOPTs only. Each original proof is
// separately reduced on a private copy. No mixed event types or partial commit.
// Default writer does not emit this extension; older binaries fail closed on it.
func applyAdoptBatch(s *authorityState, a AuthorityEvent) error {
	if s.Config.Protocol != anchoredAuthorityProtocol || a.Kind != "ADOPT_BATCH" || a.Attempt != nil || a.Reserve != nil || a.Tick != 0 || a.Completion != nil || !validFence(a.Fence) || len(a.Batch) < 2 || len(a.Batch) > 8 {
		return fmt.Errorf("ADOPT_BATCH_SHAPE")
	}
	next := *s
	next.Entries = append([]AuthorityEntry(nil), s.Entries...)
	for i := range next.Entries {
		next.Entries[i].Attempts = append([]AttemptEntry(nil), s.Entries[i].Attempts...)
	}
	for i, x := range a.Batch {
		if i > 0 && x.Index != a.Batch[i-1].Index+1 {
			return fmt.Errorf("ADOPT_BATCH_ORDER")
		}
		v := x
		if err := applyAttempt(&next, AuthorityEvent{Kind: "ADOPT", Grant: a.Grant, Fence: a.Fence, Attempt: &v}); err != nil {
			return fmt.Errorf("ADOPT_BATCH_ITEM %d: %w", i, err)
		}
	}
	*s = next
	return nil
}
