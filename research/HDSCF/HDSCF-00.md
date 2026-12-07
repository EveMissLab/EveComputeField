# HDSCF-00｜階層式動態超級計算聯邦：從問題構成計算機，到問題構成計算機集群

- English: Hierarchical Dynamic Supercomputing Federation (HDSCF): From Problem-Defined Computers to Problem-Defined Federations
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：新階段研究總綱、條件式形式化、有限參考模型；尚未取得跨實體主機或 GPU 聯邦驗收
- Canonical source: research/HDSCF/HDSCF-00.md
- 上游：AIDCC-00～12 固定結案版本 b52fc0845c8fde0d30cd093864dcd3150713e4c1；SDIEB-00～09 固定結案版本 a65346cd0a637f0433fa6e6b9801b7efe94630f6

## 摘要

本系列研究由任務意圖出發，在授權、數值契約、資源、拓撲與成本限制下，選擇既有設備、構成區域計算機，再將多個具自治邊界的計算集群組合成有期限的邏輯超級計算聯邦。其問題不是將所有 GPU 視為一片無限共享記憶體，也不是預設全球集群一定快於單機，而是讓問題的依賴、數據位置及計算特性決定物理配置與跨區分解。本文界定三個構成層、承接既有 AIDCC 與 SDIEB 的未閉合工程責任，建立跨區通信因果鏈下界、兩區域獨立分片的完整成本及延遲模型、有限選擇最優性與保守速度證據。合成參考模型保留遠端加速、跨區反而變慢、授權未知及預算使單機方案更優等反例。未宣稱已部署全球算力網路、取得外部算力使用權、實現任意程式自動分解或測得實體設備加速。

## 1. 研究起點：不是先有計算機，而是先有問題

AIDCC 提出 AI 作為智能計算媒介，將批准的任務意圖轉成可驗證計算契約，再由既有資源執行並安全退出。SDIEB 的 ODIIP（按需智能激發）與 CAR（算力資產轉生）提出可能的資本再配置需求。本階段進一步研究：如果一個問題可以由多台計算機共同求解，是否能由智能控制面為該問題選擇多個適配的區域集群，並讓這些集群暫時成為同一個邏輯計算服務？

既有相關技術並非空白。Globus 的 metacomputing 與 Grid 研究已處理異質資源、虛擬組織、認證與跨域協調 [R1][R2]；BOINC 支援高吞吐志願計算，但需面對異質性、節點失效及流動 [R3]；Slurm federation 可讓集群依各自排程策略協調作業選址 [R4]。Slurm 的聯邦作業選址不等同將每個單一緊密耦合作業跨全球所有集群同步執行。AWS 的 HPC 指引亦明確區分鬆耦合及緊密耦合，後者高度依賴低延遲網路 [R5][R6]。

HDSCF 的研究增量是提出意圖驅動、問題依賴導向、階層式構成、邊界保留、證據整合及全生命週期退出的組合研究，而不是宣稱發明網格、聯邦排程、彈性 HPC、分散式運算或工作流。智能產生的方案須可被確定性權威審查，不必也不應在每個算術步驟呼叫語言模型。需經實驗驗證哪些工作值得 AI 規劃、哪些固定規格更有效。未完成系統性文獻審查或同行評審，不宣稱全球首創。

## 2. 三層構成及物理意義

| 層 | 工作名稱 | 可配置物件 | 主要通信 |
| --- | --- | --- | --- |
| C0 | 動態計算機構成 | CPU、GPU、記憶體、儲存、局部加速器或已核定資源分片 | 本機或已核定低延遲互連 |
| C1 | 動態超級計算機集群構成 | 多台伺服器及區域高速網路、工作者、排程保留 | 區域 MPI、集合通信、資料平面或獨立工作 |
| C2 | 動態超級計算聯邦構成 | 多個區域集群與其局部資源權威 | 粗粒度分片、檢查點、摘要、可核驗結果或有界跨區通信 |

C0/C1/C2 是本系列自訂構成範圍，不是智能等級、TOP500 認證或任何通用硬體分類。C1 不必是物理單機，C2 也不必跨洲。使用「超級計算」只代表候選高效能或高吞吐應用目的；真正效能需以可比工作負載與基準測量。多台超級計算機的峰值算力加總，不等於單一任務的可用運算速率。

