#!/usr/bin/env python3
"""G3-02 paired benchmark: full replay vs exact-prefix vs exact-prefix + ADOPT batching."""
import argparse,collections,hashlib,json,math,os,pathlib,platform,random,resource,shutil,statistics,subprocess,time
import g3_bench as old
P=pathlib.Path;HERE=P(__file__).resolve().parent
TAGS={'baseline':'','cache':'hdscf_incremental','combined':'hdscf_incremental,hdscf_batch'}
GROUPS=[(kind,n,mode,v,0) for kind,n in [('prime',100000),('dag',8)] for mode in ['v4','v4-adopt'] for v in TAGS]+[('prime',100000,'v4-grain','combined',s) for s in [1,2,4,8]]
SEED=2026120802;PARENT='6e8283c309da0832bfd9919e0ab325b952c305cd';PARENT_ZIP='af335a754bdc1b73dfdb739b45e9e87b574311def516be310b6b00b681643bd0'
def sha(b):return hashlib.sha256(b).hexdigest()
def put(p,x):p.write_text(json.dumps(x,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
def check(r):
 if r['Mode']=='v4-grain':
  assert r['Protocol']=='hdscf-g3-grain/v1' and r['Verified'] and r['Kind']=='prime' and r['N']==100000 and r['Variant']=='combined' and r['Shards']==r['Grain'] and r['Workers']==min(r['Grain'],4)
  s=r['Shards'];assert r['Launched']==r['Reaped']==r['IPC']['FreshReplies']==s and r['Adopted']==r['PrefixLaunched']==0 and r['Charge']==5+3*s
  assert r['Disk']['LedgerRecords']==3+3*s==r['Disk']['AnchorRecords']==r['Disk']['AnchorCommits']
  assert r['WallNS']>0 and all(v>=0 for v in r['CPU'].values()) and sum(s['wall_ns'] for s in r['Stages'])<=r['WallNS']
 else:
  old.check(r);base=(15 if r['Kind']=='prime' else 27) if r['Mode']=='v4' else (23 if r['Kind']=='prime' else 38)
  saved=(r['Adopted']-1) if r['Mode']=='v4-adopt' and r['Variant']=='combined' else 0
  assert r['Disk']['LedgerRecords']==base-saved,(base,saved,r['Disk'])

def summary(rows,blocks):
 groups=collections.defaultdict(list)
 for r in rows:check(r);groups[(r['Kind'],r['N'],r['Mode'],r['Variant'],r['Grain'])].append(r)
 assert set(groups)==set(GROUPS) and len(rows)==blocks*len(GROUPS)
 for kind,n in [('prime',100000),('dag',8)]:assert len({r['ResultSHA'] for r in rows if r['Kind']==kind and r['N']==n})==1
 def stats(a):return old.stats(a)
 out=[];pairs=[]
 for key in GROUPS:
  a=groups[key];assert sorted(r['Block'] for r in a)==list(range(blocks));s=lambda f:stats([f(r) for r in a]);out.append(dict(kind=key[0],n=key[1],mode=key[2],variant=key[3],grain=key[4],samples=len(a),wall_ms=s(lambda r:r['WallNS']/1e6),outer_ms=s(lambda r:r['OuterWallNS']/1e6),cpu_ms=s(lambda r:sum(r['CPU'].values())/1e6),bytes=s(lambda r:r['Disk']['Bytes']),ipc=s(lambda r:r['IPC']['RequestBytes']+r['IPC']['ReplyBytes']),records=a[0]['Disk']['LedgerRecords'],charge=a[0]['Charge'],launched=a[0]['Launched'],adopted=a[0]['Adopted'],stages_ms={z['name']:s(lambda r:next(x['wall_ns']/1e6 for x in r['Stages'] if x['name']==z['name'])) for z in a[0]['Stages']}))
 for kind,n,mode in [(k,n,m) for k,n in [('prime',100000),('dag',8)] for m in ['v4','v4-adopt']]:
  for base,trial in [('baseline','cache'),('cache','combined'),('baseline','combined')]:
   a=sorted(groups[(kind,n,mode,base,0)],key=lambda r:r['Block']);b=sorted(groups[(kind,n,mode,trial,0)],key=lambda r:r['Block']);pairs.append(dict(kind=kind,n=n,mode=mode,base=base,trial=trial,ratio=stats([y['WallNS']/x['WallNS'] for x,y in zip(a,b)]),delta_ms=stats([(y['WallNS']-x['WallNS'])/1e6 for x,y in zip(a,b)]),faster=sum(y['WallNS']<x['WallNS'] for x,y in zip(a,b)),pairs=len(a)))
 return dict(scope='PASS_IN_LOCAL_BENCHMARK_SCOPE',parent=PARENT,parent_zip_sha256=PARENT_ZIP,blocks=blocks,total=len(rows),groups=out,paired=pairs,children=sum(r['Launched']+r['PrefixLaunched'] for r in rows),adopted=sum(r['Adopted'] for r in rows),records=sum(r['Disk']['LedgerRecords'] for r in rows))

def main():
 ap=argparse.ArgumentParser();ap.add_argument('output',type=P);ap.add_argument('--blocks',type=int,default=30);ap.add_argument('--through',type=int);ap.add_argument('--audit-only',action='store_true');args=ap.parse_args();out=args.output.resolve();blocks=args.blocks;through=args.through or blocks
 def rows():return [json.loads(l) for l in (out/'benchmark.jsonl').read_text().splitlines()]
 if args.audit_only:
  s=summary(rows(),blocks);assert s==json.loads((out/'summary.json').read_text());print('AUDIT_OK',s['total']);return
 assert 1<=through<=blocks<=30
 env={k:v for k,v in os.environ.items() if not k.startswith(('HDSCF_G3_','HDSCF_GRAIN_','HDSCF_JOURNAL_','HDSCF_TEST_'))};env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
 source={p.name:sha(p.read_bytes()) for p in sorted(HERE.glob('*.go'))};protocol=dict(parent=PARENT,parent_zip_sha256=PARENT_ZIP,seed=SEED,blocks=blocks,groups=[list(g) for g in GROUPS],tags=TAGS,source_sha256=source,script_sha256=sha(P(__file__).read_bytes()),reference_script_sha256=sha((HERE/'g3_bench.py').read_bytes()),order='all 16 groups shuffled each block; fresh process and authority; serial trials; cache not flushed',metrics='G3-01 full delivery boundary, same native evidence and numerical oracle; grain varies shard and reserved worker count',rss='raw rusage retained but excluded from inference per G3-01')
 work=out.parent/(out.name+'-work')
 if not out.exists():
  out.mkdir(parents=True);work.mkdir();(out/'examples').mkdir();put(out/'protocol.json',protocol);put(out/'environment.json',dict(go=subprocess.check_output(['go','version'],env=env,text=True).strip(),kernel=platform.release(),machine=platform.machine(),cpu=next(l.split(':',1)[1].strip() for l in P('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),cpu_max=P('/sys/fs/cgroup/cpu.max').read_text().strip(),memory_max=P('/sys/fs/cgroup/memory.max').read_text().strip(),gomaxprocs=4,fs=subprocess.check_output(['stat','-f','-c','%T',str(work)],text=True).strip()))
  for v,tag in TAGS.items():
   subprocess.run(['go','build','-tags',tag,'-o',str(work/(v+'-lab')),'.'],cwd=HERE,env=env,check=True);subprocess.run(['go','test','-c','-tags',tag,'-o',str(work/(v+'-test')),'.'],cwd=HERE,env=env,check=True)
  put(out/'build.json',{p.name:sha(p.read_bytes()) for p in work.iterdir() if p.is_file()});(out/'benchmark.jsonl').touch()
 assert protocol==json.loads((out/'protocol.json').read_text()) and not (out/'failure.json').exists()
 assert json.loads((out/'build.json').read_text())=={p.name:sha(p.read_bytes()) for p in work.iterdir() if p.is_file()}
 current=rows();assert len(current)%len(GROUPS)==0;start_block=len(current)//len(GROUPS);assert start_block<=through;rng=random.Random(SEED)
 with (out/'benchmark.jsonl').open('a') as log:
  for block in range(through):
   order=GROUPS.copy();rng.shuffle(order)
   if block<start_block:continue
   for ordinal,(kind,n,mode,v,grain) in enumerate(order):
    name=f'{block:02d}-{ordinal:02d}-{kind}-{mode}-{v}-{grain}';d=work/name;e=dict(env,HDSCF_G3_KIND=kind,HDSCF_G3_MODE=mode,HDSCF_G3_N=str(n),HDSCF_G3_BLOCK=str(block),HDSCF_G3_BIN=str(work/(v+'-lab')));test='TestG3Trial'
    if grain:e.update(HDSCF_GRAIN_DIR=str(d),HDSCF_GRAIN_SHARDS=str(grain));test='TestOptGrainTrial'
    else:e['HDSCF_G3_DIR']=str(d)
    before=resource.getrusage(resource.RUSAGE_CHILDREN);start=time.perf_counter_ns()
    try:
     p=subprocess.run([str(work/(v+'-test')),f'-test.run=^{test}$','-test.count=1'],env=e,capture_output=True,text=True,timeout=90);wall=time.perf_counter_ns()-start;after=resource.getrusage(resource.RUSAGE_CHILDREN);assert p.returncode==0,p.stdout+'\n'+p.stderr
     r=json.loads((d/'trial.json').read_text());r.update(Variant=v,Grain=grain,Ordinal=ordinal,OuterWallNS=wall,OuterCPUNS=round(((after.ru_utime-before.ru_utime)+(after.ru_stime-before.ru_stime))*1e9),HarnessStdout=p.stdout.strip());check(r);old.numeric(d/'numeric.json',r)
    except BaseException as ex:
     if d.exists():shutil.copytree(d,out/('failed-'+name))
     put(out/'failure.json',dict(trial=name,error=repr(ex)));raise
    log.write(json.dumps(r,separators=(',',':'))+'\n');log.flush();current.append(r)
    if block==0:shutil.copytree(d,out/'examples'/name)
    shutil.rmtree(d)
   print(f'block {block+1}/{blocks}: {len(current)} verified',flush=True)
 if through==blocks:put(out/'summary.json',summary(current,blocks));print('PASS',len(current),flush=True)
if __name__=='__main__':main()
