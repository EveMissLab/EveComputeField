# AIDCC-07｜推理與計算成本最佳化：端到端帳本、可靠性及能力重用交叉點

- English: Reasoning–Computing Cost Optimization and Amortized Capability Reuse
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：條件式成本模型、精確算術參考實作與合成測試；非實測價格或性能
- Canonical source: research/AIDCC/AIDCC-07.md
- 父篇：AIDCC-06 v0.1，commit eeb5f9572efff08a235856a29133ce3f6df909d1，blob f83f3cbec89f1536710f8a2e3dd6b68dd287a936

## 摘要

AIDCC 的起始問題是：前沿 AI 的生成式推理具資源成本，能否將其中可轉譯、可驗證的部分轉交一般或分散式計算，乃至轉成可重用能力？本篇建立三種不同成本口徑、完整帳本、區間比較、有限重試風險與能力重用的保守交叉點。研究不假定模型推理必然昂貴、分散式必然便宜，也不把訂閱價格等同供應商真實資源成本。以 BigInt 精確計算並與獨立有限枚舉對照；所有費率與風險皆為合成資料。

## 1. 比較單位及成本視角

只比較同一已批准意圖、輸入、輸出、精度、證據強度、時限及風險上限的方案。規劃候選不等於求解完成；少輸出、弱驗證及放棄部分搜尋不算同口徑節省。R/C/D/H 的模式定義延續 AIDCC-03。

區分使用者現金支出、服務供應方資源成本、以及包含機會成本的社會／經濟成本。每個帳本只能採用一個已定義視角、幣別及計費範圍；跨視角不可混加。訂閱方案當次邊際付款可能為零，但不能推出供應商的推理、能源及硬體成本為零。已包含能源與硬體的雲端計費不再額外計入同一視角的相同支出。

所有貨幣量以非負整數微貨幣單位表示；毫秒、焦耳、峰值記憶體、token 數、資料位元組及模型呼叫數另列，只有使用可信費率或明確政策權重才可換算。延遲應由端到端時鐘量測；重疊階段不能直接相加，應用關鍵路徑或完整 elapsed time。任何實測需附設備、模型版本、計費版本、有效期限、冷／熱啟動與工作負載證據。

## 2. 端到端成本帳本

| 類別 | 所涵蓋成本 |
| --- | --- |
| model | 意圖轉譯、規劃、推理及必要解說 |
| compile | 契約編譯、型別與能力檢查 |
| schedule | 分片、資源搜尋、租約、派送 |
| compute | CPU/GPU/其他執行後端 |
| storage | 記憶、儲存與持續狀態 |
| transfer | 輸入、輸出及同步資料傳輸 |
| verify | 局部及全域驗證、證書檢查 |
| cleanup | 失敗清理、取消及釋放資源 |

每筆支出有唯一 charge id、一個歸屬類別與成本區間；同一費用只能入帳一次。重試支出沿其實際類別入帳，不另加一筆已包含前述支出的「重試總費」。重用能力的前期建置、驗證、維護與失效更新按第 5 節指定攤提窗另計，不與同一批次重複列帳。參考 ledger 檢查明示八類、唯一 id 與區間型別，缺類或未知金額返回 UNKNOWN；已證明不發生成本的類別才填 [0,0]。唯一 id 不能偵測同一支出被故意換 id 重複登錄，正式帳本須由可信原始收據對帳、定義收費範圍與歸屬。本文不認證收費來源。

若每筆真實成本在區間 $[l_i,u_i]$，則總成本在

$$
C\in\left[\sum_i l_i,\sum_i u_i\right].
$$

此為確定性區間傳播，不要求獨立；若區間只是統計信賴區間，不能不經聯合覆蓋分析便稱總區間具有相同信心水準。

## 3. 保守比較與不確定性

令 A、B 的同口徑成本分別為 $[L_A,U_A]$、$[L_B,U_B]$。

**命題 07-A（區間嚴格支配）**：若 $U_A<L_B$，則任意落在指定區間的成本實現均滿足 A 比 B 便宜；反之若兩區間重疊或接觸，單由區間不能確定嚴格順序。證明：前者由傳遞性，後者存在共同端點或共同區間內的相等實現（若另有聯合約束，須另行分析）。證畢。

區間重疊不等於成本相等；UNKNOWN 亦不等於零。可在所有硬門檻通過後，以保守上界比較或以 AIDCC-03 的多目標評分決定候選，但須標記這是政策選擇，不是已證明的真實成本支配。不能因估計便宜而越過資料、授權、驗證、預算或風險限制。

