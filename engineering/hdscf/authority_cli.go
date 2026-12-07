package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func authorityCLI(args []string) error {
	if len(args) > 0 && (args[0] == "authority-init-journal" || strings.HasPrefix(args[0], "authority-journal-")) {
		return journalCLI(args)
	}
	num := func(s string) (int, error) {
		n, e := strconv.Atoi(s)
		if e != nil || strconv.Itoa(n) != s {
			return 0, fmt.Errorf("AUTH_INTEGER")
		}
		return n, nil
	}
	printV := func(v any) { fmt.Println(string(canonical(v))) }
	if len(args) == 1 && args[0] == "authority-fenced-worker" {
		return fencedWorkerIO(os.Stdin, os.Stdout)
	}
	if len(args) == 3 && args[0] == "authority-checkpoint" {
		v, err := checkpointAuthority(args[1])
		if err != nil {
			return err
		}
		return immutable(args[2], v)
	}
	if len(args) == 3 && args[0] == "authority-verify-checkpoint" {
		var v AuthorityCheckpoint
		if err := readFile(args[2], &v); err != nil {
			return err
		}
		return verifyCheckpoint(args[1], v)
	}
	if len(args) == 3 && args[0] == "authority-fence" {
		v, err := fenceAuthority(args[1], args[2])
		if err == nil {
			printV(v)
		}
		return err
	}
	if len(args) == 3 && args[0] == "authority-recover" {
		v, err := recoverFenced(args[1], args[2], nil)
		if err == nil {
			printV(v)
		}
		return err
	}
	if len(args) == 3 && args[0] == "authority-run-fenced" {
		b, err := productionFencedChild()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, err := runFenced(ctx, args[1], args[2], b, nil)
		if v.Grant != "" {
			printV(v)
		}
		return err
	}
	if len(args) == 3 && (args[0] == "authority-init" || args[0] == "authority-init-fenced") {
		var s AuthoritySettings
		if err := readFile(args[2], &s); err != nil {
			return err
		}
		if args[0] == "authority-init-fenced" {
			return initAuthorityProtocol(args[1], s, fencedAuthorityProtocol)
		}
		return initAuthority(args[1], s)
	}
	if len(args) == 5 && (args[0] == "authority-reserve-prime" || args[0] == "authority-reserve-dag") {
		var p AuthorityPlan
		if args[0] == "authority-reserve-prime" {
			p.Kind = "prime"
			p.Prime = &PrimePlan{}
			if err := readFile(args[2], &p.Prime.Request); err != nil {
				return err
			}
			if err := readFile(args[3], &p.Prime.Envelope); err != nil {
				return err
			}
		} else {
			p.Kind = "dag"
			p.DAG = &IntegerDAGPlan{}
			if err := readFile(args[2], &p.DAG.Request); err != nil {
				return err
			}
			if err := readFile(args[3], &p.DAG.Envelope); err != nil {
				return err
			}
		}
		until, err := num(args[4])
		if err != nil {
			return err
		}
		v, err := reserveAuthority(args[1], p, until, nil)
		if err == nil {
			printV(v)
		}
		return err
	}
	if len(args) == 2 && args[0] == "authority-status" {
		v, err := statusAuthority(args[1])
		if err == nil {
			printV(v)
		}
		return err
	}
	if len(args) == 3 && args[0] == "authority-cancel" {
		return cancelAuthority(args[1], args[2])
	}
	if len(args) == 3 && args[0] == "authority-tick" {
		n, err := num(args[2])
		if err != nil {
			return err
		}
		return tickAuthority(args[1], n)
	}
	if len(args) == 3 && args[0] == "authority-run" {
		b, err := productionAuthorityChild()
		if err != nil {
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		v, err := runAuthority(ctx, args[1], args[2], b)
		if v.Grant != "" {
			printV(v)
		}
		return err
	}
	if len(args) == 4 && args[0] == "authority-export" {
		v, err := authorityResult(args[1], args[2])
		if err != nil {
			return err
		}
		return writeNew(args[3], v)
	}
	return fmt.Errorf("usage: authority-init/fenced ROOT SETTINGS | authority-run-fenced ROOT GRANT | authority-fence ROOT GRANT | authority-recover ROOT GRANT | authority-checkpoint ROOT NEW_FILE | authority-verify-checkpoint ROOT FILE | authority-reserve-prime/dag ROOT REQUEST ENVELOPE UNTIL | authority-run ROOT GRANT | authority-cancel ROOT GRANT | authority-tick ROOT TICK | authority-status ROOT | authority-export ROOT GRANT NEW_RESULT")
}