邏輯計算機可由計算契約、資源身份、局部配置、聯邦路由、數值語義及結果證據共同定義。其邏輯邊界可隨任務形成與解散，實體硬體仍保留原地理、行政、資源及安全邊界。C2 的全域控制面負責候選分解與協調，不取代各區域資源所有者的准入權。兩個獨立組織即使技術可互通，也不表示具有相互派送的權利。遠端資源是經明示授權取得的服務，不是透過 AI 訂閱自動獲取的硬體權限。

## 3. 形式化對象與構成契約

令任務圖 $G=(V,E)$ 為有限有向無環依賴圖，節點是具型別、輸入、輸出、精度／誤差及驗證契約的工作；邊表示先行依賴及指定資料傳遞。循環、迭代與自適應研究須以有限展開或另有終止契約表示，不能直接視為無依賴。

令資源圖 $P=(N,L)$ 包含設備、局部集群、可用網路及跨域通道。每個候選資源須有唯一版本身份、能力、授權、有效時間、局部容量及共享約束；每條通道須提供可用通信方向、延遲及頻寬證據、資料分類與傳遞權限。物理資源與邏輯資源的重疊需明示，避免同一 GPU、功率、鏈路或記憶體配額被兩個抽象資源池重複使用。

候選計畫 $\Pi$ 包含圖分解 $\mathcal{D}$、節點配置 $\phi:V\to N$、通信路由 $\rho:E\to\mathcal{P}(L)$（具順序且方向合法的路徑，$\mathcal{P}(L)$ 在本文表示路徑集合而非冪集）、排程 $\sigma$、租約與預算 $\lambda$、驗證及提交規格 $\nu$。對每個跨區依賴邊，須取得來源與目的域對資料移轉的許可；不要求把所有原始資料匯入中央。若資料不能移動，可考慮將計算移到資料所在地、傳遞經批准摘要，或保留不可分解狀態。摘要不可默默降低原契約要求。

候選流程：

    Intent / contract
        -> task graph and equivalence evidence
        -> candidate partition and topology
        -> per-domain authority and reservation
        -> atomic or compensatable admission
        -> local execution and cross-domain receipts
        -> global verification / commit
        -> confirmed quiescence / release or quarantine

最低充分路徑先考慮直接閉式解、單一設備、現有 HPC、固定工作流，再比較動態構成候選；C0、C1、C2 不是必須逐級經歷的流程。AIDCC 的六門檻與 ExecutionEnvelope 為候選上游契約，G1/G2 尚未閉合。真正跨域部署必須驗證每個控制面與資源權威，不能從局部 P 推出整條聯邦 P。

## 4. 跨域通信的因果下界

對依賴鏈上必須實際跨域完成的 m 個順序消息，令 $\ell_j$ 為第 j 個消息在固定路徑的可證實最小單向通信時間。若下一個消息必須等待前一消息被接收及相應依賴完成，消息不可在該鏈上重疊，則

$$
T_{\mathrm{chain}}\geq\sum_{j=1}^{m}\ell_j.
$$

**命題 00-A（順序通信下界）。** 在上述必須傳送、因果先後及可信下界前提下，不論增加多少計算設備，均不能將該依賴鏈完成時間降低至其通信下界以下。證明：因果相依通信區間不得重疊，逐項下界相加即可。若演算法重新分解、減少通信次數、改變物理路徑或獲准以局部預先存在的資料消除消息，則原鏈條不再是必須的下界，需重新推導。

不能以 RTT 直接代替未知單向延遲，不能從額定頻寬推論可持續吞吐，也不能將延遲、頻寬、排隊、協議處理及同步成本重複計入。全球距離及網路拓撲仍是物理限制。對需要高頻同步的訓練、流體／有限元素及集合通信，應將緊密耦合子圖儘量保留於適合區域；是否跨域須由實測與分解契約決定。對整數區間搜尋、參數掃描、蒙地卡羅或獨立模擬，若分片之間只需少量輸入／輸出且合併可驗證，則較可能適配 C2。問題類型只是候選，不保證所有同類問題具有可分解性或加速。

## 5. 兩區域獨立分片：候選效益的有限模型

