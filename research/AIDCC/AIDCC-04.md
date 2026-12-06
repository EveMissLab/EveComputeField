# AIDCC-04｜計算任務分解與聚合：分片覆蓋、精確合併與有限重試

- English: Computational Decomposition, Verified Aggregation and Retry Deduplication
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限純運算子域的形式化、參考分解器與聚合驗證；未整合 runtime
- Canonical source: research/AIDCC/AIDCC-04.md
- 父篇：AIDCC-03 v0.1，commit f116dd17d21f30fdeb70a753eb99a0be08b54367，blob 7d778040e183664e93edacc8f9f626e15cae06d8

## 摘要

AIDCC-03 建立 R/C/D/H/A 路由。本篇使 D 具有可驗證的任務分解與結果聚合語義：分割必須完整、不交；每個邏輯分片只能貢獻一次結果；重新執行與結果到達次序不得改變已驗證答案。以有限整數區間之模同餘命中數與總和為首個工作負載，使用序列掃描模擬工作者、獨立 BigInt 等差級數公式驗證分片，測試重試、錯誤結果、缺片及非法配置。所有資料為合成、純運算，未調用真實分散式硬體或模型。本篇不承諾一般問題都有高效的獨立 oracle。

## 1. 計算單元、分片與執行實例

區分原始意圖、已確認契約、邏輯分片、執行嘗試及物理節點。邏輯分片回答「應計算哪一部分」；執行嘗試回答「哪一次被派送」；物理節點回答「由哪項已授權資源執行」。同一分片可因失聯、冗餘驗證而有多次嘗試，但不能因此擴大邏輯覆蓋量。模型可提出分解策略，分解器須獨立驗證計畫。AIDCC-03 的 D 只有在計算契約、拓撲、資源與驗證均適用時才可取得准入。

本輪只研究可獨立分解的有限純運算。具時間依賴、全域同步、重疊 halo、共享可變狀態或非結合性數值合併的問題，須另行指定依賴與邊界傳遞；不得直接套用本篇不交分片結果。

## 2. 分割覆蓋契約

令 $X=[0,n)\cap\mathbb Z$，依順序分割成 $k$ 個半開區間 $I_j=[b_j,b_{j+1})\cap\mathbb Z$。對非空輸入：

$$
0=b_0<b_1<\cdots<b_k=n.
$$

由此可得 $X=\bigcup_{j=0}^{k-1}I_j$ 且各 $I_j$ 兩兩不交。空域僅允許 $n=k=0$，合併結果使用單位元；這是本篇新工作負載的明確定義，不更改 AIDCC-02 拒絕空區間的原契約。分片 id 為固定索引，必須唯一、連續、與區間邊界一同保存。

平衡分割候選：

$$
b_j=\left\lfloor\frac{jn}{k}\right\rfloor,\quad 0\leq j\leq k.
$$

當 $1\leq k\leq n$ 時，相鄰邊界差至少一，最多為 $\lceil n/k\rceil$，因此形成合法分割。此策略只平衡元素數，不保證運算時間或節點能力相同；不均勻分割亦可在滿足覆蓋契約時准入。

**命題 04-A（分割充分性）**：在整數半開區間模型中，首端為 0、末端為 n、相鄰端點完全接合及每片非空，即充分保證全域覆蓋與不交。證明：依區間順序歸納，相鄰區間聯集為從首端至當前末端的半開區間，且彼此不重疊。空域使用空分片集合。證畢。

## 3. 何種計算可分解

若存在交換么半群 $(M,\oplus,e)$ 與元素映射 $f:X\to M$，則對上述分割：

$$
\bigoplus_{x\in X}f(x)=
\bigoplus_{j=0}^{k-1}\left(\bigoplus_{x\in I_j}f(x)\right).
$$

