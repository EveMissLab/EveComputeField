# AIDCC-10｜計算能力累積與自我迭代：證據約束的版本晉升、重用及回滾

- English: Accumulation and Self-Iteration of Compute Capabilities — Evidence-Bound Promotion, Reuse and Rollback
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限能力登錄與生命週期模型、條件式命題及合成測試；非模型自主改寫或生產部署
- Canonical source: research/AIDCC/AIDCC-10.md
- 父篇：AIDCC-09 v0.1.1，commit 899388c4481af569e5c9dea44e85fccb70648c85，blob cf51acde4b7cb40e43a439971f33586ce18e3cbc

## 摘要

AIDCC-01 定義模型退出，AIDCC-07 給出一次建置、多次重用的保守成本交叉點，AIDCC-09 建立暫態計算場生命週期。本篇將三者接合：把已批准、可獨立驗證且有明確適用域的計算能力封裝為不可變版本，建立候選、驗證、經濟晉升、調用、依賴撤銷及受限回滾規則。提出 W2→W1→W0 的條件式能力累積路徑，而非永久移除驗證或讓模型自行授權。以有限整數前綴和、固定實作清單、完整域枚舉、成本窮舉及版本狀態軌跡測試驗證候選控制面。尚未接入真實模型、UFA 私有來源或原有 Runtime，不主張通用 RSI、模型權重迭代或實機成本降低已成立。

## 1. 從一次性推理到可重用能力

一次求解成功最多證明一次執行在其聲明範圍內取得某種證據。若要升格為可重用能力，還須知道其契約、適用域、精度、實作版本、依賴、驗證器、信任來源、失效條件及資源成本。

| 階段 | 模型參與 | 可累積的產物 |
| --- | --- | --- |
| W2 | 有界重新規劃與執行耦合 | 候選方法、反例與缺口 |
| W1 | 初次轉譯後退出執行 | 已確認契約、可檢查實作與執行證據 |
| W0 | 在已批准型別化意圖與有效能力域內直接調用 | 可重播計算能力及使用收據 |

此為操作性候選路徑，不是所有問題必然可從 W2 過渡至 W0。新意圖、環境變化、精度要求、證據失效或撤權可使原能力不再適用；這時返回 NO_W0，依 AIDCC-03 在授權內重新規劃或停止，不能自行開啟昂貴模型或外部節點。W0 的零模型呼叫僅限當次已型別化、已批准的工作，不包含能力最初建置或自然語言意圖尚待解釋的階段。

## 2. 能力版本與權威分離

候選能力應具有：

- canonical contract 與版本、輸入域、輸出關係、精度、效果、前置條件；
- 內容定址的實作與相依版本、編譯器、後端能力、資料／地址授權；
- 已凍結的驗證計畫、證據類別、可重播反例、驗證器及信任根；
- 有效期、撤銷條件、政策版本、使用限制、成本帳本與適用需求範圍；
- 父版本與改進主張、已批准的晉升及回滾歷史。

模型可提出候選實作或驗證案例，但不擁有能力授權、獨立 oracle、晉升決策或信任根。候選來源、驗證器與部署權威應分開；同一模型反覆自評不構成獨立驗證。生產版須以不可變內容摘要、已認證身份、版本鎖定及外部沙盒保證候選不能在驗證後被替換。本文不執行任意模型生成程式，只測固定內建實作清單。

本輪只研究單一能力家族 sum-prefix-v1，最多 8 個依序登錄的版本。版本 descriptor 包含 version、parent、impl、lo/hi、policy、backend、until。版本及驗證證據一經建立不再修改；撤銷用額外狀態表達。父版本只記錄演進關係，不等同真正的執行依賴；依賴由固定 manifest 的實作版本決定。active 是選擇指標，不是執行權。

## 3. 技術資格：有限域保真

取明確整數工作負載 $S(n)=\sum_{i=0}^{n-1}i$，$0\leq n\leq64$；空前綴定義為零。候選能力的宣告域 $D_v=[l_v,h_v]\cap\mathbb Z$。本輪以固定內建的逐項累加及閉式公式候選、兩個帶故障的合成候選作正反控制，全部於 Number 安全整數範圍。參考 oracle 用 BigInt 累加並核對等差公式；它是另一個受限數值實作，不保證一般編譯器或任意規格的獨立性。

