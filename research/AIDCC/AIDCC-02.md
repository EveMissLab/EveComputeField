# AIDCC-02｜意圖至計算任務的轉譯理論：型別契約、語義保真與證據繫結

- English: Typed Intent-to-Compute Translation and Evidence Binding
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限型別子域的形式化與參考模型測試；非生產 runtime
- Canonical source: research/AIDCC/AIDCC-02.md
- 父篇：AIDCC-01 v0.1.1，commit 564ae080a1fbb499a137e03d6baef392754c4246，blob c9f2b1c436a2380bdef7c26f44c715e80ea8d0fe

## 摘要

AIDCC-01 建立語義、可執行性、可驗證性、授權、預算、終止六維退出門檻。本篇將自然語言與可執行程式之間建立型別化契約層：模型只提出結構化候選，由獨立意圖基準確認語義，可信編譯器依已審查運算子降低為 DAG，外部控制面核驗證據後才准入。本輪選取兩個有界整數子域，證明其對 EveComputeField float64 純 sum/mul 後端的條件式精確降低，實際執行 JavaScript 參考模型並與獨立 BigInt oracle 對照。沒有調用模型、真實 Go runtime 或遠端工作者。

## 1. 五階轉譯鏈

    自然語言意圖
      -> 模型提出型別化候選（untrusted proposal）
      -> 可信意圖基準／授權者確認
      -> 確定性契約編譯與後端降低
      -> 外部證據准入、執行、獨立驗證

分離「理解意圖」與「編譯已確認意圖」。模型不擁有最後語義裁決權，不直接生成可執行 shell、Python 或任意 DAG。已知固定意圖可由可信表單或既有契約取得，不必每次由人類確認；新歧義、變更授權及高影響操作仍須按政策升級。可信意圖基準本身不是自然語言的形式化真理，其來源與適用域需獨立確立。

## 2. 候選型別系統與語義缺口

令 $u$ 為原始意圖，$\alpha(u)$ 為尚待確認的候選集合。若存在多個不等價的候選，不能以模型信心最高為唯一裁決。令 $a$ 為有權來源確認的型別化意圖，$t$ 為模型候選。首版判準採嚴格正規化相等：

$$
N(t)=N(a).
$$

這是有限子域內的保守充分匹配規則；不接受尚無可重播證明的語義等價重寫。例如閉區間 1 至 9 與半開區間 [1,10) 具有相同元素，但首版仍因描述不同而拒絕；後續可引入經證明的等價映射，降低錯誤拒絕。匹配不代表已證明 $a$ 正確反映 $u$。

候選 envelope 僅包含 version、intent_id、revision、task。task 限以下兩種：

| 型別 | 欄位 | 初始限制 |
| --- | --- | --- |
| sum_range | start、end、endpoints（closed 或 half-open） | 非空整數區間，最多 256 個值 |
| sum_products | pairs | 1–32 組，每組恰有兩個整數 |

每個輸入整數絕對值最多 10,000；不接受字串數字、小數、NaN、Infinity、任意運算子、未知欄位、空區間或空陣列。首版固定 exact-bounded-integer 精度與單一 result 投影；空集合的加法單位元等擴展語義另立版本。JSON 原始輸入須經限長、限深、拒絕重複鍵的嚴格解碼；本輪參考模型僅處理已解碼的普通資料物件，不驗證 JSON 原始 bytes、不接受 getter、Proxy 或其他主動物件。正式編譯器須建立不可變快照，避免驗證與執行之間遭修改。

## 3. 與現有 EveComputeField 的精確降低

本輪讀取 internal/field/spec.go（blob c6e122850559a02b2447f5874e6ca1a3010a5cd7）、internal/field/runtime.go（blob 501d7b671336de543047b2a39db51f40d7ccaaf4）及 examples/local.json（blob c5aca7c285711d491b21553fbd5579c30b288f1d）。

現有 field/v0.1 的 Task 包含 id、op、float64 inputs、depends_on、node。執行順序為直接 inputs 在前，依 depends_on 順序追加依賴結果；本地執行器僅支援 sum、mul，且拒絕非有限結果。不能將一般整數算術無條件等同 float64，也不能由 Go schema 的通過推論授權、預算及取消控制已閉合。

