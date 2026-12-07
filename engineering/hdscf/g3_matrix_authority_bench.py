#!/usr/bin/env python3
"""Bounded local v4 matrix integration benchmark. No network, no fees, no inference.
Whole CLI pipeline includes fresh authority initialization, planning, reservation,
run, export, exact journal verification and status. Independent NumPy full output
comparison is outside this interval. This is exploratory, not a timing certificate.
"""
import argparse,base64,collections,hashlib,json,os,pathlib,platform,random,resource,statistics,subprocess,time
import numpy as np

def sha(b):return hashlib.sha256(b).hexdigest()
def enc(v):return json.dumps(v,separators=(',',':'),ensure_ascii=False).encode()
def put(p,v):p.write_bytes(enc(v))
def load(p):return json.loads(p.read_bytes())
def request(n,shards,field='matrix',execution='exec-1',epoch=1):
    return dict(field=field,epoch=epoch,execution=execution,contract='dense-int64-matmul/v1',n=n,seed_a=101,seed_b=901,shards=shards,max_phases=11,all_in_budget=100)
def settings():
    return dict(capacity=dict(workers=4,ipc=4,ports=8,retained_bytes=1000000),budget=1000,fields=[dict(field='matrix',budget=1000)])
def reference(n):
    def gen(seed):
        a=np.arange(n*n,dtype=np.uint64)+np.uint64(seed)
        a=(a^(a>>np.uint64(16)))*np.uint64(0x7feb352d)
        a=(a^(a>>np.uint64(15)))*np.uint64(0x846ca68b)
        a^=a>>np.uint64(16)
        return ((a%33).astype(np.int64)-16).reshape(n,n)
    return (gen(101)@gen(901)).astype('<i8',copy=False).tobytes()
def cpu():
    x=resource.getrusage(resource.RUSAGE_CHILDREN);return int((x.ru_utime+x.ru_stime)*1e9)
def cmd(binary,*args,expected=0):
    a=time.perf_counter_ns();r=subprocess.run([str(binary),*map(str,args)],capture_output=True,timeout=120);b=time.perf_counter_ns()
    if r.returncode!=expected:raise RuntimeError((args,r.returncode,r.stdout[-300:],r.stderr[-300:]))
    return r.stdout,b-a

def one(binary,d,n,shards,mode,ref,block):
    d.mkdir(parents=True);ledger=d/'ledger';anchor=d/'anchor';rq=d/'request.json';cfg=d/'settings.json';ad=d/'adoptions.json';plan=d/'plan.json';result=d/'result.json'
    put(rq,request(n,shards));put(cfg,settings());put(ad,[])
    c0=cpu();t0=time.perf_counter_ns();dur={}
    _,dur['init']=cmd(binary,'authority-anchor-init',ledger,anchor,cfg)
    _,dur['plan']=cmd(binary,'authority-journal-plan-matrix',rq,plan)
    x,dur['reserve']=cmd(binary,'authority-journal-reserve',ledger,plan,ad,10);grant=json.loads(x)['grant']
    x,dur['run']=cmd(binary,'authority-journal-run-resident' if mode=='resident' else 'authority-journal-run',ledger,grant);v=json.loads(x)
    _,dur['export']=cmd(binary,'authority-export',ledger,grant,result)
    _,dur['verify']=cmd(binary,'authority-journal-verify',ledger,grant,result)
    x,dur['status']=cmd(binary,'authority-status',ledger);status=json.loads(x);wall=time.perf_counter_ns()-t0;cp=cpu()-c0
    r=load(result);b=r['body'];data=base64.b64decode(b['matrix_data'],validate=True)
    assert b['matrix_n']==n and b['kind']=='matrix' and b['evidence']=='EXACT_IN_SCOPE' and data==ref and b['matrix_sha256']==sha(ref)
    assert len(b['proofs'])==shards and all(p['kind']=='FRESH' and p['index']==i for i,p in enumerate(b['proofs']))
    assert v['state']=='SUCCEEDED' and v['launched']==v['reaped']==(1 if mode=='resident' else shards)
    if mode=='resident': assert v['resident']['exchanges']==shards
    assert status['seq']==3+3*shards and not any(status['held'].values())
    assert v['charge']==5+3*shards+(n**3+999999)//1000000 and status['spent']==v['charge']
    files=sorted(ledger.glob('txn-*.json'));assert len(files)==status['seq']
    for p in files:assert p.read_bytes()==(anchor/p.name).read_bytes()
    assert len(list(anchor.glob('commit-*.json')))==status['seq']
    return dict(block=block,n=n,shards=shards,mode=mode,wall_ns=wall,cpu_ns=cp,phase_ns=dur,workers=v['launched'],reaped=v['reaped'],transactions=status['seq'],charge=v['charge'],output_bytes=len(data),matrix_sha256=sha(data),ledger_bytes=sum(p.stat().st_size for p in files),anchor_bytes=sum(p.stat().st_size for p in anchor.iterdir() if p.is_file()),verified=True)