結合律允許改變括號，交換律允許改變次序，單位元定義空域。這是有限折疊分解的充分條件而非所有平行問題的必要條件；非交換但結合的操作可依固定順序合併，浮點加法一般不能直接宣稱具有數學加法的結合律。平均值的例子：不能直接平均各分片平均值，應先合併 sum/count 再除以全域 count（且定義零計數行為）。去重也不等於合併運算本身具冪等性：整數加法不具冪等性，因此必須在加法之前按邏輯分片去重。

## 4. 首個可驗證工作負載

取 $0\leq n\leq10^6$，$1\leq m\leq10^4$，$0\leq r<m$。對每個 $x$，判定 $x\bmod m=r$。返回兩個整數：

$$
C=\sum_{x=0}^{n-1}[x\bmod m=r],\qquad
S=\sum_{x=0}^{n-1}x[x\bmod m=r].
$$

其中方括號是指示函數。每片回傳 $(C_j,S_j)$，全域逐分量相加。輸出契約僅承諾命中數及命中值總和，不承諾完整見證清單、成員資格證明或所有節點確實完成過掃描。

本地掃描逐個判定；獨立 verifier 對區間 [lo,hi) 求首個命中值：

$$
a=lo+((r-(lo\bmod m)+m)\bmod m).
$$

若 $a\geq hi$，回傳 (0,0)；否則令 $c=1+\lfloor(hi-1-a)/m\rfloor$，$\ell=a+(c-1)m$。區間答案為：

$$
(C_j,S_j)=\left(c,\frac{c(a+\ell)}{2}\right).
$$

公式由等差級數直接推導；verifier 使用 BigInt，掃描及聚合使用 Number。非負值保證任一部分和不超過 $n(n-1)/2\leq499999500000<2^{53}$，因此該子域的整數和可由 binary64 精確表示。這並不保證其他運算或浮點分片可以如此合併。

對此特例，直接使用封閉公式比暴力分散掃描更合理。選它是因為可以建立獨立的全域 oracle，而非展示效能收益。一般不可快速重算的任務需要另行設計證書、抽樣證據或其他驗證器；不能以抽樣冒充全域無漏解證明。

## 5. 分片、嘗試與證據繫結

計畫包含 version、intent、revision、execution、n、m、r、shards。subject 使用固定欄位序列的 JSON 字串，將任務條件與全部分片邊界繫結；是本有限模型的比較鍵，不是密碼學 digest。正式系統須額外繫結算子及後端版本、輸入摘要、驗證政策、租約和資源身分，並從 AIDCC-01/02/03 的可信控制面取得准入。

合成 dispatch grant 含 subject、shard、attempt、worker；同一 (shard,attempt) 只能對應一個 worker。最多 128 片、每片嘗試編號 1–8、最多 1024 筆 grant 及 1024 筆回覆。這些是有限資料模型上限，不是真實配額、租約或重試調度器。

receipt 再包含 count、sum。settle 在固定計畫、grant 快照、封閉回覆集合上工作：

1. 驗證計畫與 grant 清單；非法批次直接拒絕。
2. 忽略無法對應當前 subject 或已核發嘗試的回覆，計入 ignored。
3. 對符合 grant 的回覆獨立檢查局部 oracle；任何相符身分卻錯誤的數值令此批次 REJECTED，不得被後續正確副本覆蓋。
4. 同一邏輯分片只接受一次正確結果，額外正確副本計入 duplicates。
5. 有缺片且無錯誤結果，回傳 UNKNOWN；不得把部分和當全域答案。
6. 所有分片通過後才合併，並與全域公式比對；一致才回傳 VERIFIED。

grant/receipt 均為合成普通資料，假定通過外部來源認證。本模型不檢查密碼學簽章、真實 Worker、租約撤銷或惡意偽造；匹配字串不等於認證。對實際部署，應將未認證流量隔離於本層之外，避免任意第三方製造拒絕服務。錯誤結果使本批次失敗是自主採用的保守策略，後續可信重算須建立新 execution、重新准入並保留舊失敗證據。未核發的舊回覆不可推進新批次。

**命題 04-B（邏輯聚合去重）**：在合法分割、固定合成 grant、每個被採用分片結果經可靠 oracle 驗證及封閉批次無已繫結的錯誤回覆條件下，若所有分片至少有一份正確回覆，聚合結果等於全域規格，與正確副本數和到達順序無關。

