# AIDCC-08｜分散式可信性與結果驗證：證據分級、失效域與抽查界線

- English: Distributed Trust and Result Verification: Evidence Classes, Fault Domains and Audit Limits
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：條件式數學命題、有限證據分類模型及合成負控制；非生產安全驗證
- Canonical source: research/AIDCC/AIDCC-08.md
- 父篇：AIDCC-07 v0.1，commit 566456bf8c900421417c284fc65e2a3c91754738，blob 080578ae3528cbfbefc27877a0baf2ff2f7a54e2

## 摘要

分散式算力並非只需聚合資源；系統必須知道回覆是否來自有權節點、是否對應原契約、結果是否正確，以及證據究竟支持多強的結論。本篇建立完整獨立驗證、受限失效域冗餘及固定批次隨機抽查三條證據路徑，證明各自的條件式保證與失效邊界，將結果分類為 EXACT_IN_SCOPE、QUORUM_MATCH、AUDITED、UNKNOWN、REJECTED。以精確組合數、獨立枚舉及合成失效模式交叉驗證，不宣稱真實節點獨立、密碼學安全或實機驗證性能。

## 1. 三層可信性與威脅模型

| 層 | 問題 | 不足以證明 |
| --- | --- | --- |
| 身份與授權 | 誰有權執行、接收、傳送資料？ | 正確計算、無惡意 |
| 來源及版本 | 回覆是否繫結正確契約、分片、執行與證據？ | 回覆語義正確 |
| 結果證據 | 在指定驗證政策下，輸出是否符合規格？ | 規格本身正確反映自然語言意圖 |

假定控制面、批准意圖、驗證規格與信任根不被工作者任意修改；工作者可能失聯、逾期、輸出錯值、重複回覆、偽造未認證身份、串謀或共用錯誤實作。傳輸層、來源認證及租約必須由獨立可信機制提供。現有 EveComputeField README 記載的 mTLS 可提供憑證層身份認證，不證明節點程式正確、硬體獨立或結果可信。若控制面或 oracle 被攻破，本篇條件式結論不適用。

特別區分物理資源、帳號、工作者及失效域。多個程序、VM、GPU 或帳號可能共享宿主、管理權、軟體版本、資料來源、網路或供應商，不能直接視為獨立失效域。固定失效域集合與最大故障域數須由外部威脅分析事先確立；本輪不探測真實硬體或供應鏈。

## 2. 證據分類與不升格原則

| 結果 | 意義 | 可否直接聲稱全域正確 |
| --- | --- | --- |
| EXACT_IN_SCOPE | 可信且可靠的完整 oracle 或證書驗證，在明示範圍內通過 | 只在聲明的語義、輸入與信任前提下 |
| QUORUM_MATCH | 足夠多的獨立認證失效域返回相同值 | 不可無條件；依第 4 節故障上界 |
| AUDITED | 已承諾批次的抽查通過，具有指定錯誤規模的漏檢上界 | 不可；不是全域無錯證明 |
| UNKNOWN | 資料、回覆、證據、風險前提或預算不足 | 不可 |
| REJECTED | 已觀察到不合格資料、綁定錯誤或驗證反例 | 不可 |

這些不是可任意相加的可信分數，也不是單一線性成熟度刻度。EXACT_IN_SCOPE 仍受 oracle 健全性及完整意圖保真條件限制；QUORUM_MATCH 與 AUDITED 是不同假設下的不同主張，不能互相替代。若原契約要求完整驗證，不得因預算不足自行降級至抽查或冗餘一致。若允許統計交付，須在原契約明列最小關切錯誤規模、漏檢風險及其他硬門檻，保留 AUDITED 標記。AIDCC-01 的 V=P 僅可相對於原先批准的證據契約成立；不能將本分類直接映射為所有任務的 VERIFIED。

## 3. 完整獨立驗證與證書

