#!/usr/bin/env python3
"""Actual provisioned managed CLI smoke; standard-library independent oracles."""
import base64, copy, hashlib, json, math, os, pathlib, shutil, struct, subprocess, sys, tempfile

def enc(v): return json.dumps(v,separators=(',',':'),ensure_ascii=True).encode('utf8')
def put(p,v): p.write_bytes(enc(v))
def sha(b): return hashlib.sha256(b).hexdigest()
def load(p): return json.loads(p.read_bytes())

def intent(kind,field,execution):
    d=dict(protocol='hdscf-bounded-intent/v1',field=field,epoch=1,execution=execution,kind=kind,output='',prime=None,dag=None,matrix=None,limits=dict(max_workers=4,max_phases=11,max_items_per_attempt=1,all_in_budget=100,until_tick=100,max_wall_ns=0,max_cpu_ns=0),reuse='previous-fresh')
    if kind=='prime':
        d['output']='full-bitmap';d['prime']=dict(n=1000);d['limits']['max_items_per_attempt']=250
    elif kind=='matrix':
        d['output']='full-int64-le-matrix';d['matrix']=dict(n=32,seed_a=0,seed_b=901);d['limits']['max_items_per_attempt']=8
    else:
        d['output']='ordered-values-and-all-nodes';d['dag']=load(pathlib.Path('examples/dag/request.json'))['graph']
    return d

def prime_ref(n):
    return bytes(1 if x<2 or any(x%d==0 for d in range(2,math.isqrt(x)+1)) else 0 for x in range(n))

def matrix_entry(i,seed):
    mask=(1<<64)-1;x=i+seed;x=((x^(x>>16))*0x7feb352d)&mask;x=((x^(x>>15))*0x846ca68b)&mask;x^=x>>16;return x%33-16

def matrix_ref(q):
    n=q['n'];a=[matrix_entry(j,q['seed_a']) for j in range(n*n)];b=[matrix_entry(j,q['seed_b']) for j in range(n*n)]
    return b''.join(struct.pack('<q',sum(a[i*n+k]*b[k*n+j] for k in range(n))) for i in range(n) for j in range(n))

def dag_ref(g):
    nodes={x['id']:x for x in g['nodes']};memo={}
    def ev(k):
        if k not in memo:
            n=nodes[k];op=n['op']
            if op=='const':memo[k]=int(n['value'])
            else:
                a,b=(ev(x) for x in n['args']);memo[k]={'add':a+b,'sub':a-b,'mul':a*b}[op]
        return memo[k]
    for k in nodes:ev(k)
    return [str(ev(k)) for k in g['outputs']]