證明：去重映射為每個分片選出唯一數值對，oracle 使同一分片的正確回覆在數值上相同；完整覆蓋保證每個元素僅屬一片。由交換么半群折疊律得到全域答案。證畢。

本命題不保證物理 exactly-once、網路傳遞、工作者誠實或終止；只約束封閉批次的邏輯結果。真實系統需有持久性去重與原子 finalization，批次封存後遲到的回覆不得覆寫原結果；另行保留異常證據並按規則重新審查。不可將尚未封閉的串流視為已封存批次。

## 6. 分解、路由與計算場的責任

    Approved intent -> partition plan -> exact coverage validation
      -> authorized attempt grants -> independent pure workers
      -> scope checks + local oracle -> deduplicate by logical shard
      -> global aggregation + final oracle -> VERIFIED / UNKNOWN / REJECTED

分解不等於放置。首先構成邏輯分片，再依 AIDCC-03 選擇 C 或 D，後續 AIDCC-05 為每片選擇有權節點與資源租約。若發生已知失聯，可用預算內的替代嘗試，不必重新激發模型；只有契約、演算法或新異常無法由固定控制策略解決時才返回 H/R。現有 EveComputeField 的 sum/mul DAG 可承擔部分聚合概念，但沒有因本文件而取得模同餘搜尋運算子、跨主機調度、receipt 協議或真實分散式驗證。本輪不新增該 runtime 的運算子或修改既有來源。

## 7. 可重播有限參考模型

以下為本輪在 JavaScript 隔離環境實際執行之函數及測試。可存成 aidcc04.mjs 後以 Node.js 重播。輸入限定為已嚴格解碼、不可變的普通 JSON 資料；不處理 getter、Proxy、重複鍵、任意程式或 byte-level parser。fixture 產生模擬工作者及 grant，不發放真實權限、不啟動程序、不連網。全域及局部 oracle 使用同一個封閉公式，因此不是兩個獨立 oracle；其獨立性來自相對於逐元素掃描的不同演算法。