AIDCC-04 的模同餘命中數及命中值總和具有封閉公式 oracle：逐元素掃描與 BigInt 等差級數公式可作不同演算法的交叉驗證。若分片覆蓋、每片輸出及聚合均通過完整可靠 oracle，可在指定契約域內確認結果。這不證明工作者確實做過每一步掃描；只證明所要求的結果符合規格。

一般任務可以考慮：

- 獨立重算：同一規格由另一實作求解，必須處理共同規格或共同依賴錯誤。
- 可檢查證書：例如正式證明或具可靠驗證器的特定計算證書，需明列驗證器、健全性假設及完整輸入繫結。
- 受控冗餘：在已證明失效域與故障界的情況下，對同一確定性結果作條件式一致檢查。
- 統計抽查：只能在已凍結且可驗證的有限輸出單元與指定誤差規模下形成概率主張。

雜湊、簽章、Merkle root 或 mTLS 本身不是求解正確性的證明；它們可支援來源及承諾繫結。本文不實作上述密碼學協定或通用可驗證計算系統。

## 4. 受限失效域冗餘

設事前固定的認證失效域總數為 $n$，最多 $f$ 個任意行為或不回應的域，且 $n>2f$。每個誠實域依同一已確認確定性契約返回正確值 $y^*$。每個域最多貢獻一票；重複相同回覆去重，對同一封閉批次相互矛盾的回覆使該域被排除。任何同一 scope 以外的回覆不能投票。採閾值 $t=n-f$。

**命題 08-A（固定故障界下的一致性）**：若某值取得至少 $n-f$ 個不同域的有效票，則在上述前提下該值等於 $y^*$。若所有誠實域均在封閉批次內返回正確值，則至少取得 $n-f$ 票。

證明：由 $n>2f$ 得 $n-f>f$，任一達閾值集合至少含一個誠實域，其票值必為 $y^*$。至少有 $n-f$ 個誠實域，全部回覆時可達閾值。另兩不同值若各達閾值，需至少 $2(n-f)>n$ 個互不重複域，矛盾。證畢。

這是單一收集者、固定 scope、單一確定性輸出、封閉回覆集合的條件式結果，不是分散式共識協定、Byzantine agreement、部分同步下的活性證明，亦不保證多收集者原子提交。若誠實實作有共因錯誤，或實際故障域超過 f，則錯誤值可能取得全票。例如三個節點使用同一錯誤程式，全部返回 8，而正確值為 7；一致性本身無法發現此錯誤。三個帳號也不必然是三個失效域。

本輪參考 quorum 只接受外層已認證的合成 domain id 和 subject，沒有外部身份驗證。其 QUORUM_MATCH 是條件式證據標記，不自動升格為 EXACT_IN_SCOPE。額外的冗餘計算、傳輸、驗證與超時成本須納入 AIDCC-07。

## 5. 固定批次的無放回抽查

設批次包含 N 個事先承諾、可由 oracle 確定 P/F/U 的輸出單元；至少 d 個單元為錯誤。承諾須先於抽樣，且抽樣為從 N 個單元中均勻無放回選取 k 個，抽查索引不能由工作者提前控制或預測。抽樣後不可更改承諾或替換未抽查單元。抽樣及承諾未經證實、拒絕開啟、漏回覆、oracle 未知等情形不能算通過。

**命題 08-B（固定錯誤集合漏檢率）**：若至少 d 個錯誤固定於承諾之前，且每個被抽中的錯誤均被可靠 oracle 檢出，則

$$
P(\mathrm{miss})\leq
\frac{\binom{N-d}{k}}{\binom{N}{k}},
\qquad 1\leq d\leq N,\quad 0\leq k\leq N.
$$

當 $k>N-d$，分子定為零。證明：若實際錯誤數恰為 d，所有 k 子集等可能；避開錯誤的子集數為分子，總子集數為分母。錯誤更多只縮小可避開集合，因此上述值為上界。證畢。

對固定 N、d，增加 k 不會提高漏檢率；亦可透過先取均勻隨機排列、逐步增加其前綴的耦合方式證明。故可用二分搜尋取得滿足政策上限的最小 k，實作採 BigInt 精確組合數與整數交叉乘積，不將浮點近似當安全決策。k=0 的數學漏檢率為 1，本輪實際 audit 至少檢查一個單元。