令 $F_v$ 為固定實作、$O$ 為可靠 oracle。完整有限域資格條件：

$$
Q(v)=1\quad\Longleftrightarrow\quad
\forall x\in D_v,\quad F_v(x)=O(x).
$$

**命題 10-A（有限域資格的適用邊界）**：若實作及 oracle 均確定、輸入域已完整枚舉、oracle 在該域內可靠，且後續調用保持完全相同的實作、依賴、環境、契約及前置條件，則資格通過足以推出域內輸出正確。證明：任意域內輸入均在完整枚舉中已驗證；確定性及不變條件使後續結果相同，可靠 oracle 證明其符合契約。證畢。

此命題不涵蓋域外值、無界輸入、環境變化、隨機／有副作用程式、漏掉的語義條件或不可靠 oracle。有限回歸測試在一般無限域問題上不能宣稱完整驗證。合成 edge64-v1 在 0..63 正確、64 錯誤；不應把前者的證據擴大到 64。真正的能力晉升還需區分回歸域、盲測、證書、精度及實際後端測試。

對同一家族的升級，本輪保守要求新域包含父版本域、父版本曾 QUALIFIED、且新版本全域資格通過。這只保證指定輸出關係的回歸，不證明成本、非功能需求、外部副作用或安全性均改善。縮域版本不可冒稱同一家族無損升級；可在未來另立能力或明示降級政策。

## 4. 經濟資格：與技術資格正交

沿用 AIDCC-07：固定完整建置成本上界 $F_U$、每次重新推理成本下界 $r_L$、每次重用完整成本上界 $c_U$。若 $d=r_L-c_U>0$，最低嚴格節省請求數：

$$
N_*=\left\lfloor\frac{F_U}{d}\right\rfloor+1.
$$

本篇特別區分版本窗最多可承受的請求數 H 與可信需求下界 $N_L$，並要求 $0\leq N_L\leq H$。僅有 H 大於交叉點並不能證明會回收成本，因實際請求可能遠小於 H。當且僅當上述區間前提及 $N_L\geq N_*$ 成立，才具有本模型的保守經濟資格；若無可靠需求下界，保留 UNPROVEN。數值合格也不提供購買或部署授權。

**命題 10-B（保守需求下界的攤提充分性）**：在相同交付、證據、風險及成本口徑下，若實際合格請求數 $N\geq N_L\geq N_*$，則重用的最壞估計成本嚴格小於重新推理的最低估計成本。證明：$Nd\geq N_Ld>F_U$，移項即得 $F_U+Nc_U<Nr_L$。證畢。實際需求下界及成本區間未證實時不得將該命題視為經濟預測。

技術 QUALIFIED 但經濟 UNPROVEN 的能力仍可保存研究證據；本輪不將它設為 active。已投入的建置成本在後續邊際調用與回滾不應重複計費；本模型只在新晉升時檢查攤提，所有實際調用仍需 AIDCC-03 同口徑路由及最壞預算。研究必要性或戰略價值可成為其他事前明示的晉升政策，本篇沒有默默加入例外。

合成例：1200 固定成本、90 重新推理、10 重用，交叉點為 16；即使 H=20，需求下界只有 15 也不批准經濟晉升。所有數值是假資料。

## 5. 版本生命週期、撤銷與回滾

    model proposes descriptor (no execution authority)
      -> REGISTER immutable version
      -> QUALIFY: full-domain oracle / record counterexamples
          -> REJECTED or QUALIFIED
      -> PROMOTE: live technical evidence + parent regression + economics
      -> active pointer
      -> per-request scope / six gates / dependencies / current validity
      -> exact result (W0 in this toy domain) OR NO_W0 / REJECTED
      -> revoke / expire / policy change
      -> explicit qualified rollback or new approved version

狀態 PROPOSED、QUALIFIED、REJECTED 為一次性資格紀錄，revoked 為不可逆附加標記。active 可指向已失效的舊版本以保留決策歷史，但每次 dispatch 必須重新檢查，不能因 active 存在就執行。回滾只允許較舊、曾經晉升、當前仍 QUALIFIED 且未撤銷、依賴和政策仍有效的版本；不自動回退到任何看似可用的候選。即使回滾成功，回滾版本原本較小的適用域仍保留。修復遭撤銷的能力需建立新版本、重新審查依賴與證據，不能清除舊撤銷。政策改變需新版本繫結；時間只能前進。

