# AIDCC-03｜動態推理—計算路由器：受約束的模式選擇與可重播決策

- English: Dynamic Reasoning–Computing Router (DRCR)
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：候選路由規格、條件式命題及有限參考模型；未整合 runtime
- Canonical source: research/AIDCC/AIDCC-03.md
- 父篇：AIDCC-02 v0.1，commit b88eccb26aa27aee7811dae6c53a91eb5b0aefac，blob 6d1ca6be019004b61faaf04bb08ec15dbbc91a35

## 摘要

AIDCC-00 至 02 建立 AI 媒介命題、模型退出門檻及型別化意圖契約。本篇建立動態推理—計算路由器：在相同目標、證據要求、策略版本與授權的候選計畫之間，先以硬限制排除不合格方案，再以保守成本、延遲及風險估計決定 R、C、D、H 或 A。特別分離求解與規劃的交付物，避免未解決的意圖被誤報為已計算。本輪使用有限合成資料及純 JavaScript 實際測試，不調用 LLM、Go runtime、HPC 或雲端付費資源。

## 1. 問題依賴的計算模式

路由器不是選擇最強模型，而是選擇在指定契約下最適合的執行方式。

| 模式 | 計畫內容 | 本輪有限模型的資源形狀 |
| --- | --- | --- |
| R | 模型推理或受限規劃 | 至少一次模型呼叫；無外部分配的計算節點 |
| C | 契約式本地計算 | 零模型呼叫；一個計算節點 |
| D | 契約式分散計算 | 零模型呼叫；至少兩個計算節點 |
| H | 模型與外部計算耦合 | 至少一次模型呼叫及一個計算節點 |
| A | 無可准入的方案或輸入非法 | 不執行 |

calls 為此次計畫准入之後的保守模型呼叫上限，不包含已發生的歷史呼叫。nodes 為外部計算執行節點的計畫上限，與模型供應商內部的 GPU 數量無關。此表的 C/D 依首版物理執行配置分類；多進程同機與真正跨主機運算應在未來拓撲規格中分列。計數欄位本身不證明節點真的存在或彼此不同；生產端須由已認證資源清單驗證。

## 2. 先分清求解和規劃

求解（solve）的交付物是原始意圖定義的結果，規劃（plan）的交付物是有限的候選契約、反例或策略描述。兩者不是可直接比價的同一產品。

若某問題的演算法 E 未閉合，原求解契約不可准入。系統可在另有授權的前提下建立「提出候選演算法」的規劃契約。後者可具有自己的完整 S/E/V/P/B/T 證據，例如要求產出指定格式的待審查候選，而非要求證明該候選已解決原問題。規劃成功只產生候選，不自動繼承原始求解的執行權。

首版規劃階段僅允許 R，模型輸出須回到 AIDCC-02 的可信轉譯與證據准入。正式狀態由外部控制器持有：solve 的 A 不會自動啟動 plan；必須另有新 scope、剩餘預算及相應授權。H 的子計畫也須分段准入，不能因總體 H 合格而執行未授權中間步驟。

## 3. 硬門檻與候選計畫資料

上下文包含 subject、stage、policy、now、budget、weights。subject 是本輪合成的交付物識別，不是密碼學摘要；實際接入時必須繫結 AIDCC-02 正規化契約、輸入、輸出規格及驗證政策，連同執行實例、資源租約、策略版本及證據有效期。

候選包含 id、subject、stage、policy、mode、六維 gates、有效時間區間，以及 cost、time、risk、calls、nodes。gate 值 P/F/U 來自可信證據評估器，而非模型自述。參考模型只消費模擬已驗證的門檻快照；本輪不驗證簽章、資源身分或租約。

全部預測量採非負整數且需已知：

| 欄位 | 本輪單位 |
| --- | --- |
| cost | 微貨幣單位（同一指定幣別的百萬分之一，合成數據） |
| time | 毫秒，端到端保守估計 |
| risk | 百萬分率 ppm，指定交付失敗風險估計 |
| calls | 模型呼叫上限 |
| nodes | 外部計算節點上限 |

這些量是同一預測範圍的上界候選，不是假裝已校準的信賴區間；風險的數字若無可靠估計，應為 UNKNOWN 並拒絕。零只有在具有合法零上界的模型中才可使用。時間與費用估計不能代替真正的配額控制，重規劃時須扣除已消耗的預算，避免重複核發。