此概率是「若批次至少有 d 個錯誤，檢查卻全過」的條件漏檢概率，不是觀察到全過之後批次完全正確的後驗概率。沒有錯誤率先驗，不能反轉其條件。若 d 大於 1，對只有一個關鍵錯誤的情形可能完全沒有承諾的風險保障。當要求零漏解或全部單元正確，不能自行把 d 設為較大的數字來節省驗證成本。

合成案例：N=1000、k=100 時，d=1 的漏檢上界為 90%；d=10 的上界向上取整至 ppm 為 34.6928%。若政策要求漏檢上界不超過 0.1%，d=1 需要至少 999 次檢查，d=10 則至少 497 次。這不是實測故障率。

當 k=N，且所有單元的可靠 oracle 通過、承諾繫結有效，可輸出 EXACT_IN_SCOPE（僅單元範圍）；若另有全域覆蓋、關聯約束或聚合規格，仍需獨立驗證，不能靠單元抽查推論。對 k<N 即使政策風險上界為零且 d>1，也只回傳 AUDITED，不聲稱所有單元已驗證。

## 6. 驗證流程、重試與成本

    authorized contract + versioned partition
      -> authenticated scope and attempt admission
      -> fixed result commitment / sealed batch
      -> full oracle OR approved quorum OR approved random challenge
      -> validate bound openings and evidence
      -> exact / conditional quorum / statistical audit / unknown / rejected
      -> aggregation only under original verification policy

候選承諾應繫結完整有序輸出單元、分片清單、契約與輸入摘要、政策版本、execution、嘗試、oracle 版本及失效域。真正實作需選定可信序列化、簽章／承諾、challenge 隨機性來源與開啟證據，防止事後替換。必須先封存承諾再生成不可預測均勻抽樣；本輪 audit 接收外部已驗證旗標與抽樣索引，沒有產生密碼學隨機數或驗證承諾。若外層驗證被繞過，旗標不能提供安全性。

不得在看到抽查失敗後無限次重抽同一批次直到通過。若有多次正式驗證機會，應事前分配總漏檢風險及重試額度；在每次條件漏檢上界有效的前提下，可用 union bound 將各次錯誤接受概率加總，不能直接相乘並宣稱風險下降。已繫結錯值按 AIDCC-04 封存拒絕，不得以後來正確副本默默覆蓋。新執行須重新准入，保留父版本及異常證據。

完整重算或證書驗證可能比原計算昂貴；冗餘會增加 compute/transfer；抽查需支付承諾、隨機挑戰、開啟、驗證及重試成本。比較前先固定證據要求及風險上限，再依 AIDCC-07 納入成本帳本。若原契約不允許弱化，且無可承受的可靠驗證器，應回到 AIDCC-03 的 A 或重新規劃，不宣告成功。

## 7. 可重播有限參考模型

以下 JavaScript 為本輪實際執行之函數及測試，可存為 aidcc08.mjs 並以 Node.js 重播。參考模型只處理已嚴格解碼、不可變、無 getter／Proxy 的普通資料，所有身份、承諾、挑戰、oracle verdict 均為合成 fixture，沒有任何真實授權。quorum 對封閉批次執行，不持有跨程序狀態；audit 不產生真正 challenge，也不驗證密碼學開啟，只消費假定由可信外層核驗的輸入。規格測試不等於驗證器或密碼學實作的安全證明。

