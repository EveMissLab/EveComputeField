#!/usr/bin/env python3
"""Provision one local managed executable and verify an approved matrix plan."""
import base64,hashlib,json,os,sys,tempfile,subprocess,pathlib,shutil
from g3_matrix_authority_bench import enc,put,load,request,settings,reference,sha
out=pathlib.Path(sys.argv[1]).resolve();out.mkdir(parents=True,exist_ok=False)
work=pathlib.Path(tempfile.mkdtemp(prefix='hdscf-matrix-managed-'));root=work/'ledger';anchor=work/'anchor';lab=work/'lab';managed=work/'managed'
log=[];env=dict(os.environ,GOTOOLCHAIN='local',GOPROXY='off',GOSUMDB='off',GOMAXPROCS='4')
def invoke(args,expected=0,marker=None):
    r=subprocess.run(list(map(str,args)),env=env,capture_output=True,timeout=120);row=dict(args=list(map(str,args)),exit=r.returncode,stdout=r.stdout.decode(errors='replace'),stderr=r.stderr.decode(errors='replace'));log.append(row)
    assert r.returncode==expected and (marker is None or marker in row['stderr']),row
    return r.stdout
try:
    invoke(['go','build','-tags','hdscf_incremental,hdscf_batch','-o',lab,'.']);put(out/'settings.json',settings());invoke([lab,'authority-anchor-init',root,anchor,out/'settings.json']);cfg=sha((root/'config.json').read_bytes())
    pins=f'-X main.managedRoot={root} -X main.managedAnchor={anchor} -X main.managedConfigSHA={cfg}'
    invoke(['go','build','-tags','hdscf_managed,hdscf_incremental,hdscf_batch','-ldflags',pins,'-o',managed,'.'])
    q=request(128,0);c=dict(base=q,available=dict(workers=4,ipc=4,ports=8,retained_bytes=1000000),max_rows_per_attempt=32,max_wall_ns=0,max_cpu_ns=0,bounds=[]);put(out/'choice.json',c)
    invoke([managed,'authority-journal-choose-matrix',out/'choice.json',out/'selection.json']);sel=load(out/'selection.json');assert sel['status']=='SELECTED_IN_MODEL' and sel['selected']['matrix']['request']['shards']==4
    # Preview is not a grant. Submit the exact selected plan to the live authority.
    put(out/'plan.json',sel['selected']);put(out/'adopt.json',[])
    c['max_wall_ns']=100000000;put(out/'choice-unmeasured.json',c);invoke([managed,'authority-journal-choose-matrix',out/'choice-unmeasured.json',out/'selection-unmeasured.json']);u=load(out/'selection-unmeasured.json');assert u['status']=='UNRESOLVED' and u['selected'] is None
    grant=json.loads(invoke([managed,'authority-journal-reserve',root,out/'plan.json',out/'adopt.json',10]))['grant']
    invoke([managed,'authority-journal-run-resident',root,grant],1,'MANAGED_ENTRY_DENIED')
    invoke([managed,'worker'],1,'MANAGED_ENTRY_DENIED')
    invoke([lab,'authority-anchor-init',work/'other',work/'other-anchor',out/'settings.json']);invoke([managed,'authority-status',work/'other'],1,'MANAGED_AUTHORITY_SCOPE')
    v=json.loads(invoke([managed,'authority-journal-run',root,grant]));assert v['state']=='SUCCEEDED' and v['launched']==v['reaped']==4
    invoke([managed,'authority-export',root,grant,out/'result.json']);invoke([managed,'authority-journal-verify',root,grant,out/'result.json']);result=load(out/'result.json');b=result['body'];assert base64.b64decode(b['matrix_data'],validate=True)==reference(128) and b['matrix_sha256']==sha(reference(128))
    s=json.loads(invoke([managed,'authority-status',root]));assert s['seq']==15 and s['spent']==20 and not any(s['held'].values())
    invoke([managed,'authority-checkpoint',root,out/'checkpoint.json']);invoke([managed,'authority-verify-checkpoint',root,out/'checkpoint.json'])
    for i in range(1,s['seq']+1):
        p=f'txn-{i:06}.json';assert (root/p).read_bytes()==(anchor/p).read_bytes()
    shutil.copytree(root,out/'ledger-snapshot');shutil.copytree(anchor,out/'anchor-snapshot')
    put(out/'summary.json',dict(status='PASS_IN_LOCAL_SCOPE',commands=len(log),expected_rejections=sum(r['exit']!=0 for r in log),config_sha256=cfg,managed_binary_sha256=sha(managed.read_bytes()),result_sha256=b['matrix_sha256'],grant=v,authority=s,snapshot_warning='original paths/inodes no longer live; evidence only'));print('managed matrix PASS',len(log),'commands',s['seq'],'transactions')
finally:
    (out/'cli.jsonl').write_text(''.join(json.dumps(x)+'\n' for x in log),encoding='utf8');shutil.rmtree(work)
