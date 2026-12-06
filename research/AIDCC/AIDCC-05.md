# AIDCC-05｜異質計算資源的動態構成：能力目錄、拓撲放置與租約約束

- English: Dynamic Constitution of Heterogeneous Compute Resources
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：單批次有限資源放置模型、形式化命題與合成測試；非生產調度器
- Canonical source: research/AIDCC/AIDCC-05.md
- 父篇：AIDCC-04 v0.1，commit 2c22252eef585877e68c794e64f066972864baad，blob e094725f2084706cfcd6b0b5e8736b6e9502513d

## 摘要

AIDCC-04 已將邏輯分片與物理執行實例分離。本篇研究如何將已驗證的分片契約映射至具有不同能力、容量、資料政策與通訊條件的計算節點。採用固定時間窗、單一資料中心端點（home）、直接雙向傳輸及有限整數資源模型，建立容量與租約約束、成本排序、確定性放置以及有限搜尋未閉合狀態。以有剪枝搜尋和無剪枝笛卡兒積 oracle 交叉驗證；未發出真實租約、使用 GPU 或執行跨主機運算。

## 1. 分解、放置、構成的區別

分解決定問題有哪些邏輯工作；放置決定哪些獲授權節點可以承擔工作；構成決定這些節點、資料、通訊與租約在何種時間範圍形成可執行的邏輯計算環境。資源集合不是任意硬體能力之和。GPU 具有較高理論吞吐量，不代表它提供目標算子的精確整數語義；遠端記憶體容量也不能直接當作單機 RAM。

本輪只處理一個批次內可獨立執行的分片，保守假設全程同時保留運算槽與記憶體，並為每個遠端分片預留輸入及輸出資料量。沒有將時間錯開、任務遷移、共享可變記憶體或多跳路由；後續可擴展時間—拓撲聯合排程，但必須重新定義可行性。

## 2. 資源目錄與候選構成契約

| 對象 | 最小資料 |
| --- | --- |
| 批次 | snapshot、contract、execution、zone、home、start/end、budget |
| 邏輯工作 | id、精確能力版本 op、slots、mem、input/output |
| 計算節點 | id、kind、zone、ops、allowed、from/until、slots、mem、price |
| 直接鏈路 | src/dst、zone、allowed、from/until、bytes、price |

slots 為事先約定的抽象運算槽，不是物理核心或跨 GPU 等價單位；不同節點對一個槽的服務能力仍需實測。mem 為 MiB，input/output 與 bytes 為同一時間窗內的整數位元組預留，並非即時帶寬或傳輸延遲。price 分別為每槽每窗及每位元組的合成成本單位。kind 僅為描述標籤（CPU/GPU/NPU），可執行性以經驗證的精確能力版本 op 為準。

zone 是此批次唯一允許的資料信任域。home 是獨立受信資料來源與聚合端的邏輯端點，可同時是計算節點，也可以只是資料端點；本輪假設 home 已經通過外層授權。不假設其他區域或任何節點能讀取資料。只有需要傳輸且位於有效授權區域的直接鏈路才可使用；本機工作不產生遠端傳輸成本，零位元組方向無需鏈路。實際控制面需另行驗證 home、能力來源、資料政策及節點身分。

所有輸入為外層可信快照的合成 fixture；allowed 僅是資料欄位，不是認證。正式實作須繫結 AIDCC-02 契約摘要及 AIDCC-04 完整分片計畫，禁止在放置時改寫工作範圍、精度或驗證要求。本輪 id 不是密碼學身分，沒有宣稱跨主機物理獨立。

## 3. 可行性形式化

令工作集合為 $J$、候選節點為 $N$，放置映射 $\phi:J\to N$；每個工作恰分配一次。令 $a_j,m_j$ 為工作槽及記憶需求，$A_v,M_v$ 為節點可用容量。對每個節點要求：

$$
\sum_{j:\phi(j)=v}a_j\leq A_v,\qquad
\sum_{j:\phi(j)=v}m_j\leq M_v.
$$

若 $\phi(j)=v$，節點必須具有對應 op 版本、通過授權及資料區域，且節點租約覆蓋整個執行窗 $[t_0,t_1)$：$l_v\leq t_0<t_1\leq u_v$。租約右端等於執行窗右端可成立，因兩者均為半開區間。不能使用只在啟動時有效的租約。

