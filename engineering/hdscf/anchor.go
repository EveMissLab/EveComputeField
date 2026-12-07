package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// An independent *directory* in the trusted local storage model. Not a TPM,
// remote witness, independent failure domain, or defense against the same UID.
type AnchorBinding struct {
	Root string `json:"root"`
	Path string `json:"path"`
}
type AnchorCommit struct {
	ConfigSHA string `json:"config_sha256"`
	Seq       int    `json:"seq"`
	Head      string `json:"head"`
}

func validAnchorBinding(b AnchorBinding) bool {
	if !filepath.IsAbs(b.Root) || !filepath.IsAbs(b.Path) || filepath.Clean(b.Root) != b.Root || filepath.Clean(b.Path) != b.Path || b.Root == b.Path {
		return false
	}
	// Neither directory can be contained in the other.
	for _, p := range [][2]string{{b.Root, b.Path}, {b.Path, b.Root}} {
		rel, err := filepath.Rel(p[0], p[1])
		if err != nil || rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
			return false
		}
	}
	return true
}
func realPath(p string) error {
	abs, err := filepath.Abs(p)
	if err != nil {
		return err
	}
	r, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return err
	}
	if r != abs {
		return fmt.Errorf("ANCHOR_PATH_ALIAS")
	}
	return nil
}
func initAnchored(root, anchor string, settings AuthoritySettings) error {
	if err := authoritySupported(); err != nil {
		return err
	}
	var err error
	if root, err = filepath.Abs(root); err != nil {
		return err
	}
	if anchor, err = filepath.Abs(anchor); err != nil {
		return err
	}
	b := AnchorBinding{root, anchor}
	if !validAnchorBinding(b) {
		return fmt.Errorf("ANCHOR_PATH")
	}
	for _, p := range []string{root, anchor} {
		if err = realPath(filepath.Dir(p)); err != nil {
			return err
		}
		if _, e := os.Lstat(p); !os.IsNotExist(e) {
			return fmt.Errorf("ANCHOR_GENESIS_EXISTS: %s", p)
		}
	}
	var nonce [16]byte
	if _, err = rand.Read(nonce[:]); err != nil {
		return err
	}
	c := AuthorityConfig{Protocol: anchoredAuthorityProtocol, ID: hex.EncodeToString(nonce[:]), Settings: settings, Anchor: &b}
	if !goodAuthorityConfig(c) {
		return fmt.Errorf("ANCHOR_CONFIG")
	}
	// Anchor genesis first. A partial init is never automatically replaced.
	if err = createAuthorityRoot(anchor, c); err != nil {
		return err
	}
	return createAuthorityRoot(root, c)
}
func lockBoundAnchor(root string, c AuthorityConfig) (func(), error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if c.Anchor == nil || abs != c.Anchor.Root || !validAnchorBinding(*c.Anchor) {
		return nil, fmt.Errorf("ANCHOR_ROOT_SCOPE")
	}
	if err = realPath(abs); err != nil {
		return nil, err
	}
	if err = realPath(c.Anchor.Path); err != nil {
		return nil, err
	}
	// Even with distinct path strings, an alias of the same lock inode would
	// deadlock when trying to acquire the second exclusive flock.
	for _, pair := range [][2]string{{abs, c.Anchor.Path}, {filepath.Join(abs, "AUTHORITY.LOCK"), filepath.Join(c.Anchor.Path, "AUTHORITY.LOCK")}} {
		x, e := os.Lstat(pair[0])
		if e != nil {
			return nil, e
		}
		y, e := os.Lstat(pair[1])
		if e != nil {
			return nil, e
		}
		if os.SameFile(x, y) {
			return nil, fmt.Errorf("ANCHOR_STORAGE_ALIAS")
		}
	}
	unlock, err := lockAuthority(c.Anchor.Path)
	if err != nil {
		return nil, err
	}
	var a AuthorityConfig
	if err = readAuthorityFile(filepath.Join(c.Anchor.Path, "config.json"), &a); err != nil || !sameBytes(c, a) {
		unlock()
		return nil, fmt.Errorf("ANCHOR_CONFIG_MISMATCH")
	}
	return unlock, nil
}
func commitName(n int) string { return fmt.Sprintf("commit-%06d.json", n) }
func anchorCommit(c AuthorityConfig, r AuthorityRecord) AnchorCommit {
	return AnchorCommit{digest(canonical(c)), r.Body.Seq, r.Digest}
}
func anchorInventory(path string) (int, int, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0, 0, err
	}
	records, commits := map[int]bool{}, map[int]bool{}
	for _, e := range entries {
		n := e.Name()
		if !e.Type().IsRegular() {
			return 0, 0, fmt.Errorf("ANCHOR_ENTRY")
		}
		if n == "config.json" || n == "AUTHORITY.LOCK" || strings.HasPrefix(n, ".pending-") {
			continue
		}
		var pre string
		var m map[int]bool
		var name func(int) string
		if strings.HasPrefix(n, "txn-") {
			pre = "txn-"
			m = records
			name = recordName
		} else if strings.HasPrefix(n, "commit-") {
			pre = "commit-"
			m = commits
			name = commitName
		} else {
			return 0, 0, fmt.Errorf("ANCHOR_ENTRY")
		}
		k, err := strconv.Atoi(strings.TrimSuffix(strings.TrimPrefix(n, pre), ".json"))
		if err != nil || k < 1 || k > maxAuthorityRecords || n != name(k) {
			return 0, 0, fmt.Errorf("ANCHOR_NAME")
		}
		m[k] = true
	}
	for _, m := range []map[int]bool{records, commits} {
		for i := 1; i <= len(m); i++ {
			if !m[i] {
				return 0, 0, fmt.Errorf("ANCHOR_GAP")
			}
		}
	}
	if len(commits) > len(records) || len(records) > len(commits)+1 {
		return 0, 0, fmt.Errorf("ANCHOR_ORDER")
	}
	return len(records), len(commits), nil
}

