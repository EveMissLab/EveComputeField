# AIDCC-09｜動態虛擬超級計算機：計算場生命週期、資源保留與失效重構

- English: Dynamic Virtual Supercomputer — Compute-Field Lifecycle and Safe Resource Reconstitution
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1.1
- 狀態：全域候選架構與受限串行控制面模型驗證；未部署分散式超級計算機
- Canonical source: research/AIDCC/AIDCC-09.md
- 父篇：AIDCC-08 v0.1，commit 9f7c140ee18ec1d6016ba18756649d1210a2406e，blob 55172b7a97f2e00b6af91a51cd4060f36e1364d1

## 摘要

AIDCC-00 至 08 建立模型退出、型別化意圖、動態路由、分片聚合、異質資源放置、語義橋、成本與證據分級。本篇將這些責任組織為可被問題激發、依資源構成、在有限租約內執行、驗證、封存並安全釋放的候選動態虛擬超級計算機（Dynamic Virtual Supercomputer, DVSC）。特別區分持續場身份與短期執行世代，以及停止派送、結果封存和實際資源可再用的不同事件。建立兩個競爭 CPU/GPU 合成容量的串行控制面參考模型，以原子狀態轉移、容量守恆、不可變結果及舊世代拒絕為核心不變式，進行固定反例、有限深度探索與固定種子軌跡測試。沒有接入實際 AI、異質設備、網路或原有 Runtime；「超級計算機」是架構命名，不是 FLOPS 或 TOP500 性能聲明。

## 1. 從問題到暫態計算機

傳統使用方式先取得一台計算機或固定叢集，再提交問題。AIDCC 的候選方向是先確立意圖與結果契約，再由控制面選擇 R/C/D/H/A；若採計算路徑，建立當次適用的邏輯分片、節點集合、放置、資料及證據契約。物理設備不因邏輯配置而被新創造，也不保證任意跨網路設備等同緊耦合 HPC。高頻同步、共享記憶與通訊瓶頸仍需專用拓撲或回退單機。

    intent / approved contract
        -> six-gate evidence + constrained mode router
        -> logical partition and capability/placement search
        -> field & address binding + cost/risk ledger
        -> atomic reservation authority
        -> dispatch -> independent verification -> sealed result
        -> quiescence / release
        -> optional new constitution of the same logical field

控制面決定何時可進入、停止及重構；資料面只執行已授權工作、傳輸及驗證。已知控制事件可由固定規則處理，不需要模型一直在線。模型只在有界規劃／語義缺口等事件中重新激發；不能任意簽發租約或修改證據門檻。

## 2. 前序研究責任的整合邊界

| 研究 | 本篇接口責任 |
| --- | --- |
| 01 六維退出門檻 | S/E/V/P/B/T 的獨立合格證據 |
| 02 型別意圖契約 | 確認原問題、精度、輸入與輸出 |
| 03 路由 | 同一 scope 內比較 R/C/D/H/A |
| 04 分解與聚合 | 唯一分片、完整覆蓋、獨立驗證及去重 |
| 05 資源構成 | 能力、容量、通訊、時間窗與成本約束 |
| 06 四語義候選橋 | field/epoch/contract/execution 與地址、集合義務 |
| 07 成本 | 最壞預算、期望與可靠性分列 |
| 08 證據 | 按原政策保留 EXACT/QUORUM/AUDITED 等範圍 |

這些是目標接口責任，**不是已完成串接的八個實作**。本輪控制面只消費合成已批准計畫與六門檻快照，使用固定兩分片、固定能力及精確算術 oracle；不重跑 AIDCC-03 至 08 的完整參考程式，不實作網路、簽章、地址沙盒或真正的全域放置搜尋。R/H/A 的規劃與拒絕邊界保留於外層，內層只驗證 C/D 的生命週期。正式整合須逐一建立接口 conformance，拒絕不保真的 lowering。

## 3. 持續場、世代與資源所有權

令場身份 $F$ 持續存在，執行世代 $e$ 單調增加，execution key 為 $(F,e)$。完整執行繫結應包含批准契約、輸入摘要、分片計畫、資源目錄、政策、地址域、證據策略、租約及嘗試身份。本模型使用受信合成欄位而非認證摘要。