```javascript
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function dense(a,max){return Array.isArray(a)&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function record(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function id(x){return typeof x==="string"&&x.length>=1&&x.length<=64&&/^[a-z0-9]/.test(x)&&!/[^a-z0-9-]/.test(x)}

function choose(n,k){
  if(k<0||k>n)return 0n;
  k=Math.min(k,n-k);let v=1n;
  for(let i=1;i<=k;i++)v=v*BigInt(n-k+i)/BigInt(i);
  return v;
}

function miss(n,d,k){
  if(!nat(n,10000)||n===0||!nat(d,n)||d===0||!nat(k,n))return null;
  return {num:choose(n-d,k),den:choose(n,k)};
}

function ppmUpper(q){return Number((q.num*1000000n+q.den-1n)/q.den)}

function within(q,ppm){return q.num*1000000n<=q.den*BigInt(ppm)}

function samplePlan(n,d,cap,ppm){
  if(!miss(n,d,0)||!nat(cap,n)||!nat(ppm,1000000))return {status:"REJECTED",k:null};
  if(cap===0||!within(miss(n,d,cap),ppm))return {status:"UNKNOWN",k:null};
  let lo=1,hi=cap;
  while(lo<hi){const m=Math.floor((lo+hi)/2);if(within(miss(n,d,m),ppm))hi=m;else lo=m+1}
  return {status:"PLANNED",k:lo,missPpmUpper:ppmUpper(miss(n,d,lo))};
}

function audit(n,d,k,ppm,selected,checks,bindingOK,uniformChallengeOK){
  const q=miss(n,d,k);
  if(!q||k===0||!nat(ppm,1000000)||bindingOK!==true||!dense(selected,n)||selected.length!==k||
     !selected.every(i=>nat(i,n-1))||new Set(selected).size!==k||!dense(checks,n))
    return {status:"REJECTED",reason:"INVALID_BINDING_OR_INPUT"};
  const wanted=new Set(selected),seen=new Set();let bad=false,unknown=false;
  for(const c of checks){
    if(!record(c,["index","status"])||!wanted.has(c.index)||seen.has(c.index)||!["P","F","U"].includes(c.status))
      return {status:"REJECTED",reason:"INVALID_OPENING"};
    seen.add(c.index);
    if(c.status==="F")bad=true;
    if(c.status==="U")unknown=true;
  }
  if(bad)return {status:"REJECTED",reason:"ORACLE_MISMATCH"};
  if(unknown||seen.size!==k)return {status:"UNKNOWN",reason:"MISSING_OR_UNKNOWN"};
  if(k===n)return {status:"EXACT_IN_SCOPE",checked:k};
  if(uniformChallengeOK!==true)return {status:"UNKNOWN",reason:"CHALLENGE_NOT_ESTABLISHED"};
  if(!within(q,ppm))return {status:"UNKNOWN",reason:"RISK_BOUND_EXCEEDS_POLICY"};
  return {status:"AUDITED",checked:k,minBad:d,missPpmUpper:ppmUpper(q)};
}

function quorum(subject,domains,f,replies){
  if(!id(subject)||!dense(domains,9)||domains.length===0||!domains.every(id)||new Set(domains).size!==domains.length||
    !nat(f,4)||2*f>=domains.length||!dense(replies,128))
    return {status:"REJECTED",reason:"INVALID_INPUT",value:null};
  const eligible=new Set(domains),votes=new Map();
  for(const r of replies){
    if(!record(r,["subject","domain","value"])||r.subject!==subject||!eligible.has(r.domain)||!Number.isSafeInteger(r.value)||Math.abs(r.value)>1000000)
      return {status:"REJECTED",reason:"INVALID_VOTE",value:null};
    if(!votes.has(r.domain))votes.set(r.domain,new Set());
    votes.get(r.domain).add(r.value===0?0:r.value);
  }
  const counts=new Map(),equivocated=[];
  for(const [d,values] of votes){
    if(values.size!==1){equivocated.push(d);continue}
    const v=values.values().next().value;counts.set(v,(counts.get(v)||0)+1);
  }
  const threshold=domains.length-f;
  const winners=[...counts].filter(([,c])=>c>=threshold);
  if(winners.length===1)return {status:"QUORUM_MATCH",value:winners[0][0],votes:winners[0][1],threshold,equivocated:equivocated.sort()};
  return {status:"UNKNOWN",reason:"NO_QUORUM",value:null,threshold,equivocated:equivocated.sort()};
}

function tests(){
  const counts={sampling:0,planner:0,audit:0,quorum:0,ordering:0,invalid:0};
  let assumptionCases=0,wrongOverBound=0,quorumCases=0;
  function bitcount(x){let s=0;while(x){s+=x&1;x>>>=1}return s}
  // Exhaustive enumeration of sample/defect masks, independently of binomial arithmetic.
  for(let n=1;n<=7;n++){
    const bySize=Array.from({length:n+1},()=>[]);
    for(let mask=0;mask<(1<<n);mask++)bySize[bitcount(mask)].push(mask);
    for(let d=1;d<=n;d++)for(let k=0;k<=n;k++){
      const b=miss(n,d,k),total=bySize[k].length;
      for(const defect of bySize[d]){
        let avoided=0;for(const s of bySize[k])if((s&defect)===0)avoided++;
        eq(BigInt(avoided)*b.den,BigInt(total)*b.num);counts.sampling++;
      }
    }
  }
  // Small exact enumeration of minimal admissible sample size, including risk/cap boundaries.
  for(let n=1;n<=20;n++)for(let d=1;d<=n;d++)for(const ppm of [0,1000,100000,500000,1000000])for(const cap of [0,Math.floor(n/2),n]){
    const got=samplePlan(n,d,cap,ppm);let want=null;
    for(let k=1;k<=cap;k++){
      const q=miss(n,d,k);
      if(q.num*1000000n<=q.den*BigInt(ppm)){want=k;break}
    }
    eq(got.k,want);eq(got.status,want===null?"UNKNOWN":"PLANNED");counts.planner++;
  }
  eq(samplePlan(1000,1,1000,1000).k,999);counts.planner++;
  eq(samplePlan(1000,1,998,1000).status,"UNKNOWN");counts.planner++;
  const ten=samplePlan(1000,10,1000,1000);
  eq(within(miss(1000,10,ten.k),1000),true);
  eq(within(miss(1000,10,ten.k-1),1000),false);counts.planner++;
  const make=s=>s.map(index=>({index,status:"P"}));
  const pick=[0,2,4],ok=make(pick);
  function at(k,d,ppm,sel,checks,bound,random,want,reason){
    const v=audit(5,d,k,ppm,sel,checks,bound,random);eq(v.status,want);
    if(reason!==undefined)eq(v.reason,reason);counts.audit++;
  }
  at(3,2,100000,pick,ok,true,true,"AUDITED");
  at(3,2,99999,pick,ok,true,true,"UNKNOWN","RISK_BOUND_EXCEEDS_POLICY");
  at(3,1,100000,pick,ok,true,true,"UNKNOWN","RISK_BOUND_EXCEEDS_POLICY");
  at(3,2,100000,pick,ok,true,false,"UNKNOWN","CHALLENGE_NOT_ESTABLISHED");
  at(3,2,100000,pick,ok,false,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(3,2,100000,pick,ok.slice(0,2),true,true,"UNKNOWN","MISSING_OR_UNKNOWN");
  at(3,2,100000,pick,[{index:0,status:"F"}],true,true,"REJECTED","ORACLE_MISMATCH");
  at(3,2,100000,pick,[...ok.slice(0,2),{index:4,status:"U"}],true,true,"UNKNOWN","MISSING_OR_UNKNOWN");
  at(3,2,100000,pick,ok.concat(ok[0]),true,true,"REJECTED","INVALID_OPENING");
  at(3,2,100000,pick,[{index:1,status:"P"},...ok.slice(1)],true,true,"REJECTED","INVALID_OPENING");
  at(3,2,100000,[0,0,4],ok,true,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(3,2,100000,[0,2,5],ok,true,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(3,2,100000,Array(3),ok,true,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(3,2,100000,pick,Array(3),true,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(5,1,0,[0,1,2,3,4],make([0,1,2,3,4]),true,false,"EXACT_IN_SCOPE");
  at(5,1,0,[0,1,2,3,4],make([0,1,2,3]),true,false,"UNKNOWN","MISSING_OR_UNKNOWN");
  at(5,1,0,[0,1,2,3,4],[...make([0,1,2,3]),{index:4,status:"F"}],true,false,"REJECTED","ORACLE_MISMATCH");
  at(0,1,1000000,[],[],true,true,"REJECTED","INVALID_BINDING_OR_INPUT");
  at(3,2,100000,pick,ok,"true",true,"REJECTED","INVALID_BINDING_OR_INPUT");
  // Domain patterns: honest correct, missing, wrong1, wrong2, equivocation.
  // For the theorem's promised environment only states with at most f non-honest patterns are counted.
  for(let n=1;n<=5;n++){
    const domains=Array.from({length:n},(_,i)=>"d"+i);
    for(let f=0;2*f<n;f++)for(let state=0;state<5**n;state++){
      let z=state,bad=0;const rs=[];
      for(let i=0;i<n;i++){
        const mode=z%5;z=Math.floor(z/5);
        const add=v=>rs.push({subject:"exec-1",domain:domains[i],value:v});
        if(mode!==0)bad++;
        if(mode===0)add(7);
        if(mode===2)add(8);
        if(mode===3)add(9);
        if(mode===4){add(7);add(8)}
      }
      const got=quorum("exec-1",domains,f,rs);
      if(bad<=f){eq(got.status,"QUORUM_MATCH");eq(got.value,7);assumptionCases++}
      if(bad>f&&got.status==="QUORUM_MATCH"&&got.value!==7)wrongOverBound++;
      // Independent tally using arrays and domain-level unique values, no Map-based vote count.
      const unambiguous=domains.map(d=>[...new Set(rs.filter(r=>r.domain===d).map(r=>r.value))]).filter(a=>a.length===1).map(a=>a[0]);
      const expected=[7,8,9].find(v=>unambiguous.filter(x=>x===v).length>=n-f);
      eq(got.status,expected===undefined?"UNKNOWN":"QUORUM_MATCH");eq(got.value,expected===undefined?null:expected);
      quorumCases++;counts.quorum++;
    }
  }
  const ds=["d0","d1","d2"],vote=(domain,value,subject="exec-1")=>({subject,domain,value});
  const good=[vote("d0",7),vote("d1",7),vote("d2",8)];
  const base=quorum("exec-1",ds,1,good);
  eq(base.status,"QUORUM_MATCH");eq(base.value,7);counts.quorum++;
  const repeated=Array.from({length:50},()=>vote("d0",8));
  eq(quorum("exec-1",ds,1,repeated).status,"UNKNOWN");counts.quorum++;
  const shared=ds.map(d=>vote(d,8));
  eq(quorum("exec-1",ds,1,shared).value,8);counts.quorum++;
  const equiv=[...good,vote("d0",8)];
  eq(quorum("exec-1",ds,1,equiv).status,"UNKNOWN");counts.quorum++;
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
  const rs=[...good,vote("d2",8),vote("d2",9)];
  const wanted=JSON.stringify(quorum("exec-1",ds,1,rs));
  for(let i=0;i<128;i++){
    const a=rs.slice();
    for(let j=a.length-1;j>0;j--){const k=rand(j+1);[a[j],a[k]]=[a[k],a[j]]}
    eq(JSON.stringify(quorum("exec-1",ds.slice().reverse(),1,a)),wanted);counts.ordering++;
  }
  for(const args of [[0,1,0],[5,0,1],[5,6,1],[5,1,6],[5,1,1.5],[null,1,1],[10001,1,1]]){
    eq(miss(...args),null);counts.invalid++;
  }
  for(const args of [[5,1,6,100],[5,1,1,-1],[5,1,1,1000001],[5,1,1,"1"]]){
    eq(samplePlan(...args).status,"REJECTED");counts.invalid++;
  }
  for(const args of [["exec-1",["d0","d0"],0,[]],["exec-1",ds,2,[]],["exec-1",Array(3),1,[]],["exec-1",ds,1,[vote("other",7)]],["exec-1",ds,1,[vote("d0",7,"exec-2")]],["exec-1",ds,1,[vote("d0",NaN)]],["exec-1",ds,1,Array(2)],["exec-1",ds,1,[{...vote("d0",7),extra:1}]]]){
    eq(quorum(...args).status,"REJECTED");counts.invalid++;
  }
  return {counts,assumptionCases,wrongOverBound,quorumCases,example:{one:samplePlan(1000,1,1000,1000).k,ten:ten.k,miss100_10:ppmUpper(miss(1000,10,100)),miss100_1:ppmUpper(miss(1000,1,100))}};
}

console.log(tests());
```