def summarize(rows):
    groups=collections.defaultdict(list)
    for r in rows:
        assert r['verified'];groups[(r['n'],r['shards'],r['mode'])].append(r)
    result=[]
    for (n,s,m),a in sorted(groups.items()):
        v=dict(n=n,shards=s,mode=m,samples=len(a))
        for k in ('wall_ns','cpu_ns','ledger_bytes','anchor_bytes','workers','transactions','charge'):
            v[k+'_median']=statistics.median(x[k] for x in a)
        v['run_ns_median']=statistics.median(x['phase_ns']['run'] for x in a)
        result.append(v)
    return dict(samples=len(rows),workers=sum(x['workers'] for x in rows),transactions=sum(x['transactions'] for x in rows),groups=result)
def main():
    p=argparse.ArgumentParser();p.add_argument('output',type=pathlib.Path);p.add_argument('--binary',type=pathlib.Path);p.add_argument('--blocks',type=int,default=8);p.add_argument('--through',type=int);p.add_argument('--audit-only',action='store_true');p.add_argument('--smoke-boundary',action='store_true');a=p.parse_args()
    out=a.output.resolve();out.mkdir(parents=True,exist_ok=True);raw=out/'benchmark.jsonl'
    if a.audit_only:
        rows=[json.loads(x) for x in raw.read_text().splitlines()];want=load(out/'summary.json');proto=load(out/'protocol.json')
        assert summarize(rows)==want and len(rows)==len(proto['order'])
        assert [[r['block'],r['n'],r['shards'],r['mode']] for r in rows]==proto['order']
        refs={n:reference(n) for n in (128,256)}
        for r in rows:
            n,s,m=r['n'],r['shards'],r['mode'];assert r['matrix_sha256']==sha(refs[n]) and r['output_bytes']==8*n*n and r['transactions']==3+3*s and r['workers']==r['reaped']==(1 if m=='resident' else s) and r['charge']==5+3*s+(n**3+999999)//1000000
            if r['block']==0:
                d=out/'runs'/f'00-{n}-{s}-{m}';b=load(d/'result.json')['body'];assert base64.b64decode(b['matrix_data'],validate=True)==refs[n]
                for f in (d/'ledger').glob('txn-*.json'):assert f.read_bytes()==(d/'anchor'/f.name).read_bytes()
        print(json.dumps(want,indent=2));return
    binary=a.binary.resolve();assert binary.is_file()
    if a.smoke_boundary:
        row=one(binary,out/'boundary-320',320,1,'cold',reference(320),-1);put(out/'boundary.json',row);print(row);return
    assert 1<=a.blocks<=30 and 1<=(a.through or a.blocks)<=a.blocks
    menu=[(n,s,'cold') for n in (128,256) for s in (1,2,4,8)]+[(n,4,'resident') for n in (128,256)]
    rng=random.Random(2026120804);order=[]
    for block in range(a.blocks):
        z=menu[:];rng.shuffle(z);order.extend((block,*x) for x in z)
    proto=dict(seed=2026120804,blocks=a.blocks,order=order,measurement='fresh CLI init-plan-reserve-run-export-verify-status, NumPy full verification outside timing',scope='exploratory local integration; not a trusted performance bound',binary_sha256=sha(binary.read_bytes()))
    protocol=out/'protocol.json';
    if protocol.exists():assert protocol.read_bytes()==enc(proto)
    else:
        put(protocol,proto);put(out/'environment.json',dict(go=subprocess.check_output(['go','version'],text=True).strip(),machine=platform.machine(),python=platform.python_version(),numpy=np.__version__,cpu_max=pathlib.Path('/sys/fs/cgroup/cpu.max').read_text().strip(),memory_max=pathlib.Path('/sys/fs/cgroup/memory.max').read_text().strip(),gomaxprocs=os.environ.get('GOMAXPROCS'),processor=next((l.split(':',1)[1].strip() for l in pathlib.Path('/proc/cpuinfo').read_text().splitlines() if l.startswith('model name')),'unknown')))
    rows=[json.loads(x) for x in raw.read_text().splitlines()] if raw.exists() else []
    assert [(r['block'],r['n'],r['shards'],r['mode']) for r in rows]==order[:len(rows)]
    refs={n:reference(n) for n in (128,256)}
    work=out/'runs';work.mkdir(exist_ok=True)
    import shutil
    for block,n,s,m in order[len(rows):10*(a.through or a.blocks)]:
        d=work/f'{block:02d}-{n}-{s}-{m}';assert not d.exists(),str(d)
        row=one(binary,d,n,s,m,refs[n],block)
        with raw.open('a',encoding='utf8') as f:f.write(json.dumps(row,sort_keys=True)+'\n');f.flush();os.fsync(f.fileno())
        rows.append(row)
        if block!=0:shutil.rmtree(d)
    summary=summarize(rows);put(out/'summary.json',summary);print('verified samples',len(rows),'of',len(order),flush=True)
if __name__=='__main__':main()