依賴圖為有限有向無環版本化關係。live 要求實作直接依賴與其全部祖先均未撤銷。本模型固定 arith-root-v1、loop-kernel-v1、formula-kernel-v1 三個合成依賴；其權威為外部已批准 fixture，不能由模型增加或重授權。若共同根被撤銷，所有依賴路徑被阻斷；不同實作名稱不能掩蓋共因依賴。真正依賴版本、完整閉包及實體能力證據須獨立核定。

**命題 10-C（受限撤銷閉包與回滾隔離）**：在固定可信依賴圖、不可逆撤銷、所有新調用必經 live、且回滾亦重新檢查 live 的條件下，一個被撤銷的依賴不可能透過切換 active 指標恢復任何依賴它的版本的新調用資格。證明：對該依賴的所有可達反向依賴，沿依賴閉包至少有一個被撤銷頂點；live 的合取必為假。切換指標不改變撤銷集合與依賴圖，因此無法重新滿足 live。證畢。

本命題只約束新准入，不會自動終止已開始的遠端執行。AIDCC-09 的停止、世代 fencing、可信靜止確認與資源釋放仍須獨立實作。既有封存結果的歷史不因撤銷而被改寫，但若撤銷揭示過往證據失效，應另發可追溯的更正／撤回記錄並阻止繼續使用。本文不實作已執行結果的撤回流程。

## 6. 與 UFA、RSI／RAI 的候選研究界面

能力累積可以成為 UFA 類可重用功能集合的候選來源；每一個通過資格的功能仍須依上游自身的格式、版本及授權規格另行審查，不能直接寫入上游正典。公開能力交換契約只描述抽象責任，不複製私有倉庫內容。本輪未接入或修改 UFA。

RSI／RAI 的候選耦合應區分：

1. 工作流選擇與推理退出策略改進；
2. 可重用功能、編譯與計算圖改進；
3. 能力生成／驗證流程自身改進；
4. 模型架構、訓練或權重改變（另一研究層）。

本篇只研究第 1、2 項的有限能力登錄及晉升控制。對第 3 項的任何遞迴改進，外部權威、證據策略及資源授權不能由候選自己放寬；第 4 項不在本輪範圍。它並非自動發現新演算法、遞迴自我改進已成立或通用智能增長的證明。一次部署的版本回滾也不等同模型本體回滾。

## 7. 可重播有限參考模型

下方 JavaScript 為本輪實際執行的函數與測試，可存為 aidcc10.mjs 並以 Node.js 重播。本輪在隔離 JavaScript 環境執行，未調用 Node CLI、LLM、真實 Runtime、網路、GPU 或付費資源。輸入限嚴格解碼、不可變的普通資料；事件由可信串行控制面提供。內建 manifest、oracle、合成成本與六門檻旗標是固定測試前提，不代表真實認證。descriptor 以固定欄位資料、JSON 字串繫結證據；未實作 canonical bytes、內容雜湊、簽章、第三方程式沙盒、併發原子指標更新或持久性復原。每次 dispatch 亦重算 oracle，以防資格標記單獨被當成正確性證據；本輪不主張這具有速度或成本優勢。