## 4. 有界重試、失敗成本及成功結果成本

考慮單一已准入、純且可重試的求解流程，啟動固定成本上界 F，每次嘗試成本上界 A，每次失敗額外清理成本上界 B；最多 k 次嘗試，成功即停止。假設每次在先前皆失敗的條件下，仍具有失敗機率上界 q（含驗證失敗），且控制器能在期限內安全進行下一次嘗試。此假設比僅知道各次邊際失敗率更強，無法由節點數推導；若缺乏條件風險上界，拒絕宣稱重試會使風險呈指數下降。若共因故障使後續必定失敗，便不能使用低 q。

**命題 07-B（有限重試上界）**：

$$
P(\mathrm{all\ fail})\leq q^k,
$$

$$
E[C]\leq F+
A\sum_{i=0}^{k-1}q^i+B\sum_{i=1}^{k}q^i.
$$

證明：依條件機率連乘，前 i 次全部失敗的機率最多為 $q^i$。第 i 次嘗試需要先前 i-1 次失敗，第 i 次清理需要前 i 次失敗；以指示函數期望及逐項成本上界求和即可。無需額外假設獨立，但必須滿足每個條件機率上界。證畢。

最壞成本預留為 $F+k(A+B)$，不能以期望值替代預算。若因時限或撤權中途停止，仍需另計無結果的風險；不能沿用上述成功率下界。實作前須證明所有計入的嘗試、清理、驗證與控制開銷有可執行上限。

當 $q<1$，以預期總支出除以成功驗證機率下界，可得每份成功交付成本的保守比率上界：

$$
K_{\mathrm{verified}}\leq
\frac{F+A\sum_{i=0}^{k-1}q^i+B\sum_{i=1}^{k}q^i}{1-q^k}.
$$

這是同類重複請求的期望成本／期望成功數之比，不是單次成功條件下的期望成本，也不保證任一有限樣本的實際比率。當成功機率下界為零，該比率為未知，不能當作免費。此上界不含解決另一個不等價問題的效益；真實環境中的資源相關性、失敗原因與重試可行性需獨立驗證。

參考模型將 q 表示為千分率整數、k 限 1–8，所有概率以分母 $1000^k$ 的 BigInt 精確計算。風險向上取整 ppm、預期成本及每份成功交付成本向上取整微貨幣單位。admit 僅接收可信 retry 函數產物；真實准入仍需 AIDCC-01 六門檻及 AIDCC-03 的 scope、期限與授權。

合成例：F=10、A=20、B=5、q=0.1、k=3。預期成本上界 32.755，最壞 85，全部失敗風險上界 0.001，成功交付成本比率上界約 32.788。成本向上取整後分別為 33 與 33；若預算只有 33，仍不能准入此三次重試方案。

## 5. 推理轉化為可重用能力的交叉點

比較每次重新推理 R，與一次建置經驗證能力後多次計算的 C/H。令 N 為同一有效能力版本期間的合格請求數，F 為前期建置、驗證、該期間固定維護及失效處理的完整額外成本，r、c 為同口徑每請求成本；可變維護、重新授權、計算與驗證均納入 c，不應省略。假定所有請求與版本適用域一致、沒有其他未入帳成本，且每請求風險與證據滿足同一上限：

$$
C_R(N)=Nr,\qquad C_{\mathrm{reuse}}(N)=F+Nc.
$$

**命題 07-C（保守攤提交叉點）**：令 F、r、c 分別有可信區間，取 $F_U,r_L,c_U$。若 $d=r_L-c_U>0$，則對整數 N，只要

$$
N\geq\left\lfloor\frac{F_U}{d}\right\rfloor+1,
$$

便有 $F_U+Nc_U<Nr_L$，因此在區間內最壞重用成本仍嚴格低於最便宜的重新推理成本。若 $d\leq0$，本區間充分判準不能證明存在交叉點，並非證明重用永遠無利。證明：移項得 $Nd>F_U$，取最小嚴格大於該商的整數。證畢。

能力生命週期限定 H 次合格請求，若交叉點超過 H，則本版本尚不能認證回收建置成本。N=0 不會回收正建置成本；即使 F=0 也需要至少一個請求才出現嚴格節省。N 不能直接用使用者數、總流量或未知未來需求代替。已投入且不可回收的成本在後續邊際路由應另列 sunk cost，不應重新收取；本式是前置投資決策的完整生命週期比較。