狀態：

| 狀態 | 意義 | 持有資源 |
| --- | --- | --- |
| IDLE | 尚未提議任何世代 | 否 |
| PROPOSED | 形成候選配置，尚未保留 | 否 |
| RESERVED | 原子預留容量與預算 | 是 |
| RUNNING | 已開始接受有界計算回覆 | 是 |
| STOPPING | 取消、失效或錯值；禁止繼續接收結果 | 是 |
| SETTLED | 完整驗證結果已封存 | 是，直到確認靜止 |
| RELEASED | 已封存歷史、釋放容量；可提議新世代 | 否 |

正常路徑為 PROPOSED → RESERVED → RUNNING → SETTLED → RELEASED。失效或取消在持有資源時進入 STOPPING，只有可信的 quiescence 確認才能釋放。取消尚未保留的 PROPOSED 可直接封存 RELEASED。租約逾期不是遠端程序已終止的證明；若無法取得終止證據，容量仍隔離，不得因時間已過便讓新執行重用。SETTLED 後即使租約逾期，已驗證結果也不被覆寫；釋放仍需確認。正式系統須區分可重用實體容量、資料刪除與持久場身份，並為晚到異常另外保留稽核紀錄。本輪拒絕晚到訊息但不實作持久異常帳本。

## 4. 保留、預算與安全不變式

令 $J_e$ 為世代 e 的固定工作集合，$a_{e,j,v}$、$m_{e,j,v}$ 為分配至節點 v 的槽與記憶體需求。對所有仍持有資源的世代集合 $H$，要求：

$$
U_v=\sum_{e\in H}\sum_{j\in J_e}a_{e,j,v}\leq A_v,\qquad
M_v=\sum_{e\in H}\sum_{j\in J_e}m_{e,j,v}\leq B_v.
$$

保留前重新核對最新授權、租約與全部資源剩餘量；任一項不足便拒絕，不可只保留部分資源。實際控制面必須原子執行檢查與寫入，或提供可證明等價的交易協議；本輪純 reducer 串行化轉移，不證明分散式鎖、崩潰恢復、時鐘同步或多權威一致性。

**命題 09-A（串行保留守恆）**：若初態資源占用為零、所有保留轉移在全部維度檢查成功後原子增加占用、只有已持有且確認靜止的世代能按其原始配置釋放一次，其餘轉移不修改占用，則每一步均滿足上式及非負約束。

證明：對轉移序列歸納。保留成功以前提確保新占用不超容量；拒絕保持原狀態。釋放只減去該仍持有世代的貢獻，不會為負；其餘事件不改變資源向量。故所有有限前綴保持不變式。證畢。前提若被實際非原子保留、重複釋放或未終止工作破壞，不能沿用結論。

本模型每場初始合成保留費額度 9；RESERVE 一次扣除該配置的確定成本，無論結果成功或失敗均不退回，以保守核算上界。前序世代扣除不因重構而清零。這不是 AIDCC-07 全端到端預算實作，未包括模型、編譯、傳輸、證據與清理成本；正式版本必須先取得其完整最壞支出上界，並在全域配額下原子預留及對帳。僅有合成保留費不構成真實支出授權。

## 5. 世代隔離與證據封存

只接受與當前執行 key、邏輯分片、指定節點、原始證據等級相符的回覆，且須處於 RUNNING、租約未過期、節點未撤權。合成參考模型還以可靠固定整數 oracle 檢查數值；EXACT_IN_SCOPE 字串本身不足以接受錯誤答案。正確重複回覆不增加分片數；已繫結錯值在封存前導致 STOPPING/REJECTED，不能由後續正確副本掩蓋。所有分片通過且批次明確結束後才可 FINALIZE。SETTLED 結果不再接受新回覆；正式版本須另有稽核與有權撤銷／修正發布流程，不修改原封存證據。

**命題 09-B（受限世代隔離）**：在唯一場身份、單調不重用的世代、所有可影響結果或釋放的事件均驗證當前 execution key、以及可信事件入口不可繞過的條件下，任何舊世代回覆或釋放事件均不能改變新世代結果或占用。證明：舊 key 與當前 key 不同，因此事件不滿足轉移前置條件；拒絕不改變狀態。若 field id 或世代可重用、認證被偽造或外部記憶體寫入可繞過控制面，此命題不適用。證畢。