令 home 為 $h$、工作輸入及輸出為 $d_j^{in},d_j^{out}$，對每個遠端節點 $v\ne h$ 及各自方向的容量 $B_{hv},B_{vh}$：

$$
\sum_{j:\phi(j)=v}d_j^{in}\leq B_{hv},\qquad
\sum_{j:\phi(j)=v}d_j^{out}\leq B_{vh}.
$$

正流量方向須存在有效授權鏈路，租約同樣覆蓋全窗且區域符合政策。兩方向分開核算；此模型假設快照已給出可分別保留的容量，若實體共享半雙工或骨幹，必須額外引入共享容量約束，否則會超估。沒有鏈路時不能將正流量當作零。

**命題 05-A（整體配置必要性）**：個別相容性不推出聯合放置可行性。例如兩個工作各需要 4 MiB、同一節點只有 4 MiB，兩個工作各自能放置，卻不能在本輪並行預留條件下共同放置。通訊容量與預算也有相同的共享資源反例。反之，全部條件通過只表示本模型內的配置可行，並不推出真實硬體能在指定時間完成。

## 4. 成本、搜尋與未知狀態

若 $p_v$ 是每槽成本，$q_{uv}$ 是每位元組鏈路成本，配置成本為：

$$
K(\phi)=\sum_{j\in J}p_{\phi(j)}a_j+
\sum_{\substack{j\in J\\\phi(j)\ne h}}
(q_{h,\phi(j)}d_j^{in}+q_{\phi(j),h}d_j^{out}).
$$

零流量項成本定為零，無需存在鏈路。只考慮 $K(\phi)\leq b$ 的配置，並在有限可行集合中最小化 K。工作與節點以 ASCII id 固定順序排列，同成本取字典序最小配置。成本均為非負有界整數；本輪上限使運算在 JS 安全整數範圍內。固定窗的資料量及運算槽不能推導實際耗時；AIDCC-03 的時間、失敗風險及授權門檻仍須另行提供。

搜尋採深度優先、累計節點及雙向鏈路使用量，違反上限或成本不可能優於當前最優解時剪枝。最多 8 個工作、6 個節點、12 條直接鏈路、100 萬個候選嘗試。空工作批次允許零成本空配置，無須實際啟動計算場。

| 狀態 | 意義 |
| --- | --- |
| FEASIBLE | 完整搜尋或有證明的剪枝後，找到模型內最低成本配置 |
| INFEASIBLE | 已完成有限搜尋，模型內無可行配置 |
| UNKNOWN | 搜尋額度耗盡，不能斷言不可行或最優；不返回執行配置 |
| REJECTED | 資料格式非法、重複身分或無效搜尋上限 |

**命題 05-B（受限搜尋完備與最小性）**：在固定合法快照、非負成本、有限唯一 id 集合下，若搜尋未耗盡額度，逐工作窮舉加上上述剪枝可得到模型內最優配置，或正確報告 INFEASIBLE。證明：任意完整映射均對應一條搜尋分支；容量與成本使用量只增不減，違規前綴不能因追加工作而變為合法。已找到成本 K 的較早字典序完整映射後，成本至少 K 的後續前綴不能產生更低成本或更早平手配置。其餘分支均被窮舉，因此最優或不可行結論成立。證畢。若搜尋截斷則不採該結論。

## 5. 與動態計算場及路由器耦合

    verified logical shard graph
      -> resource catalog + capability evidence
      -> policy, topology and lease snapshot
      -> bounded placement search
      -> proposed resource constitution
      -> atomic revalidation and reservation (future)
      -> dispatch and receipts (AIDCC-04)
      -> release or bounded replan

配置是候選而不是租約；在 dispatch 前須重新檢查 snapshot、contract、execution、授權、資源及時間窗，原子保留全部槽、記憶與鏈路容量，失敗則不得部分派送。並行請求可能同時看見同一剩餘容量，因此靜態搜尋成功不保證併發安全。資源撤銷或失聯須停止對應嘗試，保留已驗證結果；依 AIDCC-01/03 的預算重規劃，並按 AIDCC-04 去重。重新配置不可靜默改寫原工作契約或弱化驗證。實際資源不足應回報 UNKNOWN/A 或在原授權內回退。