合成例：固定建置上界 1200，每次重新推理成本下界 90，每次重用成本上界 10，差額 80。第 15 次最多持平，第 16 次才嚴格節省。若版本只支援 10 次合格請求，不能宣稱投資已回收。若自動轉譯與驗證需要持續重新推理，c 會增大，交叉點可能消失。

## 6. 實驗設計與 AIDCC-03 回饋

同一工作負載建立 R（直接模型）、固定人工 C、AIDCC 轉譯後 C、D、H、重用能力等基準；無法取得相同驗證交付物者記為失敗、超時或不適用，不以更弱答案填補。每組應凍結意圖、輸入、oracle、模型與算子版本、費率、驗證門檻及最大重試。分列首次建置、冷／暖執行、有效版本內重用、失效重建；保留負結果。D 的資料搬移、同步、分片與驗證可能超過計算收益；小型任務及具有封閉公式的 AIDCC-04 案例應作負控制。所有方案均不得因成本而弱化證據要求。

輸出成本帳本、時間追蹤、實際收據、風險校準資料及同口徑區間；未能確定的欄位標 UNKNOWN。AIDCC-03 只接收符合硬門檻且有可信估計的候選，模型不得自行修改費率、風險上界或控制器預算。AIDCC-10 可將經驗證的能力與版本化適用域納入重用帳本；本篇不實作該能力晉升。成本收益不是投資報酬預測，尚無真實價格資料或實測加速比。

## 7. 可重播參考模型

以下 JavaScript 為本輪在隔離環境實際執行的函數與測試，可存為 aidcc07.mjs 後用 Node.js 重播。ledger 的金額、retry 上界、風險及版本窗均為合成 fixture；輸入限嚴格解碼且不可變的普通資料，不處理 getter、Proxy、重複 JSON 鍵或外部認證。retry 的結果只在明列條件下具數學意義；獨立枚舉以每次固定 q 的特例對照數值算術，並不檢驗真實條件風險。未調用模型、網路、Go runtime 或付費資源。

