#!/usr/bin/env python3
"""Offline Linux smoke test; create new independent paths, not a deployment."""
from pathlib import Path
import hashlib, json, os, shutil, subprocess, sys, tempfile

module = Path(__file__).resolve().parent
output = Path(sys.argv[1]).resolve()
output.mkdir(parents=True, exist_ok=False)
work = Path(tempfile.mkdtemp(prefix="hdscf-g204-"))
root, anchor = work / "ledger", work / "witness"
lab, managed, unprovisioned = work / "lab", work / "managed", work / "unprovisioned"
env = dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off")
log = []

def invoke(args, expected=0, marker=None, data=None):
    args = [str(a) for a in args]
    p = subprocess.run(args, cwd=module, env=env, input=data, capture_output=True, timeout=90)
    row = {"argv": args, "exit": p.returncode, "stdout": p.stdout.decode(errors="replace"), "stderr": p.stderr.decode(errors="replace")}
    log.append(row)
    if p.returncode != expected or marker is not None and marker not in row["stderr"]:
        raise RuntimeError(row)
    return row["stdout"]

def write_json(path, obj):
    path.write_text(json.dumps(obj, ensure_ascii=False, separators=(",", ":")), encoding="utf-8")

try:
    invoke(["go", "build", "-o", lab, "."])
    invoke([lab, "authority-anchor-init", root, anchor, "examples/authority/settings.json"])
    cfg_sha = hashlib.sha256((root / "config.json").read_bytes()).hexdigest()
    pins = f"-X main.managedRoot={root} -X main.managedAnchor={anchor} -X main.managedConfigSHA={cfg_sha}"
    invoke(["go", "build", "-tags", "hdscf_managed", "-ldflags", pins, "-o", managed, "."])
    invoke(["go", "build", "-tags", "hdscf_managed", "-o", unprovisioned, "."])
    invoke([unprovisioned, "authority-status", root], 1, "MANAGED_UNPROVISIONED")
    denied = ["run", "demo", "worker", "dag-run", "dag-worker", "dag-demo", "field-start", "field-next", "authority-anchor-init", "authority-init", "authority-init-fenced", "authority-init-journal", "authority-run", "authority-run-fenced", "authority-fenced-worker", "authority-reserve-prime", "authority-reserve-dag", "unknown"]
    for command in denied:
        invoke([managed, command], 1, "MANAGED_ENTRY_DENIED")
    # A valid alternative v4 authority and a legacy v3 authority both exist,
    # but cannot be dispatched or inspected by this provisioned binary.
    other, other_anchor, legacy = work / "other", work / "other-witness", work / "legacy"
    invoke([lab, "authority-anchor-init", other, other_anchor, "examples/authority/settings.json"])
    invoke([lab, "authority-init-journal", legacy, "examples/authority/settings.json"])
    for alt in (other, legacy):
        invoke([managed, "authority-status", alt], 1, "MANAGED_AUTHORITY_SCOPE")
    empty = output / "adopt-empty.json"
    empty.write_bytes(b"[]")
    results = {}
    for kind, request in (("prime", "examples/request.json"), ("dag", "examples/dag/request.json")):
        plan, result = output / (kind + "-plan.json"), output / (kind + "-result.json")
        invoke([managed, "authority-journal-plan-" + kind, request, plan])
        v = json.loads(invoke([managed, "authority-journal-reserve", root, plan, empty, "10"]))
        grant = v["grant"]
        v = json.loads(invoke([managed, "authority-journal-run", root, grant]))
        assert v["state"] == "SUCCEEDED" and v["launched"] == 8 and v["reaped"] == 8
        invoke([managed, "authority-export", root, grant, result])
        invoke([managed, "authority-journal-verify", root, grant, result])
        results[kind] = v
    status = json.loads(invoke([managed, "authority-status", root]))
    assert status["spent"] == 70 and status["held"] == {"workers":0,"ipc":0,"ports":0,"retained_bytes":0}
    assert status["seq"] == 54
    cp = output / "checkpoint.json"
    invoke([managed, "authority-checkpoint", root, cp])
    invoke([managed, "authority-verify-checkpoint", root, cp])
    # Terminal ledger, no active workers. Delete only the committed primary tail
    # temporarily to validate the actual CLI detects a unilateral rollback.
    tail = root / f'txn-{status["seq"]:06d}.json'
    saved = work / "saved-tail"
    tail.rename(saved)
    try:
        invoke([managed, "authority-status", root], 1, "ANCHOR_ROLLBACK")
        invoke([managed, "authority-anchor-reconcile", root], 1, "ANCHOR_ROLLBACK")
        invoke([managed, "authority-journal-run", root, results["dag"]["grant"]], 1, "ANCHOR_ROLLBACK")
    finally:
        # Test harness restores exact original bytes, not an automatic repair.
        saved.rename(tail)
    restored = json.loads(invoke([managed, "authority-status", root]))
    assert restored == status
    invoke([managed, "authority-verify-checkpoint", root, cp])
    for i in range(1, status["seq"]+1):
        name = f"txn-{i:06d}.json"
        assert (root/name).read_bytes() == (anchor/name).read_bytes()
        assert (anchor/f"commit-{i:06d}.json").is_file()
    shutil.copytree(root, output / "ledger-snapshot")
    shutil.copytree(anchor, output / "anchor-snapshot")
    write_json(output / "smoke-summary.json", {"scope":"PASS_IN_LOCAL_SCOPE", "config_sha256":cfg_sha,"commands":len(log), "expected_rejections":sum(x["exit"]!=0 for x in log),"legacy_entry_rejections":len(denied),"alternate_root_rejections":2,"rollback_cli_rejections":3,"unprovisioned_rejections":1,"status":status,"results":results,"snapshot_warning":"Absolute paths and fence inode identities describe original live test; copied snapshots are evidence, not a running authority."})
    print("Managed CLI PASS",len(log),"commands;", status["seq"],"committed events; spent",status["spent"])
finally:
    (output / "cli.jsonl").write_text("".join(json.dumps(x,ensure_ascii=False)+"\n" for x in log),encoding="utf-8")
    shutil.rmtree(work)