本輪採固定 n 個同質、可獨立求解且輸出可合併的分片，無分片間通信。控制及合併在已授權 origin A 執行；A 有 $p_A>0$ 個等效工作者，B 有 $p_B>0$ 個。每個分片固定計算時間 $t_A,t_B>0$。指派 k 個到 B，$0\leq k\leq n$，不把同一分片重複計為已完成。各域本地工作者只服務該域；資料已在 origin，B 每片輸入／輸出各一個消息，B 先完成所有輸入，再並行執行全部分片，再依序回收全部結果。這是保守的無流水線批次協議，而非全球最優通信策略。

設 $\ell$ 為每個消息非傳輸延遲（包括此模型已列的協議開銷），$b>0$ 為固定傳輸速率（每時隙 payload 單位），$d_I,d_O$ 為每個消息的資料量。零 payload 仍保留消息延遲：

$$
t_I=\ell+\lceil d_I/b\rceil,\qquad t_O=\ell+\lceil d_O/b\rceil.
$$

B 的建立及可信清理交還時間為 $s,r\geq0$；共同前處理與最終驗證合併為 $a,z\geq0$。所有時間用同一離散單位，B 與 A 同時開始各自分支，無未列的共享 CPU、電力、記憶體、鏈路或排隊；共同階段不與分支重疊。則

$$
T_A(k)=\lceil(n-k)/p_A\rceil t_A,
$$

$$
T_B(k)=
\begin{cases}
0,& k=0,\\
s+k t_I+\lceil k/p_B\rceil t_B+k t_O+r,& k>0.
\end{cases}
$$

$$
T(k)=a+\max(T_A(k),T_B(k))+z.
$$

若時間是已核定保守上界而非固定時長，則 T 只表示此候選批次協議的端到端上界，不能用兩個上界相減證明實際加速。模型假定所有分片成功、契約等價且所有必要資源已保留；若故障、排隊、重試或取消需要額外資源，必須加入可信界或返回未知。清理未確認時不得釋放。

令完整增量成本 $c_A,c_B$ 為每個分片在各域的核定成本（含必要本地保留與運算），$c_W$ 為每個遠端分片的完整通信與相關增量成本，$F_B$ 為 B 啟用及清理固定費，$F_0$ 為共同前處理、最終合併等固定費。僅在這些成本已涵蓋全部必要費用且無重複時，計畫成本可寫為：

$$
C(k)=F_0+(n-k)c_A+kc_B+\mathbf{1}_{k>0}(F_B+kc_W).
$$

成本不是硬體 FLOPS、電力或時間的混合單位。與 AIDCC-07 一致，正式實驗須另列模型、編譯、排程、運算、儲存、傳輸、驗證、清理及必要保留的完整帳本。若結果、精度、授權或實際成本口徑不同，不進行加速／節省比較。

令硬時限 D、硬預算 M，候選需滿足 $T(k)\leq D$、$C(k)\leq M$，共同控制、實際使用的域與鏈路證據均為 P。F 為已拒絕，U 不准入且保留未閉合；未使用的資源不構成必要門檻。候選最小化 T，平手依序最小化 C 及 k。此目標是首篇自主選擇的有限示例，不表示唯一合理經濟目標。

**命題 00-B（有限分片菜單最優性）。** 在上述固定協議、同質分片、獨立資源、固定時間／成本與可信門檻下，逐一核對 n+1 個整數配置並取符合硬限制的字典序最優者，即為該有限菜單的最優計畫。證明：所有可選 k 均在有限區間內，逐一檢查不遺漏任何菜單元素；按目標排序即可。此不是一般 DAG 分割、異質資源選擇或多區域流水線的全域最優證明。若有未核定候選 U，只能聲稱已准入菜單內最優，不能聲稱其優於所有未知方案。

## 6. 加速證據與合成正反例

**命題 00-C（保守的跨域加速證書）。** 對相同契約與完整計量範圍的單區域方案及聯邦方案，若其真實時間分別落在可信區間 $[L_A,U_A]$、$[L_F,U_F]$，且 $U_F<L_A$，則聯邦方案嚴格較快。若 $U_A<L_F$ 則單區域嚴格較快。證明由界的傳遞性。區間重疊時，除已證實單點相等外，本篇返回 UNRESOLVED；若另有可信聯合界，可再縮小判定。這不是信賴區間的概率保證。只有上界而缺下界時，不能宣稱實際加速。若單區域方案因硬限制不可行，聯邦可能提供可行性，而不是有定義的單區域加速比。