```javascript
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function nat(x,max=1000000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function dense(a,n){return Array.isArray(a)&&a.length===n&&Array.from({length:n},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function interval(x){return dense(x,2)&&nat(x[0])&&nat(x[1])&&x[0]<=x[1]}

function ceil(a,b){return (a+b-1n)/b}

const categories=["model","compile","schedule","compute","storage","transfer","verify","cleanup"];

function ledger(rows){
  if(!Array.isArray(rows)||rows.length>128||!dense(rows,rows.length))return {status:"REJECTED"};
  const seen=new Set(),covered=new Set();
  let lo=0,hi=0,unknown=false;
  for(const r of rows){
    if(!r||typeof r!=="object"||Object.keys(r).length!==3||!["id","category","amount"].every(k=>Object.prototype.hasOwnProperty.call(r,k))||typeof r.id!=="string"||r.id.length<1||r.id.length>64||/[^a-z0-9-]/.test(r.id)||seen.has(r.id)||!categories.includes(r.category)||!(r.amount===null||interval(r.amount)))return {status:"REJECTED"};
    seen.add(r.id);covered.add(r.category);
    if(r.amount===null)unknown=true;else{lo+=r.amount[0];hi+=r.amount[1]}
  }
  if(unknown||covered.size!==categories.length)return {status:"UNKNOWN"};
  return {status:"KNOWN",lo,hi}
}

function reuse(f,r,c,horizon){
  if(!interval(f)||!interval(r)||!interval(c)||!nat(horizon,1000000))return {status:"REJECTED"};
  const d=BigInt(r[0])-BigInt(c[1]),F=BigInt(f[1]);
  if(d<=0n)return {status:"NO_CERTIFIED_CROSSOVER",first:null};
  const first=F/d+1n;
  return first>BigInt(horizon)?{status:"OUTSIDE_HORIZON",first:Number(first)}:{status:"CERTIFIED",first:Number(first)}
}

function compare(a,b){
  if(!interval(a)||!interval(b))return "UNKNOWN_OR_INVALID";
  return a[1]<b[0]?"A_CHEAPER":b[1]<a[0]?"B_CHEAPER":"UNRESOLVED"
}

function retry(setup,attempt,cleanup,q,k){
  if(![setup,attempt,cleanup].every(v=>nat(v))||!nat(q,1000)||!nat(k,8)||k===0)return {status:"REJECTED"};
  const Q=BigInt(q),D=1000n,K=BigInt(k),den=D**K;
  let reach=den,expected=BigInt(setup)*den;
  for(let i=0;i<k;i++){
    expected+=BigInt(attempt)*reach;
    reach=reach*Q/D;
    expected+=BigInt(cleanup)*reach;
  }
  const success=den-reach;
  return {status:"KNOWN",expectedNumerator:String(expected),denominator:String(den),
    riskNumerator:String(reach),riskPpmUpper:Number(ceil(reach*1000000n,den)),
    worst:setup+k*(attempt+cleanup),expectedUpper:Number(ceil(expected,den)),
    perVerifiedUpper:success===0n?null:Number(ceil(expected,success))}
}

function admit(metrics,budget,riskPpm){
  if(!metrics||metrics.status!=="KNOWN"||!nat(budget,20000000000)||!nat(riskPpm,1000000))return false;
  return Number.isSafeInteger(metrics.worst)&&metrics.worst<=budget&&Number.isSafeInteger(metrics.riskPpmUpper)&&metrics.riskPpmUpper<=riskPpm&&metrics.perVerifiedUpper!==null;
}

function tests(){
  const counts={ledger:0,reuse:0,comparison:0,retry:0,budget:0,invalid:0};
  const rows=categories.map((category,i)=>({id:"fee-"+i,category,amount:[i,i+1]}));
  eq(JSON.stringify(ledger(rows)),JSON.stringify({status:"KNOWN",lo:28,hi:36}));counts.ledger++;
  eq(ledger(rows.slice(1)).status,"UNKNOWN");counts.ledger++;
  for(let i=0;i<8;i++){
    const a=rows.map(x=>({...x}));a[i].amount=null;eq(ledger(a).status,"UNKNOWN");counts.ledger++;
    eq(ledger(rows.concat(rows[i])).status,"REJECTED");counts.invalid++;
    const b=rows.map(x=>({...x}));b[i].amount=[2,1];eq(ledger(b).status,"REJECTED");counts.invalid++;
  }
  eq(JSON.stringify(ledger(rows.slice().reverse())),JSON.stringify(ledger(rows)));counts.ledger++;
  // Integer threshold versus independent bounded enumeration.
  for(let F=0;F<=20;F++)for(let r=0;r<=10;r++)for(let c=0;c<=10;c++){
    const got=reuse([0,F],[r,r+2],[0,c],40);
    let first=null;for(let n=1;n<=40;n++)if(F+n*c<n*r){first=n;break}
    eq(got.status==="CERTIFIED"?got.first:null,first);
    eq(got.status,r<=c?"NO_CERTIFIED_CROSSOVER":"CERTIFIED");
    counts.reuse++;
  }
  eq(reuse([10,20],[5,8],[1,4],20).status,"OUTSIDE_HORIZON");counts.reuse++;
  eq(reuse([10,20],[5,8],[1,4],21).first,21);counts.reuse++;
  eq(reuse([0,0],[1,1],[0,0],0).status,"OUTSIDE_HORIZON");counts.reuse++;
  for(let al=0;al<=5;al++)for(let ah=al;ah<=5;ah++)for(let bl=0;bl<=5;bl++)for(let bh=bl;bh<=5;bh++){
    const outcomes=[];for(let a=al;a<=ah;a++)for(let b=bl;b<=bh;b++)outcomes.push(Math.sign(a-b));
    const expected=outcomes.every(v=>v<0)?"A_CHEAPER":outcomes.every(v=>v>0)?"B_CHEAPER":"UNRESOLVED";
    eq(compare([al,ah],[bl,bh]),expected);counts.comparison++;
  }
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
  // Independent enumeration over the first-success position and all-failed branch.
  function differential(F,A,C,q,k){
    const x=retry(F,A,C,q,k),D=1000n,Q=BigInt(q),den=D**BigInt(k);
    let sum=0n,mass=0n;
    for(let i=1;i<=k;i++){
      const weight=Q**BigInt(i-1)*(D-Q)*D**BigInt(k-i);
      mass+=weight;sum+=weight*BigInt(F+i*A+(i-1)*C)
    }
    const fail=Q**BigInt(k);
    mass+=fail;sum+=fail*BigInt(F+k*(A+C));
    eq(mass,den);eq(x.expectedNumerator,String(sum));eq(x.denominator,String(den));eq(x.riskNumerator,String(fail));
    eq(x.expectedUpper,Number(ceil(sum,den)));eq(x.perVerifiedUpper,fail===den?null:Number(ceil(sum,den-fail)));
    eq(x.riskPpmUpper,Number(ceil(fail*1000000n,den)));eq(x.expectedUpper<=x.worst,true);
    counts.retry++;
    const more=retry(F,A,C,Math.min(1000,q+1),k);
    eq(BigInt(more.expectedNumerator)>=BigInt(x.expectedNumerator),true);
    eq(more.riskPpmUpper>=x.riskPpmUpper,true);counts.retry++;
  }
  for(const q of [0,1,100,500,999,1000])for(let k=1;k<=8;k++)differential(7,13,3,q,k);
  for(let i=0;i<256;i++)differential(rand(1000),rand(1000),rand(1000),rand(1001),1+rand(8));
  const x=retry(10,20,5,100,3);
  eq(x.worst,85);eq(x.riskPpmUpper,1000);
  for(const [budget,risk,want] of [[85,1000,true],[84,1000,false],[85,999,false],[x.expectedUpper,1000,false],[85,1000000,true]]){
    eq(admit(x,budget,risk),want);counts.budget++;
  }
  eq(admit(retry(0,0,0,1000,2),0,1000000),false);counts.budget++;
  for(const args of [[null,1,0,0,1],[1,-1,0,0,1],[1,1,0,1001,1],[1,1,0,0,0],[1,1,0,0,9],[1,1,0,0,1.5]]){
    eq(retry(...args).status,"REJECTED");counts.invalid++;
  }
  for(const a of [null,Array(2),[1],[2,1],[0,NaN],["1",2]]){eq(reuse(a,[1,2],[0,1],10).status,"REJECTED");counts.invalid++}
  for(const a of [null,Array(8),[...rows,{id:"x",category:"unknown",amount:[0,0]}]]){eq(ledger(a).status,"REJECTED");counts.invalid++}
  eq(compare(null,[0,1]),"UNKNOWN_OR_INVALID");counts.invalid++;
  return counts
}

console.log(tests());
```