令 $b$ 為各資源與風險上限，$q$ 為當前交付物，$s$ 為可信狀態。可行集合定義為：

$$
\mathcal F(q,s,b)=\{a\in\mathcal A:
G(a,q,s)=P,\quad U(a)\leq b\}.
$$

$G$ 包括六門檻、scope、有效期、版本與模式形狀；$U$ 是逐項比較的上界向量。任何未知或失敗不進入 $\mathcal F$。非法候選欄位拒絕個別候選；非法上下文、重複候選 id、無效 id、稀疏清單或候選數超限拒絕整批，以免重播紀錄歧義。時間採半開有效期，現在時間等於到期時間即失效。

## 4. 固定尺度的保守比較

在合格候選間，取正規化尺度 $C_0=10000$ 微貨幣單位、$T_0=1000$ 毫秒；風險以 $r/10^6$ 表示。權重 $w_c,w_t,w_r$ 為 0 至 100 的整數且不可全零，本輪尺度只是自主選定的可重播研究預設，不是已經估計的市場交換率。

$$
J(a)=w_c\frac{c_a}{10000}
+w_t\frac{t_a}{1000}
+w_r\frac{r_a}{10^6}.
$$

使用共同尺度乘以 $10^6$，避免浮點排序與跨平台平手漂移：

$$
L(a)=100w_c c_a+1000w_t t_a+w_r r_a.
$$

參考模型以 BigInt 比較 L，平手採候選 ASCII id 升序。所有比較只在相同 scope、策略、時間快照及交付條件下成立；輸入、權重、版本與拒絕理由須記錄。模型不得自行調低權重以越過任何硬上限。若無可行候選，輸出 A，並保留各候選拒絕原因。

**命題 03-A（有限候選最小性）**：在固定有效上下文、有限唯一 id 候選集與指定評分規則下，若可行集合非空，路由器回傳其中 L 最小者；若同分，回傳 id 最小者。候選輸入次序不影響選擇。

證明：迭代保持目前所有已檢查合格候選的二元排序最小值；加入任一合格候選時僅在二元序更小時替換。由有限歸納得結論。拒絕記錄另按 id 排序，可重播輸出不依候選次序。此命題不是全域真實成本最優或估計準確性證明。

**命題 03-B（預算收緊單調性）**：固定其餘資料、門檻及評分，令 $b'\leq b$，則 $\mathcal F(q,s,b')\subseteq\mathcal F(q,s,b)$。若兩集合非空，收緊後最小 L 不小於收緊前。若原先選定者仍合格，依相同平手規則仍選該候選。證明由逐項上限及集合包含直接得到。此處不涵蓋收緊預算後重新估計風險、生成新候選或更改權重的情況。

## 5. 分散式交叉點與非全域最優

考慮同一公開合成工作量 n 的局部延遲模型：

$$
T_C(n)=10n,\qquad T_D(n)=90+2n.
$$

數值為示意毫秒，不是實測。若成本與風險一致、其他條件通過且時間權重為正，D 較快的條件為 $n>90/8$，故整數 n 至少為 12。n=10 時 C 為 100、D 為 110；n=100 時 C 為 1000、D 為 290。增加分散式節點不一定有利；傳輸、排程、同步、驗證和失敗重試可能抵銷平行化收益。此線性模型沒有宣稱真實網路的伸縮性，後續須量測分片、資料位置及通訊拓撲。

## 6. 動態切換與控制面

    Intent scope -> candidate planner
      -> evidence/admission snapshot -> constrained router
      -> R / C / D / H / A
      -> independent verification and resource receipts
      -> complete OR known retry OR bounded replan OR stop

每次路由僅為某次快照的決策，不能直接成為有效執行租約。正式 dispatch 前須原子檢查最新政策、資源、證據及可用預算，保留配額；若過期、資源衝突或被撤銷，拒絕舊選擇並重新路由。必須區分模型退出後正常監控（不需模型）與新假說/契約需要重新激發。切換成本、取消成本、尚未完成的純分片與已驗證成果均計入新計畫；不得反覆切換以耗盡預算。AIDCC-01 的最大重試與介入額度仍適用。生產控制器需另行實作原子保留、逾時、重試、撤銷與執行收據，本輪不模擬其真實併發。

## 7. 可重播有限模型

