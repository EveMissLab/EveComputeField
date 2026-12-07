package main

import (
	"context"
	"fmt"
	"os"
	"time"
)

func recoveryCLI(args []string) error {
	if len(args) == 3 && args[0] == "field-envelope" {
		var q Request
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		e, err := Build(q)
		if err != nil {
			return err
		}
		return writeNew(args[2], e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	launch := observeChild(exe, []string{"worker"}, nil)
	if len(args) == 2 && args[0] == "field-status" {
		p, h, err := fieldRead(args[1])
		if err != nil {
			return err
		}
		fmt.Printf("VERIFIED_LOCAL_HISTORY field=%s epochs=%d reserved=%d state=%s\n", p.Field, len(h), last(h).Plan.Body.Reserved, last(h).End.Body.State)
		return nil
	}
	if len(args) != 5 {
		return fmt.Errorf("usage: field-envelope REQUEST NEW_ENVELOPE | field-start ROOT POLICY REQUEST ENVELOPE | field-intent ROOT REQUEST ENVELOPE NEW_INTENT | field-next ROOT REQUEST ENVELOPE INTENT | field-status ROOT")
	}
	var q Request
	var e Envelope
	root := args[1]
	if args[0] == "field-start" {
		var p FieldPolicy
		if err = readFile(args[2], &p); err != nil {
			return err
		}
		if err = readFile(args[3], &q); err != nil {
			return err
		}
		if err = readFile(args[4], &e); err != nil {
			return err
		}
		return fieldStart(ctx, root, p, q, e, launch)
	}
	if err = readFile(args[2], &q); err != nil {
		return err
	}
	if err = readFile(args[3], &e); err != nil {
		return err
	}
	if args[0] == "field-intent" {
		a, err := suggest(root, q, e)
		if err != nil {
			return err
		}
		return writeNew(args[4], a)
	}
	if args[0] == "field-next" {
		var a Adoption
		if err = readFile(args[4], &a); err != nil {
			return err
		}
		return fieldNext(ctx, root, q, e, a, launch)
	}
	return fmt.Errorf("UNKNOWN_FIELD_COMMAND")
}