## 8. 本輪驗證結果

| 類型 | 通過案例 |
| --- | ---: |
| 完整成本帳本與未知處理 | 11 |
| 重用交叉點／有限窮舉 | 2544 |
| 成本區間支配／全整數組合 | 441 |
| 重試首成功分支枚舉與單調性 | 608 |
| 最壞預算與風險准入 | 6 |
| 非法／缺失資料負控制 | 32 |
| 合計 | 3642 |

交叉點窮舉 F=0..20、r=0..10、c=0..10，與逐次 N=1..40 的直接比較一致；另有版本窗邊界。成本區間遍歷 0..5 的所有合法整數閉區間對。重試涵蓋 q=0、0.001、0.1、0.5、0.999、1 及 k=1..8、256 組固定種子資料，對照第一成功位置及全失敗分支的精確機率質量與成本，並驗證風險與期望上界隨 q 增大不降低。案例可能彼此重疊；所有結果是模型規格測試，不代表實機成功率、成本節省或模型準確率。

## 9. 邊界與下一輪

本輪自主採用區間嚴格支配、有限條件失敗率及同一有效版本窗的攤提模型。未實測各路徑成本、能源或延遲，未校準風險，未證明真實模型可以正確生成可重用能力；未實作付費資源授權、原子預算、撤銷及實際排程。既有 EveComputeField runtime 與其他倉庫均未修改。

下一輪 AIDCC-08：分散式可信性與結果驗證。研究惡意與故障工作者、共因失敗、證據信任根、獨立驗證與抽樣的界線，以及在不任意增加驗證成本下如何維持結果可信性；建立可重播威脅模型與負控制。

## 10. 來源

1. AIDCC-00：https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md
2. AIDCC-03：https://github.com/EveMissLab/EveComputeField/blob/f116dd17d21f30fdeb70a753eb99a0be08b54367/research/AIDCC/AIDCC-03.md
3. AIDCC-04：https://github.com/EveMissLab/EveComputeField/blob/2c22252eef585877e68c794e64f066972864baad/research/AIDCC/AIDCC-04.md
4. AIDCC-05：https://github.com/EveMissLab/EveComputeField/blob/5800d8249d36aeac7597f65156f0a479dfa73310/research/AIDCC/AIDCC-05.md
5. AIDCC-06：https://github.com/EveMissLab/EveComputeField/blob/eeb5f9572efff08a235856a29133ce3f6df909d1/research/AIDCC/AIDCC-06.md

**智能的成本優勢，不一定來自每一次思考都更便宜，而可能來自一次經驗證的思考，使未來不再需要為同一類問題重新支付思考的代價。**
