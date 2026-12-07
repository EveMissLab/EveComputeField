"""Validate preserved local receipts; not a benchmark or authenticity proof."""
import hashlib, json, statistics
from pathlib import Path
root = Path(__file__).resolve().parent
for line in (root/'SHA256SUMS').read_text().splitlines():
    expected, name = line.split('  ', 1)
    assert hashlib.sha256((root/name).read_bytes()).hexdigest() == expected, name
rows=[json.loads(x) for x in (root/'benchmark.jsonl').read_text().splitlines()]
p=json.loads((root/'protocol.json').read_text())
summary=json.loads((root/'summary.json').read_text())
fields=['Total','Plan','Spawn','Work','Verify','Close','ParentCPU','WorkerCPU']
assert len(rows)==300 and len({(x['N'],x['Mode'],x['Rep']) for x in rows})==300
for d in summary:
    xs=[x for x in rows if x['N']==d['n'] and x['Mode']==d['mode']]
    assert len(xs)==30 and sorted(x['Rep'] for x in xs)==list(range(30))
    assert all(x['Status']=='VERIFIED' and x['Total']>=sum(x[k] for k in ['Plan','Spawn','Work','Verify','Close']) for x in xs)
    assert all(len(set(x['PIDs']))==(4 if d['mode'] in ('cold','warm') else 1) for x in xs)
    assert all((x['Count'],x['Sum'],x['Digest'])==(d['count'],d['sum'],d['digest']) for x in xs)
    assert all(statistics.median(x[k] for x in xs)==d['median_ns'][k] for k in fields)
    assert statistics.quantiles([x['Total'] for x in xs],n=20,method='inclusive')[18]==d['p95_ns']
    assert statistics.median(x['Wire'] for x in xs)==d['wire_median_bytes']
assert len(summary)==len(p['modes'])*len(p['sizes'])
for n in p['sizes']:
    assert len({(x['Count'],x['Sum'],x['Digest']) for x in rows if x['N']==n})==1
f=json.loads((root/'fault.json').read_text()); assert f['child_exit']==17 and f['reused']==1 and f['fresh']==7
assert all(f[k] for k in ['stale_rejected','duplicate_rejected','missing_rejected','corruption_rejected','range_rejected','artifact_corruption_rejected','artifact_truncation_rejected','wrong_artifact_identity_rejected','old_workers_reaped','new_workers_reaped'])
print('PASS: artifact hashes; 300 formal samples; 10 summary groups; local fault receipts')