```javascript
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function record(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,max){return Array.isArray(a)&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z0-9][a-z0-9-]{0,63}$/.test(x)}

function validPlan(p){
  if(!record(p,["version","intent","revision","execution","n","m","r","shards"])||p.version!=="aidcc/partition/v0.1"||!id(p.intent)||!id(p.execution)||!nat(p.revision,1000000000)||p.revision===0||!nat(p.n,1000000)||!nat(p.m,10000)||p.m===0||!nat(p.r,p.m-1)||!dense(p.shards,128))return false;
  let end=0;
  for(let i=0;i<p.shards.length;i++){
    const s=p.shards[i];
    if(!record(s,["index","lo","hi"])||s.index!==i||s.lo!==end||!nat(s.hi,p.n)||s.hi<=s.lo)return false;
    end=s.hi;
  }
  return end===p.n;
}

function balanced(n,m,r,k,execution="exec-1"){
  if(!nat(n,1000000)||!nat(m,10000)||m===0||!nat(r,m-1)||!nat(k,128)||(n===0?k!==0:k===0||k>n)||!id(execution))throw Error("INVALID_PLAN");
  const shards=Array.from({length:k},(_,i)=>({index:i,lo:Math.floor(i*n/k),hi:Math.floor((i+1)*n/k)}));
  const p={version:"aidcc/partition/v0.1",intent:"synthetic-mod",revision:1,execution,n,m,r,shards};
  if(!validPlan(p))throw Error("INVALID_PLAN");
  return p;
}

function subject(p){
  return JSON.stringify([p.version,p.intent,p.revision,p.execution,p.n,p.m,p.r,p.shards.map(s=>[s.index,s.lo,s.hi])]);
}

function scan(lo,hi,m,r){
  let count=0,sum=0;
  for(let x=lo;x<hi;x++)if(x%m===r){count++;sum+=x}
  return {count,sum};
}

function oracle(lo,hi,m,r){
  const a=BigInt(lo),b=BigInt(hi),d=BigInt(m),v=BigInt(r);
  const first=a+(v-a%d+d)%d;
  if(first>=b)return {count:0,sum:0};
  const count=1n+(b-1n-first)/d;
  const last=first+(count-1n)*d;
  return {count:Number(count),sum:Number(count*(first+last)/2n)};
}

function validGrants(p,grants){
  if(!dense(grants,1024))return false;
  const key=subject(p),seen=new Set();
  for(const g of grants){
    if(!record(g,["subject","shard","attempt","worker"])||g.subject!==key||!nat(g.shard,p.shards.length-1)||!nat(g.attempt,8)||g.attempt===0||!id(g.worker))return false;
    const a=g.shard+":"+g.attempt;
    if(seen.has(a))return false;
    seen.add(a);
  }
  return true;
}

function settle(p,grants,receipts){
  if(!validPlan(p)||!validGrants(p,grants)||!dense(receipts,1024))
    return {status:"REJECTED",reason:"INVALID_BATCH",result:null};
  const key=subject(p),issued=new Map(grants.map(g=>[g.shard+":"+g.attempt,g.worker]));
  const good=new Map(),bad=new Set();let ignored=0,duplicates=0;
  for(const r of receipts){
    if(!record(r,["subject","shard","attempt","worker","count","sum"])||r.subject!==key||!nat(r.shard,p.shards.length-1)||!nat(r.attempt,8)||r.attempt===0||!id(r.worker)||issued.get(r.shard+":"+r.attempt)!==r.worker){
      ignored++;continue;
    }
    const s=p.shards[r.shard],want=oracle(s.lo,s.hi,p.m,p.r);
    if(!nat(r.count,s.hi-s.lo)||!nat(r.sum,499999500000)||r.count!==want.count||r.sum!==want.sum){bad.add(r.shard);continue}
    if(good.has(r.shard)){duplicates++;continue}
    good.set(r.shard,{count:r.count,sum:r.sum});
  }
  const missing=p.shards.filter(s=>!good.has(s.index)).map(s=>s.index);
  const invalid=[...bad].sort((a,b)=>a-b),audit={missing,invalid,ignored,duplicates,accepted:good.size};
  if(invalid.length)return {status:"REJECTED",reason:"BOUND_RESULT_MISMATCH",result:null,audit};
  if(missing.length)return {status:"UNKNOWN",reason:"MISSING_SHARDS",result:null,audit};
  let count=0,sum=0;
  for(const s of p.shards){const x=good.get(s.index);count+=x.count;sum+=x.sum}
  const expected=oracle(0,p.n,p.m,p.r);
  if(count!==expected.count||sum!==expected.sum)return {status:"REJECTED",reason:"GLOBAL_MISMATCH",result:null,audit};
  return {status:"VERIFIED",reason:null,result:{count,sum},audit};
}

function fixture(p,attempts=1){
  const grants=[],receipts=[];
  for(const s of p.shards)for(let attempt=1;attempt<=attempts;attempt++){
    const g={subject:subject(p),shard:s.index,attempt,worker:"worker-"+attempt};
    grants.push(g);receipts.push({...g,...scan(s.lo,s.hi,p.m,p.r)});
  }
  return {grants,receipts};
}

function tests(){
  const counts={coverage:0,aggregation:0,ordering:0,faults:0,malformed:0};
  function expect(group,actual,status,reason=null){
    eq(actual.status,status);eq(actual.reason,reason);
    if(status!=="VERIFIED")eq(actual.result,null);
    counts[group]++;
  }
  function verified(p,attempts=1){
    const f=fixture(p,attempts),v=settle(p,f.grants,f.receipts),want=scan(0,p.n,p.m,p.r);
    expect("aggregation",v,"VERIFIED");
    eq(JSON.stringify(v.result),JSON.stringify(want));
    eq(v.audit.duplicates,p.shards.length*(attempts-1));
  }
  for(let n=0;n<=32;n++)for(let k=n===0?0:1;k<=n;k++){
    const p=balanced(n,3,1,k);
    eq(validPlan(p),true);
    const seen=Array(n).fill(0);
    for(const s of p.shards)for(let x=s.lo;x<s.hi;x++)seen[x]++;
    eq(seen.every(x=>x===1),true);counts.coverage++;
    verified(p);
  }
  // An alternative, non-balanced partition is valid if coverage remains exact.
  const unequal=balanced(11,3,1,2);
  unequal.shards=[{index:0,lo:0,hi:1},{index:1,lo:1,hi:11}];verified(unequal,2);
  let seed=20261207;function rand(){seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed}
  for(let i=0;i<256;i++){
    const n=1+rand()%512,m=1+rand()%100,r=rand()%m,k=1+rand()%Math.min(n,32);
    verified(balanced(n,m,r,k),1+i%2);
  }
  for(const [n,m,r,k] of [[1000000,1,0,128],[1000000,10000,9999,128],[1000000,9999,0,1],[1,10000,9999,1],[0,1,0,0]])
    verified(balanced(n,m,r,k));
  // Independent direct-loop versus closed-form checks for every small subinterval.
  for(let lo=0;lo<=10;lo++)for(let hi=lo;hi<=10;hi++)for(let m=1;m<=5;m++)for(let r=0;r<m;r++){
    eq(JSON.stringify(oracle(lo,hi,m,r)),JSON.stringify(scan(lo,hi,m,r)));counts.aggregation++;
  }
  const p=balanced(20,3,1,4),f=fixture(p),two=fixture(p,2);
  function permutations(a){if(!a.length)return [[]];return a.flatMap((v,i)=>permutations(a.filter((_,j)=>i!==j)).map(xs=>[v,...xs]))}
  for(const receipts of permutations(f.receipts)){eq(JSON.stringify(settle(p,f.grants,receipts)),JSON.stringify(settle(p,f.grants,f.receipts)));counts.ordering++}
  for(let i=0;i<128;i++){
    const rs=two.receipts.concat([two.receipts[0]]).slice();
    for(let j=rs.length-1;j>0;j--){const k=rand()%(j+1);[rs[j],rs[k]]=[rs[k],rs[j]]}
    eq(JSON.stringify(settle(p,two.grants,rs)),JSON.stringify(settle(p,two.grants,two.receipts.concat([two.receipts[0]]))));counts.ordering++;
  }
  for(let i=0;i<4;i++){
    expect("faults",settle(p,f.grants,f.receipts.filter((_,j)=>j!==i)),"UNKNOWN","MISSING_SHARDS");
    const rs=f.receipts.filter((_,j)=>j!==i).concat(two.receipts.find(r=>r.shard===i&&r.attempt===2));
    expect("faults",settle(p,two.grants,rs),"VERIFIED");
    for(const patch of [{count:f.receipts[i].count+1},{sum:f.receipts[i].sum+1},{count:null},{sum:-1}]){
      const bad={...f.receipts[i],...patch};
      expect("faults",settle(p,f.grants,f.receipts.concat(bad)),"REJECTED","BOUND_RESULT_MISMATCH");
      eq(JSON.stringify(settle(p,f.grants,[bad,...f.receipts])),JSON.stringify(settle(p,f.grants,f.receipts.concat(bad))));counts.ordering++;
    }
  }
  for(const patch of [{subject:"stale"},{worker:"other"},{attempt:8},{shard:9},{attempt:"1"},{extra:true}]){
    const v=settle(p,f.grants,f.receipts.concat({...f.receipts[0],...patch}));
    expect("faults",v,"VERIFIED");eq(v.audit.ignored,1);
    expect("faults",settle(p,f.grants,[{...f.receipts[0],...patch},...f.receipts.slice(1)]),"UNKNOWN","MISSING_SHARDS");
  }
  expect("faults",settle(balanced(20,3,1,4,"exec-2"),[],f.receipts),"UNKNOWN","MISSING_SHARDS");
  const clone=x=>JSON.parse(JSON.stringify(x));
  const mutations=[
    q=>q.shards[0].lo=1,q=>q.shards[1].lo++,q=>q.shards[1].lo--,q=>q.shards[0].hi=q.shards[0].lo,
    q=>q.shards.pop(),q=>q.shards[1].index=0,q=>q.shards.reverse(),q=>q.shards[3].hi++,
    q=>q.n=1000001,q=>q.m=0,q=>q.r=q.m,q=>q.revision=0,q=>q.execution="bad id",q=>q.extra=true,
    q=>delete q.shards[0],q=>q.shards[0].extra=true
  ];
  for(const mutate of mutations){const q=clone(p);mutate(q);eq(validPlan(q),false);expect("malformed",settle(q,[],[]),"REJECTED","INVALID_BATCH")}
  for(const gs of [null,Array(1),[...f.grants,f.grants[0]],[{...f.grants[0],subject:"wrong"}],[{...f.grants[0],attempt:0}],[{...f.grants[0],worker:"bad id"}]])
    expect("malformed",settle(p,gs,f.receipts),"REJECTED","INVALID_BATCH");
  for(const rs of [null,Array(1),Array.from({length:1025},()=>f.receipts[0])])
    expect("malformed",settle(p,f.grants,rs),"REJECTED","INVALID_BATCH");
  return counts;
}

console.log(tests());
```