本輪不允許在活動世代內移動工作或沿用未封存的舊分片；失效後先安全釋放，再建立新世代並重做兩片。未來可復用已驗證純分片，但須以不可變內容、契約與 oracle 版本及來源證據建立額外等價契約；不得僅憑 shard index 沿用舊值。

## 6. 有限參考工作負載與控制面

兩個固定邏輯場 alpha、beta 分別計算 [0,4) 與 [4,8) 的整數和，各有兩個長度為 2 的不交分片。每片要求 1 抽象運算槽及 2 合成記憶單位。cpu 候選容量 (2,4)、每槽成本 2；gpu 候選容量 (1,2)、每槽成本 3。這些是假資料，不是實際硬體特性、價格或能力證據。兩個節點均假定支援固定整數工作負載。C 模式一個節點，D 模式兩個不同合成 id；不能由 id 判定物理獨立。所有網路、定址、停止及資格證據假定在受信外層已審核，本輪不實作。

控制面使用同步純 reducer；每個轉移回傳新狀態，拒絕則返回原狀態。時間為離散 0..5，最多三個世代；每場保留費額度 9。node 撤權永久生效於本模型，沒有重新授權功能。過期／撤權觸發 STOPPING；收到 scope 匹配且經可信外層認證的 quiescence 才釋放。合成 quiesced=true 不是實機終止證明，不能將其作為不可信 worker 自述直接接入正式 authority。

測試關注：兩場競爭同一 GPU、全有或全無保留、失敗不扣款、封存後仍持有資源、未確認靜止不可釋放、舊 execution 不可改變新世代、預算不重置、過期及撤權、錯值否決、完整結果封存。以獨立掃描所有場的配置及歷史重新計算占用與扣費，核對每步不變式。探索採固定事件生成器與狀態去重，不是任意輸入或無界系統的完整形式模型檢查。

## 7. 可重播參考模型

以下完整 JavaScript 為本輪隔離環境實際執行的函數與測試，可取程式區塊存為 aidcc09.mjs 並以 Node.js 重播。僅處理已嚴格解碼、不可變、無 getter/Proxy 的普通資料。未調用 AI、網路、Go runtime、真實租約、付費資源或硬體，未執行 Node CLI。事件入口、計畫批准、quiescence 均為合成可信前提；不把 gate 或 quiescence 旗標視為真正安全機制。

