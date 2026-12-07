//go:build linux

package main

func journalAdoptBatch(ss *fenceSession, xs []AttemptEvent, hook func(string)) (bool, error) {
	used := false
	err := withAuthority(ss.root, func(s *authorityState) error {
		if s.Config.Protocol != anchoredAuthorityProtocol {
			return nil
		}
		e, err := permitLocked(s, ss.root, ss.reservation.Grant, ss.fence, ss.file, journalAuthorityProtocol)
		if err != nil {
			return err
		}
		if err = appendAuthority(ss.root, s, AuthorityEvent{Kind: "ADOPT_BATCH", Grant: e.Reservation.Grant, Fence: e.Fence, Batch: xs}, hook); err != nil {
			return err
		}
		used = true
		return nil
	})
	return used, err
}
