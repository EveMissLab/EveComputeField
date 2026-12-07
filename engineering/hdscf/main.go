package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func writeNew(path string, v any) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	b := canonical(v)
	n, err := f.Write(b)
	if err == nil && n != len(b) {
		err = fmt.Errorf("SHORT_WRITE")
	}
	if err == nil {
		err = f.Sync()
	}
	ce := f.Close()
	if err == nil {
		err = ce
	}
	if err != nil {
		_ = os.Remove(path)
	}
	return err
}
func readFile(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return readCanonical(f, v, maxWire)
}
func run(q Request, e Envelope, path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := execute(ctx, q, e, childLaunch(exe, []string{"worker"}, nil))
	if err != nil {
		return err
	}
	if err = writeNew(path, r); err != nil {
		return err
	}
	fmt.Printf("VERIFIED count=%d sum=%d bitmap_sha256=%s envelope=%s all_in_units=%d\n", r.Body.Count, r.Body.Sum, r.Body.BitmapSHA, e.Digest, e.Body.Charges.Total)
	return nil
}
func cli(args []string) error {
	if managedOnly && (len(args) == 0 || !managedCommand(args[0])) {
		return fmt.Errorf("MANAGED_ENTRY_DENIED")
	}
	if managedOnly && !managedConfigured() {
		return fmt.Errorf("MANAGED_UNPROVISIONED")
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "authority-anchor-") {
		return anchorCLI(args)
	}
	if len(args) > 0 && strings.HasPrefix(args[0], "authority-") {
		return authorityCLI(args)
	}
	if len(args) > 0 && (args[0] == "dag-demo" || args[0] == "dag-plan" || args[0] == "dag-run" || args[0] == "dag-verify" || args[0] == "dag-worker") {
		return dagCLI(args)
	}
	if len(args) > 0 && (args[0] == "field-envelope" || args[0] == "field-start" || args[0] == "field-intent" || args[0] == "field-next" || args[0] == "field-status") {
		return recoveryCLI(args)
	}
	if len(args) == 1 && args[0] == "worker" {
		return workerIO(os.Stdin, os.Stdout)
	}
	if len(args) == 2 && args[0] == "demo" {
		d := args[1]
		q := sampleRequest()
		e, err := Build(q)
		if err != nil {
			return err
		}
		if err = os.Mkdir(d, 0700); err != nil {
			return err
		}
		if err = writeNew(filepath.Join(d, "request.json"), q); err != nil {
			return err
		}
		if err = writeNew(filepath.Join(d, "envelope.json"), e); err != nil {
			return err
		}
		return run(q, e, filepath.Join(d, "result.json"))
	}
	if len(args) == 4 && (args[0] == "run" || args[0] == "verify") {
		var q Request
		var e Envelope
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		if err := readFile(args[2], &e); err != nil {
			return err
		}
		if args[0] == "run" {
			return run(q, e, args[3])
		}
		var r Result
		if err := readFile(args[3], &r); err != nil {
			return err
		}
		if err := CheckResult(q, e, r); err != nil {
			return err
		}
		fmt.Println("VERIFIED_OFFLINE_CONTENT")
		return nil
	}
	return fmt.Errorf("usage: hdscf demo NEW_DIR | run REQUEST ENVELOPE NEW_RESULT | verify REQUEST ENVELOPE RESULT")
}
func main() {
	if err := cli(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