```javascript
const GATES=["S","E","V","P","B","T"];
const IMPLS=["loop-v1","formula-v1","offbyone-v1","edge64-v1"];
const DEPS={"arith-root-v1":[],"loop-kernel-v1":["arith-root-v1"],"formula-kernel-v1":["arith-root-v1"]};
const MANIFEST={"loop-v1":"loop-kernel-v1","formula-v1":"formula-kernel-v1","offbyone-v1":"formula-kernel-v1","edge64-v1":"formula-kernel-v1"};

function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function copy(x){return JSON.parse(JSON.stringify(x))}

function rec(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function own(o,k){return typeof k==="string"&&Object.prototype.hasOwnProperty.call(o,k)}

function initial(){return {now:0,policy:"policy-1",revokedDeps:[],versions:[],active:null,audit:[]}}

function descriptor(s,impl,lo,hi,until=10,parent=s.active){
  return {version:s.versions.length+1,parent,impl,lo,hi,policy:s.policy,backend:"cpu-ref-v1",until}
}

function validDescriptor(s,d){
  return rec(d,["version","parent","impl","lo","hi","policy","backend","until"])&&
    d.version===s.versions.length+1&&nat(d.version,8)&&
    (d.version===1?d.parent===null:nat(d.parent,d.version-1)&&d.parent>=1)&&
    own(MANIFEST,d.impl)&&nat(d.lo,64)&&nat(d.hi,64)&&d.lo<=d.hi&&d.policy===s.policy&&
    d.backend==="cpu-ref-v1"&&nat(d.until,20)&&d.until>s.now
}

function value(impl,n){
  if(impl==="loop-v1"){let v=0;for(let i=0;i<n;i++)v+=i;return v}
  if(impl==="formula-v1")return n*(n-1)/2;
  if(impl==="offbyone-v1")return n*(n+1)/2;
  if(impl==="edge64-v1")return n===64?2017:n*(n-1)/2;
  throw Error("UNKNOWN_IMPL")
}

function oracle(n){
  let sum=0n;for(let i=0n;i<BigInt(n);i++)sum+=i;
  const m=BigInt(n);
  eq(sum,m*(m-1n)/2n);
  return Number(sum)
}

function assess(d,now){
  const bad=[];let tested=0;
  for(let n=d.lo;n<=d.hi;n++){tested++;if(value(d.impl,n)!==oracle(n))bad.push(n)}
  return {oracle:"prefix-sum-bigint-v1",descriptor:JSON.stringify(d),at:now,tested,bad}
}

function depLive(s,key,seen=[]){
  if(!own(DEPS,key)||seen.includes(key)||s.revokedDeps.includes(key))return false;
  return DEPS[key].every(p=>depLive(s,p,[...seen,key]))
}

function lookup(s,version){return nat(version,s.versions.length)&&version>0?s.versions[version-1]:null}

function live(s,v){
  return !!v&&v.status==="QUALIFIED"&&!v.revoked&&v.d.policy===s.policy&&v.d.until>s.now&&
    v.evidence!==null&&v.evidence.descriptor===JSON.stringify(v.d)&&v.evidence.bad.length===0&&
    v.evidence.tested===v.d.hi-v.d.lo+1&&depLive(s,MANIFEST[v.d.impl])
}

function economics(e){
  if(!rec(e,["fixedUpper","reasonLower","reuseUpper","demandLower","horizon"])||
    !["fixedUpper","reasonLower","reuseUpper","demandLower","horizon"].every(k=>nat(e[k],1000000))||e.demandLower>e.horizon)return {status:"REJECTED",first:null};
  const d=e.reasonLower-e.reuseUpper;
  if(d<=0)return {status:"UNPROVEN",first:null};
  const first=Number(BigInt(e.fixedUpper)/BigInt(d)+1n);
  return {status:first<=e.demandLower?"CERTIFIED":"UNPROVEN",first}
}

function step(old,e){
  const reject=reason=>({ok:false,reason,state:old});
  const accept=s=>{s.audit.push(copy(e));return {ok:true,reason:null,state:s}};
  if(!e||typeof e!=="object"||Array.isArray(e))return reject("EVENT");
  if(e.type==="REGISTER"){
    if(!rec(e,["type","descriptor"])||!validDescriptor(old,e.descriptor))return reject("DESCRIPTOR");
    const s=copy(old);s.versions.push({d:copy(e.descriptor),status:"PROPOSED",revoked:false,evidence:null});
    return accept(s)
  }
  if(e.type==="TICK"){
    if(!rec(e,["type","now"])||!nat(e.now,20)||e.now<=old.now)return reject("CLOCK");
    const s=copy(old);s.now=e.now;return accept(s)
  }
  if(e.type==="POLICY"){
    if(!rec(e,["type","policy"])||old.policy!=="policy-1"||e.policy!=="policy-2")return reject("POLICY");
    const s=copy(old);s.policy=e.policy;return accept(s)
  }
  if(e.type==="REVOKE_DEP"){
    if(!rec(e,["type","dependency"])||!own(DEPS,e.dependency)||old.revokedDeps.includes(e.dependency))return reject("DEPENDENCY");
    const s=copy(old);s.revokedDeps.push(e.dependency);return accept(s)
  }
  const prev=lookup(old,e.version);
  if(!prev)return reject("VERSION");
  const s=copy(old),v=lookup(s,e.version);
  if(e.type==="QUALIFY"){
    if(!rec(e,["type","version"])||v.status!=="PROPOSED"||v.revoked||v.d.policy!==s.policy||v.d.until<=s.now||!depLive(s,MANIFEST[v.d.impl]))return reject("QUALIFICATION");
    v.evidence=assess(v.d,s.now);
    v.status=v.evidence.bad.length?"REJECTED":"QUALIFIED";
    return accept(s)
  }
  if(e.type==="PROMOTE"){
    if(!rec(e,["type","version","economics"])||!live(s,v)||v.d.parent!==s.active)return reject("TECHNICAL_GATE");
    const parent=lookup(s,v.d.parent);
    if(parent&&(parent.status!=="QUALIFIED"||v.d.lo>parent.d.lo||v.d.hi<parent.d.hi))return reject("REGRESSION_DOMAIN");
    if(economics(e.economics).status!=="CERTIFIED")return reject("ECONOMIC_GATE");
    s.active=e.version;return accept(s)
  }
  if(e.type==="REVOKE_VERSION"){
    if(!rec(e,["type","version"])||v.revoked)return reject("REVOCATION");
    v.revoked=true;return accept(s)
  }
  if(e.type==="ROLLBACK"){
    if(!rec(e,["type","version"])||s.active===null||e.version>=s.active||!live(s,v)||
      !s.audit.some(x=>x.type==="PROMOTE"&&x.version===e.version))return reject("ROLLBACK_GATE");
    s.active=e.version;return accept(s)
  }
  return reject("EVENT")
}

function request(s,n,extra={}){
  return {contract:"sum-prefix-v1",n,version:s.active,policy:s.policy,backend:"cpu-ref-v1",gates:Object.fromEntries(GATES.map(k=>[k,"P"])),...extra}
}

function dispatch(s,q){
  if(!rec(q,["contract","n","version","policy","backend","gates"])||q.contract!=="sum-prefix-v1"||
    !nat(q.n,64)||q.version!==s.active||q.policy!==s.policy||q.backend!=="cpu-ref-v1"||
    !rec(q.gates,GATES)||!GATES.every(k=>q.gates[k]==="P"))return {status:"NO_W0",reason:"SCOPE_OR_GATE",result:null};
  const v=lookup(s,s.active);
  if(!live(s,v))return {status:"NO_W0",reason:"STALE_OR_UNQUALIFIED",result:null};
  if(q.n<v.d.lo||q.n>v.d.hi)return {status:"NO_W0",reason:"OUTSIDE_DOMAIN",result:null};
  const result=value(v.d.impl,q.n);
  if(result!==oracle(q.n))return {status:"REJECTED",reason:"ORACLE_MISMATCH",result:null};
  return {status:"EXACT_IN_SCOPE",version:v.d.version,result,modelCalls:0}
}

function invariants(s){
  eq(nat(s.now,20),true);
  eq(new Set(s.revokedDeps).size,s.revokedDeps.length);
  for(let i=0;i<s.versions.length;i++){
    const v=s.versions[i];eq(v.d.version,i+1);eq(typeof v.revoked,"boolean");
    eq(v.status==="PROPOSED",v.evidence===null);
    if(v.evidence){
      eq(v.evidence.descriptor,JSON.stringify(v.d));eq(v.evidence.tested,v.d.hi-v.d.lo+1);
      eq(JSON.stringify(v.evidence.bad),JSON.stringify(assess(v.d,v.evidence.at).bad));
      eq(v.status==="QUALIFIED",v.evidence.bad.length===0)
    }
  }
  if(s.active!==null){
    eq(lookup(s,s.active).status,"QUALIFIED");
    eq(s.audit.some(e=>e.type==="PROMOTE"&&e.version===s.active),true)
  }
}

function checked(old,e){
  const before=JSON.stringify(old),r=step(old,e);
  eq(JSON.stringify(old),before);
  if(!r.ok){eq(r.state,old);return r}
  const s=r.state;
  invariants(s);eq(s.now>=old.now,true);eq(s.versions.length>=old.versions.length,true);
  eq(JSON.stringify(s.audit.slice(0,old.audit.length)),JSON.stringify(old.audit));
  eq(s.audit.length,old.audit.length+1);
  eq(old.revokedDeps.every(d=>s.revokedDeps.includes(d)),true);
  for(let i=0;i<old.versions.length;i++){
    const a=old.versions[i],b=s.versions[i];
    eq(JSON.stringify(a.d),JSON.stringify(b.d));
    if(a.evidence!==null){eq(JSON.stringify(a.evidence),JSON.stringify(b.evidence));eq(a.status,b.status)}
    if(a.revoked)eq(b.revoked,true)
  }
  return r
}

function tests(){
  const counts={qualification:0,economics:0,gates:0,fixed:0,traces:0,dispatch:0};
  const econ={fixedUpper:1200,reasonLower:90,reuseUpper:10,demandLower:16,horizon:20};
  const e=(type,version,extra={})=>({type,version,...extra});
  let s=initial();
  function act(event,want,reason){
    const x=checked(s,event);eq(x.ok,want);if(reason)eq(x.reason,reason);s=x.state;counts.fixed++
  }
  function reg(impl,lo,hi,until=10,parent=s.active){act({type:"REGISTER",descriptor:descriptor(s,impl,lo,hi,until,parent)},true)}
  function call(n,status,reason,extra={}){
    const x=dispatch(s,request(s,n,extra));eq(x.status,status);
    if(reason)eq(x.reason,reason);if(status==="EXACT_IN_SCOPE"){eq(x.result,oracle(n));eq(x.modelCalls,0)}else eq(x.result,null);
    counts.dispatch++
  }
  // Exhaustive small interval qualification, including known wrong implementations.
  for(const impl of IMPLS)for(let lo=0;lo<=16;lo++)for(let hi=lo;hi<=16;hi++){
    const a=initial(),d=descriptor(a,impl,lo,hi),r=step(a,{type:"REGISTER",descriptor:d});
    eq(r.ok,true);const t=checked(r.state,e("QUALIFY",1));eq(t.ok,true);
    const v=lookup(t.state,1),bad=[];
    for(let n=lo;n<=hi;n++)if(impl==="offbyone-v1"&&n>0)bad.push(n);
    eq(JSON.stringify(v.evidence.bad),JSON.stringify(bad));
    eq(v.status,bad.length?"REJECTED":"QUALIFIED");counts.qualification++
  }
  for(const [impl,lo,hi,want] of [["edge64-v1",63,63,[]],["edge64-v1",63,64,[64]],["formula-v1",0,64,[]],["offbyone-v1",0,0,[]],["offbyone-v1",64,64,[64]]]){
    const d=descriptor(initial(),impl,lo,hi);
    eq(JSON.stringify(assess(d,0).bad),JSON.stringify(want));counts.qualification++
  }
  // Threshold against direct integer enumeration, including bounded demand.
  for(let F=0;F<=12;F++)for(let r=0;r<=8;r++)for(let c=0;c<=8;c++)for(const N of [0,1,5,13]){
    const got=economics({fixedUpper:F,reasonLower:r,reuseUpper:c,demandLower:N,horizon:13});
    let first=null;for(let n=1;n<=13;n++)if(F+n*c<n*r){first=n;break}
    eq(got.first,first);eq(got.status,first!==null&&first<=N?"CERTIFIED":"UNPROVEN");counts.economics++
  }
  eq(economics({...econ,demandLower:21}).status,"REJECTED");counts.economics++;
  eq(economics({...econ,demandLower:15}).status,"UNPROVEN");counts.economics++;
  eq(economics(econ).first,16);counts.economics++;
  reg("loop-v1",0,8,12);
  call(4,"NO_W0","STALE_OR_UNQUALIFIED");
  act(e("PROMOTE",1,{economics:econ}),false,"TECHNICAL_GATE");
  act(e("QUALIFY",1),true);
  act(e("PROMOTE",1,{economics:{...econ,demandLower:15}}),false,"ECONOMIC_GATE");
  act(e("PROMOTE",1,{economics:econ}),true);call(8,"EXACT_IN_SCOPE");call(9,"NO_W0","OUTSIDE_DOMAIN");
  const base=copy(s);
  for(let i=0;i<729;i++){
    let z=i;const gates={};for(const k of GATES){gates[k]=["P","F","U"][z%3];z=Math.floor(z/3)}
    const r=dispatch(base,request(base,4,{gates}));
    eq(r.status,i===0?"EXACT_IN_SCOPE":"NO_W0");counts.gates++
  }
  for(const extra of [{version:2},{policy:"policy-2"},{backend:"gpu-v1"},{contract:"other"},{n:4.5},{n:"4"},{gates:{...request(s,4).gates,V:true}}])call(4,"NO_W0","SCOPE_OR_GATE",extra);
  reg("edge64-v1",0,64,12);act(e("QUALIFY",2),true);eq(lookup(s,2).status,"REJECTED");
  act(e("PROMOTE",2,{economics:econ}),false,"TECHNICAL_GATE");
  reg("formula-v1",0,4,12);act(e("QUALIFY",3),true);act(e("PROMOTE",3,{economics:econ}),false,"REGRESSION_DOMAIN");
  reg("formula-v1",0,16,10);act(e("QUALIFY",4),true);
  act(e("PROMOTE",4,{economics:econ}),true);
  call(16,"EXACT_IN_SCOPE");call(4,"NO_W0","SCOPE_OR_GATE",{version:1});
  act(e("ROLLBACK",3),false,"ROLLBACK_GATE"); // Qualified but never promoted.
  act({type:"REVOKE_DEP",dependency:"formula-kernel-v1"},true);
  call(4,"NO_W0","STALE_OR_UNQUALIFIED");eq(s.active,4);
  act(e("ROLLBACK",1),true);call(4,"EXACT_IN_SCOPE");call(16,"NO_W0","OUTSIDE_DOMAIN");
  act({type:"REVOKE_DEP",dependency:"arith-root-v1"},true);
  call(4,"NO_W0","STALE_OR_UNQUALIFIED");
  act(e("PROMOTE",4,{economics:econ}),false,"TECHNICAL_GATE");
  act(e("REVOKE_VERSION",1),true);act(e("REVOKE_VERSION",1),false,"REVOCATION");
  reg("loop-v1",0,8,12);act(e("QUALIFY",5),false,"QUALIFICATION");
  s=copy(base);
  act({type:"TICK",now:12},true);call(4,"NO_W0","STALE_OR_UNQUALIFIED");
  act({type:"TICK",now:11},false,"CLOCK");
  s=copy(base);act({type:"POLICY",policy:"policy-2"},true);call(4,"NO_W0","STALE_OR_UNQUALIFIED");
  reg("loop-v1",0,8,12);act(e("QUALIFY",2),true);act(e("PROMOTE",2,{economics:econ}),true);
  act(e("ROLLBACK",1),false,"ROLLBACK_GATE");call(4,"EXACT_IN_SCOPE");
  for(const patch of [{version:9},{parent:0},{impl:["loop-v1"]},{backend:"gpu-v1"},{lo:-1},{hi:65},{until:0},{policy:"policy-1"}]){
    const d={...descriptor(s,"loop-v1",0,8,12),...patch};act({type:"REGISTER",descriptor:d},false,"DESCRIPTOR")
  }
  act({type:"REVOKE_DEP",dependency:["arith-root-v1"]},false,"DEPENDENCY");
  // Long mixed traces: test immutable artifacts and fail-closed dispatch after every step.
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
  for(let t=0;t<128;t++){
    let z=initial();
    for(let j=0;j<40;j++){
      const a=[],n=z.versions.length;
      if(n<8&&z.now<20){
        const parent=n===0?null:(z.active||1),hi=rand(65),lo=rand(hi+1);
        a.push({type:"REGISTER",descriptor:descriptor(z,IMPLS[rand(4)],lo,hi,Math.min(20,z.now+1+rand(8)),parent)})
      }
      if(z.now<20)a.push({type:"TICK",now:z.now+1});
      if(z.policy==="policy-1")a.push({type:"POLICY",policy:"policy-2"});
      for(const d of Object.keys(DEPS))a.push({type:"REVOKE_DEP",dependency:d});
      for(let i=1;i<=n;i++)a.push(e("QUALIFY",i),e("PROMOTE",i,{economics:econ}),e("REVOKE_VERSION",i),e("ROLLBACK",i));
      const r=checked(z,a[rand(a.length)]);z=r.state;counts.traces++;
      const x=rand(65),q=dispatch(z,request(z,x));
      if(q.status==="EXACT_IN_SCOPE"){
        const v=lookup(z,z.active);eq(q.result,oracle(x));eq(v.revoked,false);eq(x>=v.d.lo&&x<=v.d.hi,true);
        eq(v.d.policy,z.policy);eq(v.d.until>z.now,true);eq(depLive(z,MANIFEST[v.d.impl]),true)
      }else eq(q.result,null);
      counts.dispatch++
    }
  }
  return counts
}

console.log(tests());
```