```javascript
const GATES=["S","E","V","P","B","T"];
const HELD=["RESERVED","RUNNING","STOPPING","SETTLED"];
const CAP={"cpu":{"slots":2,"mem":4,"price":2},"gpu":{"slots":1,"mem":2,"price":3}};
const BUDGET=9,MAX_EPOCH=3;

function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function copy(x){return JSON.parse(JSON.stringify(x))}

function rec(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,n){return Array.isArray(a)&&a.length===n&&Array.from({length:n},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function initial(){
  return {now:0,nodes:{cpu:{allowed:true,slots:0,mem:0},gpu:{allowed:true,slots:0,mem:0}},
    fields:["alpha","beta"].map((id,i)=>({id,contract:"sum-"+i,base:i*4,epoch:0,status:"IDLE",plan:null,charge:0,spent:0,receipts:[null,null],outcome:null,result:null,history:[]}))};
}

function execId(f,epoch=f.epoch){return f.id+"-"+epoch}

function oracle(f,j){const lo=f.base+2*j;return 2*lo+1}

function plan(f,mode,end=4){
  return {field:f.id,epoch:f.epoch+1,execution:execId(f,f.epoch+1),contract:f.contract,policy:"policy-1",mode,
    nodes:mode==="D"?["cpu","gpu"]:["cpu","cpu"],end,evidence:"EXACT_IN_SCOPE",gates:Object.fromEntries(GATES.map(k=>[k,"P"]))};
}

function validPlan(p,f,now){
  return rec(p,["field","epoch","execution","contract","policy","mode","nodes","end","evidence","gates"])&&
    p.field===f.id&&p.epoch===f.epoch+1&&p.epoch<=MAX_EPOCH&&p.execution===execId(f,p.epoch)&&p.contract===f.contract&&p.policy==="policy-1"&&
    ["C","D"].includes(p.mode)&&dense(p.nodes,2)&&p.nodes.every(n=>typeof n==="string"&&Object.prototype.hasOwnProperty.call(CAP,n))&&
    new Set(p.nodes).size===(p.mode==="D"?2:1)&&nat(p.end,5)&&p.end>now&&p.evidence==="EXACT_IN_SCOPE"&&rec(p.gates,GATES)&&GATES.every(k=>p.gates[k]==="P");
}

function loads(p){
  const u={cpu:{slots:0,mem:0},gpu:{slots:0,mem:0}};let cost=0;
  for(const n of p.nodes){u[n].slots++;u[n].mem+=2;cost+=CAP[n].price}
  return {u,cost}
}

function live(s,f){return s.now<f.plan.end&&f.plan.nodes.every(n=>s.nodes[n].allowed===true)}

function stop(f,outcome){f.status="STOPPING";f.outcome=outcome;f.result=null}

function archive(f){
  f.history.push({epoch:f.epoch,execution:execId(f),outcome:f.outcome,charge:f.charge,result:f.result});
  f.status="RELEASED";f.plan=null;f.charge=0;f.receipts=[null,null];f.outcome=null;f.result=null
}

function step(old,e){
  const reject=reason=>({ok:false,reason,state:old});
  const accept=state=>({ok:true,reason:null,state});
  if(!e||typeof e!=="object"||Array.isArray(e))return reject("EVENT");
  if(e.type==="TICK"){
    if(!rec(e,["type","now"])||!nat(e.now,5)||e.now<=old.now)return reject("CLOCK");
    const s=copy(old);s.now=e.now;
    for(const f of s.fields)if(["RESERVED","RUNNING"].includes(f.status)&&!live(s,f))stop(f,"EXPIRED");
    return accept(s)
  }
  if(e.type==="REVOKE"){
    if(!rec(e,["type","node"])||typeof e.node!=="string"||!Object.prototype.hasOwnProperty.call(CAP,e.node)||!old.nodes[e.node].allowed)return reject("NODE");
    const s=copy(old);s.nodes[e.node].allowed=false;
    for(const f of s.fields)if(["RESERVED","RUNNING"].includes(f.status)&&f.plan.nodes.includes(e.node))stop(f,"REVOKED");
    return accept(s)
  }
  const index=old.fields.findIndex(f=>f.id===e.field);
  if(index<0)return reject("FIELD");
  const original=old.fields[index];
  if(e.type==="PROPOSE"){
    if(!rec(e,["type","field","plan"])||!["IDLE","RELEASED"].includes(original.status)||!validPlan(e.plan,original,old.now))return reject("PROPOSAL");
    const s=copy(old),f=s.fields[index];
    f.epoch=e.plan.epoch;f.plan=copy(e.plan);f.status="PROPOSED";
    return accept(s)
  }
  const keys=["type","field","execution"];
  if(!original.plan||e.execution!==execId(original))return reject("SCOPE");
  const s=copy(old),f=s.fields[index];
  if(e.type==="RESERVE"){
    if(!rec(e,keys)||f.status!=="PROPOSED")return reject("STATE");
    if(!live(s,f))return reject("LEASE");
    const {u,cost}=loads(f.plan);
    if(f.spent+cost>BUDGET)return reject("BUDGET");
    for(const n of Object.keys(CAP))if(s.nodes[n].slots+u[n].slots>CAP[n].slots||s.nodes[n].mem+u[n].mem>CAP[n].mem)return reject("CAPACITY");
    // Commit all dimensions or none; this reducer is serialized, not a distributed transaction.
    for(const n of Object.keys(CAP)){s.nodes[n].slots+=u[n].slots;s.nodes[n].mem+=u[n].mem}
    f.charge=cost;f.spent+=cost;f.status="RESERVED";return accept(s)
  }
  if(e.type==="START"){
    if(!rec(e,keys)||f.status!=="RESERVED"||!live(s,f))return reject("STATE");
    f.status="RUNNING";return accept(s)
  }
  if(e.type==="RECEIPT"){
    if(!rec(e,[...keys,"shard","node","evidence","value"])||f.status!=="RUNNING"||!live(s,f)||!nat(e.shard,1)||e.node!==f.plan.nodes[e.shard]||e.evidence!=="EXACT_IN_SCOPE"||!Number.isSafeInteger(e.value))return reject("RECEIPT");
    // The toy authority checks the actual arithmetic; the evidence label alone is not enough.
    if(e.value!==oracle(f,e.shard)){stop(f,"REJECTED");return accept(s)}
    if(f.receipts[e.shard]!==null)return reject("DUPLICATE");
    f.receipts[e.shard]=e.value;return accept(s)
  }
  if(e.type==="FINALIZE"){
    if(!rec(e,keys)||f.status!=="RUNNING"||!live(s,f)||f.receipts.some((v,j)=>v!==oracle(f,j)))return reject("INCOMPLETE");
    f.status="SETTLED";f.outcome="VERIFIED";f.result=f.receipts[0]+f.receipts[1];return accept(s)
  }
  if(e.type==="CANCEL"){
    if(!rec(e,keys))return reject("EVENT");
    if(f.status==="PROPOSED"){f.outcome="CANCELLED";archive(f);return accept(s)}
    if(!["RESERVED","RUNNING"].includes(f.status))return reject("STATE");
    stop(f,"CANCELLED");return accept(s)
  }
  if(e.type==="RELEASE"){
    if(!rec(e,[...keys,"quiesced"])||!["STOPPING","SETTLED"].includes(f.status)||e.quiesced!==true)return reject("QUIESCENCE");
    const {u}=loads(f.plan);
    for(const n of Object.keys(CAP)){s.nodes[n].slots-=u[n].slots;s.nodes[n].mem-=u[n].mem}
    archive(f);return accept(s)
  }
  return reject("EVENT")
}

function invariants(s){
  const totals={cpu:[0,0],gpu:[0,0]};
  for(const f of s.fields){
    eq(nat(f.epoch,MAX_EPOCH),true);eq(nat(f.spent,BUDGET),true);
    const inactive=["IDLE","RELEASED"].includes(f.status);
    eq(f.plan===null,inactive);
    eq(f.history.length,inactive?f.epoch:f.epoch-1);
    f.history.forEach((h,i)=>{eq(h.epoch,i+1);eq(h.execution,f.id+"-"+(i+1));eq(h.result,h.outcome==="VERIFIED"?4*f.base+6:null)});
    const held=HELD.includes(f.status);
    let expectedCharge=0;
    if(held){
      for(const node of f.plan.nodes){totals[node][0]++;totals[node][1]+=2;expectedCharge+=CAP[node].price}
    }
    eq(f.charge,expectedCharge);
    eq(f.spent,f.history.reduce((a,h)=>a+h.charge,0)+expectedCharge);
    if(["RESERVED","RUNNING"].includes(f.status)){eq(s.now<f.plan.end,true);eq(f.plan.nodes.every(n=>s.nodes[n].allowed),true)}
    if(f.plan){eq(f.plan.execution,execId(f));eq(f.plan.epoch,f.epoch);eq(f.plan.contract,f.contract)}
    for(let j=0;j<2;j++)eq(f.receipts[j]===null||f.receipts[j]===oracle(f,j),true);
    eq(f.result,f.status==="SETTLED"?4*f.base+6:null);
    if(f.status==="SETTLED"){eq(f.outcome,"VERIFIED");eq(f.receipts.every((v,j)=>v===oracle(f,j)),true)}
    if(f.status==="STOPPING")eq(["EXPIRED","REVOKED","CANCELLED","REJECTED"].includes(f.outcome),true)
  }
  for(const n of Object.keys(CAP)){
    eq(s.nodes[n].slots,totals[n][0]);eq(s.nodes[n].mem,totals[n][1]);
    eq(nat(s.nodes[n].slots,CAP[n].slots),true);eq(nat(s.nodes[n].mem,CAP[n].mem),true)
  }
}

function checkTransition(old,e){
  const before=JSON.stringify(old),r=step(old,e);
  eq(JSON.stringify(old),before);
  if(!r.ok){eq(r.state,old);return r}
  invariants(r.state);
  eq(r.state.now>=old.now,true);
  for(let i=0;i<2;i++){
    const a=old.fields[i],b=r.state.fields[i];
    eq(b.epoch>=a.epoch,true);eq(b.spent>=a.spent,true);
    eq(JSON.stringify(b.history.slice(0,a.history.length)),JSON.stringify(a.history));
    if(HELD.includes(a.status)&&!HELD.includes(b.status))eq(e.type,"RELEASE");
    if(a.status==="SETTLED"&&e.type!=="RELEASE")eq(JSON.stringify(a),JSON.stringify(b))
  }
  return r
}

function ev(f,type,extra={}){return {type,field:f.id,execution:execId(f),...extra}}

function events(s){
  const a=[];
  if(s.now<5)a.push({type:"TICK",now:s.now+1});
  for(const n of Object.keys(CAP))if(s.nodes[n].allowed)a.push({type:"REVOKE",node:n});
  for(const f of s.fields){
    if(["IDLE","RELEASED"].includes(f.status)){
      if(f.epoch<MAX_EPOCH&&s.now<5)for(const m of ["C","D"])a.push({type:"PROPOSE",field:f.id,plan:plan(f,m,Math.min(5,s.now+2))});
      continue
    }
    for(const type of ["RESERVE","START","FINALIZE","CANCEL"])a.push(ev(f,type));
    a.push(ev(f,"RELEASE",{quiesced:true}));
    if(f.status==="RUNNING")for(let j=0;j<2;j++){
      const receipt=ev(f,"RECEIPT",{shard:j,node:f.plan.nodes[j],evidence:"EXACT_IN_SCOPE",value:oracle(f,j)});
      a.push(receipt,{...receipt,value:receipt.value+1})
    }
    a.push({...ev(f,"FINALIZE"),execution:f.id+"-0"})
  }
  return a
}

function tests(){
  let fixed=0,s=initial();
  function act(e,want,reason){
    const r=checkTransition(s,e);eq(r.ok,want);if(reason)eq(r.reason,reason);s=r.state;fixed++
  }
  const f=i=>s.fields[i],a=(i,type,extra={})=>ev(f(i),type,extra);
  const propose=(i,m,end=4)=>act({type:"PROPOSE",field:f(i).id,plan:plan(f(i),m,end)},true);
  const receipt=(i,j,extra={})=>a(i,"RECEIPT",{shard:j,node:f(i).plan.nodes[j],evidence:"EXACT_IN_SCOPE",value:oracle(f(i),j),...extra});
  propose(0,"D");propose(1,"D");
  act(a(0,"START"),false,"STATE");act(a(0,"RESERVE"),true);
  act(a(1,"RESERVE"),false,"CAPACITY");eq(f(1).spent,0);eq(s.nodes.cpu.slots,1);
  act(a(0,"START"),true);act(a(0,"FINALIZE"),false,"INCOMPLETE");
  act(receipt(0,0,{execution:"alpha-0"}),false,"SCOPE");
  act(receipt(0,0,{node:"gpu"}),false,"RECEIPT");
  act(receipt(0,0,{evidence:"AUDITED"}),false,"RECEIPT");
  act(receipt(0,1),true);act(receipt(0,1),false,"DUPLICATE");
  act(receipt(0,0),true);act(a(0,"FINALIZE"),true);eq(f(0).result,6);
  act(receipt(0,0,{value:100}),false,"RECEIPT");
  act(a(1,"RESERVE"),false,"CAPACITY");
  act(a(0,"RELEASE",{quiesced:false}),false,"QUIESCENCE");
  act(a(0,"RELEASE",{quiesced:true}),true);eq(f(0).history[0].result,6);
  act(a(1,"RESERVE"),true);act(a(1,"START"),true);act(a(1,"CANCEL"),true);
  propose(0,"C");act(a(0,"RESERVE"),false,"CAPACITY");
  act({...a(1,"RELEASE",{quiesced:true}),execution:"beta-0"},false,"SCOPE");
  act(a(1,"RELEASE",{quiesced:true}),true);
  act(a(0,"RESERVE"),true);eq(f(0).spent,9);
  act(a(0,"START"),true);
  act(receipt(0,0,{execution:"alpha-1"}),false,"SCOPE");
  act(receipt(0,0),true);act(receipt(0,1),true);act(a(0,"FINALIZE"),true);
  act(a(0,"RELEASE",{quiesced:true}),true);
  propose(0,"C");act(a(0,"RESERVE"),false,"BUDGET");act(a(0,"CANCEL"),true);
  eq(f(0).history.length,3);eq(f(0).history[2].charge,0);
  s=initial();propose(0,"D",2);propose(1,"D",4);
  act(a(0,"RESERVE"),true);act(a(0,"START"),true);act({type:"TICK",now:2},true);
  eq(f(0).status,"STOPPING");eq(f(0).outcome,"EXPIRED");
  act(a(1,"RESERVE"),false,"CAPACITY");act(receipt(0,0),false,"RECEIPT");
  act(a(0,"RELEASE",{quiesced:true}),true);act(a(1,"RESERVE"),true);
  act({type:"REVOKE",node:"gpu"},true);eq(f(1).outcome,"REVOKED");
  act(a(1,"START"),false,"STATE");act(a(1,"RELEASE",{quiesced:true}),true);
  propose(1,"D",4);act(a(1,"RESERVE"),false,"LEASE");act(a(1,"CANCEL"),true);
  propose(1,"C",4);act(a(1,"RESERVE"),true);act(a(1,"START"),true);act(receipt(1,0),true);
  act(receipt(1,0,{value:0}),true);eq(f(1).outcome,"REJECTED");
  act(a(1,"FINALIZE"),false,"INCOMPLETE");act(a(1,"RELEASE",{quiesced:true}),true);
  s=initial();
  for(const patch of [{policy:"other"},{epoch:2},{execution:"alpha-0"},{mode:"R"},{evidence:"AUDITED"},{gates:{...plan(f(0),"C").gates,V:"U"}},{nodes:["cpu","cpu"],mode:"D"},{nodes:[ "cpu","unknown"]},{end:0}]){
    act({type:"PROPOSE",field:"alpha",plan:{...plan(f(0),"C"),...patch}},false,"PROPOSAL")
  }
  // Reject JS object-key coercion before counting logical node identities.
  for(const nodes of [[["cpu"],["cpu"]],[["cpu"],"cpu"],["cpu",["gpu"]]]){
    act({type:"PROPOSE",field:"alpha",plan:{...plan(f(0),"D"),nodes}},false,"PROPOSAL")
  }
  for(const node of [["cpu"],["gpu"],{id:"cpu"}])act({type:"REVOKE",node},false,"NODE");
  // Finite bounded exploration with state deduplication; no claim of unbounded model checking.
  let frontier=[initial()],seen=new Set(frontier.map(x=>JSON.stringify(x))),edges=0,accepted=0,rejected=0;
  const depth=7;
  invariants(frontier[0]);
  for(let d=0;d<depth;d++){
    const next=[];
    for(const old of frontier)for(const e of events(old)){
      const r=checkTransition(old,e);edges++;
      if(!r.ok){rejected++;continue}
      accepted++;const key=JSON.stringify(r.state);
      if(!seen.has(key)){seen.add(key);next.push(r.state)}
    }
    frontier=next;
    if(seen.size>100000)throw Error("EXPLORATION_LIMIT");
  }
  // Seeded long traces extend beyond the bounded exploration depth.
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
  let randomEdges=0,randomAccepted=0;
  for(let t=0;t<128;t++){
    let z=initial();
    for(let j=0;j<40;j++){
      const choices=events(z);if(!choices.length)break;
      const r=checkTransition(z,choices[rand(choices.length)]);
      z=r.state;randomEdges++;if(r.ok)randomAccepted++
    }
  }
  return {fixed,depth,states:seen.size,frontier:frontier.length,edges,accepted,rejected,randomEdges,randomAccepted,totalTransitions:fixed+edges+randomEdges}
}

console.log(tests());
```