本輪重讀 EveComputeField runtime.go（blob 501d7b671336de543047b2a39db51f40d7ccaaf4），其現有 Executor 依 task.node 取得後端，原生純 sum/mul 使用 float64；目前不能據此聲稱已具有本輪能力目錄、物理資源租約或跨主機放置器。本規格擬由 AIDCC 作控制面，EveComputeField 作候選執行場，EML-NOVA-Compute 作候選異質後端；所有耦合仍須逐項驗收。本輪不修改 runtime。

## 6. 可重播有限模型

以下 JavaScript 為本輪實際執行的函數與測試，可將程式區塊存成 aidcc05.mjs 並用 Node.js 重播。place 以逐分支累計及剪枝運作，brute 在葉節點從頭計算資源使用量與成本，不剪枝；兩者在合成域交叉比較，並非兩個獨立實機調度器。brute 只用於合法小型 fixture，其 localeCompare 的工作排序在本輪測試 id 域 j0、j1 等與 ASCII 序一致；正式 oracle 須固定跨語系排序。資料限定為已嚴格解碼、不可變的普通 JSON，無 getter、Proxy、重複鍵或原型操控。本輪不實作 bytes parser、快照認證、並行鎖或租約簽發。

```javascript
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function record(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,max){return Array.isArray(a)&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z0-9][a-z0-9-]{0,63}$/.test(x)}

function unique(a){return new Set(a).size===a.length}

function lease(x){return typeof x.allowed==="boolean"&&nat(x.from)&&nat(x.until)&&x.from<x.until}

function valid(s){
  if(!record(s,["version","snapshot","contract","execution","zone","home","start","end","budget","jobs","nodes","links"])||
    s.version!=="aidcc/place/v0.1"||![s.snapshot,s.contract,s.execution,s.zone,s.home].every(id)||
    !nat(s.start)||!nat(s.end)||s.start>=s.end||!nat(s.budget,1000000000000)||
    !dense(s.jobs,8)||!dense(s.nodes,6)||!dense(s.links,12))return false;
  if(!s.jobs.every(j=>record(j,["id","op","slots","mem","input","output"])&&id(j.id)&&id(j.op)&&nat(j.slots,1024)&&j.slots>0&&nat(j.mem)&&nat(j.input)&&nat(j.output))||!unique(s.jobs.map(j=>j.id)))return false;
  if(!s.nodes.every(n=>record(n,["id","kind","zone","ops","allowed","from","until","slots","mem","price"])&&id(n.id)&&["cpu","gpu","npu"].includes(n.kind)&&id(n.zone)&&dense(n.ops,16)&&n.ops.every(id)&&unique(n.ops)&&lease(n)&&nat(n.slots,1024)&&nat(n.mem)&&nat(n.price,10000))||!unique(s.nodes.map(n=>n.id)))return false;
  const endpoints=new Set([s.home,...s.nodes.map(n=>n.id)]);
  if(!s.links.every(l=>record(l,["src","dst","zone","allowed","from","until","bytes","price"])&&endpoints.has(l.src)&&endpoints.has(l.dst)&&l.src!==l.dst&&(l.src===s.home||l.dst===s.home)&&id(l.zone)&&lease(l)&&nat(l.bytes)&&nat(l.price,10000)))return false;
  return unique(s.links.map(l=>l.src+":"+l.dst));
}

function active(x,s){return x.allowed===true&&x.zone===s.zone&&x.from<=s.start&&s.end<=x.until}

function ordered(a){return a.slice().sort((x,y)=>x.id<y.id?-1:x.id>y.id?1:0)}

function place(s,limit=1000000){
  if(!valid(s)||!nat(limit,1000000)||limit<1)return {status:"REJECTED",assignment:null,cost:null};
  const jobs=ordered(s.jobs),nodes=ordered(s.nodes),links=new Map(s.links.map(l=>[l.src+":"+l.dst,l]));
  const used=nodes.map(()=>({slots:0,mem:0})),traffic=new Map(),chosen=[];
  let visits=0,truncated=false,best=null;
  function dfs(i,cost){
    if(i===jobs.length){
      // All complete assignments are visited in lexicographic order.
      if(best===null||cost<best.cost)best={cost,assignment:chosen.map((n,k)=>({job:jobs[k].id,node:n}))};
      return;
    }
    const j=jobs[i];
    for(let a=0;a<nodes.length;a++){
      if(visits>=limit){truncated=true;return}
      visits++;
      const n=nodes[a],u=used[a];
      if(!active(n,s)||!n.ops.includes(j.op)||u.slots+j.slots>n.slots||u.mem+j.mem>n.mem)continue;
      const transfers=n.id===s.home?[]:[[s.home+":"+n.id,j.input],[n.id+":"+s.home,j.output]].filter(([,b])=>b>0);
      let delta=n.price*j.slots,ok=true;
      for(const [key,b] of transfers){
        const l=links.get(key);
        if(!l||!active(l,s)||(traffic.get(key)||0)+b>l.bytes){ok=false;break}
        delta+=l.price*b;
      }
      if(!ok||cost+delta>s.budget||(best!==null&&cost+delta>=best.cost))continue;
      u.slots+=j.slots;u.mem+=j.mem;
      for(const [key,b] of transfers)traffic.set(key,(traffic.get(key)||0)+b);
      chosen.push(n.id);dfs(i+1,cost+delta);chosen.pop();
      for(const [key,b] of transfers)traffic.set(key,traffic.get(key)-b);
      u.slots-=j.slots;u.mem-=j.mem;
      if(truncated)return;
    }
  }
  dfs(0,0);
  if(truncated)return {status:"UNKNOWN",assignment:null,cost:null,visits};
  if(best===null)return {status:"INFEASIBLE",assignment:null,cost:null,visits};
  return {status:"FEASIBLE",...best,visits};
}

function brute(s){
  // Independent Cartesian enumeration, no pruning, recompute all loads at leaves.
  const js=s.jobs.slice().sort((a,b)=>a.id.localeCompare(b.id)),ns=s.nodes;
  const order=js.map(j=>j.id);
  let best=null,bestKey=null;
  const count=ns.length**js.length;
  for(let v=0;v<count;v++){
    let z=v;const picked=js.map(()=>{const n=ns[z%ns.length];z=Math.floor(z/ns.length);return n});
    if(picked.some((n,i)=>!n.allowed||n.zone!==s.zone||n.from>s.start||n.until<s.end||n.ops.indexOf(js[i].op)<0))continue;
    let cost=0,ok=true;
    for(const n of ns){
      const list=js.filter((j,i)=>picked[i].id===n.id);
      const slots=list.reduce((a,j)=>a+j.slots,0),mem=list.reduce((a,j)=>a+j.mem,0);
      if(slots>n.slots||mem>n.mem){ok=false;break}
      cost+=slots*n.price;
      if(n.id===s.home)continue;
      for(const [src,dst,bytes] of [[s.home,n.id,list.reduce((a,j)=>a+j.input,0)],[n.id,s.home,list.reduce((a,j)=>a+j.output,0)]]){
        if(bytes===0)continue;
        const l=s.links.find(q=>q.src===src&&q.dst===dst);
        if(!l||l.allowed!==true||l.zone!==s.zone||l.from>s.start||l.until<s.end||bytes>l.bytes){ok=false;break}
        cost+=bytes*l.price;
      }
      if(!ok)break;
    }
    if(!ok||cost>s.budget)continue;
    const key=picked.map(n=>n.id).join("\u0001");
    if(best===null||cost<best.cost||(cost===best.cost&&key<bestKey)){
      best={status:"FEASIBLE",cost,assignment:picked.map((n,i)=>({job:order[i],node:n.id}))};bestKey=key;
    }
  }
  return best||{status:"INFEASIBLE",cost:null,assignment:null};
}

function fixture(){
  return {version:"aidcc/place/v0.1",snapshot:"snap-1",contract:"contract-1",execution:"exec-1",zone:"lab",home:"hub",start:10,end:20,budget:1000,
    jobs:[{id:"j0",op:"mod-int-v1",slots:1,mem:4,input:6,output:2},{id:"j1",op:"mod-int-v1",slots:1,mem:4,input:6,output:2}],
    nodes:[{id:"hub",kind:"cpu",zone:"lab",ops:["mod-int-v1"],allowed:true,from:0,until:20,slots:1,mem:4,price:7},
      {id:"gpu",kind:"gpu",zone:"lab",ops:["mod-int-v1"],allowed:true,from:0,until:20,slots:2,mem:8,price:1}],
    links:[{src:"hub",dst:"gpu",zone:"lab",allowed:true,from:0,until:20,bytes:12,price:0},
      {src:"gpu",dst:"hub",zone:"lab",allowed:true,from:0,until:20,bytes:4,price:0}]};
}

function tests(){
  const counts={differential:0,permutation:0,hard:0,malformed:0,limit:0};let feasible=0,infeasible=0;
  function check(s,group,expected=null){
    const r=place(s),o=brute(s);
    eq(r.status,o.status);eq(r.cost,o.cost);eq(JSON.stringify(r.assignment),JSON.stringify(o.assignment));
    if(expected!==null)eq(r.status,expected);
    counts[group]++;return r;
  }
  let seed=20261207;
  function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n}
  for(let i=0;i<512;i++){
    const s=fixture(),nn=1+rand(4),nj=rand(5);
    s.nodes=Array.from({length:nn},(_,a)=>({id:a===0?"hub":"n"+a,kind:["cpu","gpu","npu"][rand(3)],zone:rand(8)===0?"foreign":"lab",
      ops:rand(4)===0?["other-v1"]:rand(3)===0?["mod-int-v1","other-v1"]:["mod-int-v1"],allowed:rand(9)!==0,from:0,until:rand(7)===0?19:20,
      slots:1+rand(4),mem:2+rand(12),price:rand(5)}));
    s.jobs=Array.from({length:nj},(_,j)=>({id:"j"+j,op:rand(4)===0?"other-v1":"mod-int-v1",slots:1+rand(2),mem:1+rand(6),input:rand(8),output:rand(4)}));
    s.links=s.nodes.filter(n=>n.id!=="hub").flatMap(n=>[[s.home,n.id],[n.id,s.home]].filter(()=>rand(8)!==0).map(([src,dst])=>({src,dst,zone:rand(12)===0?"foreign":"lab",allowed:rand(10)!==0,from:0,until:rand(9)===0?19:20,bytes:rand(17),price:rand(4)})));
    s.budget=rand(80);
    eq(valid(s),true);
    const r=check(s,"differential");if(r.status==="FEASIBLE")feasible++;else infeasible++;
    const shuffled={...s,jobs:s.jobs.slice().reverse(),nodes:s.nodes.slice().reverse(),links:s.links.slice().reverse()};
    const q=place(shuffled);eq(JSON.stringify(r),JSON.stringify(q));counts.permutation++;
  }
  const base=fixture();let r=check(base,"hard","FEASIBLE");eq(r.cost,2);eq(r.assignment.every(a=>a.node==="gpu"),true);
  for(const mutate of [
    s=>s.nodes[1].mem=4,s=>s.nodes[1].slots=1,s=>s.links[0].bytes=11,s=>s.links[1].bytes=3,
    s=>s.links[0].price=2,s=>s.links[1].price=4]){
    const s=fixture();mutate(s);r=check(s,"hard","FEASIBLE");
    eq(new Set(r.assignment.map(a=>a.node)).size,2);
  }
  for(const mutate of [
    s=>s.nodes[1].ops=["fp32-v1"],s=>s.nodes[1].allowed=false,s=>s.nodes[1].zone="foreign",
    s=>s.nodes[1].until=19,s=>s.nodes[1].from=11,s=>s.links.pop(),s=>s.links[0].allowed=false,
    s=>s.links[1].zone="foreign",s=>s.links[0].until=19,s=>s.budget=1]){
    const s=fixture();mutate(s);check(s,"hard","INFEASIBLE");
  }
  const zero=fixture();zero.jobs=[];zero.nodes=[];zero.links=[];check(zero,"hard","FEASIBLE");
  const noNodes=fixture();noNodes.nodes=[];noNodes.links=[];check(noNodes,"hard","INFEASIBLE");
  const local=fixture();local.jobs=local.jobs.slice(0,1);local.nodes=local.nodes.slice(0,1);local.links=[];check(local,"hard","FEASIBLE");
  const noTransfer=fixture();noTransfer.jobs=noTransfer.jobs.map(j=>({...j,input:0,output:0}));noTransfer.links=[];check(noTransfer,"hard","FEASIBLE");
  for(const mutate of [
    s=>s.nodes.push(s.nodes[0]),s=>s.jobs.push(s.jobs[0]),s=>s.links.push(s.links[0]),s=>s.nodes[0].allowed="true",s=>s.nodes[0].kind="magic",
    s=>s.nodes[0].ops=Array(1),s=>s.jobs[0].slots=0,s=>s.jobs[0].input=-1,s=>s.jobs[0].mem=NaN,s=>s.links[0].dst="missing",
    s=>s.links[0].price=1.1,s=>s.start=s.end,s=>s.budget=null,s=>delete s.jobs[0],s=>s.nodes[0].from=s.nodes[0].until,
    s=>s.extra=1,s=>s.nodes[0].ops=["mod-int-v1","mod-int-v1"],s=>s.links[0].src=s.links[0].dst]){
    const s=fixture();mutate(s);eq(place(s).status,"REJECTED");counts.malformed++;
  }
  for(const lim of [0,-1,NaN,1.5,1000001]){eq(place(base,lim).status,"REJECTED");counts.malformed++}
  for(const lim of [1,2,3]){const x=place(base,lim);eq(x.status,"UNKNOWN");eq(x.assignment,null);eq(x.cost,null);counts.limit++}
  const full=place(base);eq(place(base,full.visits).status,"FEASIBLE");counts.limit++;
  const tie=fixture();tie.nodes[0].price=1;tie.nodes[0].slots=2;tie.nodes[0].mem=8;
  const t=check(tie,"hard","FEASIBLE");eq(t.assignment.every(a=>a.node==="gpu"),true);
  return {counts,feasible,infeasible};
}

console.log(tests());
```