## 8. 本輪驗證結果

| 類型 | 通過分組案例 |
| --- | ---: |
| 小批次錯誤集合／抽查集合無放回窮舉 | 1757 |
| 最小抽查數與風險／預算邊界 | 3153 |
| 抽查、缺失、未知及完整證據分類 | 19 |
| 失效域票數窮舉與共因故障負控制 | 10909 |
| 重複回覆及順序不變 | 128 |
| 非法資料與 scope 拒絕 | 19 |
| 合計 | 15985 |

失效域模式窮舉 10905 組，其中 237 組滿足所選故障模式數不超過 f 且其他域皆回傳正確值的強前提，全部返回正確 quorum。在超出該前提的合成狀態中，實際觀察到 474 組錯誤 quorum；這些是刻意保留的反例，不是測試失敗或真實故障率。另顯式測試三域共用錯誤輸出、單域 50 次重複回覆不能增加票數、相互矛盾回覆排除該域。

抽查測試遍歷 N=1..7 的所有非空錯誤集合與全部樣本大小，以直接位元遮罩枚舉獨立核對組合數公式；規劃測試遍歷 N=1..20、d=1..N、五種政策風險及三種驗證預算，並測試 N=1000 的邊界。參考模型的全部測試為有限分組案例，可能重疊；未測試真實對抗者、網路、簽章、失效域物理獨立性或 oracle 真實可靠性。