## 8. 驗證結果

v0.1.1 補充：複審發現 v0.1 以 JavaScript 物件鍵查詢檢查節點身份，可能接受可轉型為 cpu/gpu 的非字串值，並使集合 distinct 計數失真。現於提議及撤權入口要求嚴格字串型別，新增 6 組負控制；修訂後完整程式重新執行通過。原 v0.1 保留於 commit 23236871570c77cf7afd52901bec9cd3f65aacfc。

| 驗證項目 | 結果 |
| --- | ---: |
| 固定情境轉移（含拒絕） | 72 |
| 有限探索深度 | 7 |
| 有限探索去重可達狀態（含初態） | 8836 |
| 最深層新狀態 | 5187 |
| 探索轉移總數 | 46336 |
| 其中接受／拒絕 | 20480 / 25856 |
| 固定種子軌跡轉移（128 條、各最多 40 步） | 4714 |
| 其中接受 | 1982 |
| 合計檢查轉移（含重疊及拒絕） | 51122 |

所有上述轉移的斷言通過。拒絕事件驗證原狀態未改；接受事件驗證容量不超額、帳本一致、時間與世代與扣費不回退、歷史前綴不改寫、僅 RELEASE 可卸除已持有資源、SETTLED 結果不可因其他事件變更。最深層仍有新狀態，因此明確不是全狀態空間閉合，也不將固定種子軌跡視為獨立樣本或實際失效率。固定情境涵蓋兩場互斥、預算正好用盡、失效後回退與錯誤回覆；純數值 oracle 只對本固定工作負載有效。

