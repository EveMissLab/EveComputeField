#!/usr/bin/env python3
"""G4-02 provisioned managed proposal smoke; standard-library independent oracles."""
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
work=pathlib.Path(tempfile.mkdtemp(prefix='hdscf-proposal-'));root=work/'ledger';anchor=work/'anchor';lab=work/'lab';managed=work/'managed'
env=dict(os.environ,GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4');log=[]
def invoke(args,expected=0,marker=None):
    cmd=list(map(str,args));r=subprocess.run(cmd,env=env,capture_output=True,timeout=60)
    row=dict(args=cmd,exit=r.returncode,stdout=r.stdout.decode(errors='replace'),stderr=r.stderr.decode(errors='replace'));log.append(row)
    assert r.returncode==expected and (marker is None or marker in row['stderr']),row
    return r.stdout

def status(): return json.loads(invoke([managed,'authority-status',root]))
def evaluate(i,label,policy='policy.json',op='evaluate'):
    ip=out/(label+'-intent.json');dp=out/(label+'-report.json');put(ip,i);invoke([managed,'authority-journal-proposal-'+op,root,ip,out/policy,dp]);d=load(dp);assert d['digest']==sha(enc(d['body']));assert d['body']['base']['body']['intent_sha256']==sha(enc(i));return ip,dp,d

def approve(d,yes=True):
    return dict(protocol='hdscf-proposal-approval/v1',report_sha256=d['digest'],candidate_intent_sha256=sha(enc(d['body']['candidate_intent'])),candidate_decision_sha256=d['body']['candidate_decision']['digest'],approved=yes)

def incomplete(kind,execution):
    i=intent(kind,kind,execution);i['output']='';i['reuse']='';i['limits']['max_workers']=0;return i

try:
    invoke(['go','build','-tags','hdscf_incremental,hdscf_batch','-o',lab,'.'])
    settings=dict(capacity=dict(workers=4,ipc=4,ports=8,retained_bytes=1000000),budget=200,fields=[dict(field=k,budget=100) for k in ['dag','matrix','prime']]);put(out/'settings.json',settings)
    put(out/'policy.json',dict(protocol='hdscf-proposal/v1',max_calls=1,timeout_ms=2000));put(out/'disabled.json',dict(protocol='hdscf-proposal/v1',max_calls=0,timeout_ms=0))
    invoke([lab,'authority-anchor-init',root,anchor,out/'settings.json']);cfg=sha((root/'config.json').read_bytes());pins=f'-X main.managedRoot={root} -X main.managedAnchor={anchor} -X main.managedConfigSHA={cfg}'
    invoke(['go','build','-tags','hdscf_managed,hdscf_incremental,hdscf_batch','-ldflags',pins,'-o',managed,'.']);before=status();assert before['seq']==0 and before['spent']==0
    missing=incomplete('prime','missing-budget');missing['limits']['all_in_budget']=None
    hard=incomplete('matrix','hard');hard['limits']['max_wall_ns']=1000000000
    unsupported=intent('prime','prime','unsupported');unsupported['kind']='unknown'
    impossible=intent('prime','prime','no-budget');impossible['limits']['all_in_budget']=0
    blocked=[('complete',intent('prime','prime','complete'),'W0_READY','policy.json'),('missing',missing,'USER_INPUT_REQUIRED','policy.json'),('hard',hard,'BOUND_REQUIRED','policy.json'),('unsupported',unsupported,'CONTRACT_REVIEW_REQUIRED','policy.json'),('no-budget',impossible,'STOP','policy.json'),('disabled',incomplete('prime','disabled'),'W1_DISABLED','disabled.json')]
    for label,i,want,pol in blocked:
        _,_,d=evaluate(i,label,pol);assert d['body']['status']==want and d['body']['ticket'] is None and d['body']['reply'] is None and d['body']['candidate_intent'] is None
    assert status()==before
    i=incomplete('prime','prime-exec');ip,dp,d=evaluate(i,'route',op='route');assert d['body']['status']=='W1_ALLOWED' and d['body']['reply'] is None
    ticket=d['body']['ticket'];assert set(ticket['body'])=={'protocol','base_decision_sha256','policy_sha256','kind','problem_size','missing'}
    ip,dp,d=evaluate(i,'stale');assert d['body']['status']=='REVIEW_REQUIRED';assert status()==before
    put(out/'stale-approval.json',approve(d));invoke([managed,'authority-tick',root,1]);invoke([managed,'authority-journal-proposal-reserve',root,ip,out/'policy.json',dp,out/'stale-approval.json'],1,'PROPOSAL_STALE_OR_MISMATCH')
    grants=[];results=[];stub_success=1
    for kind in ['prime','dag','matrix']:
        i=incomplete(kind,kind+'-exec');ip,dp,d=evaluate(i,kind);stub_success+=1;assert d['body']['status']=='REVIEW_REQUIRED';b=d['body'];c=b['candidate_intent'];assert c['limits']['all_in_budget']==i['limits']['all_in_budget'] and c['limits']['until_tick']==i['limits']['until_tick'] and c['limits']['max_items_per_attempt']==i['limits']['max_items_per_attempt'];assert c['field']==i['field'] and c['execution']==i['execution'] and c['prime']==i['prime'] and c['dag']==i['dag'] and c['matrix']==i['matrix'];assert c['reuse']=='none' and c['limits']['max_workers']==1
        state=status();assert state['seq']==b['base']['body']['seq'] and state['spent']==sum(g['charge'] for g in grants)
        tp=out/(kind+'-ticket.json');rp=out/(kind+'-reply.json');put(tp,b['ticket']);put(rp,b['reply']);review=out/(kind+'-review.json');invoke([managed,'authority-journal-proposal-review',root,ip,out/'policy.json',tp,rp,review]);assert review.read_bytes()==dp.read_bytes()
        if kind=='prime':
            bad=copy.deepcopy(b['reply']);bad['patch']['budget']=999;put(out/'illegal-reply.json',bad);invoke([managed,'authority-journal-proposal-review',root,ip,out/'policy.json',tp,out/'illegal-reply.json',out/'illegal-review.json'],1,'NONCANONICAL_JSON')
            put(out/'denied-approval.json',approve(d,False));invoke([managed,'authority-journal-proposal-reserve',root,ip,out/'policy.json',dp,out/'denied-approval.json'],1,'PROPOSAL_APPROVAL_OR_RESERVATION')
            forged=copy.deepcopy(d);forged['body']['candidate_intent']['limits']['all_in_budget']=999;forged['digest']=sha(enc(forged['body']));put(out/'forged-report.json',forged);put(out/'forged-approval.json',approve(forged));invoke([managed,'authority-journal-proposal-reserve',root,ip,out/'policy.json',out/'forged-report.json',out/'forged-approval.json'],1,'PROPOSAL_STALE_OR_MISMATCH')
            assert status()==state
        ap=out/(kind+'-approval.json');put(ap,approve(d));g=json.loads(invoke([managed,'authority-journal-proposal-reserve',root,ip,out/'policy.json',dp,ap]));assert g['state']=='RESERVED' and g['grant']==b['candidate_decision']['body']['proposed_reservation']['grant'];grants.append(g)
        inspect=out/(kind+'-reserved.json');invoke([managed,'authority-journal-inspect',root,g['grant'],inspect]);assert load(inspect)['proposal_approval']==dict(original_intent=i,policy=load(out/'policy.json'),report=d,approval=load(ap));assert status()['seq']==state['seq']+1
        invoke([managed,'authority-journal-proposal-reserve',root,ip,out/'policy.json',dp,ap],1,'PROPOSAL_STALE_OR_MISMATCH')
        v=json.loads(invoke([managed,'authority-journal-run',root,g['grant']]));assert v['state']=='SUCCEEDED' and v['launched']==v['reaped']==(8 if kind=='dag' else 4)
        result=out/(kind+'-result.json');invoke([managed,'authority-export',root,g['grant'],result]);invoke([managed,'authority-journal-verify',root,g['grant'],result]);x=load(result);z=x['body'];assert x['digest']==sha(enc(z));assert len(z['proofs'])==v['launched']
        if kind=='prime':assert base64.b64decode(z['bitmap'],validate=True)==prime_ref(i['prime']['n'])
        elif kind=='dag':assert [x['value'] for x in z['outputs']]==dag_ref(i['dag'])
        else:assert base64.b64decode(z['matrix_data'],validate=True)==matrix_ref(i['matrix'])
        results.append(dict(kind=kind,digest=x['digest'],launched=v['launched'],reaped=v['reaped'],charge=v['charge'],independent_oracle=True))
    invoke([managed,'authority-journal-proposal-run',root,grants[0]['grant']],1,'MANAGED_ENTRY_DENIED')
    invoke([lab,'authority-anchor-init',work/'other',work/'other-anchor',out/'settings.json']);invoke([managed,'authority-journal-proposal-route',work/'other',ip,out/'policy.json',out/'outside.json'],1,'MANAGED_AUTHORITY_SCOPE')
    s=status();assert s['seq']==58 and s['spent']==76 and not any(s['held'].values()),s
    invoke([managed,'authority-checkpoint',root,out/'checkpoint.json']);invoke([managed,'authority-verify-checkpoint',root,out/'checkpoint.json'])
    proofs=0
    for k in range(1,s['seq']+1):
        n=f'txn-{k:06}.json';assert (root/n).read_bytes()==(anchor/n).read_bytes();event=load(root/n)['body']['event'];proofs+=int('proposal_approval' in event)
    assert proofs==3
    shutil.copytree(root,out/'ledger-snapshot');shutil.copytree(anchor,out/'anchor-snapshot')
    summary=dict(status='PASS_IN_LOCAL_PROPOSAL_SCOPE',commands=len(log),expected_rejections=sum(x['exit']!=0 for x in log),successful_stub_evaluations=stub_success,noninvoking_routes=len(blocked),pure_route_calls=1,model_calls=0,proof_records=proofs,authority=s,managed_binary_sha256=sha(managed.read_bytes()),results=results,snapshot_warning='original paths/inodes not live; evidence only')
    (out/'summary.json').write_text(json.dumps(summary,indent=2)+'\n',encoding='utf8');print('managed proposal PASS',len(log),'commands',s['seq'],'transactions',s['spent'],'units',stub_success,'successful stub evaluations')
finally:
    (out/'cli.jsonl').write_text(''.join(json.dumps(x)+'\n' for x in log),encoding='utf8');shutil.rmtree(work)
