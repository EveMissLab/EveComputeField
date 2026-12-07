//go:build !linux

package main

import "fmt"

func authoritySupported() error            { return fmt.Errorf("AUTH_LINUX_ONLY") }
func lockAuthority(string) (func(), error) { return nil, authoritySupported() }