## 8. 驗證結果

| 測試類型 | 通過分組案例 |
| --- | ---: |
| 有限域資格與反例枚舉 | 617 |
| 攤提交叉點與需求下界窮舉 | 4215 |
| 六維三值調用門檻窮舉 | 729 |
| 固定晉升、撤銷、回滾、版本負控制 | 39 |
| 固定種子混合生命週期轉移 | 5120 |
| 調用與失效後拒絕檢查 | 5139 |
| 合計 | 15859 |

資格測試遍歷四個合成實作、0..16 所有非空閉整數子域及 64 邊界反例；對只在界外錯誤的實作，不把小域資格擴張至未測域。經濟測試遍歷固定成本 0..12、重新推理與重用成本 0..8、四個需求下界，逐請求比較直接成本；另檢查需求超過版本窗、15 次持平與第 16 次嚴格節省。729 個六維三值狀態僅全 P 可在其餘已合格的固定條件下調用。

固定情境含未驗證版本、已資格但經濟不足、故障版本、縮域升級、未曾晉升的回滾候選、舊版請求、依賴及共同根撤銷、直接版本撤銷、時效失效、策略切換及非法 descriptor。128 條固定種子軌跡各 40 步，逐步檢查版本與證據不可變、撤銷單調、歷史前綴保持及拒絕不改狀態，並嘗試調用。這些案例可能重疊，不是全部狀態空間、模型準確率或真實經濟回報。能力實作均預先編寫，不是 AI 自主學得。