// Caller holds both locks (primary then witness). All regular operations fail
// closed on a pending intent. Only explicit repair can finish the exact event.
func checkAnchor(root string, s *authorityState, repair bool) (*authorityState, error) {
	path := s.Config.Anchor.Path
	prepared, committed, err := anchorInventory(path)
	if err != nil {
		return nil, err
	}
	if s.Seq < committed {
		return nil, fmt.Errorf("ANCHOR_ROLLBACK")
	}
	if s.Seq > prepared {
		return nil, fmt.Errorf("ANCHOR_BEHIND")
	}
	// A clean history can compare raw canonical bytes against the just-validated
	// primary records. Pending repair retains the full original verifier.
	if incrementalEnabled && prepared == committed && s.Seq == prepared && len(s.verifiedPrefix) == prepared {
		if err := compareAnchorPrefix(path, s); err != nil {
			return nil, err
		}
		if err := syncDir(path); err != nil {
			return nil, err
		}
		return s, nil
	}
	var pending AuthorityRecord
	for i := 1; i <= prepared; i++ {
		var a AuthorityRecord
		if err = readAuthorityFile(filepath.Join(path, recordName(i)), &a); err != nil {
			return nil, err
		}
		if a.Body.Seq != i || a.Digest != digest(canonical(a.Body)) {
			return nil, fmt.Errorf("ANCHOR_RECORD")
		}
		if i <= s.Seq {
			var r AuthorityRecord
			if err = readAuthorityFile(filepath.Join(root, recordName(i)), &r); err != nil {
				return nil, err
			}
			if !sameBytes(a, r) {
				return nil, fmt.Errorf("ANCHOR_FORK")
			}
		}
		if i <= committed {
			var c AnchorCommit
			if err = readAuthorityFile(filepath.Join(path, commitName(i)), &c); err != nil {
				return nil, err
			}
			if c != anchorCommit(s.Config, a) {
				return nil, fmt.Errorf("ANCHOR_COMMIT_MISMATCH")
			}
		} else {
			pending = a
		}
	}
	if err = syncDir(path); err != nil {
		return nil, err
	}
	if prepared == committed {
		return s, nil
	}
	if !repair {
		return nil, fmt.Errorf("ANCHOR_PENDING_RECONCILE")
	}
	if s.Seq == committed {
		// Validate full intended next event with the ordinary reducer and headroom.
		if !sameBytes(pending, authorityRecord(s, pending.Body.Event)) {
			return nil, fmt.Errorf("ANCHOR_PENDING_CHAIN")
		}
		if err = applyAuthority(s, pending.Body.Event); err != nil {
			return nil, err
		}
		if prepared+journalHeadroom(s) > maxAuthorityRecords {
			return nil, fmt.Errorf("ANCHOR_HEADROOM")
		}
		if err = publishAuthority(root, pending, nil); err != nil {
			return nil, err
		}
	} else if err = syncDir(root); err != nil {
		return nil, err
	}
	// Never turn an unprepared suffix into a commit. The prepared event was
	// already authorized before publication; reconciliation performs no dispatch.
	if err = publishValue(path, commitName(prepared), anchorCommit(s.Config, pending), nil); err != nil {
		return nil, err
	}
	return replayAuthority(root)
}
func phaseHook(h func(string), prefix string) func(string) {
	if h == nil {
		return nil
	}
	return func(s string) { h(prefix + "-" + s) }
}
func publishAnchored(root string, c AuthorityConfig, r AuthorityRecord, hook func(string)) error {
	path := c.Anchor.Path
	if err := publishAuthority(path, r, phaseHook(hook, "PREPARE")); err != nil {
		return err
	}
	if err := publishAuthority(root, r, phaseHook(hook, "LEDGER")); err != nil {
		return err
	}
	return publishValue(path, commitName(r.Body.Seq), anchorCommit(c, r), phaseHook(hook, "COMMIT"))
}
func reconcileAnchor(root string) error {
	return withAuthorityMode(root, true, func(s *authorityState) error { return nil })
}
func anchorCLI(args []string) error {
	if len(args) == 4 && args[0] == "authority-anchor-init" {
		var s AuthoritySettings
		if err := readFile(args[3], &s); err != nil {
			return err
		}
		return initAnchored(args[1], args[2], s)
	}
	if len(args) == 2 && args[0] == "authority-anchor-reconcile" {
		return reconcileAnchor(args[1])
	}
	return fmt.Errorf("usage: authority-anchor-init ROOT ANCHOR SETTINGS | authority-anchor-reconcile ROOT")
}

