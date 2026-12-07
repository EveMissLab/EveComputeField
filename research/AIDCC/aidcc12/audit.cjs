// AIDCC-12: trusted, hash-pinned research-source replay only.
"use strict";
const fs=require("node:fs"),path=require("node:path"),crypto=require("node:crypto");
const pins=["b49e78b180e4f1df196f2580d0a6722a7fb7cea0","c9f2b1c436a2380bdef7c26f44c715e80ea8d0fe","6d1ca6be019004b61faaf04bb08ec15dbbc91a35","7d778040e183664e93edacc8f9f626e15cae06d8","e094725f2084706cfcd6b0b5e8736b6e9502513d","1f017fb09da02652a93d3685bc722b87ab788936","f83f3cbec89f1536710f8a2e3dd6b68dd287a936","080578ae3528cbfbefc27877a0baf2ff2f7a54e2","55172b7a97f2e00b6af91a51cd4060f36e1364d1","cf51acde4b7cb40e43a439971f33586ce18e3cbc","3c94a481b2303acca7c0b4e6c612bfcbf317882c","689643cd6a3deecb75e852b6388b2c6ed2be2417"];
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function block(s){return s.match(/```javascript\n([\s\S]*?)\n```/)[1]}

function audit(sources){
  const expected=[780,522,3514,2540,1073,1311,3642,15985,51122,15859],replay=[];
  for(let i=0;i<12;i++){
    const c=sources[i],p=c.replace(/```[\s\S]*?```/g,"").replace(/^(?: {4}|\t).*$/gm,"");
    eq(!/[\u0000\uFFFD\r]/.test(c)&&c.endsWith("\n"),true);
    eq(p.split("\n").filter(l=>l==="$$").length%2,0);
    eq(p.split("\n").every(l=>l==="$$"||(l.match(/(?<!\\)\$/g)||[]).length%2===0)&&!/\\[\[\]()]/.test(p),true);
    if(i===0||i===11)continue;
    const output=[];
    if(i===1){
      const part=c.slice(c.indexOf('    const assert = require("node:assert/strict");'),c.indexOf("本輪以 JavaScript 同邏輯重播")).split("\n").filter(l=>l.startsWith("    ")).map(l=>l.slice(4)).join("\n");
      Function("require","console",part)(()=>({equal:eq}),{log:x=>output.push(x)});
    }else Function("console",block(c))({log:x=>output.push(x)});
    eq(output.length,1);
    const x=output[0];
    const total=i===9?x.totalTransitions:i===1?x.admitted+x.denied+x.isolatedGateCases+x.malformedGateCases+x.eventCases+x.malformedEventCases+x.budgetCases:Object.values(x.counts||x).reduce((a,b)=>a+b,0);
    eq(total,expected[i-1]);replay.push({round:i,total,output:x});
  }
  const names=[["balanced","subject","scan","settle"],["valid","place","brute"],["fixture","bridge","verify"]];
  const [p4,p5,p6]=names.map((xs,i)=>Function(block(sources[i+4]).replace(/console\.log\(tests\(\)\);\s*$/,"return {"+xs.join(",")+"};"))());
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
  const c={projection:0,feasible:0,infeasible:0,settled:0,wrongNode:0,permutation:0};
  for(let i=0;i<256;i++){
    const n=rand(513),k=n===0?0:1+rand(Math.min(8,n)),m=1+rand(64),r=rand(m);
    const s=p6.fixture(n,k);s.partition=p4.balanced(n,m,r,k,s.field.execution);
    s.catalog.nodes.forEach(x=>{x.allowed=rand(5)!==0;x.slots=rand(5);x.mem=rand(9);x.price=rand(6);x.until=rand(7)===0?19:20});
    s.catalog.links.forEach(x=>{x.allowed=rand(5)!==0;x.bytes=rand(8193);x.price=rand(2)});
    s.field.budget=rand(4097);
    const b=p6.bridge(s);eq(p6.verify(s,b),true);eq(p5.valid(b.placement),true);c.projection++;
    const a=p5.place(b.placement),o=p5.brute(b.placement);
    eq(a.status,o.status);eq(a.cost,o.cost);eq(JSON.stringify(a.assignment),JSON.stringify(o.assignment));
    if(a.status==="INFEASIBLE"){c.infeasible++;continue}
    eq(a.status,"FEASIBLE");c.feasible++;
    const placed=new Map(a.assignment.map(x=>[x.job,x.node]));
    const grants=s.partition.shards.map(sh=>({subject:p4.subject(s.partition),shard:sh.index,attempt:1,worker:placed.get("j"+sh.index)}));
    const receipts=grants.map(g=>{const sh=s.partition.shards[g.shard];return {...g,...p4.scan(sh.lo,sh.hi,m,r)}});
    const settled=p4.settle(s.partition,grants,receipts);
    eq(settled.status,"VERIFIED");eq(JSON.stringify(settled.result),JSON.stringify(p4.scan(0,n,m,r)));c.settled++;
    eq(JSON.stringify(p4.settle(s.partition,grants,receipts.slice().reverse())),JSON.stringify(settled));c.permutation++;
    if(k>0){const changed=receipts.map((x,j)=>j===0?{...x,worker:"wrong-node"}:x);eq(p4.settle(s.partition,grants,changed).status,"UNKNOWN");c.wrongNode++}
  }
  const s=p6.fixture(20,2),b=p6.bridge(s),next=JSON.parse(JSON.stringify(s));next.field.epoch++;next.address.epoch++;
  const b2=p6.bridge(next);eq(p6.verify(next,b),false);eq(p6.verify(next,b2),true);
  const same=p4.subject(s.partition)===p4.subject(next.partition);eq(same,true);
  const grants=s.partition.shards.map(sh=>({subject:p4.subject(s.partition),shard:sh.index,attempt:1,worker:"hub"}));
  const receipts=grants.map(g=>({...g,...p4.scan(s.partition.shards[g.shard].lo,s.partition.shards[g.shard].hi,s.partition.m,s.partition.r)}));
  const stale=p4.settle(next.partition,grants,receipts);eq(stale.status,"VERIFIED");
  const t=JSON.parse(JSON.stringify(b));t.placement.budget++;eq(p6.verify(s,t),false);eq(p5.valid(t.placement),true);
  eq(c.projection,256);eq(c.feasible,49);eq(c.infeasible,207);eq(c.settled,49);eq(c.wrongNode,49);eq(c.permutation,49);
  return {sourceCount:12,replayCount:replay.length,replayTotal:replay.reduce((a,b)=>a+b.total,0),replay,cross:c,crossTotal:c.projection+c.settled+c.permutation+c.wrongNode,counterexamples:{oldReceiptsAcceptedByStandaloneSettle:stale.status,epochChangedButSamePartitionSubject:same,oldBridgeRejectedByBridgeVerifier:true,modifiedPlacementValidAsStandalone:true,modifiedPlacementRejectedByBridge:true}};
}
const root=process.argv[2]||path.join(__dirname,"..");
const sources=pins.map((pin,i)=>{const name="AIDCC-"+String(i).padStart(2,"0")+".md";const b=fs.readFileSync(path.join(root,name));const hash=crypto.createHash("sha1").update("blob "+b.length+"\0").update(b).digest("hex");eq(hash,pin);return new TextDecoder("utf-8",{fatal:true}).decode(b)});
console.log(JSON.stringify(audit(sources),null,2));