對 sum_range，編譯器生成單一 local sum 節點，以明確列舉的輸入表示區間，最多 256 項。對 sum_products，為每一對生成 local mul 節點，再由 result sum 節點依序聚合。unit_count=1 是本輪固定邏輯單元配置，不代表一顆實體核心。field_id=aidcc-02-demo 僅限測試；持續性場在正式執行時須由受信配置器分配 identity 及 state，避免多任務覆蓋。首版不進行平行分片、不生成遠端節點，也不使用未沙盒化命名工作負載。

**命題 02-A（有界整數降低的保真）**：若輸入在第 2 節定義域內，且後端依上述節點語義執行、採 IEEE 754 binary64 的正確捨入加乘，則 result 與對應數學整數結果一致。

證明：sum_range 任一部分和絕對值最多 $256\cdot10000=2560000$。sum_products 的每項乘積絕對值最多 $10000^2=100000000$，任一聚合部分和絕對值最多 $32\cdot10000^2=3200000000$。兩者均小於 $2^{53}$，每一整數中間結果皆可由 binary64 精確表示。逐步加乘因精確值可表示而不發生捨入誤差，依任務拓撲歸納，result 等於數學整數結果。證畢。

此命題不涵蓋大整數、一般浮點、任意 DAG、後端故障或惡意工作者。正負值的抵消不被用來放寬中間值上界；例如浮點求和中最終值很小，仍可能因中間值過大而丟失整數精度。

## 4. 計算契約與六維證據繫結

契約包含正規化意圖（含 revision）、policy_version、backend、precision、verification、output、limits 和 field projection。limits 是此有限型別的結構上限，不是實機 CPU、記憶體、費用及期限的強制機制。

每筆證據含 gate、status、issuer、subject、issued_at、expires_at。生產版須以認證的獨立來源、信任根、不可變契約 digest、輸入 digest、運算子與後端版本、驗證政策、資源租約、執行實例、撤銷查詢及有效期構成完整 admission context；預算與終止證據須真實且可執行。資料、版本、策略改動都必須重新准入。

本輪以固定欄位排序後的 JSON.stringify 字串作為有限模型的 subject，同一資料值需從受信編譯器重建。這不是密碼學雜湊或簽名，不能證明 issuer 真的授權；fixtureReceipts 是模擬已由可信控制面驗證的資料，不是外部授權。正式跨語言版本須選定 canonical serialization、內容雜湊及簽章規格；本輪不聲稱與 Go Spec.Digest 等價。

令 $c$ 為編譯契約、$h(c)$ 為其完整身分的候選繫結函數，$e_j$ 為對應門檻證據。准入要求：

$$
\bigwedge_{j\in\{S,E,V,P,B,T\}}
\left(\mathrm{Valid}_j(e_j,h(c),s,p,b)=P\right).
$$

必須同時滿足六維；任何未知、失敗、過期、錯誤來源、重複門檻或 subject 不符均拒絕。證據只是某時刻與指定信任域的見證，執行期間仍需檢查租約、撤銷與時限。本輪只測試有限資料模型的來源字串、版本繫結及半開有效期 [issued_at,expires_at)，不實作真實撤銷或簽章。

**命題 02-B（受限證據重放拒絕）**：在本輪固定序列化及普通不可變資料的前提下，若契約的正規化序列化字串發生變化，舊證據的 subject 不再相等，因此不能單獨令新契約通過 admit。這是字串相等規則的直接推論；不涵蓋惡意重新簽發、碰撞、驗證後修改、同契約跨執行重放或編譯器失陷。

## 5. 反例與預設拒絕

| 情境 | 結果與原因 |
| --- | --- |
| 「1 到 10」被翻成 [1,10) | SEMANTIC_MISMATCH；正確答案 55、錯誤 45 |
| 新增 shell 運算子 | UNKNOWN_OPERATOR |
| 候選包含額外未定義欄位 | TASK_SHAPE / ENVELOPE |
| 將原始授權的 revision 改成 2 | SEMANTIC_MISMATCH |
| 使用小數或越界整數 | INTEGER_DOMAIN |
| 使用空區間、超過範圍的區間 | RANGE_SIZE |
| 稀疏陣列、非法 pair | TASK_SHAPE / PAIR_SHAPE |
| 新策略版本重用舊證據 | subject 不符，拒絕 |
| 只有五個 gate、門檻重複或未知 | 拒絕 |
| 證據剛好到期 | 拒絕；有效期右端不含 |

更一般的自然語言意圖、未知演算法、數值誤差、隱私資料或副作用操作，在首版均不因此規格取得執行資格。此處拒絕表示該計算契約不能准入，可在 AIDCC-01 的有界條件下重新轉譯或停止，而非永遠禁止解決原問題。

