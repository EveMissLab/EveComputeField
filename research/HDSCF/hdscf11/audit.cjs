const SPECS=[
  {
    "key": "h0",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-00.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "e9e5abf6f5acb6260185a964bedf9b5beaf19fcf"
  },
  {
    "key": "h1",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-01.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "8e3093607e04b418d7fd166850434ebc6ccc976d"
  },
  {
    "key": "h2",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-02.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "451a47cae43d20545ac77a758872180ae04eadee"
  },
  {
    "key": "h3",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-03.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "dd45e132ac9cc6ba5d0511a9e71777df6ebc0046"
  },
  {
    "key": "h4",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-04.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "3b98de384fc7ba667ced2c8c24f9c05e20820871"
  },
  {
    "key": "h5",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-05.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "7f29b29981c9e1357b54b9b426a07bc28af7c29a"
  },
  {
    "key": "h6",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-06.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "bdc52664f983999bfb65ba94b0c0b66d966f7b55"
  },
  {
    "key": "h7",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-07.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "3b98dad2f54b7d45ef5a18f8bd842542bbbf3072"
  },
  {
    "key": "h8",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-08.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "d76f5a1766c76edc10f3b7e4e6b172cddd2a0e0b"
  },
  {
    "key": "h9",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-09.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "55bf41a580d04d743375d3fecd17b4f8bd99ba2e"
  },
  {
    "key": "h10",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/HDSCF/HDSCF-10.md",
    "ref": "b41d5280cd5240eccf258e32b737fadee86b9e30",
    "sha": "970d10b446fa84d237b20b94dace5c7866c2aa02"
  },
  {
    "key": "a8",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/AIDCC/AIDCC-08.md",
    "ref": "b52fc0845c8fde0d30cd093864dcd3150713e4c1",
    "sha": "55172b7a97f2e00b6af91a51cd4060f36e1364d1"
  },
  {
    "key": "a10",
    "repository_full_name": "EveMissLab/EveComputeField",
    "path": "research/AIDCC/AIDCC-10.md",
    "ref": "b52fc0845c8fde0d30cd093864dcd3150713e4c1",
    "sha": "3c94a481b2303acca7c0b4e6c612bfcbf317882c"
  },
  {
    "key": "s6",
    "repository_full_name": "EveMissLab/Frontier-Scaling-Lab",
    "path": "docs/sdieb/SDIEB-06.md",
    "ref": "a65346cd0a637f0433fa6e6b9801b7efe94630f6",
    "sha": "de06b59ac89098bdd4525c0f4d3af65ea833dd30"
  },
  {
    "key": "s7",
    "repository_full_name": "EveMissLab/Frontier-Scaling-Lab",
    "path": "docs/sdieb/SDIEB-07.md",
    "ref": "a65346cd0a637f0433fa6e6b9801b7efe94630f6",
    "sha": "2f3ce262d277a0066772e9ff466b0b764481a290"
  }
];
const EXPECT=[8787,9534,6022,3320,915,8628,115,8917,2791,1151],BEXPECT=[6,6,7,4,4,5,50,84];
function eq(a,b,m=""){if(a!==b)throw Error("ASSERT "+m+" "+String(a)+" != "+String(b))}

function same(a,b){return JSON.stringify(a)===JSON.stringify(b)}

function clone(x){return JSON.parse(JSON.stringify(x))}

function block(s){const m=s.match(/```javascript\n([\s\S]*?)\n```/);if(!m)throw Error("CODE BLOCK");return m[1]}

function load(s,names){return Function(block(s).replace(/console\.log\(tests\(\)\);\s*$/,"return {"+names.join(",")+"};"))()}

