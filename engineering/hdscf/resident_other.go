//go:build !linux

package main

import (
	"context"
	"io"
)

func residentWorkerIO(io.Reader, io.Writer) error { return authoritySupported() }
func productionResidentChild() (authorityChildSpec, error) {
	return authorityChildSpec{}, authoritySupported()
}
func runResident(context.Context, string, string, authorityChildSpec, func(string)) (GrantView, error) {
	return GrantView{}, authoritySupported()
}