## 6. 可重播參考模型

以下完整 JavaScript 是本輪實際執行的函數與測試；可將程式區塊存為 aidcc02.mjs，使用 Node.js 執行（本輪執行環境為 JavaScript 隔離環境，未另行執行 Node CLI）。modelExecute 模擬已讀取的 Go sum/mul 語義，並非實際 Go 運行；oracle 使用 BigInt 與封閉公式／獨立累加。測試沒有呼叫模型或網路，不發放任何真實授權。輸入、批准意圖、policyVersion 和 receipts 均為合成 fixture；fixtureReceipts 不得進入生產准入流程。admit 只用於受信 compile 產出的固定資料；任意物件不可直接交給 admit。

```javascript
function fail(code){throw new Error(code)}

function shape(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>i).every(i=>Object.prototype.hasOwnProperty.call(a,i))}

function integer(v){if(!Number.isSafeInteger(v)||Math.abs(v)>10000)fail("INTEGER_DOMAIN");return v===0?0:v}

function normalize(t){
  if(t?.kind==="sum_range"){
    if(!shape(t,["kind","start","end","endpoints"]))fail("TASK_SHAPE");
    const start=integer(t.start),end=integer(t.end);
    if(!["closed","half-open"].includes(t.endpoints))fail("ENDPOINTS");
    const n=end-start+(t.endpoints==="closed"?1:0);
    if(end<start||n<1||n>256)fail("RANGE_SIZE");
    return {kind:t.kind,start,end,endpoints:t.endpoints};
  }
  if(t?.kind==="sum_products"){
    if(!shape(t,["kind","pairs"])||!dense(t.pairs,1,32))fail("TASK_SHAPE");
    return {kind:t.kind,pairs:t.pairs.map(p=>{if(!dense(p,2,2))fail("PAIR_SHAPE");return [integer(p[0]),integer(p[1])]})};
  }
  fail("UNKNOWN_OPERATOR");
}

function envelope(o){
  if(!shape(o,["version","intent_id","revision","task"])||o.version!=="aidcc/intent/v0.1"||typeof o.intent_id!=="string"||! /^[a-z][a-z0-9-]{0,63}$/.test(o.intent_id)||!Number.isSafeInteger(o.revision)||o.revision<1)fail("ENVELOPE");
  return {version:o.version,intent_id:o.intent_id,revision:o.revision,task:normalize(o.task)};
}

function compile(proposal,approved,policyVersion){
  const p=envelope(proposal),a=envelope(approved);
  if(JSON.stringify(p)!==JSON.stringify(a))fail("SEMANTIC_MISMATCH");
  if(typeof policyVersion!=="string"||! /^policy-[1-9][0-9]{0,8}$/.test(policyVersion))fail("POLICY");
  let tasks;
  if(a.task.kind==="sum_range"){
    const {start,end,endpoints}=a.task,n=end-start+(endpoints==="closed"?1:0);
    tasks=[{id:"result",op:"sum",inputs:Array.from({length:n},(_,i)=>start+i),node:"local"}];
  }else{
    tasks=a.task.pairs.map((p,i)=>({id:"p-"+i,op:"mul",inputs:p,node:"local"}));
    tasks.push({id:"result",op:"sum",inputs:[],depends_on:tasks.map(t=>t.id),node:"local"});
  }
  return {version:"aidcc/contract/v0.1",intent:a,policy_version:policyVersion,backend:"field/v0.1:local",precision:"exact-bounded-integer",verification:"independent-integer-oracle",output:"result",limits:{max_tasks:33,max_range_inputs:256,max_abs_input:10000},field:{version:"field/v0.1",field_id:"aidcc-02-demo",unit_count:1,memory_domains:[],tasks}};
}

function oracle(t){
  if(t.kind==="sum_range"){
    const a=BigInt(t.start),b=BigInt(t.end)-(t.endpoints==="half-open"?1n:0n);
    return ((b-a+1n)*(a+b))/2n;
  }
  return t.pairs.reduce((s,[a,b])=>s+BigInt(a)*BigInt(b),0n);
}

function modelExecute(c){
  const values=new Map();
  for(const t of c.field.tasks){
    const args=[...t.inputs,...(t.depends_on||[]).map(d=>{if(!values.has(d))fail("DEPENDENCY");return values.get(d)})];
    if(t.op!=="sum"&&t.op!=="mul")fail("UNKNOWN_OPERATOR");
    const value=t.op==="sum"?args.reduce((a,b)=>a+b,0):args.reduce((a,b)=>a*b,1);
    if(!Number.isSafeInteger(value))fail("PRECISION");
    values.set(t.id,value);
  }
  return values.get(c.output);
}

const issuers={"S":"intent-authority","E":"backend-review","V":"verification-review","P":"policy-authority","B":"budget-authority","T":"termination-review"};

function admit(c,receipts,now){
  if(!Number.isSafeInteger(now)||now<0||!dense(receipts,6,6))return false;
  const subject=JSON.stringify(c),seen=new Set();
  for(const r of receipts){
    if(!shape(r,["gate","status","issuer","subject","issued_at","expires_at"])||typeof r.gate!=="string"||!Object.prototype.hasOwnProperty.call(issuers,r.gate)||seen.has(r.gate)||r.status!=="P"||r.issuer!==issuers[r.gate]||r.subject!==subject||!Number.isSafeInteger(r.issued_at)||!Number.isSafeInteger(r.expires_at)||r.issued_at<0||r.issued_at>now||r.expires_at<=now)return false;
    seen.add(r.gate);
  }
  return seen.size===6;
}

function fixtureReceipts(c){return Object.entries(issuers).map(([gate,issuer])=>({gate,status:"P",issuer,subject:JSON.stringify(c),issued_at:10,expires_at:20}))}

function intent(task){return {version:"aidcc/intent/v0.1",intent_id:"demo",revision:1,task}}

function verifyTests(){
  const counts={semantic:0,rejection:0,evidence:0};
  function eq(a,b){if(a!==b)fail("TEST_MISMATCH:"+String(a)+":"+String(b))}
  function rejects(f,code){let got="";try{f()}catch(e){got=e.message}eq(got,code);counts.rejection++}
  function semantic(t){const a=intent(t),c=compile(a,a,"policy-1");eq(BigInt(modelExecute(c)),oracle(t));counts.semantic++}
  for(let a=-8;a<=8;a++)for(let b=a;b<=8;b++)for(const endpoints of ["closed","half-open"])if(a<b||endpoints==="closed")semantic({kind:"sum_range",start:a,end:b,endpoints});
  for(const [start,end,endpoints] of [[-10000,-9745,"closed"],[9745,10000,"closed"],[-10000,-9744,"half-open"],[9744,10000,"half-open"],[10000,10000,"closed"],[-10000,-10000,"closed"]])semantic({kind:"sum_range",start,end,endpoints});
  let seed=20261207;function rand(){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed}
  for(let i=0;i<128;i++){const pairs=Array.from({length:1+rand()%32},()=>[rand()%20001-10000,rand()%20001-10000]);semantic({kind:"sum_products",pairs})}
  for(const p of [[10000,10000],[-10000,10000],[-10000,-10000],[0,10000]])semantic({kind:"sum_products",pairs:Array.from({length:32},()=>p.slice())});
  const a=intent({kind:"sum_range",start:1,end:10,endpoints:"closed"}),c=compile(a,a,"policy-1");
  eq(modelExecute(c),55);counts.semantic++;
  const changed=task=>({...a,task});
  rejects(()=>compile(changed({...a.task,endpoints:"half-open"}),a,"policy-1"),"SEMANTIC_MISMATCH");
  rejects(()=>compile(changed({...a.task,end:9}),a,"policy-1"),"SEMANTIC_MISMATCH");
  rejects(()=>compile({...a,revision:2},a,"policy-1"),"SEMANTIC_MISMATCH");
  rejects(()=>compile({...a,intent_id:"other"},a,"policy-1"),"SEMANTIC_MISMATCH");
  rejects(()=>compile({...a,version:"v2"},a,"policy-1"),"ENVELOPE");
  rejects(()=>compile({...a,revision:0},a,"policy-1"),"ENVELOPE");
  rejects(()=>compile({...a,extra:true},a,"policy-1"),"ENVELOPE");
  rejects(()=>compile(a,a,"anything"),"POLICY");
  for(const [t,code] of [
    [{...a.task,endpoints:"unknown"},"ENDPOINTS"],
    [{...a.task,end:300},"RANGE_SIZE"],
    [{...a.task,start:20},"RANGE_SIZE"],
    [{...a.task,start:10,endpoints:"half-open"},"RANGE_SIZE"],
    [{...a.task,start:0.5},"INTEGER_DOMAIN"],
    [{...a.task,end:10001},"INTEGER_DOMAIN"],
    [{...a.task,start:"1"},"INTEGER_DOMAIN"],
    [{...a.task,extra:1},"TASK_SHAPE"],
    [{kind:"shell",command:"anything"},"UNKNOWN_OPERATOR"],
    [{kind:"sum_products",pairs:[]},"TASK_SHAPE"],
    [{kind:"sum_products",pairs:Array(2)},"TASK_SHAPE"],
    [{kind:"sum_products",pairs:[[1,]]},"PAIR_SHAPE"],
    [{kind:"sum_products",pairs:[[1,2,3]]},"PAIR_SHAPE"],
    [{kind:"sum_products",pairs:[[1,null]]},"INTEGER_DOMAIN"],
    [{kind:"sum_products",pairs:Array.from({length:33},()=>[1,2])},"TASK_SHAPE"]
  ])rejects(()=>normalize(t),code);
  function decision(receipts,now,want,contract=c){eq(admit(contract,receipts,now),want);counts.evidence++}
  decision(fixtureReceipts(c),10,true);decision(fixtureReceipts(c).reverse(),19,true);
  decision(fixtureReceipts(c),9,false);decision(fixtureReceipts(c),20,false);
  decision(fixtureReceipts(c),NaN,false);decision(fixtureReceipts(c),10.5,false);
  for(let i=0;i<6;i++){
    for(const patch of [{status:"F"},{status:"U"},{issuer:"model"},{subject:"wrong"},{expires_at:10},{issued_at:11},{issued_at:"10"},{gate:"toString"},{extra:1}]){
      const rr=fixtureReceipts(c);rr[i]={...rr[i],...patch};decision(rr,10,false);
    }
    const rr=fixtureReceipts(c);rr[i]=rr[(i+1)%6];decision(rr,10,false);
  }
  decision(fixtureReceipts(c).slice(1),10,false);decision(Array(6),10,false);
  decision(fixtureReceipts(c),10,false,compile(a,a,"policy-2"));
  const b=intent({kind:"sum_range",start:1,end:9,endpoints:"closed"});
  decision(fixtureReceipts(c),10,false,compile(b,b,"policy-1"));
  const revised={...a,revision:2};
  decision(fixtureReceipts(c),10,false,compile(revised,revised,"policy-1"));
  return counts;
}

console.log(verifyTests());
```

