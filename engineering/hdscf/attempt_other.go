//go:build !linux

package main

import (
	"context"
	"io"
)

func journalWorkerIO(io.Reader, io.Writer) error { return authoritySupported() }
func runJournal(context.Context, string, string, authorityChildSpec, func(string)) (GrantView, error) {
	return GrantView{}, authoritySupported()
}
func productionJournalChild() (authorityChildSpec, error) {
	return authorityChildSpec{}, authoritySupported()
}
