//go:build !linux

package main

import (
	"context"
	"io"
)

func fenceAuthority(string, string) (GrantView, error) { return GrantView{}, authoritySupported() }
func recoverFenced(string, string, func(string)) (GrantView, error) {
	return GrantView{}, authoritySupported()
}
func runFenced(context.Context, string, string, authorityChildSpec, func(string)) (GrantView, error) {
	return GrantView{}, authoritySupported()
}
func fencedWorkerIO(io.Reader, io.Writer) error { return authoritySupported() }
func productionFencedChild() (authorityChildSpec, error) {
	return authorityChildSpec{}, authoritySupported()
}