## 7. 驗證結果

| 類型 | 通過案例 |
| --- | ---: |
| 有剪枝放置器／獨立無剪枝 oracle 差分 | 512 |
| 反轉工作、節點及鏈路次序 | 512 |
| 異質能力、容量、雙向鏈路、租約與成本負控制 | 22 |
| 非法資料與上限拒絕 | 23 |
| 搜尋截斷及完整性邊界 | 4 |
| 合計 | 1073 |

512 組固定種子合成配置：FEASIBLE 189 組，INFEASIBLE 323 組。此比例由合成分布決定，不是實際算力可用率。

固定案例含兩個分片均可放在 GPU 候選，但節點記憶體、運算槽、輸入或輸出容量縮減後必須改為 CPU/GPU 混合；成本變化亦可使混合配置更合適。能力版本不符、禁止使用、跨域、租約不足、缺失正流量鏈路或預算不足均可導致不可行。空批次及零流量具明確語義；非法格式不能以 UNKNOWN 混淆。搜尋上限耗盡時即使已找到局部配置也不對外回傳，避免把未閉合最優當作已完成。反轉輸入順序後完整決策輸出一致。上述皆為分組案例，可能重疊，沒有真實 GPU/CPU 吞吐、能耗或網路性能測量。

## 8. 研究邊界與下一輪