## 9. 研究邊界與下一輪

本輪自主選定有限前綴和作為能力家族、可信串行權威、整個適用域測試、保守不縮域升級、需求下界經濟晉升及明示回滾。尚未完成自然語言能力抽取、真實 UFA 介接、任意演算法驗證、實機部署、模型自我修改、外部依賴認證、真實成本／需求校準、撤銷後正在執行工作隔離及持久交易。既有 EveComputeField Runtime 與其他倉庫均未修改。

下一輪 AIDCC-11：最小可行原型與基準測試。優先建立單機、無外部模型的可執行控制面與真實本地運算橋，使用已批准固定工作負載、相同 oracle、端到端時間／記憶體等可觀測量，區分參考模型、實際本機運算、單機多進程與真實雙主機。若雙主機或 GPU 不可用，保留 NOT_RUN，不以合成節點冒充實機。可在 AIDCC-12 全域驗收後再決定是否進入大型工程。

## 10. 來源與追溯

1. AIDCC-01 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/564ae080a1fbb499a137e03d6baef392754c4246/research/AIDCC/AIDCC-01.md
2. AIDCC-02：https://github.com/EveMissLab/EveComputeField/blob/b88eccb26aa27aee7811dae6c53a91eb5b0aefac/research/AIDCC/AIDCC-02.md
3. AIDCC-03：https://github.com/EveMissLab/EveComputeField/blob/f116dd17d21f30fdeb70a753eb99a0be08b54367/research/AIDCC/AIDCC-03.md
4. AIDCC-07：https://github.com/EveMissLab/EveComputeField/blob/566456bf8c900421417c284fc65e2a3c91754738/research/AIDCC/AIDCC-07.md
5. AIDCC-08：https://github.com/EveMissLab/EveComputeField/blob/9f7c140ee18ec1d6016ba18756649d1210a2406e/research/AIDCC/AIDCC-08.md
6. AIDCC-09 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/899388c4481af569e5c9dea44e85fccb70648c85/research/AIDCC/AIDCC-09.md

**能力的累積不是把曾經成功的推理永久神聖化，而是讓每一次可以重用的智能成果，都保有它成立的條件、失效的邊界與被修正的可能。**