// The managed build is provisioned by an administrator after genesis. Linker
// pins are static strings, not environment overrides or CLI-controlled settings.
var managedRoot, managedAnchor, managedConfigSHA string

func managedConfigured() bool {
	if !validAnchorBinding(AnchorBinding{managedRoot, managedAnchor}) {
		return false
	}
	b, err := hex.DecodeString(managedConfigSHA)
	return err == nil && len(b) == 32 && hex.EncodeToString(b) == managedConfigSHA
}
func managedScope(root string, c AuthorityConfig) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if !managedConfigured() || c.Protocol != anchoredAuthorityProtocol || c.Anchor == nil || abs != managedRoot || c.Anchor.Root != managedRoot || c.Anchor.Path != managedAnchor || digest(canonical(c)) != managedConfigSHA {
		return fmt.Errorf("MANAGED_AUTHORITY_SCOPE")
	}
	return nil
}

// Explicit allowlist for the managed executable, not an OS security sandbox.
func managedCommand(s string) bool {
	switch s {
	case "authority-anchor-reconcile", "authority-journal-plan-prime", "authority-journal-plan-dag", "authority-journal-plan-matrix", "authority-journal-choose-matrix", "authority-journal-proposal-route", "authority-journal-proposal-evaluate", "authority-journal-proposal-review", "authority-journal-proposal-reserve", "authority-journal-proposal-stub", "authority-journal-intent-preview", "authority-journal-intent-reserve", "authority-journal-suggest", "authority-journal-reserve", "authority-journal-run", "authority-journal-inspect", "authority-journal-verify", "authority-journal-worker", "authority-status", "authority-tick", "authority-cancel", "authority-fence", "authority-recover", "authority-export", "authority-checkpoint", "authority-verify-checkpoint", "verify", "dag-verify":
		return true
	}
	return false
}