function format(s){const p=s.replace(/```[\s\S]*?```/g,"").replace(/^(?: {4}|\t).*$/gm,"");return !/[\u0000\uFFFD\r]/.test(s)&&s.endsWith("\n")&&!/[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/.test(s)&&p.split("\n").filter(l=>l==="$$").length%2===0&&p.split("\n").every(l=>l==="$$"||(l.match(/(?<!\\)\$/g)||[]).length%2===0)&&!/\\[\[\]()]/.test(p)}

function lower(P,c,s,p){
 const checked=P.inspect(c,s,p);eq(checked.status,"FEASIBLE_IN_MODEL");
 const v=Object.fromEntries(c.resources.map(r=>[r.id,Array(8).fill(0)])),tm=new Map(p.tasks.map(t=>[t.id,t]));
 const add=(k,a,b,n)=>{for(let t=a;t<b;t++)v[k][t]+=n};
 for(const t of s.tasks){const a=tm.get(t.id),o=t.options.find(o=>o.device===a.device);for(const [k,n] of Object.entries(o.use))add(k,a.start,a.start+o.dur,n)}
 for(const e of s.edges){const a=tm.get(e.from),r=p.routes.find(x=>x.id===e.id);let at=a.device;add(c.devices.find(d=>d.id===at).buffer,0,8,e.size);
  for(let i=0;i<r.path.length;i++){const l=c.links.find(l=>l.id===r.path[i]),st=r.starts[i],end=st+P.duration(e,l);for(const k of l.rateKeys)add(k,st,end,e.rate);for(const [k,n] of Object.entries(l.extra))add(k,st,end,n);at=l.to;add(c.devices.find(d=>d.id===at).buffer,0,8,e.size)}
  eq(at,tm.get(e.to).device);
 }
 for(const k of Object.keys(v))eq(Math.max(...v[k]),checked.peaks[k]);
 return {v,cost:checked.cost,time:checked.time};
}

function owner(k){return k.endsWith("-a")?"a":k.endsWith("-b")?"b":"s"}

function claimRows(v){return Object.entries(v).filter(([_,a])=>a.some(n=>n>0)).map(([resource,slots])=>({resource,owner:owner(resource),slots}))}

function lowerGuard(P,c,s,p,e){
 // Trusted registry, fresh authentic approval and worst cleanup bounds are external.
 const r=P.inspect(c,s,p);if(r.status!=="FEASIBLE_IN_MODEL")return false;
 const l=lower(P,c,s,p),expected=claimRows(l.v).sort((a,b)=>a.resource.localeCompare(b.resource));
 if(!e||!Array.isArray(e.claims))return false;
 return e.contract===s.contract&&e.placement===JSON.stringify(p)&&e.binding===p.subject&&e.catalog===c.revision&&Number.isSafeInteger(e.charge)&&e.charge>=l.cost&&same(e.claims.slice().sort((a,b)=>a.resource.localeCompare(b.resource)),expected);
}

function probes(S){
 const P=load(S.h4,["fixture","solve","inspect","duration"]),A=load(S.h5,["envelope","init","activate","owners"]),B=load(S.h6,["bridge"]),W=load(S.h8,["registry","request","profile","session","must","admit","route","step"]),V=load(S.h7,["context","receipts","settle"]),D=load(S.h1,["fixture","assignment","certificate","execute","canonical"]),K=load(S.h9,["fixture","solve","delta"]);
 const {c,s}=P.fixture(),p=P.solve(c,s).best.plan,L=lower(P,c,s,p);
 const config={revision:c.revision,budget:100,resources:c.resources.map(r=>({id:r.id,owner:owner(r.id),cap:r.cap})),approved:[]};
 const e=A.envelope(config,"audit-exec","audit-field",1,2,claimRows(L.v),L.cost+2,{contract:s.contract,placement:JSON.stringify(p),binding:p.subject,partition:s.variant});
 function approved(x){const z={...config,approved:[x]},st=A.init(z);if(!st)return false;return A.activate(z,st,x).tx[x.execution].phase==="ACTIVE"}
 eq(approved(e),true);eq(lowerGuard(P,c,s,p,e),true);
 const out=[];
 for(const [name,mutate] of [
  ["omitted-claim",x=>{x.claims=x.claims.filter(q=>q.resource!=="wire")}],
  ["understated-charge",x=>{x.charge=0}],
  ["shifted-vector",x=>{const q=x.claims.find(q=>q.resource==="slot-a");q.slots=[q.slots[7],...q.slots.slice(0,7)]}]
 ]){
  const x=clone(e);mutate(x);eq(approved(x),true,name);eq(lowerGuard(P,c,s,p,x),false,name);out.push({name,parentAccepted:true,guardRejected:true});
 }
 const g=D.fixture(),perm={...g,nodes:g.nodes.slice().reverse()},part=D.certificate(perm,D.assignment(perm,[1,1,0,0]));eq(D.execute(perm,part).status,"EXACT_IN_MODEL");
 const gc=V.context({...perm,input:"snapshot-v1"});eq(V.settle(gc,[]).status,"REJECTED");
 const repaired=V.context({...g,input:"snapshot-v1"});eq(V.settle(repaired,V.receipts(repaired)).status,"EXACT_IN_SCOPE");
 out.push({name:"node-order-lowering",sourceAccepted:true,targetRejected:true,explicitTopoProjectionAccepted:true});
 const r=W.registry(),q=W.request(1,W.profile({budget:4}),{fixed:false});let st=W.must(r,W.session(20,2),{type:"OPEN",q});eq(W.route(r,st).status,"PLAN_NEEDED");st=W.must(r,st,{type:"ASK"});st=W.must(r,st,{type:"OFFER",call:st.call,kind:"local"});st=W.must(r,st,W.admit(r,st));eq(st.committed,6);out.push({name:"execution-budget-not-all-in",executionCap:4,planningCost:2,fieldCommitted:st.committed});
 const seal=W.must(r,st,{type:"RESULT",subject:JSON.stringify(st.q),evidence:"EXACT_IN_SCOPE",verdict:"P"});eq(seal.sealed.evidence,"EXACT_IN_SCOPE");eq(Object.prototype.hasOwnProperty.call(seal.sealed,"output"),false);out.push({name:"result-label-not-content",flagAccepted:true,outputStored:false});
 const z=B.bridge(S.h5);eq(z.workerClosedBeforeShared,true);eq(z.remainingSharedBeforeItsProof,1);out.push({name:"worker-close-not-all-authorities",sharedHeld:1});
 const base=K.fixture(),a=K.solve(base,"KEEP").best,b=K.solve(base,"ODIIP").best,j=K.solve(base,"DUAL").best,k=K.solve({...base,reservation:"PEAK"},"DUAL").best;eq(K.delta(a,k).lo,5);eq(K.delta(b,k).hi,-4);eq(K.delta(b,j).lo,1);out.push({name:"baseline-and-joint-proof",peakVsKeep:5,peakVsODIIP:-4,jointVsODIIP:1});
 return {groups:out.length,loweringPositive:1,items:out};
}

function audit(S){
 for(const x of SPECS)eq(format(S[x.key]),true,x.key);
 const main=EXPECT.map((expected,i)=>{const v=load(S["h"+i],["tests"]).tests();const n=Object.values(v).reduce((a,b)=>a+b,0);eq(n,expected,"h"+i);return {n:i,total:n,counts:v}});
 const args=[[S.h1],[S.h2],[[S.h1,S.h2,S.h3]],[S.h4],[S.h5],[[S.h1,S.h6,S.a8]],[[S.h4,S.h7,S.a10]],[[S.s6,S.s7,S.h5,S.h8]]];
 const cross=args.map((a,i)=>{const v=load(S["h"+(i+2)],["bridge"]).bridge(...a);eq(v.groups,BEXPECT[i],"bridge "+(i+2));return {n:i+2,...v}});
 return {main,total:main.reduce((s,v)=>s+v.total,0),cross,crossTotal:cross.reduce((s,v)=>s+v.groups,0),formatCount:SPECS.length,probes:probes(S)};
}

// Run only on the pinned, trusted source bytes. Node wrapper re-verifies Git object IDs.
if(require.main===module){
 const fs=require("node:fs"),path=require("node:path"),crypto=require("node:crypto");
 if(process.argv.length!==4)throw Error("usage: node audit.cjs EVE_COMPUTE_FIELD_ROOT FRONTIER_SCALING_LAB_ROOT");
 const S={};
 for(const x of SPECS){
  const root=x.repository_full_name==="EveMissLab/EveComputeField"?process.argv[2]:process.argv[3],b=fs.readFileSync(path.join(root,x.path));
  const sha=crypto.createHash("sha1").update("blob "+b.length+"\0").update(b).digest("hex");
  if(sha!==x.sha)throw Error("PIN "+x.key);
  const t=new TextDecoder("utf-8",{fatal:true,ignoreBOM:true}).decode(b);
  if(!Buffer.from(t,"utf8").equals(b))throw Error("UTF8 "+x.key);
  S[x.key]=t;
 }
 console.log(JSON.stringify(audit(S),null,2));
}
module.exports={audit,SPECS};
