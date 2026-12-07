#!/usr/bin/env python3
"""Paired v4 resident experiment and separate exact matrix kernel; local only."""
import argparse,collections,hashlib,json,os,pathlib,platform,random,shutil,subprocess,time
import numpy as np
import g3_bench as old
P=pathlib.Path;HERE=P(__file__).resolve().parent
SEED=2026120803;TAGS='hdscf_incremental,hdscf_batch'
GROUPS=[('resident',k,n,m) for k,n in [('prime',100000),('dag',8)] for m in ['cold','resident']]+[('matrix','matrix',n,m) for n in [128,384,640] for m in ['serial','parallel','child']]
PARENT='804e5f0de57b038585d8f9aaaea5c77c685fd0369312fb973a51824f0177e83e'
def sha(b):return hashlib.sha256(b).hexdigest()
def put(p,x):p.write_text(json.dumps(x,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
def expected_matrix(n):
 def make(seed):
  x=np.arange(n*n,dtype=np.uint64)+np.uint64(seed);x=(x^(x>>np.uint64(16)))*np.uint64(0x7feb352d);x=(x^(x>>np.uint64(15)))*np.uint64(0x846ca68b);x^=x>>np.uint64(16)
  return ((x%np.uint64(33)).astype(np.int64)-16).reshape(n,n)
 return (make(101)@make(901)).astype('<i8',copy=False).tobytes(order='C')
def check(r,expected):
 assert r['Verified'] and r['WallNS']>0 and r['Launched']==r['Reaped'] and all(v>=0 for v in r['CPU'].values())
 assert (r['Suite'],r['Kind'],r['N'],r['Mode']) in GROUPS
 if r['Suite']=='resident':
  jobs=4 if r['Kind']=='prime' else 8
  assert r['Jobs']==r['Exchanges']==r['IPC']['FreshReplies']==jobs and r['Launched']==(1 if r['Mode']=='resident' else jobs)
  assert r['Disk']['LedgerRecords']==r['Disk']['AnchorRecords']==r['Disk']['AnchorCommits']==3+3*jobs
  assert r['Charge']==(17 if jobs==4 else 41) and r['FrameBytes']==(8*jobs if r['Mode']=='resident' else 0)
  assert 0<r['ExecuteNS']<=r['WallNS'] and min(r['ColdReplayNS'],r['WarmReplayNS'])>0
 else:
  assert r['SHA']==expected[str(r['N'])] and r['OutputBytes']==8*r['N']**2
  assert r['Launched']==(4 if r['Mode']=='child' else 0) and r['Workers']==(1 if r['Mode']=='serial' else 4)
  assert (r['ReplyBytes']>0)==(r['Mode']=='child') and (r['RequestBytes']>0)==(r['Mode']=='child')
  assert all(r[x]>0 for x in ['ComputeNS','OracleNS','DeliveryNS']) and r['ComputeNS']+r['OracleNS']+r['DeliveryNS']<=r['WallNS']
def summarize(rows,blocks,expected):
 d=collections.defaultdict(list)
 for r in rows:check(r,expected);d[(r['Suite'],r['Kind'],r['N'],r['Mode'])].append(r)
 assert len(rows)==len(GROUPS)*blocks and set(d)==set(GROUPS)
 groups=[];paired=[]
 for key in GROUPS:
  a=sorted(d[key],key=lambda r:r['Block']);assert [r['Block'] for r in a]==list(range(blocks));assert len({r.get('SHA',r.get('ResultSHA')) for r in a})==1
  ms=lambda f:old.stats([f(r)/1e6 for r in a]);g=dict(suite=key[0],kind=key[1],n=key[2],mode=key[3],samples=len(a),wall_ms=ms(lambda r:r['WallNS']),cpu_ms=ms(lambda r:sum(r['CPU'].values())),launched=a[0]['Launched'])
  if key[0]=='resident':g.update(execute_ms=ms(lambda r:r['ExecuteNS']),cold_replay_ms=ms(lambda r:r['ColdReplayNS']),warm_replay_ms=ms(lambda r:r['WarmReplayNS']),records=a[0]['Disk']['LedgerRecords'],exchanges=a[0]['Exchanges'],charge=a[0]['Charge'],bytes=old.stats([r['Disk']['Bytes'] for r in a]),ipc_bytes=old.stats([r['IPC']['RequestBytes']+r['IPC']['ReplyBytes']+r['FrameBytes'] for r in a]))
  else:g.update(compute_ms=ms(lambda r:r['ComputeNS']),oracle_ms=ms(lambda r:r['OracleNS']),delivery_ms=ms(lambda r:r['DeliveryNS']),ipc_bytes=old.stats([r['RequestBytes']+r['ReplyBytes'] for r in a]),output_bytes=a[0]['OutputBytes'])
  groups.append(g)
 for suite,k,n,m in GROUPS:
  base='cold' if suite=='resident' else 'serial'
  if m==base:continue
  a=sorted(d[suite,k,n,base],key=lambda r:r['Block']);b=sorted(d[suite,k,n,m],key=lambda r:r['Block']);assert all(x.get('SHA',x.get('ResultSHA'))==y.get('SHA',y.get('ResultSHA')) for x,y in zip(a,b))
  paired.append(dict(suite=suite,kind=k,n=n,base=base,trial=m,wall_ratio=old.stats([y['WallNS']/x['WallNS'] for x,y in zip(a,b)]),faster=sum(y['WallNS']<x['WallNS'] for x,y in zip(a,b)),pairs=blocks))
 return dict(scope='PASS_IN_LOCAL_BENCHMARK_SCOPE',blocks=blocks,samples=len(rows),children=sum(r['Launched'] for r in rows),authority_records=sum(r['Disk']['LedgerRecords'] for r in rows if r['Suite']=='resident'),groups=groups,paired=paired)
def main():
 ap=argparse.ArgumentParser();ap.add_argument('output',type=P);ap.add_argument('--blocks',type=int,default=30);ap.add_argument('--through',type=int);ap.add_argument('--audit-only',action='store_true');a=ap.parse_args();out=a.output.resolve();blocks=a.blocks;through=a.through or blocks;assert 1<=through<=blocks<=30
 def rows():return [json.loads(l) for l in (out/'benchmark.jsonl').read_text().splitlines()]
 if a.audit_only:
  protocol=json.loads((out/'protocol.json').read_text());s=summarize(rows(),blocks,protocol['matrix_sha256']);assert s==json.loads((out/'summary.json').read_text());print('AUDIT_OK',s['samples']);return
 env={k:v for k,v in os.environ.items() if not k.startswith(('HDSCF_G3_','HDSCF_MATRIX_','HDSCF_RESIDENT_','HDSCF_JOURNAL_','HDSCF_TEST_'))};env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
 refs={n:expected_matrix(n) for n in [128,384,640]};expected={str(n):sha(b) for n,b in refs.items()};work=out.parent/(out.name+'-work')
 protocol=dict(parent_zip_sha256=PARENT,seed=SEED,blocks=blocks,groups=[list(g) for g in GROUPS],tags=TAGS,source_sha256={p.name:sha(p.read_bytes()) for p in sorted(HERE.glob('*.go'))},script_sha256=sha(P(__file__).read_bytes()),matrix_sha256=expected,independent_oracle='NumPy exact int64; each complete output checked',boundary='Wall includes generation/plan/init, computation, verification, output write+sync+readback; excludes separate status replay diagnostics and outer test startup',order='13 groups shuffled per block; fresh test process and directory; OS page cache not flushed')
 if not out.exists():
  out.mkdir(parents=True);work.mkdir();(out/'examples').mkdir();put(out/'protocol.json',protocol);put(out/'environment.json',dict(go=subprocess.check_output(['go','version'],env=env,text=True).strip(),kernel=platform.release(),cpu=next(l.split(':',1)[1].strip() for l in P('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),cpu_max=P('/sys/fs/cgroup/cpu.max').read_text().strip(),memory_max=P('/sys/fs/cgroup/memory.max').read_text().strip(),numpy=np.__version__,gomaxprocs=4));subprocess.run(['go','build','-tags',TAGS,'-o',str(work/'lab'),'.'],cwd=HERE,env=env,check=True);subprocess.run(['go','test','-c','-tags',TAGS,'-o',str(work/'test'),'.'],cwd=HERE,env=env,check=True);put(out/'build.json',{n:sha((work/n).read_bytes()) for n in ['lab','test']});(out/'benchmark.jsonl').touch()
 assert protocol==json.loads((out/'protocol.json').read_text());assert json.loads((out/'build.json').read_text())=={n:sha((work/n).read_bytes()) for n in ['lab','test']};current=rows();assert not (out/'failure.json').exists();rng=random.Random(SEED)
 with (out/'benchmark.jsonl').open('a') as log:
  for block in range(through):
   order=GROUPS.copy();rng.shuffle(order)
   for ordinal,(suite,k,n,m) in enumerate(order):
    index=block*len(GROUPS)+ordinal
    if index<len(current):
     q=current[index];assert (q['Suite'],q['Kind'],q['N'],q['Mode'])==(suite,k,n,m) and q['Block']==block and q['Ordinal']==ordinal;continue
    name=f'{block:02d}-{ordinal:02d}-{suite}-{k}-{n}-{m}';d=work/name;e=dict(env,HDSCF_G3_BIN=str(work/'lab'),HDSCF_G3_BLOCK=str(block));test='TestG3ResidentTrial'
    if suite=='resident':e.update(HDSCF_RESIDENT_BENCH_DIR=str(d),HDSCF_G3_KIND=k,HDSCF_RESIDENT_MODE=m)
    else:test='TestG3MatrixTrial';e.update(HDSCF_MATRIX_DIR=str(d),HDSCF_MATRIX_N=str(n),HDSCF_MATRIX_MODE=m)
    try:
     start=time.perf_counter_ns();p=subprocess.run([str(work/'test'),f'-test.run=^{test}$','-test.count=1'],env=e,capture_output=True,text=True,timeout=60);outer=time.perf_counter_ns()-start;assert p.returncode==0,p.stdout+p.stderr
     r=json.loads((d/'trial.json').read_text());r.update(Suite=suite,Kind=k,Ordinal=ordinal,OuterWallNS=outer,HarnessStdout=p.stdout.strip());check(r,expected)
     if suite=='resident':old.numeric(d/'numeric.json',r)
     else:assert (d/'numeric.bin').read_bytes()==refs[n]
    except BaseException as ex:
     put(out/'failure.json',dict(trial=name,error=repr(ex)));raise
    log.write(json.dumps(r,separators=(',',':'))+'\n');log.flush();current.append(r)
    if block==0:shutil.copytree(d,out/'examples'/name)
    shutil.rmtree(d)
   print('block',block+1,'/',blocks,':',len(current),'verified',flush=True)
 if through==blocks:put(out/'summary.json',summarize(current,blocks,expected));print('PASS',len(current),flush=True)
if __name__=='__main__':main()