out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=False)
work=pathlib.Path(tempfile.mkdtemp(prefix='hdscf-intent-'));root=work/'ledger';anchor=work/'anchor';lab=work/'lab';managed=work/'managed'
env=dict(os.environ,GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4');log=[]
def invoke(args,expected=0,marker=None):
    cmd=list(map(str,args));r=subprocess.run(cmd,env=env,capture_output=True,timeout=60)
    row=dict(args=cmd,exit=r.returncode,stdout=r.stdout.decode(errors='replace'),stderr=r.stderr.decode(errors='replace'));log.append(row)
    assert r.returncode==expected and (marker is None or marker in row['stderr']),row
    return r.stdout

def status(): return json.loads(invoke([managed,'authority-status',root]))
def preview(i,label):
    ip=out/(label+'-intent.json');dp=out/(label+'-decision.json');put(ip,i);invoke([managed,'authority-journal-intent-preview',root,ip,dp]);d=load(dp);assert d['digest']==sha(enc(d['body']));assert d['body']['intent_sha256']==sha(enc(i));return ip,dp,d
try:
    invoke(['go','build','-tags','hdscf_incremental,hdscf_batch','-o',lab,'.'])
    settings=dict(capacity=dict(workers=4,ipc=4,ports=8,retained_bytes=1000000),budget=200,fields=[dict(field=k,budget=100) for k in ['dag','matrix','prime']]);put(out/'settings.json',settings)
    invoke([lab,'authority-anchor-init',root,anchor,out/'settings.json']);cfg=sha((root/'config.json').read_bytes());pins=f'-X main.managedRoot={root} -X main.managedAnchor={anchor} -X main.managedConfigSHA={cfg}'
    invoke(['go','build','-tags','hdscf_managed,hdscf_incremental,hdscf_batch','-ldflags',pins,'-o',managed,'.']);before=status();assert before['seq']==0 and before['spent']==0
    missing=intent('prime','prime','missing');missing['limits']['all_in_budget']=None
    unsupported=intent('prime','prime','unsupported');unsupported['kind']='unknown'
    hard=intent('matrix','matrix','hard');hard['limits']['max_wall_ns']=10**12
    impossible=intent('prime','prime','no-budget');impossible['limits']['all_in_budget']=0
    for label,i,want in [('missing',missing,'NEEDS_CLARIFICATION'),('unsupported',unsupported,'UNSUPPORTED_CONTRACT'),('hard-limit',hard,'UNRESOLVED'),('no-budget',impossible,'NO_FEASIBLE_PLAN')]:
        ip,dp,d=preview(i,label);assert d['body']['status']==want and d['body']['proposed_reservation'] is None
        invoke([managed,'authority-journal-intent-reserve',root,ip,dp],1,'INTENT_NOT_READY')
    i=intent('prime','prime','prime-exec');ip,dp,d=preview(i,'prime');assert d['body']['status']=='READY_W0';assert d['body']['seq']==0
    j=intent('matrix','matrix','matrix-exec');jp,jd,stale=preview(j,'stale-matrix');assert stale['body']['status']=='READY_W0'
    # Hash consistency alone must not authorize a modified budget/claim.
    forged=copy.deepcopy(d);forged['body']['proposed_reservation']['charge']-=1;forged['digest']=sha(enc(forged['body']));put(out/'forged-decision.json',forged)
    invoke([managed,'authority-journal-intent-reserve',root,ip,out/'forged-decision.json'],1,'STALE_OR_MISMATCH')
    assert status()==before
    grants=[];results=[]
    for kind,req,pp,dd in [('prime',i,ip,dp),('dag',intent('dag','dag','dag-exec'),None,None),('matrix',j,None,None)]:
        if pp is None:pp,dd,decision=preview(req,kind)
        else:decision=d
        assert decision['body']['status']=='READY_W0'
        g=json.loads(invoke([managed,'authority-journal-intent-reserve',root,pp,dd]));assert g['state']=='RESERVED';assert g['grant']==decision['body']['proposed_reservation']['grant'];assert g['charge']==decision['body']['proposed_reservation']['charge']
        if kind=='prime':invoke([managed,'authority-journal-intent-reserve',root,jp,jd],1,'STALE_OR_MISMATCH')
        invoke([managed,'authority-journal-intent-reserve',root,pp,dd],1,'STALE_OR_MISMATCH')
        v=json.loads(invoke([managed,'authority-journal-run',root,g['grant']]));assert v['state']=='SUCCEEDED' and v['launched']==v['reaped']==(8 if kind=='dag' else 4);grants.append(v)
        rp=out/(kind+'-result.json');invoke([managed,'authority-export',root,g['grant'],rp]);invoke([managed,'authority-journal-verify',root,g['grant'],rp]);x=load(rp);b=x['body'];assert x['digest']==sha(enc(b));assert len(b['proofs'])==v['launched']
        if kind=='prime': assert base64.b64decode(b['bitmap'],validate=True)==prime_ref(req['prime']['n'])
        elif kind=='dag':assert [x['value'] for x in b['outputs']]==dag_ref(req['dag'])
        else:assert base64.b64decode(b['matrix_data'],validate=True)==matrix_ref(req['matrix'])
        results.append(dict(kind=kind,digest=x['digest'],launched=v['launched'],charge=v['charge'],independent_oracle=True))
    invoke([managed,'worker'],1,'MANAGED_ENTRY_DENIED');invoke([managed,'authority-journal-intent-run',root,grants[0]['grant']],1,'MANAGED_ENTRY_DENIED')
    invoke([lab,'authority-anchor-init',work/'other',work/'other-anchor',out/'settings.json']);invoke([managed,'authority-journal-intent-preview',work/'other',ip,out/'outside.json'],1,'MANAGED_AUTHORITY_SCOPE')
    s=status();assert s['seq']==57 and s['spent']==76 and not any(s['held'].values()),s
    invoke([managed,'authority-checkpoint',root,out/'checkpoint.json']);invoke([managed,'authority-verify-checkpoint',root,out/'checkpoint.json'])
    for k in range(1,s['seq']+1):
        p=f'txn-{k:06}.json';assert (root/p).read_bytes()==(anchor/p).read_bytes()
    shutil.copytree(root,out/'ledger-snapshot');shutil.copytree(anchor,out/'anchor-snapshot')
    summary=dict(status='PASS_IN_LOCAL_SCOPE',commands=len(log),expected_rejections=sum(x['exit']!=0 for x in log),authority=s,managed_binary_sha256=sha(managed.read_bytes()),results=results,model_calls=0,snapshot_warning='original paths/inodes not live; evidence only')
    (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n',encoding='utf8');print('managed intent PASS',len(log),'commands',s['seq'],'transactions',s['spent'],'units')
finally:
    (out/'cli.jsonl').write_text(''.join(json.dumps(x)+'\n' for x in log),encoding='utf8');shutil.rmtree(work)
