package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func runDAG(q DAGRequest, e DAGEnvelope, path string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	r, err := executeDAG(ctx, q, e, dagChild(exe, []string{"dag-worker"}, nil))
	if err != nil {
		return err
	}
	if err = writeNew(path, r); err != nil {
		return err
	}
	fmt.Printf("DAG_VERIFIED nodes=%d ports=%d workers=%d phases=%d all_in_units=%d result=%s\n", len(e.Body.Jobs), len(e.Body.Edges), e.Body.Workers, e.Body.Phases, e.Body.Charges.Total, r.Digest)
	return nil
}
func dagCLI(args []string) error {
	if len(args) == 1 && args[0] == "dag-worker" {
		return dagWorkerIO(os.Stdin, os.Stdout)
	}
	if len(args) == 2 && args[0] == "dag-demo" {
		q := sampleDAG()
		e, err := BuildDAG(q)
		if err != nil {
			return err
		}
		d := args[1]
		if err = os.Mkdir(d, 0700); err != nil {
			return err
		}
		if err = writeNew(filepath.Join(d, "request.json"), q); err != nil {
			return err
		}
		if err = writeNew(filepath.Join(d, "envelope.json"), e); err != nil {
			return err
		}
		return runDAG(q, e, filepath.Join(d, "result.json"))
	}
	if len(args) == 3 && args[0] == "dag-plan" {
		var q DAGRequest
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		e, err := BuildDAG(q)
		if err != nil {
			return err
		}
		return writeNew(args[2], e)
	}
	if len(args) == 4 && (args[0] == "dag-run" || args[0] == "dag-verify") {
		var q DAGRequest
		var e DAGEnvelope
		if err := readFile(args[1], &q); err != nil {
			return err
		}
		if err := readFile(args[2], &e); err != nil {
			return err
		}
		if args[0] == "dag-run" {
			return runDAG(q, e, args[3])
		}
		var r DAGResult
		if err := readFile(args[3], &r); err != nil {
			return err
		}
		if err := CheckDAGResult(q, e, r); err != nil {
			return err
		}
		fmt.Println("DAG_VERIFIED_OFFLINE_CONTENT")
		return nil
	}
	return fmt.Errorf("usage: hdscf dag-demo NEW_DIR | dag-plan REQUEST NEW_ENVELOPE | dag-run REQUEST ENVELOPE NEW_RESULT | dag-verify REQUEST ENVELOPE RESULT")
}
