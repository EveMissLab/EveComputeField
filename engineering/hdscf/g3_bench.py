#!/usr/bin/env python3
"""G3-01 offline local benchmark. Incremental complete blocks; no failed-row deletion."""
import argparse,base64,collections,hashlib,json,math,os,pathlib,platform,random,resource,shutil,statistics,subprocess,time
P=pathlib.Path; HERE=P(__file__).resolve().parent
MODES='direct serial parallel child child-serial v3 v4 v3-recompute v3-adopt v4-recompute v4-adopt'.split()
GROUPS=[('prime',n,m) for n in (10000,100000) for m in MODES]+[('dag',8,m) for m in MODES if m not in ('serial','parallel')]
SEED=20261208;PARENT='6e8283c309da0832bfd9919e0ab325b952c305cd'
def sha(b):return hashlib.sha256(b).hexdigest()
def write(p,v):p.write_text(json.dumps(v,ensure_ascii=False,indent=2)+'\n',encoding='utf8')
def bitmap(n):
 a=bytearray(n);a[:2]=b'\1\1'
 for p in range(2,math.isqrt(n-1)+1):
  if not a[p]:
   s=p*p;a[s:n:p]=b'\1'*((n-1-s)//p+1)
 return bytes(a)
REF={n:bitmap(n) for n in (10000,100000)}
DAG={'a':'8','b':'3','c':'5','d':'15','e':'6','f':'21','g':'0','h':'0'}
def numeric(p,r):
 b=p.read_bytes();d=json.loads(b);assert sha(b)==r['ResultSHA'] and d['Kind']==r['Kind']
 if r['Kind']=='prime':
  ref=REF[r['N']];assert base64.b64decode(d['Bitmap'],validate=True)==ref and d['BitmapSHA']==sha(ref) and d['Count']==ref.count(0) and d['Sum']==sum(i for i,x in enumerate(ref) if x==0)
 else:
  assert len(d['Values'])==8 and {v['Node']:v['Value'] for v in d['Values']}==DAG
  assert [(v['Node'],v['Value']) for v in d['Outputs']]==[('f','21'),('c','5'),('h','0'),('f','21')]
def check(r):
 assert r['Protocol']=='hdscf-g3-bench/v1' and r['Verified'] and r['WallNS']>0 and all(v>=0 for v in r['CPU'].values())
 assert len({s['name'] for s in r['Stages']})==len(r['Stages']) and sum(s['wall_ns'] for s in r['Stages'])<=r['WallNS']
 m=r['Mode'];j=m.startswith(('v3','v4'));retry=m.endswith(('-recompute','-adopt'));prime=r['Kind']=='prime';ad=(2 if prime else 5) if m.endswith('-adopt') else 0
 assert r['Adopted']==ad
 n=r['Shards']-ad if j or m.startswith('child') else 0
 assert r['Launched']==r['Reaped']==r['IPC']['FreshReplies']==n
 assert r['PrefixLaunched']==r['PrefixReaped']==((3 if prime else 6) if retry else 0)
 assert r['PrefixSuccessfulIPC']['FreshReplies']==((2 if prime else 5) if retry else 0)
 assert r['Charge']==((17 if prime else 41)*(2 if retry else 1) if j else 0)
 assert r['Disk']['AnchorRecords']==r['Disk']['AnchorCommits']==(r['Disk']['LedgerRecords'] if m.startswith('v4') else 0)
 assert r['Disk']['Bytes']>0 and r['Disk']['AllocatedBytes']>=0

def stats(x):return {'median':statistics.median(x),'p95':sorted(x)[math.ceil(len(x)*.95)-1],'min':min(x),'max':max(x)}
def retry_ns(r):return sum(s['wall_ns'] for s in r['Stages'] if s['name'] in ('retry_plan','reserve','execute','export_verify','delivery'))
def summarize(rows,blocks):
 g=collections.defaultdict(list)
 for r in rows:check(r);g[(r['Kind'],r['N'],r['Mode'])].append(r)
 assert set(g)==set(GROUPS) and len(rows)==len(GROUPS)*blocks
 for kind,n in [('prime',10000),('prime',100000),('dag',8)]:assert len({r['ResultSHA'] for r in rows if (r['Kind'],r['N'])==(kind,n)})==1
 out=[];pairs=[]
 for k in GROUPS:
  a=g[k];assert sorted(r['Block'] for r in a)==list(range(blocks));s=lambda f:stats([f(r) for r in a]);m=k[2]
  out.append(dict(kind=k[0],n=k[1],mode=m,samples=len(a),wall_ms=s(lambda r:r['WallNS']/1e6),outer_ms=s(lambda r:r['OuterWallNS']/1e6),cpu_ms=s(lambda r:sum(r['CPU'].values())/1e6),outer_cpu_ms=s(lambda r:r['OuterCPUNS']/1e6),self_rss_kib=s(lambda r:r['SelfMaxRSSKiB']),child_rss_kib=s(lambda r:r['ChildMaxRSSKiB']),ipc_bytes=s(lambda r:r['IPC']['RequestBytes']+r['IPC']['ReplyBytes']),prefix_ipc_bytes=s(lambda r:r['PrefixSuccessfulIPC']['RequestBytes']+r['PrefixSuccessfulIPC']['ReplyBytes']),disk_bytes=s(lambda r:r['Disk']['Bytes']),disk_allocated_bytes=s(lambda r:r['Disk']['AllocatedBytes']),files=s(lambda r:r['Disk']['Files']),records=s(lambda r:r['Disk']['LedgerRecords']),anchor_records=s(lambda r:r['Disk']['AnchorRecords']),prefix_records=s(lambda r:r['PrefixDisk']['LedgerRecords']),charge=a[0]['Charge'],launched=a[0]['Launched'],prefix_launched=a[0]['PrefixLaunched'],adopted=a[0]['Adopted'],retry_ms=s(lambda r:retry_ns(r)/1e6) if m.endswith(('-recompute','-adopt')) else None,stages_ms={x:s(lambda r:next(z['wall_ns']/1e6 for z in r['Stages'] if z['name']==x)) for x in [z['name'] for z in a[0]['Stages']]},result_sha=a[0]['ResultSHA']))
 for kind,n in [('prime',10000),('prime',100000),('dag',8)]:
  for base,trial,metric in [('direct','child','wall'),('child-serial','v3','wall'),('v3','v4','wall')]+[(v+'-recompute',v+'-adopt',metric) for v in ('v3','v4') for metric in ('wall','retry')]:
   a=sorted(g[(kind,n,base)],key=lambda r:r['Block']);b=sorted(g[(kind,n,trial)],key=lambda r:r['Block']);f=retry_ns if metric=='retry' else lambda r:r['WallNS'];ds=[(f(y)-f(x))/1e6 for x,y in zip(a,b)];pairs.append(dict(kind=kind,n=n,base=base,trial=trial,metric=metric,ratio=stats([f(y)/f(x) for x,y in zip(a,b)]),delta_ms=stats(ds),trial_faster=sum(x<0 for x in ds),pairs=len(a)))
 return dict(scope='PASS_IN_LOCAL_BENCHMARK_SCOPE',parent=PARENT,blocks=blocks,total_samples=len(rows),groups=out,paired=pairs)
def main():
 ap=argparse.ArgumentParser();ap.add_argument('output',type=P);ap.add_argument('--blocks',type=int,default=30);ap.add_argument('--through',type=int);ap.add_argument('--audit-only',action='store_true');a=ap.parse_args();out=a.output.resolve()
 def rows():return [json.loads(l) for l in (out/'benchmark.jsonl').read_text().splitlines()]
 if a.audit_only:
  s=summarize(rows(),a.blocks);assert s==json.loads((out/'summary.json').read_text());print('AUDIT_OK',s['total_samples']);return
 assert 1<=a.blocks<=30;through=a.through or a.blocks;assert 1<=through<=a.blocks
 env={k:v for k,v in os.environ.items() if not k.startswith(('HDSCF_G3_','HDSCF_JOURNAL_','HDSCF_TEST_'))};env.update(GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
 source={p.name:sha(p.read_bytes()) for p in sorted(HERE.glob('*.go'))}
 protocol=dict(parent=PARENT,seed=SEED,blocks=a.blocks,groups=[list(x) for x in GROUPS],order='shuffle all groups in each block',fresh_process_and_authority=True,cache='not flushed; serial trials; no discarded successful rows',timeout=90,full_examples='block 0; all formal rows retained; stop and preserve failures',worker='unchanged lab; failed prefix uses existing exit-17 journal helper',metrics='stages + outer process; getrusage self and waited children; separate RSS maxima; successful canonical application payload; retained files/allocated blocks; no energy or actual fees',source_sha256=source,script_sha256=sha(P(__file__).read_bytes()))
 work=out.parent/(out.name+'-work');lab=work/'lab';test=work/'trial.test'
 if not out.exists():
  out.mkdir(parents=True);work.mkdir();(out/'examples').mkdir();write(out/'protocol.json',protocol)
  write(out/'environment.json',dict(go=subprocess.check_output(['go','version'],env=env,text=True).strip(),kernel=platform.release(),machine=platform.machine(),cpu=next(l.split(':',1)[1].strip() for l in P('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),cpu_max=P('/sys/fs/cgroup/cpu.max').read_text().strip(),memory_max=P('/sys/fs/cgroup/memory.max').read_text().strip(),gomaxprocs=4,fs=subprocess.check_output(['stat','-f','-c','%T',str(work)],text=True).strip()))
  subprocess.run(['go','build','-o',str(lab),'.'],cwd=HERE,env=env,check=True);subprocess.run(['go','test','-c','-o',str(test),'.'],cwd=HERE,env=env,check=True)
  write(out/'build.json',dict(lab_sha256=sha(lab.read_bytes()),test_sha256=sha(test.read_bytes())));(out/'benchmark.jsonl').touch()
 assert protocol==json.loads((out/'protocol.json').read_text()) and not (out/'failure.json').exists()
 assert json.loads((out/'build.json').read_text())==dict(lab_sha256=sha(lab.read_bytes()),test_sha256=sha(test.read_bytes()))
 current=rows();assert len(current)%len(GROUPS)==0;start_block=len(current)//len(GROUPS);assert start_block<=through
 rng=random.Random(SEED)
 with (out/'benchmark.jsonl').open('a') as log:
  for block in range(through):
   order=GROUPS.copy();rng.shuffle(order)
   if block<start_block:continue
   for ordinal,(kind,n,mode) in enumerate(order):
    name=f'{block:02d}-{ordinal:02d}-{kind}-{n}-{mode}';d=work/name;e=dict(env,HDSCF_G3_DIR=str(d),HDSCF_G3_KIND=kind,HDSCF_G3_MODE=mode,HDSCF_G3_N=str(n),HDSCF_G3_BLOCK=str(block),HDSCF_G3_BIN=str(lab));before=resource.getrusage(resource.RUSAGE_CHILDREN);start=time.perf_counter_ns()
    try:
     proc=subprocess.run([str(test),'-test.run=^TestG3Trial$','-test.count=1'],env=e,capture_output=True,text=True,timeout=90);wall=time.perf_counter_ns()-start;after=resource.getrusage(resource.RUSAGE_CHILDREN);assert proc.returncode==0,proc.stdout+'\n'+proc.stderr
     r=json.loads((d/'trial.json').read_text());r.update(Ordinal=ordinal,OuterWallNS=wall,OuterCPUNS=round(((after.ru_utime-before.ru_utime)+(after.ru_stime-before.ru_stime))*1e9),HarnessStdout=proc.stdout.strip());check(r);numeric(d/'numeric.json',r)
    except BaseException as ex:
     if d.exists():shutil.copytree(d,out/('failed-'+name))
     write(out/'failure.json',dict(trial=name,error=repr(ex)));raise
    log.write(json.dumps(r,separators=(',',':'))+'\n');log.flush();current.append(r)
    if block==0:shutil.copytree(d,out/'examples'/name)
    shutil.rmtree(d)
   print(f'block {block+1}/{a.blocks}: {len(current)} verified trials',flush=True)
 if through==a.blocks:
  s=summarize(current,a.blocks);write(out/'summary.json',s);print('PASS',s['total_samples'],flush=True)
if __name__=='__main__':main()