## 9. 研究邊界與工程驗收路徑

本輪自主採用單一可信串行權威、固定兩節點／兩場／兩分片、整數精確 oracle、非退款式保留成本與等待 quiescence 的保守釋放策略。沒有更動既有 Runtime 或其他倉庫；本篇不是可部署超級計算機。尚未完成：真實多主機能力／拓撲量測、原子交易與崩潰恢復、持久租約及 fencing、物理資源身份去重、可信終止、傳輸與資料隔離、密碼學證據、實際分片復用、成本校準、AI 轉譯與路由全鏈測試。對沒有可驗證終止能力的後端，資源可能長期隔離；須由外部有權機制處理，不能為了活性而直接清空帳本。

EveComputeField 已有自己的持續場身份、邏輯單元與狀態語義；本篇 DVSC 是候選控制面，不替代該權威。EML-NOVA、MSSP、EML-ADDR、集合體及場語言仍需按 AIDCC-06 的來源與介面邊界逐項驗收。

下一輪 AIDCC-10：計算能力累積與自我迭代。研究如何從已驗證執行中提取可重用能力描述、精度及適用域、來源與反例，將 W2 → W1 → W0 的候選路徑轉化為版本化能力晉升、回歸驗證、撤銷及回滾規則，並結合 AIDCC-07 的保守重用成本交叉點。不能僅因曾成功一次就使模型生成的程式取得永久執行資格。

## 10. 來源與追溯

1. AIDCC-00 至 08 研究系列：https://github.com/EveMissLab/EveComputeField/tree/9f7c140ee18ec1d6016ba18756649d1210a2406e/research/AIDCC
2. AIDCC-05：https://github.com/EveMissLab/EveComputeField/blob/5800d8249d36aeac7597f65156f0a479dfa73310/research/AIDCC/AIDCC-05.md
3. AIDCC-06：https://github.com/EveMissLab/EveComputeField/blob/eeb5f9572efff08a235856a29133ce3f6df909d1/research/AIDCC/AIDCC-06.md
4. AIDCC-07：https://github.com/EveMissLab/EveComputeField/blob/566456bf8c900421417c284fc65e2a3c91754738/research/AIDCC/AIDCC-07.md
5. AIDCC-08：https://github.com/EveMissLab/EveComputeField/blob/9f7c140ee18ec1d6016ba18756649d1210a2406e/research/AIDCC/AIDCC-08.md
6. EveComputeField README：https://github.com/EveMissLab/EveComputeField/blob/main/README.md

**動態計算機的核心不是無限擴張算力，而是能因問題而形成、因證據而完成，並在真正安全釋放之後再次形成。**