合成重計算例：n=48、A/B 工作者 4/12、各分片時間 100、B 建立/清理 4/2、每消息延遲 1、速率 4、輸入輸出各 1、共同前處理與合併各 3。完整單區域時間 1206，最佳已准入分片配置 k=32，完整時間 440（A 分支 400，B 分支 434），時間比 2.741。單區域成本 100、最佳時間方案成本 137；假資料並非物理 GPU 基準。若硬預算降至 100，選 k=0，時間 1206。把分片計算時間降為 1、消息延遲提高為 100，模型選 k=0，時間 18，跨區不可取。鏈路資格 U 時，48 個含 B 的候選未准入，已知本地可行，不把 U 當作物理失效。這些對照保留「更多資源反而無利」及「更快但更貴」的反例。

本模型與 AIDCC-12 保持一致：其實測前綴和閉式公式遠快於多進程構成，不應以新增算力節點代替數學化簡。正式研究至少包括直接公式、最佳合理單區域基線、固定多區域方案及智能選擇方案；保存失敗、重試、全部時間與成本，不得只比較熱路徑。

## 7. 有限參考模型與重播

下方 JavaScript 接受普通嚴格解碼合成資料，最多 64 個分片、每域最多 64 個等效工作者、其餘整數欄位有界；時間和成本均在安全整數範圍。已核定 P/F/U 為外部資格旗標，非實際資源證據。evaluate 依閉式批次帳本，solve 枚舉所有 k，oracle 另以明確工作者最早空閒分配及逐消息傳輸迴圈核對，compare 檢查外部可信時間區間。未執行模型、網路或實體加速器；成本、延遲及工作時間為合成輸入。唯一程式碼區塊可擷取成 JavaScript 重播。