下方 JavaScript 函數及測試為本輪實際執行內容；可複製程式區塊到 aidcc03.mjs 並以 Node.js 執行。執行環境為 JavaScript 隔離環境，無網路、模型或硬體資源調用。輸入限定為已嚴格解碼且不可變的普通 JSON 資料，無 getter、Proxy、重複鍵或原型操控；本輪未實作 byte-level parser 或可信快照。測試 fixture 不是外部認證，不能用來准入真實工作。

```javascript
const gates=["S","E","V","P","B","T"];
const modes=["R","C","D","H"];

function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function record(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,max){return Array.isArray(a)&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z0-9][a-z0-9-]{0,63}$/.test(x)}

function validContext(c){
  return record(c,["subject","stage","now","budget","weights","policy"])&&id(c.subject)&&id(c.policy)&&["solve","plan"].includes(c.stage)&&nat(c.now)&&
    record(c.budget,["cost","time","risk","calls","nodes"])&&Object.keys(c.budget).every(k=>nat(c.budget[k],k==="risk"?1000000:k==="calls"?1000:k==="nodes"?1024:1000000000))&&
    record(c.weights,["cost","time","risk"])&&Object.values(c.weights).every(x=>nat(x,100))&&Object.values(c.weights).some(x=>x>0)
}

function shapeCandidate(a){
  return record(a,["id","subject","stage","policy","mode","gates","valid_from","valid_until","cost","time","risk","calls","nodes"])&&id(a.id)&&id(a.subject)&&id(a.policy)&&["solve","plan"].includes(a.stage)&&modes.includes(a.mode)&&
    record(a.gates,gates)&&gates.every(k=>["P","F","U"].includes(a.gates[k]))&&nat(a.valid_from)&&nat(a.valid_until)&&a.valid_from<a.valid_until&&
    nat(a.cost)&&nat(a.time)&&nat(a.risk,1000000)&&nat(a.calls,1000)&&nat(a.nodes,1024)
}

function reason(a,c){
  if(!shapeCandidate(a))return "INVALID_OR_UNKNOWN";
  if(a.subject!==c.subject||a.stage!==c.stage||a.policy!==c.policy)return "SCOPE";
  if(c.now<a.valid_from||c.now>=a.valid_until)return "STALE";
  if(gates.some(k=>a.gates[k]!=="P"))return "GATE";
  if(c.stage==="plan"&&(a.mode!=="R"||a.nodes!==0))return "PLAN_ONLY";
  if((a.mode==="R"&&(a.calls<1||a.nodes!==0))||
     (a.mode==="C"&&(a.calls!==0||a.nodes!==1))||
     (a.mode==="D"&&(a.calls!==0||a.nodes<2))||
     (a.mode==="H"&&(a.calls<1||a.nodes<1)))return "MODE_SHAPE";
  if(["cost","time","risk","calls","nodes"].some(k=>a[k]>c.budget[k]))return "BUDGET";
  return null
}

function score(a,w){
  return 100n*BigInt(w.cost)*BigInt(a.cost)+1000n*BigInt(w.time)*BigInt(a.time)+BigInt(w.risk)*BigInt(a.risk)
}

function route(c,items){
  if(!validContext(c)||!dense(items,128)||items.some(a=>!a||!id(a.id))||new Set(items.map(a=>a.id)).size!==items.length)
    return {mode:"A",selected:null,score:null,reason:"INVALID_BATCH",rejected:[]};
  let best=null,bestScore=null;const rejected=[];
  for(const a of items){
    const why=reason(a,c);
    if(why!==null){rejected.push({id:a.id,reason:why});continue}
    const s=score(a,c.weights);
    if(best===null||s<bestScore||(s===bestScore&&a.id<best.id)){best=a;bestScore=s}
  }
  rejected.sort((a,b)=>a.id<b.id?-1:a.id>b.id?1:0);
  return best===null?{mode:"A",selected:null,score:null,reason:"NO_FEASIBLE_CANDIDATE",rejected}:
    {mode:best.mode,selected:best.id,score:String(bestScore),reason:null,rejected}
}

function fixtureContext(stage="solve"){
  return {subject:"intent-demo-rev1",stage,now:10,budget:{cost:100000,time:10000,risk:100000,calls:5,nodes:8},weights:{cost:1,time:1,risk:1},policy:"policy-1"}
}

function fixture(mode="C",name=mode.toLowerCase()){
  return {id:name,subject:"intent-demo-rev1",stage:"solve",policy:"policy-1",mode,gates:Object.fromEntries(gates.map(k=>[k,"P"])),valid_from:1,valid_until:20,cost:100,time:100,risk:10,calls:["R","H"].includes(mode)?1:0,nodes:mode==="R"?0:mode==="D"?2:1}
}

function runTests(){
  const counts={gate:0,decision:0,malformed:0,ordering:0,budget:0};
  const c=fixtureContext();
  function test(group,ctx,items,mode,selected=null,why=null){
    const r=route(ctx,items);eq(r.mode,mode);eq(r.selected,selected);if(why!==null)eq(r.reason,why);counts[group]++
  }
  for(const m of modes)for(let n=0;n<729;n++){
    let z=n;const a=fixture(m),truth=[];
    for(const k of gates){const v=["P","F","U"][z%3];z=Math.floor(z/3);a.gates[k]=v;truth.push(v)}
    const allowed=truth.filter(v=>v==="P").length===6;
    test("gate",c,[a],allowed?m:"A",allowed?a.id:null);
  }
  const R=fixture("R"),C=fixture("C"),D=fixture("D"),H=fixture("H");
  test("decision",c,[R,C,D,H],"C","c");
  for(const a of [R,C,D,H])test("decision",c,[{...a,time:1},...([R,C,D,H].filter(b=>b.id!==a.id))],a.mode,a.id);
  test("decision",c,[{...D,cost:0,time:0,gates:{...D.gates,P:"F"}},C],"C","c");
  test("decision",c,[{...D,cost:0,time:0,risk:null},C],"C","c");
  test("decision",c,[{...D,cost:0,time:0,valid_until:10},C],"C","c");
  test("decision",c,[{...D,cost:0,time:0,policy:"policy-2"},C],"C","c");
  test("decision",c,[{...D,cost:0,time:0,subject:"other"},C],"C","c");
  test("decision",c,[],"A",null,"NO_FEASIBLE_CANDIDATE");
  const pc=fixtureContext("plan"),pr={...R,stage:"plan"};
  test("decision",pc,[pr],"R","r");
  test("decision",pc,[R],"A");
  test("decision",pc,[{...C,stage:"plan"}],"A");
  test("decision",c,[pr],"A");
  test("decision",c,[{...C,nodes:2}],"A");
  test("decision",c,[{...D,nodes:1}],"A");
  test("decision",c,[{...C,calls:1}],"A");
  test("decision",c,[{...H,calls:0}],"A");
  test("decision",c,[{...R,nodes:1}],"A");
  test("decision",c,[{...R,calls:0}],"A");
  test("decision",c,[{...H,nodes:0}],"A");
  test("decision",{...c,now:1},[C],"C","c");
  test("decision",{...c,now:20},[C],"A");
  for(const patch of [{risk:null},{cost:NaN},{time:-1},{cost:1.5},{risk:1000001},{calls:"0"},{gates:{...C.gates,S:true}},{gates:{S:"P"}},{extra:1},{valid_from:20},{mode:"A"},{nodes:1025}])
    test("malformed",c,[{...C,...patch}],"A");
  for(const ctx of [null,{...c,now:NaN},{...c,stage:"anything"},{...c,budget:{...c.budget,time:-1}},{...c,weights:{cost:0,time:0,risk:0}},{...c,weights:{cost:101,time:1,risk:1}}])
    test("malformed",ctx,[C],"A",null,"INVALID_BATCH");
  for(const items of [null,Array(1),[C,C],[{...C,id:"bad ID"}],Array.from({length:129},(_,i)=>fixture("C","id-"+i))])
    test("malformed",c,items,"A",null,"INVALID_BATCH");
  function perm(a){if(a.length===0)return [[]];return a.flatMap((v,i)=>perm(a.filter((_,j)=>i!==j)).map(p=>[v,...p]))}
  const ordered=[R,C,{...D,gates:{...D.gates,S:"U"}},H];
  const expected=JSON.stringify(route(c,ordered));
  for(const p of perm(ordered)){eq(JSON.stringify(route(c,p)),expected);counts.ordering++}
  let seed=20261207;function rand(){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed}
  for(let i=0;i<256;i++){
    const a=modes.map(m=>({...fixture(m),cost:rand()%1000,time:rand()%1000,risk:rand()%1000}));
    // Independent numerical oracle: bounded scores in this fixture fit exactly in JS Number.
    const w={cost:rand()%10+1,time:rand()%10+1,risk:rand()%10+1};
    const ctx={...c,weights:w};
    const val=x=>100*w.cost*x.cost+1000*w.time*x.time+w.risk*x.risk;
    const expect=a.slice().sort((x,y)=>val(x)-val(y)||(x.id<y.id?-1:x.id>y.id?1:0))[0];
    const res=route(ctx,a);eq(res.selected,expect.id);eq(res.score,String(val(expect)));counts.ordering++;
    const k=["cost","time","risk","calls","nodes"][i%5];
    const tightened={...ctx,budget:{...ctx.budget,[k]:Math.floor(ctx.budget[k]/(2+i%8))}};
    const after=route(tightened,a);
    const eligible=a.filter(x=>Object.keys(tightened.budget).every(key=>x[key]<=tightened.budget[key]));
    const e=eligible.sort((x,y)=>val(x)-val(y)||(x.id<y.id?-1:x.id>y.id?1:0))[0];
    eq(after.selected,e?e.id:null);if(after.score!==null)eq(BigInt(after.score)>=BigInt(res.score),true);counts.budget++;
  }
  for(const k of ["cost","time","risk","calls","nodes"]){
    const a=fixture("H");
    test("budget",{...c,budget:{...c.budget,[k]:a[k]}},[a],"H","h");
    test("budget",{...c,budget:{...c.budget,[k]:a[k]-1}},[a],"A");
  }
  // Synthetic cross-over: D has fixed setup overhead but lower slope.
  for(const n of [1,10,100,1000]){
    const local={...C,cost:0,risk:0,time:10*n};
    const dist={...D,cost:0,risk:0,time:90+2*n};
    const win=n<=10?local:dist;
    test("decision",c,[dist,local],win.mode,win.id);
  }
  // Above any zero budget, zero is a known bound, null is unknown.
  const zero={...C,cost:0,time:0,risk:0};
  test("decision",{...c,budget:{...c.budget,cost:0,time:0,risk:0}},[zero],"C","c");
  return counts
}

console.log(runTests());
```