本輪自主選擇單批次、固定窗、單 home 星狀拓撲與保守同時預留，目的是先建立可證明的配置語義，不追求大規模實際排程速度。分時執行、節點共享物理資源、帶寬時序、跨網段路由、硬體身分去重、實際能力探測、配額原子保留、撤銷及故障恢復仍未閉合。配置結果不是算力憑證，不能取代 AIDCC-03 的六門檻。星狀邏輯拓撲也不證明實體鏈路沒有共享瓶頸。

下一輪 AIDCC-06 將研究集合體、定址與場語言耦合：把節點集合、能力謂詞、邏輯分片、位置映射、資料通道及租約表示為具型別的跨語言構成契約，先建立可審查的語義投影，再考慮真正整合 MSSP、EML-NOVA 與 EveComputeField。

## 9. 來源

1. AIDCC-00：https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md
2. AIDCC-03：https://github.com/EveMissLab/EveComputeField/blob/f116dd17d21f30fdeb70a753eb99a0be08b54367/research/AIDCC/AIDCC-03.md
3. AIDCC-04：https://github.com/EveMissLab/EveComputeField/blob/2c22252eef585877e68c794e64f066972864baad/research/AIDCC/AIDCC-04.md
4. EveComputeField runtime.go（本輪讀取 blob 見第 5 節）：https://github.com/EveMissLab/EveComputeField/blob/main/internal/field/runtime.go

**真正的計算資源構成，不是把所有可見算力加在一起，而是使每一份算力在同一問題、同一證據與同一授權下成為可用的計算結構。**