```javascript
const keys=["n","workersA","workersB","timeA","timeB","setupB","releaseB","latency","bandwidth","input","output","commonTime","mergeTime","costA","costB","feeB","wireCost","fixedCost","deadline","budget","common","local","remote","link"],G=["P","F","U"];
function eq(a,b){if(a!==b)throw Error("ASSERT "+String(a)+" != "+String(b))}

function nat(x,m=1000000){return Number.isSafeInteger(x)&&x>=0&&x<=m}

function record(x,k){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===k.length&&k.every(y=>Object.prototype.hasOwnProperty.call(x,y))}

function valid(x){
 return record(x,keys)&&keys.every(k=>["common","local","remote","link"].includes(k)?G.includes(x[k]):nat(x[k]))&&
 nat(x.n,64)&&x.n>0&&nat(x.workersA,64)&&x.workersA>0&&nat(x.workersB,64)&&x.workersB>0&&x.timeA>0&&x.timeB>0&&x.bandwidth>0&&x.deadline>0;
}

function evaluate(x,k){
 if(!valid(x)||!nat(k,x.n))return {status:"INVALID_OR_UNKNOWN"};
 const gates=[x.common,...(k<x.n?[x.local]:[]),...(k>0?[x.remote,x.link]:[])];
 if(gates.includes("F"))return {status:"INELIGIBLE"};
 if(gates.includes("U"))return {status:"UNRESOLVED"};
 // Every remote shard has one input envelope and one result envelope, even for zero payload.
 const send=x.latency+Math.ceil(x.input/x.bandwidth),receive=x.latency+Math.ceil(x.output/x.bandwidth);
 const local=Math.ceil((x.n-k)/x.workersA)*x.timeA;
 const remote=k===0?0:x.setupB+k*send+Math.ceil(k/x.workersB)*x.timeB+k*receive+x.releaseB;
 const time=x.commonTime+Math.max(local,remote)+x.mergeTime;
 const cost=x.fixedCost+(x.n-k)*x.costA+k*x.costB+(k>0?x.feeB+k*x.wireCost:0);
 return {status:time<=x.deadline&&cost<=x.budget?"ADMISSIBLE":"LIMIT",k,local,remote,time,cost};
}

function solve(x){
 if(!valid(x))return {status:"INVALID_OR_UNKNOWN"};
 const all=Array.from({length:x.n+1},(_,k)=>evaluate(x,k));
 const options=all.filter(x=>x.status==="ADMISSIBLE").sort((a,b)=>a.time-b.time||a.cost-b.cost||a.k-b.k);
 return {status:options.length?"KNOWN":all.some(x=>x.status==="UNRESOLVED")?"UNRESOLVED":"NO_FEASIBLE_PLAN",best:options[0]||null,unresolved:all.filter(x=>x.status==="UNRESOLVED").length,baseline:all[0]};
}

function bound(a){return Array.isArray(a)&&a.length===2&&nat(a[0])&&nat(a[1])&&a[0]<=a[1]}

function compare(local,distributed){
 if(!bound(local)||!bound(distributed))return "UNRESOLVED";
 if(distributed[1]<local[0])return "CERTIFIED_DISTRIBUTED_FASTER";
 if(local[1]<distributed[0])return "CERTIFIED_LOCAL_FASTER";
 if(local[0]===local[1]&&distributed[0]===distributed[1]&&local[0]===distributed[0])return "CERTIFIED_TIE";
 return "UNRESOLVED";
}

function oracle(x,k){
 if(x.common!=="P"||(k<x.n&&x.local!=="P")||(k>0&&(x.remote!=="P"||x.link!=="P")))return null;
 const a=Array(x.workersA).fill(x.commonTime),b=Array(x.workersB).fill(0);
 let t=x.commonTime,coins=x.fixedCost;
 for(let i=0;i<x.n-k;i++){const j=a.indexOf(Math.min(...a));a[j]+=x.timeA;coins+=x.costA}
 if(k>0){
   t+=x.setupB;coins+=x.feeB;
   for(let i=0;i<k;i++){t+=x.latency;for(let bytes=x.input;bytes>0;bytes-=x.bandwidth)t++;coins+=x.costB+x.wireCost}
   b.fill(t);
   for(let i=0;i<k;i++){const j=b.indexOf(Math.min(...b));b[j]+=x.timeB}
   t=Math.max(...b);
   for(let i=0;i<k;i++){t+=x.latency;for(let bytes=x.output;bytes>0;bytes-=x.bandwidth)t++}
   t+=x.releaseB;
 }
 return {time:Math.max(...a,t)+x.mergeTime,cost:coins,k};
}

function fixture(patch={}){
 return {n:48,workersA:4,workersB:12,timeA:100,timeB:100,setupB:4,releaseB:2,latency:1,bandwidth:4,input:1,output:1,commonTime:3,mergeTime:3,costA:2,costB:2,feeB:5,wireCost:1,fixedCost:4,deadline:1000000,budget:1000000,common:"P",local:"P",remote:"P",link:"P",...patch};
}

function tests(){
 const c={timing:0,optimizer:0,gates:0,interval:0,scenario:0,invalid:0};
 for(let n=1;n<=8;n++)for(let a=1;a<=3;a++)for(let b=1;b<=3;b++)for(const ta of [1,4])for(const tb of [1,3])for(const lat of [0,2])for(const bw of [1,3]){
   const x=fixture({n,workersA:a,workersB:b,timeA:ta,timeB:tb,latency:lat,bandwidth:bw,input:3,output:2});
   const choices=[];
   for(let k=0;k<=n;k++){const v=evaluate(x,k),o=oracle(x,k);eq(v.time,o.time);eq(v.cost,o.cost);choices.push(o);c.timing++}
   choices.sort((a,b)=>a.time-b.time||a.cost-b.cost||a.k-b.k);
   const v=solve(x);eq(v.best.k,choices[0].k);eq(v.best.time,choices[0].time);eq(v.best.cost,choices[0].cost);c.optimizer++;
 }
 // Admission gates: independent F dominates U, even for all-local/all-remote choices.
 for(const common of G)for(const local of G)for(const remote of G)for(const link of G)for(let k=0;k<=3;k++){
   const x=fixture({n:3,common,local,remote,link}),v=evaluate(x,k);
   let f=common==="F",u=common==="U";
   if(k!==3){f=f||local==="F";u=u||local==="U"}
   if(k!==0){f=f||remote==="F"||link==="F";u=u||remote==="U"||link==="U"}
   eq(v.status,f?"INELIGIBLE":u?"UNRESOLVED":"ADMISSIBLE");c.gates++;
 }
 const ints=[];for(let a=0;a<=5;a++)for(let b=a;b<=5;b++)ints.push([a,b]);
 for(const a of ints)for(const b of ints){
   const v=compare(a,b),r=new Set();
   for(let l=a[0];l<=a[1];l++)for(let d=b[0];d<=b[1];d++)r.add(d<l?"CERTIFIED_DISTRIBUTED_FASTER":l<d?"CERTIFIED_LOCAL_FASTER":"CERTIFIED_TIE");
   eq(v,r.size===1?[...r][0]:"UNRESOLVED");c.interval++;
 }
 let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
 for(let i=0;i<512;i++){
   const x=fixture({n:1+rand(12),workersA:1+rand(5),workersB:1+rand(5),timeA:1+rand(8),timeB:1+rand(8),setupB:rand(10),releaseB:rand(10),latency:rand(6),bandwidth:1+rand(5),input:rand(10),output:rand(10),deadline:1+rand(100),budget:rand(70),common:"P",local:G[rand(3)],remote:G[rand(3)],link:G[rand(3)]});
   const o=Array.from({length:x.n+1},(_,k)=>oracle(x,k)).filter(v=>v&&v.time<=x.deadline&&v.cost<=x.budget).sort((a,b)=>a.time-b.time||a.cost-b.cost||a.k-b.k);
   const got=solve(x);eq(got.best?.k??null,o[0]?.k??null);if(o.length){eq(got.best.time,o[0].time);eq(got.best.cost,o[0].cost)}c.optimizer++;
 }
 const heavy=solve(fixture());eq(heavy.best.time<heavy.baseline.time,true);eq(heavy.best.k>0,true);c.scenario++;
 const light=solve(fixture({timeA:1,timeB:1,latency:100}));eq(light.best.k,0);c.scenario++;
 const gated=solve(fixture({link:"U"}));eq(gated.best.k,0);eq(gated.unresolved,48);c.scenario++;
 const localOnly=solve(fixture({remote:"F"}));eq(localOnly.best.k,0);c.scenario++;
 const remoteOnly=solve(fixture({local:"F"}));eq(remoteOnly.best.k,48);eq(remoteOnly.baseline.status,"INELIGIBLE");c.scenario++;
 eq(solve(fixture({budget:0})).status,"NO_FEASIBLE_PLAN");c.scenario++;
 eq(solve(fixture({deadline:1,link:"U"})).status,"UNRESOLVED");c.scenario++;
 eq(solve(fixture({budget:100})).best.k,0);c.scenario++;
 eq(compare([90,120],[60,100]),"UNRESOLVED");c.scenario++;
 eq(compare([90,120],[60,89]),"CERTIFIED_DISTRIBUTED_FASTER");c.scenario++;
 for(const x of [null,fixture({n:0}),fixture({n:65}),fixture({workersB:0}),fixture({bandwidth:0}),fixture({input:null}),fixture({timeB:-1}),fixture({common:true}),{...fixture(),extra:1}]){eq(solve(x).status,"INVALID_OR_UNKNOWN");c.invalid++}
 eq(evaluate(fixture(),49).status,"INVALID_OR_UNKNOWN");c.invalid++;
 eq(compare([2,1],[0,1]),"UNRESOLVED");c.invalid++;
 eq(compare(null,[0,1]),"UNRESOLVED");c.invalid++;
 return c;
}

console.log(tests());
```

