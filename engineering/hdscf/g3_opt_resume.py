#!/usr/bin/env python3
"""Complete ONLY a partially logged block after an interrupted G3-02 harness.
Preserves the interrupted directory; does not drop or repeat completed rows.
"""
import g3_opt_bench as b
import json,os,resource,random,subprocess,shutil,time,sys
from pathlib import Path
out=Path(sys.argv[1]).resolve();work=out.parent/(out.name+'-work');protocol=json.loads((out/'protocol.json').read_text());assert protocol['script_sha256']==b.sha((b.HERE/'g3_opt_bench.py').read_bytes())
assert protocol['source_sha256']=={p.name:b.sha(p.read_bytes()) for p in sorted(b.HERE.glob('*.go'))}
assert json.loads((out/'build.json').read_text())=={p.name:b.sha(p.read_bytes()) for p in work.iterdir() if p.is_file()}
rows=[json.loads(l) for l in (out/'benchmark.jsonl').read_text().splitlines()];block,offset=divmod(len(rows),len(b.GROUPS));assert 0<offset<len(b.GROUPS) and not (out/'failure.json').exists()
rng=random.Random(b.SEED)
for k in range(block+1):order=b.GROUPS.copy();rng.shuffle(order)
for i,r in enumerate(rows[block*len(order):]):assert (r['Kind'],r['N'],r['Mode'],r['Variant'],r['Grain'])==order[i] and r['Ordinal']==i and r['Block']==block;b.check(r)
name=lambda i,k,m,v,g:f'{block:02d}-{i:02d}-{k}-{m}-{v}-{g}'
interrupted=work/name(offset,order[offset][0],order[offset][2],order[offset][3],order[offset][4]);assert interrupted.is_dir() and not (interrupted/'trial.json').exists()
# Caller confirmed no benchmark or child process remains. This folder is a diagnostic,
# not a valid trial; do not use its ledger as an active authority.
shutil.move(str(interrupted),out/('interrupted-'+interrupted.name));b.put(out/'resume.json',dict(block=block,retained_valid_rows=len(rows),next_ordinal=offset,interrupted_directory=interrupted.name,reason='outer container call timeout; no complete trial.json; previous completed rows retained',resume_source_sha256=b.sha(Path(__file__).read_bytes())))
env={k:v for k,v in os.environ.items() if not k.startswith(('HDSCF_G3_','HDSCF_GRAIN_','HDSCF_JOURNAL_','HDSCF_TEST_'))};env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
with (out/'benchmark.jsonl').open('a') as log:
 for ordinal in range(offset,len(order)):
  kind,n,mode,v,grain=order[ordinal];d=work/name(ordinal,kind,mode,v,grain);e=dict(env,HDSCF_G3_KIND=kind,HDSCF_G3_MODE=mode,HDSCF_G3_N=str(n),HDSCF_G3_BLOCK=str(block),HDSCF_G3_BIN=str(work/(v+'-lab')));test='TestG3Trial'
  if grain:e.update(HDSCF_GRAIN_DIR=str(d),HDSCF_GRAIN_SHARDS=str(grain));test='TestOptGrainTrial'
  else:e['HDSCF_G3_DIR']=str(d)
  before=resource.getrusage(resource.RUSAGE_CHILDREN);start=time.perf_counter_ns()
  try:
   p=subprocess.run([str(work/(v+'-test')),f'-test.run=^{test}$','-test.count=1'],env=e,capture_output=True,text=True,timeout=90);wall=time.perf_counter_ns()-start;after=resource.getrusage(resource.RUSAGE_CHILDREN);assert p.returncode==0,p.stdout+'\n'+p.stderr
   r=json.loads((d/'trial.json').read_text());r.update(Variant=v,Grain=grain,Ordinal=ordinal,OuterWallNS=wall,OuterCPUNS=round(((after.ru_utime-before.ru_utime)+(after.ru_stime-before.ru_stime))*1e9),HarnessStdout=p.stdout.strip());b.check(r);b.old.numeric(d/'numeric.json',r)
  except BaseException as ex:
   if d.exists():shutil.copytree(d,out/('failed-'+d.name))
   b.put(out/'failure.json',dict(trial=d.name,error=repr(ex)));raise
  log.write(json.dumps(r,separators=(',',':'))+'\n');log.flush();rows.append(r);shutil.rmtree(d)
print('completed interrupted block:',len(rows))