## 8. 驗證結果

| 類型 | 通過案例 |
| --- | ---: |
| 小域平衡分割逐元素覆蓋 | 529 |
| 分片／全域聚合與公式—掃描比對 | 1781 |
| 回覆次序不變及錯誤優先 | 168 |
| 缺片、重試、錯值與過期 scope 負控制 | 37 |
| 非法計畫、grant 與批次拒絕 | 25 |
| 合計 | 2540 |

覆蓋測試遍歷 n=0 至 32 的所有合法平衡片數；另含非均勻分割、256 組固定種子配置、百萬元素的邊界工作負載與全部小子區間的公式／掃描比對。四分片的 24 種排列、128 組含重試與重複回覆的打亂順序，以及正確與錯誤回覆的前後交換均保持相同結算結果。負控制包含缺片、替代嘗試、錯誤數值、錯誤身分、未核發嘗試、舊 execution、重疊、缺口、重複 id、空片及非法批次。分組測試有重疊；掃描與驗證均在單一 JavaScript 執行環境，百萬元素不等於百萬節點，也沒有平行效能測量。

## 9. 後續研究及未閉合事項

本輪自主選擇可封閉形式驗證的純模同餘聚合，並採保守的已繫結錯值拒絕策略。實際密碼學證據、動態重試、持久性去重、執行租約、資料傳輸、節點失效及真實跨主機測試尚未閉合；本篇不提供通用分散式系統可靠性證明。獨立 oracle 的驗證成本若已接近原計算，分散式策略可能不具效益；需由 AIDCC-07 同口徑成本比較。

下一輪 AIDCC-05：異質計算資源的動態構成。從已驗證的邏輯分片圖出發，設計節點能力目錄、資料位置、相容性、資源租約與拓撲放置條件。分片的正確性不因資源增加而改變；資源選擇的工作是使其在授權、預算與性能條件下能被執行。

## 10. 來源

1. AIDCC-00：https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md
2. AIDCC-01 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/564ae080a1fbb499a137e03d6baef392754c4246/research/AIDCC/AIDCC-01.md
3. AIDCC-02：https://github.com/EveMissLab/EveComputeField/blob/b88eccb26aa27aee7811dae6c53a91eb5b0aefac/research/AIDCC/AIDCC-02.md
4. AIDCC-03：https://github.com/EveMissLab/EveComputeField/blob/f116dd17d21f30fdeb70a753eb99a0be08b54367/research/AIDCC/AIDCC-03.md

**分散式智能的起點不是讓更多機器同時工作，而是讓每一份工作都能回到同一個可驗證的問題。**