| 檢查類型 | 通過分組案例 |
| --- | ---: |
| 批次時間／成本與逐工作者及逐消息核對 | 6336 |
| 有限配置及預算時限最優選擇 | 1664 |
| 三值資格門檻 | 324 |
| 時間區間比較與整數補全 | 441 |
| 正反案例 | 10 |
| 非法及未知資料拒絕 | 12 |
| 合計 | 8787 |

以上為有限合成分組規格檢查，不是市場、真實網路、GPU、通用分解或安全認證。時間區間的獨立補全只核對本有限比較器。所有測試可能有部分重疊。

## 8. 新階段研究路線：HDSCF-00～11

採一輪一篇、父版固定、原始收據、保留反例及分階段部署阻斷；本篇只建立 00，後續篇數為自主規劃，可依研究證據版本化修正。

| 篇 | 主題 | 主要驗收 |
| --- | --- | --- |
| 00 | 研究總綱、三層構成、物理及計算邊界 | 本篇有限模型與正反例 |
| 01 | 問題依賴圖、語義保真與可分解性 | DAG、分割證書、合併語義與不可分割負控制 |
| 02 | 多層資源圖、異質設備與拓撲 | 物理身份、精度、記憶體、互連及共享容量 |
| 03 | 跨區通信、延遲、資料位置與同步代價 | 通信下界、切割量、瓶頸、重疊與不確定界 |
| 04 | 問題導向的集群構成及配置搜尋 | 多候選排程、有限最優與不可行拒絕 |
| 05 | 聯邦資源權威、全鏈封套與跨域保留 | AIDCC G1/G2、共享配額、租約與原子／補償交易 |
| 06 | 局部自治、故障恢復、提交與安全解散 | grant 唯一、fencing、去重、撤權、可信靜止 |
| 07 | 跨集群結果合併、精度與可驗證計算 | oracle、證據等級、數值誤差與重複工作控制 |
| 08 | 智能規劃、最低充分介入與計算方案沉澱 | W2/W1/W0、路由成本、固定基線、獨立標註 |
| 09 | 聯邦經濟、ODIIP/CAR 耦合及安全空窗 | 資源保留、端到端成本、轉用與不經濟反例 |
| 10 | 分階段工程原型及基準 | 先單機，再經授權雙主機、再物理 GPU；未具資源保持 NOT_RUN |
| 11 | 全域驗收、反例總帳及工程擴張條件 | 固定來源重播、真正跨域證據、部署阻斷 |

