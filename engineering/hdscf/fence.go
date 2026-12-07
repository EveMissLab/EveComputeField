package main

import (
	"encoding/hex"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

// The record binds one execution to one stable Linux lock inode and a random token.
// The token is an identity, not a secret or a signature.
type ExecutionFence struct {
	Token    string `json:"token"`
	Device   uint64 `json:"device"`
	Inode    uint64 `json:"inode"`
	StartSeq int    `json:"start_seq"`
}
type FenceMarker struct {
	Authority      string `json:"authority"`
	Grant          string `json:"grant"`
	EnvelopeDigest string `json:"envelope_digest"`
	Token          string `json:"token"`
}

func validFence(f *ExecutionFence) bool {
	if f == nil || f.Inode == 0 || f.StartSeq < 1 || f.StartSeq > maxAuthorityRecords {
		return false
	}
	b, e := hex.DecodeString(f.Token)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == f.Token
}
func fenceName(g string) string { return "fence-" + g + ".lock" }
func validFenceName(n, id string) bool {
	pre := "fence-" + id + ":"
	if !strings.HasPrefix(n, pre) || !strings.HasSuffix(n, ".lock") {
		return false
	}
	p := strings.TrimSuffix(strings.TrimPrefix(n, pre), ".lock")
	i, e := strconv.Atoi(p)
	return e == nil && i >= 1 && i <= maxAuthorityRecords && fmt.Sprintf("%06d", i) == p
}
func applyFenced(s *authorityState, a AuthorityEvent) error {
	if a.Reserve != nil || a.Tick != 0 || !validFence(a.Fence) || (a.Kind != "FINISH" && a.Completion != nil) {
		return fmt.Errorf("FENCE_EVENT_SHAPE")
	}
	e := s.entry(a.Grant)
	if e == nil {
		return fmt.Errorf("AUTH_GRANT")
	}
	switch a.Kind {
	case "START":
		if e.State != "RESERVED" || s.Tick >= e.Reservation.Until || a.Fence.StartSeq != s.Seq+1 {
			return fmt.Errorf("AUTH_START_STATE")
		}
		for _, v := range s.Entries {
			if v.Fence != nil && (v.Fence.Token == a.Fence.Token || (v.Fence.Device == a.Fence.Device && v.Fence.Inode == a.Fence.Inode)) {
				return fmt.Errorf("FENCE_ID_REUSE")
			}
		}
		e.Fence = a.Fence
		e.State = "ACTIVE"
		return nil
	case "FENCE":
		if e.State != "ACTIVE" || e.Fence == nil || *e.Fence != *a.Fence {
			return fmt.Errorf("FENCE_STATE")
		}
		e.State = "STOPPING"
		return nil
	case "RECOVER":
		if e.State != "STOPPING" || e.Fence == nil || *e.Fence != *a.Fence {
			return fmt.Errorf("FENCE_RECOVER_STATE")
		}
		e.State = "RECOVERED"
		return nil
	case "FINISH":
		if (e.State != "ACTIVE" && e.State != "STOPPING") || e.Fence == nil || *e.Fence != *a.Fence {
			return fmt.Errorf("AUTH_FINISH_STATE")
		}
		if e.State == "STOPPING" && (a.Completion == nil || a.Completion.Outcome != "FAILED" || a.Completion.Reason != "FENCED") {
			return fmt.Errorf("FENCE_FINISH_STATE")
		}
		var err error
		if a.Completion != nil && a.Completion.Resident != nil && s.Config.Protocol != anchoredAuthorityProtocol {
			return fmt.Errorf("RESIDENT_V4_REQUIRED")
		}
		if isJournalProtocol(s.Config.Protocol) {
			err = validateJournalCompletion(e, a.Completion, s.Tick)
		} else {
			err = validateCompletion(e, a.Completion, s.Tick)
		}
		if err != nil {
			return err
		}
		e.State = a.Completion.Outcome
		e.Completion = a.Completion
		return nil
	}
	return fmt.Errorf("FENCE_EVENT_KIND")
}

// External checkpoints are caller-held witnesses, not an automatic anti-rollback service.
type AuthorityCheckpoint struct {
	Authority string `json:"authority"`
	ConfigSHA string `json:"config_sha256"`
	Seq       int    `json:"seq"`
	Head      string `json:"head"`
}

func checkpointAuthority(root string) (AuthorityCheckpoint, error) {
	var c AuthorityCheckpoint
	err := withAuthority(root, func(s *authorityState) error {
		c = AuthorityCheckpoint{s.Config.ID, digest(canonical(s.Config)), s.Seq, s.Head}
		return nil
	})
	return c, err
}
func verifyCheckpoint(root string, c AuthorityCheckpoint) error {
	return withAuthority(root, func(s *authorityState) error {
		if c.Authority != s.Config.ID || c.ConfigSHA != digest(canonical(s.Config)) || c.Seq < 0 || c.Seq > s.Seq {
			return fmt.Errorf("CHECKPOINT_ROLLBACK_OR_SCOPE")
		}
		head := c.ConfigSHA
		if c.Seq > 0 {
			var r AuthorityRecord
			if err := readAuthorityFile(filepath.Join(root, recordName(c.Seq)), &r); err != nil {
				return err
			}
			head = r.Digest
		}
		if head != c.Head {
			return fmt.Errorf("CHECKPOINT_FORK")
		}
		return nil
	})
}