## 7. 本輪測試結果

| 測試類型 | 通過案例 |
| --- | ---: |
| 精確數值降低與獨立 BigInt oracle | 428 |
| 不合法意圖與型別拒絕 | 23 |
| 六維證據及時效／版本繫結 | 71 |
| 合計 | 522 |

語義測試含 -8 至 8 的所有非空閉／半開整數區間、最大長度與邊界整數、128 組固定種子 sum_products、32 組極值乘積聚合及 1 至 10 意圖基準；最後一類基準與其他測試可能重複。證據測試含六個門檻逐一污染、重複／缺失門檻、有效期邊界、不同 policy、intent revision、不同 task 以及輸入格式異常。上述計數為分組案例，不能解釋為自然語言理解準確率或獨立實機成功率。

可驗證性仍有兩個不同層級：確定性的型別／編譯／證據判準已在受限模型測試；從真實自然語言生成正確意圖、證據認證與生產資源准入尚未測試。獨立 oracle 對本子域有效，但對一般數值求解或不可枚舉搜尋不能直接套用。

## 8. 研究邊界與下一輪

本輪自主選擇局部 exact integer 子域作為第一個保真橋，刻意拒絕未確認的擴展，不修改既有 EveComputeField runtime。Go 後端實際 ParseJSON/ExecuteRun、端到端跨語言編譯、模型翻譯評估、資源實測、密碼學證據、租約及撤銷仍待驗收。

AIDCC-03 將以上述契約與六維證據作為入口，研究可重播的 R/C/D/H/A 動態路由：硬門檻優先、成本及延遲估計在合格候選間比較、未知不偽裝成零、不把模型退出等同分散式必然更快。

## 9. 來源

1. AIDCC-01 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/564ae080a1fbb499a137e03d6baef392754c4246/research/AIDCC/AIDCC-01.md
2. EveComputeField spec.go、runtime.go、examples/local.json（本輪讀取 blob 見第 3 節）：https://github.com/EveMissLab/EveComputeField
3. AIDCC-00：https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md

**真正的意圖編譯，不是把人類的話變成任何能執行的程式，而是把人類的意圖變成不能被錯誤執行而冒充成功的契約。**