研究與工程必須分離。01～04 可在有限規格及合成拓撲內推進；05/06 必須與 AIDCC-12 G1/G2 的實際契約、持久交易、跨 epoch 及靜止確認接合，不能用本篇旗標代替。07/08 可先在受信本地負載驗證，09 保留 SDIEB-09 X02 共享電力及 X03 唯一 grant 反例。10 不假定擁有兩台物理主機、GPU、跨域帳號或雲端預算；必要資源缺失時只能交付本地證據、測試規格與 NOT_RUN，不能把多進程、VM 或合成延遲標記冒充跨區實證。

本系列以 EveComputeField 為研究宿主；AIDCC 是候選控制面，既有 Field Runtime 保留執行權威，EML-NOVA-Compute 為候選異質後端；其他介面須獨立核定，不修改其 canonical IR 或私有能力來源。SDIEB 提供經濟及資產轉用背景。本文僅新增研究原稿，不修改既有研究、runtime 或企業實際資源配置，不招募公開節點、不購置硬體、不執行未授權工作。

## 9. 來源與研究邊界

- [R1] Foster, I., & Kesselman, C. (1997). Globus: a Metacomputing Infrastructure Toolkit. International Journal of High Performance Computing Applications, 11(2). https://doi.org/10.1177/109434209701100205
- [R2] Foster, I., Kesselman, C., & Tuecke, S. (2001). The Anatomy of the Grid: Enabling Scalable Virtual Organizations. International Journal of High Performance Computing Applications, 15(3). https://doi.org/10.1177/109434200101500302
- [R3] Anderson, D. P. (2020). BOINC: A Platform for Volunteer Computing. Journal of Grid Computing, 18, 99–122. https://doi.org/10.1007/s10723-019-09497-9
- [R4] SchedMD, Slurm Federated Scheduling Guide. https://slurm.schedmd.com/federation.html （檢索 2026-12-07）
- [R5] AWS, High Performance Computing Lens, Tightly coupled scenarios. https://docs.aws.amazon.com/wellarchitected/latest/high-performance-computing-lens/tightly-coupled-scenarios.html （檢索 2026-12-07）
- [R6] AWS, High Performance Computing Lens, Workload architecture. https://docs.aws.amazon.com/wellarchitected/latest/high-performance-computing-lens/workload-architecture.html （檢索 2026-12-07）
- [R7] AIDCC-00～12 固定研究版本：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R8] SDIEB-00～09 固定研究版本：https://github.com/EveMissLab/Frontier-Scaling-Lab/tree/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb

本輪採兩區域獨立同質分片、串行通信批次、不重疊的共同階段、固定整數時間及成本、已給定外部資格。未校準現實資料中心及網路，不主張各類超級計算機能自由組合，未證明智能可自主為任意問題選擇最優拓撲。HDSCF-01 將先研究問題依賴圖與分解正確性；不以更大的集群先行取代尚未解決的語義與權威問題。

**未來的計算機不必永遠擁有固定的邏輯邊界；但當問題成為計算機的構成理由，物理、契約與證據仍然是它不可越過的邊界。**