## 8. 測試報告

| 類型 | 通過案例 |
| --- | ---: |
| 四模式六維三值窮舉 | 2916 |
| 模式切換、拒絕及交叉點 | 29 |
| 非法候選與批次輸入 | 23 |
| 順序不變及獨立評分 oracle | 280 |
| 預算邊界及收緊單調性 | 266 |
| 合計 | 3514 |

四模式各窮舉 729 種門檻，共 2916 種；在所有其他條件固定合格時，每模式僅全 P 可准入，共 4 組准入、2912 組拒絕。其餘測試包括四模式可獨立勝出、便宜但未授權的候選被淘汰、未知值不當零、scope 與有效期不符、規劃／求解隔離、24 種候選順序及 256 組固定種子比較。獨立評分 oracle 使用此測試域中不會溢位的 Number 算術與排序，對照 BigInt 逐步最小化；不是獨立真實成本來源。256 組預算收緊及十組邊界測試也有與其他案例重疊，合計僅為分組測試數，不能解釋為模型路由準確率。

## 9. 邊界與下一輪

本輪自主採取「硬門檻優先、保守上界、固定尺度與確定性平手」策略，不以 AI 自由裁決替代可重播路由。候選產生、預測校準、風險估計、真正租約與證據認證、控制面並行及實機成本皆未驗證；原有 EveComputeField runtime 不修改。尚未證明 R/C/D/H 在一般自然語言問題上的最優選擇或分散式加速。實際 R/H 模型呼叫與 C/D 後端尚未接入。

下一輪 AIDCC-04 將研究計算任務分解與聚合，建立分片覆蓋、不交、合併律、邊界條件、重試去重及獨立 oracle，讓 D 不只是一個候選路由標籤，而有明確的計算正確性契約。

## 10. 來源

1. AIDCC-00：https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md
2. AIDCC-01 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/564ae080a1fbb499a137e03d6baef392754c4246/research/AIDCC/AIDCC-01.md
3. AIDCC-02：https://github.com/EveMissLab/EveComputeField/blob/b88eccb26aa27aee7811dae6c53a91eb5b0aefac/research/AIDCC/AIDCC-02.md

**智能路由的目的不是永遠動用最大的算力，而是在不犧牲意圖、證據與授權的前提下，選擇值得被動用的算力。**