## 9. 邊界與下一輪

本輪自主採用完整驗證、固定故障域冗餘及固定承諾無放回抽查的分級政策；沒有開放任意節點，也不將任何合成 flag 視為真正認證。通用證書協定、可靠 oracle 來源、統計校準、共因風險、持久性 finalization、真正隨機挑戰與認證仍未閉合。未修改既有 EveComputeField runtime 或其他倉庫，沒有付費資源與實機效能測試。

下一輪 AIDCC-09：動態虛擬超級計算機。將 AIDCC-01 至 08 的意圖契約、模式路由、分片、放置、語義繫結、成本及證據整合至候選計算場生命週期：構成、准入、保留、派送、驗證、釋放與失效重構。保持控制面與資料面分離，明示何種能力只是模擬、何種仍需實際多主機驗收。

## 10. 來源

1. AIDCC-01 v0.1.1：https://github.com/EveMissLab/EveComputeField/blob/564ae080a1fbb499a137e03d6baef392754c4246/research/AIDCC/AIDCC-01.md
2. AIDCC-03：https://github.com/EveMissLab/EveComputeField/blob/f116dd17d21f30fdeb70a753eb99a0be08b54367/research/AIDCC/AIDCC-03.md
3. AIDCC-04：https://github.com/EveMissLab/EveComputeField/blob/2c22252eef585877e68c794e64f066972864baad/research/AIDCC/AIDCC-04.md
4. AIDCC-06：https://github.com/EveMissLab/EveComputeField/blob/eeb5f9572efff08a235856a29133ce3f6df909d1/research/AIDCC/AIDCC-06.md
5. AIDCC-07：https://github.com/EveMissLab/EveComputeField/blob/566456bf8c900421417c284fc65e2a3c91754738/research/AIDCC/AIDCC-07.md
6. EveComputeField README：https://github.com/EveMissLab/EveComputeField/blob/main/README.md

**一個可信的分散式計算場，不是所有節點都給出相同的答案，而是每個答案所承擔的證據強度，從未超過它真正可以證明的範圍。**
