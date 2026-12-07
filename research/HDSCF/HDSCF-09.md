# HDSCF-09｜聯邦經濟、ODIIP 與 CAR 耦合：受權研究算力的增量價值與保留守恆

- English: Federated Compute Economics — Coupling On-Demand Intelligence Intensity and Compute Asset Reconstitution
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：條件式經濟及容量模型、有限聯合菜單、跨篇復驗；非市場實證或部署
- Canonical source: research/HDSCF/HDSCF-09.md
- 父篇：HDSCF-08，commit 4100f8a6506d2d904cb5a0467ed6b45fc1dc2d52，blob d76f5a1766c76edc10f3b7e4e6b172cddd2a0e0b
- 經濟上游：SDIEB-00～09，固定結案提交 a65346cd0a637f0433fa6e6b9801b7efe94630f6

## 摘要

HDSCF-00～08 建立從問題分解、物理資源、通信、聯合求解、資源權威、故障恢復、結果證據至構成能力重用的候選架構。本文耦合 SDIEB 的按需智能激發（ODIIP）與算力資產轉生（CAR），研究在維持原服務契約、升階保留、設備適配、共享資源、可信交還及完整費用的條件下，是否可將同一計算基礎設施用於其他經授權的研究或商業任務。建立固定必須服務群、可選付費／訂閱額度／內部研究工作、共同容量帳本、生命週期峰值與條件式聯合窗口、最壞成本預留、完整交付下的增量營運貢獻界及獨立實際收款模型。有限模型復驗既有 ODIIP 菜單、SDIEB-09 共享功率反例、HDSCF-05 過期持有與 08 攤提。保留無需求、轉用成本、共同容量、不可釋放 grant、現金不足、未交付及無可比基準等反例。本文不假定現有 AI 訂閱包含通用算力權利，不證明企業實際收益、成熟智能泡沫或全球超級計算服務已部署。

## 1. 研究原始問題及三條獨立責任

本研究的出發點是使 AI 供應商有理由主動開放經授權的科研算力，而不是把既有 AI 推理服務當作通用 HPC 使用許可。這是候選商業及工程模式；供應商是否允許、是否適配、成本與風險是否可承受，須由真實權威、契約及觀測決定。

| 組件 | 責任 |
| --- | --- |
| ODIIP（SDIEB-06） | 原服務按最低充分能力及可信有界升階路由 |
| CAR（SDIEB-07） | 將技術及經濟適配的資產轉供其他工作，完整清理及交還 |
| HDSCF-04/05/06/07/08 | 問題構成、共同排程、保留權威、故障隔離、全域驗證及方法沉澱 |

技術上不需要最高智能，不代表客戶不願付費選擇高階服務。只有在原契約允許且交付、時限、證據及風險等價的固定任務群，才可比較不同路由。原始高階保留不是當期實際消耗；容量節省不是現金節省；計畫准入不是交付；認列收入不是收款。本篇不以任何一個量代替其餘量，也不以名義 FLOPS 或閒置率換算通用計算能力。

本篇只研究固定短窗、既有資產與準備費，非完整長期資本最佳化。KEEP、ODIIP、DUAL 是本輪三種比較政策；未將長期 CONVERT、EXIT 選項判為無效。資產的技術適配、壽命、折舊、退出殘值、資本付款與現金流仍由 SDIEB-04/05/07/08 的獨立口徑處理。內部研究的社會價值、知識價值及商業選擇權可另評估，但不能以臆造金額列為外部營收。

## 2. 原服務契約及有界升階

固定原服務群 Q，每個請求均已確認原契約、能力／驗證門檻及授權。與 SDIEB-06 一致，L 為已核定低階充分方案，H 為直接高階，C 為受權低階試算且保留一次高階升階；A 為不承接。本輪 Q 是不可犧牲的已承諾群，故候選內不允許 A。若任何原服務沒有合格配置，回 NO_CERTIFIED_PLAN 或其他明示阻斷；不以拒絕原服務換取研究收入。若服務失敗，事後結算仍保留，不將計畫接受當已交付。

對 C 設低階成本 l、高階成本 h、額外升階待命成本 a、已核定升階概率上界 p。僅在其前提有效且費用完整時：

$$
C_C^{L}=l+a,\qquad C_C^{U}=l+a+h,\qquad
E[C_C]\leq l+a+ph.
$$

H 的固定成本為 h+a，L 為 l。期待值比較只描述成本上界，不證明交付概率、收益或可釋放容量。C 必須為每個承諾請求保留最壞分支所需高階資源；同一批次的升階可能相關，不可把平均升階數當峰值。若低階試算不能安全停止、或可信 verifier 不足，則不可准入 C。完整硬預算以最壞成本而非期望值核算。即使期望成本較低，也可能因最壞成本或保留限制而選 H。當低階合格但客戶契約指定高階，本輪不得用 L 替代該契約。

本輪固定六時隙，每請求從相對時點 0 開始；C 的低階階段與其高階預留不重疊。低／高資源池分別有固定容量，兩者每占一槽同時占一單位共同功率。這是合成等效資源向量，並非低階與高階 GPU 實際功率或性能相同。真實異質拓撲需逐設備、能力、精度、記憶體、通信、電力與資料位置核定，沿 HDSCF-02/03/04；本篇僅保留三個已解析資源身份。

## 3. 統一保留與研究算力的可售界

對資源 r，固定已核定容量 K，既有未釋放 grant g 有其保守生命週期峰值 $b_{g,r}$。依 HDSCF-05：

$$
R_r=K_r-\sum_{g\in E_{\rm held}} b_{g,r}.
$$

已到期不構成釋放。只有當當前權威核定原唯一 grant 的全部相關作用靜止，才從 held 集合移除。本文 holds 是外部可信快照；release 比對 grant 與 proof，旗標 P 已假定包含當前權威、完整上下文及靜止驗證，並不自行實作認證或資源交易。grant ID 不重用為必要前提；同名但不同實體、漏掉的權威、偽造的 proof 不在有限模型保證內。過期或 proof U/F、錯 grant 都保持扣額。R 為負直接阻斷，不將不一致快照截為零。

令原服務最壞預留為 $A_{r,t}$、其他工作及完整清理／恢復為 $J_{r,t}$。任何候選必須

$$
A_{r,t}+J_{r,t}\leq R_r,\quad \forall r,t.
$$

**命題 09-A（剩餘資源及聯合保留守恆）。** 在物理身份不重複、既有峰值扣額可信、所有活動需求界及共同資源完整、實際占用受保留約束且取得原子權威保留的前提下，逐資源逐時隙的上式保證既有持有與新聯合工作不超容量。證明：既有占用不大於其峰值總和，與上式相加即不超 K。此命題沿 SDIEB-09 X02 與 HDSCF-04，不能由兩個局部帳本分別可行推出聯合可行。

額外區分兩種候選保留政策：

- PEAK：原服務在一個已核定聚合 grant 內；每個其他工作獨立 grant。對原服務及各研究工作分別取生命週期峰值，相加後不得超 R。即使排程不重疊，也不提前回收未釋放的獨立 grant。
- JOINT：原服務及全部其他工作由同一新聯合封套完整保留，對合計時隙向量取峰值。只有另有可信聯合排程、phase fencing、靜止及恢復保證，才作此條件式候選；在每個資源 owner 的 grant 中維持總峰值，內部不得跨預定窗口重疊。任一必要證據未知不准入。這不是讓不同 execution 借用 05 尚未釋放的 grant，也不證明當前工程已能安全回填。

對研究工作，必須有 P 的資料／支出權、設備適配與完整清理證據；工作區間含運算與清理，完整在截止前，不能只保留熱路徑。模型只接受每工作固定一個資源池及功率，沒有實際硬體內存、網路、跨區路由、動態分割、驅動切換或強制終止；這些在完整 HDSCF 計畫中須另列且已核定。PEAK 與 JOINT 是兩種不同授權前提下的計畫比較，不得把兩種容量相加。無法確認實際 handoff 時保持隔離並停止新增派送；不能因研究工作經濟有利而放寬靜止要求。

## 4. 完整交付情境的增量營運帳本

本輪每項其他工作分為 paid（新增外部付費）、credit（已批准訂閱附帶或補助額度）、internal（內部研究）。credit 與 internal 的本次新增外部收款均固定為零；既有訂閱預付款若已列期初現金，不得再作新收款。非付費工作可由事前指定 minMission 服務數下界進入 DUAL 菜單，這是候選研究／公益政策的約束，不等於保證收益或該任務必然可承接。沒有任務或缺證時不得虛構需求。

每個計畫 p 的完整增量成本區間為 $[C_p^L,C_p^U]$，固定主服務新收款及其他已列外部交付新收款區間為 $[M_p^L,M_p^U]$。DUAL 支付非負準備成本 F，即使未承接研究工作亦計入。主服務收款對各完整交付候選固定相同；按批准條款另有高階價格差異時需重建比較契約。本輪成本含其合成口徑的路由、待命、運行、準備、驗證及清理等完整增量項；無實際成本、折舊、稅、資本付款或公司估值估計。期初已可動用現金及硬支出預算須至少覆蓋最壞成本上界，保守假設所有支出先於新增收款，不借用尚未收取的應收款。共同既有負擔若兩策略相同可在增量比較抵銷，但在企業現金及生存門檻中仍須計入；本模型期初現金為扣除共同負擔的可用營運額度，不是整家公司資金。

令候選營運淨收款區間

$$
V_p=[M_p^L-C_p^U,M_p^U-C_p^L].
$$

這只是指定完整交付情境、已核定界及收付口徑的淨現金貢獻，不是已實現利潤、FCFF 或估值。對同一主服務群的可比基準 b 與候選 p：

$$
\Delta_{p,b}\in[V_p^L-V_b^U,V_p^U-V_b^L].
$$

**命題 09-B（保守增量價值判準）。** 若兩計畫皆可在明列契約下完整交付，主服務同口徑不劣化、成本及收款界可靠，則差區間包含實際同情境差。若下界嚴格為正，證得條件式增量價值；若上界嚴格為負，證得條件式損失；其餘除已證單點平手外保持未判定。證明：對兩個區間的任意可取值逐項相減，最小差不小於候選下界減基準上界，最大差不大於候選上界減基準下界。若基準不具相同主服務可行性、缺少真實成本或需求，不能形成可靠差；不比較不存在的交付。

KEEP 僅允許 H，無新增研究工作；ODIIP 比較 L/H/C，無研究工作；DUAL 再增加合格研究候選及準備費。兩個不同對照不可混同：DUAL 相對 KEEP 有利，可能只來自 ODIIP 節省；證明轉用本身的附加價值，必須另比較 DUAL 相對 ODIIP。若 DUAL 支持非付費研究且相對 ODIIP 較差，但相對 KEEP 仍正，表示在合成可比情境中，部分原路由節省可負擔專項研究；不是研究本身具有新增營收，也不表示企業有義務提供免費額度。真正決策還須考慮機會成本、其他付費需求、內部價值、服務品質及風險；所有可行替代機會應列入，未列出者不能宣稱已最佳化。

## 5. 有限聯合菜單及反事實

本輪對每個必須服務請求枚舉全部 L/H/C 可認證方案（不含 A），對每個可選工作枚舉不承接及全部合法開始時隙。先核對硬門檻、共同資源、生命週期政策、使命配額及最壞費用，再最大化條件式淨收款下界；同值先取較低最壞成本、較少可選工作、固定配置字串。這是自主選定的保守目標，並非一般最優資產配置。尚未核定的候選不准入，不能宣告其物理不可行；無已認證菜單不代表全部可能算法無解。最多三個請求、三個其他工作、六時隙，搜尋上界由有限菜單決定，不是實際大型聯邦求解器。

**命題 09-C（有限菜單及不劣化基準）。** 若固定必須服務群、資源與費用口徑、候選集合及所有所需證據，完整枚舉每種主服務方式及可選工作開始時刻，再取通過硬限制之最大下界，即為該已核定有限菜單的最優下界。證明：所有合法選擇均在有限笛卡兒積內；每項按同一判準獨立核對，取最大值。這不保證真實最優、隨機最優或原服務事後成功。

合成 fixture：原服務主收入 15；L 時長 1、成本 2；H 時長 2、含待命費成本 11；高低池各 1 槽、共同功率 2。付費科研需高池運算 2 加清理 1、費用 3、新收款 8；非付費額度需高池運算 1 加清理 1、費用 2、收款 0。DUAL 準備費 2，使命政策要求一個非付費工作。無其他既有持有，全部適配及保守權威旗標 P。所有數值是合成整數，不代表公司費率、需求、實測功率或實際付款。計畫新收款假設完整交付、已列界成立。

| 政策／保留條件 | 原服務 | 科研工作數 | 最壞成本 | 新收款下界 | 淨收款下界 |
| --- | --- | ---: | ---: | ---: | ---: |
| keep | H | 0 | 11 | 15 | 4 |
| odiip | L | 0 | 2 | 15 | 13 |
| dual | L | 2 | 9 | 23 | 14 |
| peak | L | 1 | 6 | 15 | 9 |

在 JOINT 強前提下，DUAL 相對 KEEP 的條件式增量為 10，相對 ODIIP 為 1；PEAK 只容許一個非付費工作，相對 ODIIP 少 4。後者仍比 KEEP 有利 5，但其差來自路由節省，不是非付費研究營收。無其他需求時，DUAL 準備費使其相對 ODIIP 損失 2。準備費提高至 10，即使仍有兩個科研工作，也較 ODIIP 損失 7。既有高池峰值未確認釋放時，即使其 grant 已過期，DUAL 無認證使命方案，ODIIP 仍可選 L。若兩個必須服務請求只能由 H 或 C 承接，而 H 全在相同時隙競爭，KEEP 不可行而 ODIIP 可能可行；此時不宣稱相對 KEEP 的可比經濟節省。所有對照保留未交付情況，沒有機率權重或預測。

## 6. 收據、實際收款及失敗不等價

settlement 是與 plan 分離的合成收據核對：將固定輸入快照、政策、路由與開始時刻繫結；要求受信成本證據、主服務群及全部已選工作唯一交付／收款收據。主服務在此是不可分割的收款 bundle，只有全群驗證交付才能認列其本輪已賺取新收款；付費研究同理；非付費研究及內部使用永遠不列新增外部收款。未交付時外部預付款、退款及負債不在此 earned-cash ledger；需另列實際財務帳本。未證明交付、成本或收款則 UNKNOWN，不將缺收據填零。錯誤身份、重複、超出本 ledger 批准收款或將非付費工作計為現金則拒絕。

若成本／收款超出原界，回 BOUND_BREACH 並保留已核定實際量；不由原模型抹去虧損或負現金。若明確失敗且仍在界內，回 PARTIAL_OR_FAILED。這不是實際付款、不可變財務收據、完整會計或共識實作。真實費用可能在失敗後繼續發生；須在最壞預留界中包含失敗、補償、持有與清理。實際交付需 07 的證據等級及完整依賴，不接受模型自述。最終研究結果正確也不代表 05/06 全資源已釋放；下一計畫仍須使用新權威快照。

例：JOINT 候選全部交付、實際成本 9、新收款 23，淨收款 14。若付費工作失敗、其新收款為零而全部成本仍支付，淨收款為 6，狀態 PARTIAL_OR_FAILED；不能保留原計畫的 14。若工作交付卻沒有收到已假定的最低收款，回 BOUND_BREACH。即使模型證得條件式增量，不保證真實盈利或現金充足；SDIEB-08 的收款滯後、債務及資本付款仍需獨立建模。

## 7. 固定來源橋接與可重播參考模型

本輪從固定提交讀回四個父來源，核對 Git blob：

- docs/sdieb/SDIEB-06.md：de06b59ac89098bdd4525c0f4d3af65ea833dd30
- docs/sdieb/SDIEB-07.md：2f3ce262d277a0066772e9ff466b0b764481a290
- research/HDSCF/HDSCF-05.md：7f29b29981c9e1357b54b9b426a07bc28af7c29a
- research/HDSCF/HDSCF-08.md：d76f5a1766c76edc10f3b7e4e6b172cddd2a0e0b

橋接責任：81 組 ODIIP 菜單與 SDIEB-06 原 plans（扣除 A，另外加入本篇成本下界）；重現 SDIEB-09 X02 共享功率反例，使用 SDIEB-07 原 solver，低階試算與高階保留為不同帳本時，原其他工作可行，扣除低階既有共同功率後拒絕該工作。HDSCF-05 原權威模型在過期時仍保有 GPU 與共享功率，投影至本篇剩餘容量後阻斷新研究工作。HDSCF-08 economics 的嚴格交叉點例 F=12、r=5、c=1、需求下界 4 回 CERTIFIED；此只是能力沉澱的獨立經濟資格，不替代新計畫完整費用。若節省尚未實際發生，不把預估攤提收益加進本篇可用現金。父函數僅在固定合成子域核對，無真實租約或生產整合。

下列 JavaScript 接受普通嚴格解碼且由外部權威核定的不可變合成資料。oracle 對一個主請求、一個其他工作、無額外未核定欄位之有限子域，以獨立活動指示函數枚舉時點及容量，核對可行候選數及最優下界。bridge(sources) 僅可在核對上述固定 Git blob 後執行；內部動態抽取受信父程式，不得用於任意第三方文本。

```javascript
const T=6,R=["low","high","power"],G=["P","F","U"],POL=["KEEP","ODIIP","DUAL"],QK=["id","common","low","high","probe","verify","lowCost","highCost","reserve","lowTime","highTime","pUpper","deadline","budget"];
function eq(a,b,m=""){if(a!==b)throw Error("ASSERT "+m+" "+String(a)+" != "+String(b))}

function rec(x,k){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===k.length&&k.every(y=>Object.prototype.hasOwnProperty.call(x,y))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)}

function uniq(a){return new Set(a).size===a.length}

function copy(x){return JSON.parse(JSON.stringify(x))}

function same(a,b){return JSON.stringify(a)===JSON.stringify(b)}

function asc(a,b){return a<b?-1:a>b?1:0}

function vec(){return Object.fromEntries(R.map(k=>[k,Array(T).fill(0)]))}

function peaks(v){return Object.fromEntries(R.map(k=>[k,Math.max(...v[k])]))}

function validQ(q){return rec(q,QK)&&id(q.id)&&["common","low","high","probe","verify"].every(k=>G.includes(q[k]))&&["lowCost","highCost","reserve","budget"].every(k=>nat(q[k]))&&nat(q.pUpper,1000)&&["lowTime","highTime","deadline"].every(k=>nat(q[k],T)&&q[k]>0)}

function validJob(j){
 return rec(j,["id","pool","kind","gate","fit","cleanupProof","ready","deadline","run","cleanup","power","cost","cashLow","cashHigh"])&&id(j.id)&&["low","high"].includes(j.pool)&&["paid","credit","internal"].includes(j.kind)&&[j.gate,j.fit,j.cleanupProof].every(x=>G.includes(x))&&[j.ready,j.deadline,j.run,j.cleanup].every(x=>nat(x,T))&&j.ready<j.deadline&&j.run>0&&j.cleanup>0&&nat(j.power,8)&&j.power>0&&[j.cost,j.cashLow,j.cashHigh].every(x=>nat(x))&&j.cashLow<=j.cashHigh&&(j.kind==="paid"||j.cashHigh===0);
}

function valid(s){
 return rec(s,["revision","capacity","holds","requests","jobs","reservation","jointProof","adapt","cash","budget","primaryCash","minMission"])&&nat(s.revision)&&s.revision>0&&rec(s.capacity,R)&&R.every(k=>nat(s.capacity[k],8))&&dense(s.holds,0,8)&&s.holds.every(h=>rec(h,["grant","peak","expired","release"])&&id(h.grant)&&rec(h.peak,R)&&R.every(k=>nat(h.peak[k],8))&&typeof h.expired==="boolean"&&(h.release===null||rec(h.release,["grant","proof"])&&id(h.release.grant)&&G.includes(h.release.proof)))&&uniq(s.holds.map(h=>h.grant))&&dense(s.requests,1,3)&&s.requests.every(validQ)&&uniq(s.requests.map(q=>q.id))&&dense(s.jobs,0,3)&&s.jobs.every(validJob)&&uniq(s.jobs.map(j=>j.id))&&!s.jobs.some(j=>j.id==="primary")&&["PEAK","JOINT"].includes(s.reservation)&&G.includes(s.jointProof)&&[s.adapt,s.cash,s.budget,s.primaryCash].every(x=>nat(x))&&nat(s.minMission,3);
}

function residual(s){
 const hold=Object.fromEntries(R.map(k=>[k,0]));
 for(const h of s.holds)if(!(h.release&&h.release.grant===h.grant&&h.release.proof==="P"))for(const k of R)hold[k]+=h.peak[k];
 return Object.fromEntries(R.map(k=>[k,s.capacity[k]-hold[k]]));
}

function menu(q){
 const out=[];
 if(q.common!=="P"||q.verify!=="P")return out;
 const span=(s,n)=>Array.from({length:n},(_,i)=>s+i);
 function put(mode,low,high,lower,worst,expected1000,time){
  if(time<=q.deadline&&worst<=q.budget)out.push({mode,low,high,lower,worst,expected1000});
 }
 if(q.low==="P")put("L",span(0,q.lowTime),[],q.lowCost,q.lowCost,q.lowCost*1000,q.lowTime);
 if(q.high==="P")put("H",[],span(0,q.highTime),q.highCost+q.reserve,q.highCost+q.reserve,(q.highCost+q.reserve)*1000,q.highTime);
 if(q.low!=="F"&&q.high==="P"&&q.probe==="P")put("C",span(0,q.lowTime),span(q.lowTime,q.highTime),q.lowCost+q.reserve,q.lowCost+q.highCost+q.reserve,1000*(q.lowCost+q.reserve)+q.pUpper*q.highCost,q.lowTime+q.highTime);
 return out;
}

function options(j){const a=[null];if([j.gate,j.fit,j.cleanupProof].every(x=>x==="P"))for(let t=j.ready;t+j.run+j.cleanup<=j.deadline;t++)a.push(t);return a}

function inspect(s,policy,modes,starts){
 if(!valid(s)||!POL.includes(policy)||!dense(modes,s.requests.length,s.requests.length)||!dense(starts,s.jobs.length,s.jobs.length))return null;
 if(policy==="DUAL"&&s.reservation==="JOINT"&&s.jointProof!=="P")return null;
 const res=residual(s);if(R.some(k=>res[k]<0))return null;
 const base=vec(),extra=vec(),separate=Object.fromEntries(R.map(k=>[k,0]));
 let lower=policy==="DUAL"?s.adapt:0,upper=lower,expected1000=lower*1000,cl=0,ch=0,mission=0,n=0;
 const primary=[];
 for(let i=0;i<s.requests.length;i++){
  const q=s.requests[i],p=menu(q).find(p=>p.mode===modes[i]);
  if(!p||policy==="KEEP"&&p.mode!=="H")return null;
  lower+=p.lower;upper+=p.worst;expected1000+=p.expected1000;primary.push({id:q.id,mode:p.mode});
  for(const t of p.low){base.low[t]++;base.power[t]++}
  for(const t of p.high){base.high[t]++;base.power[t]++}
 }
 const jobs=[];
 for(let i=0;i<s.jobs.length;i++){
  const j=s.jobs[i],start=starts[i];if(start===null)continue;
  if(policy!=="DUAL"||!options(j).includes(start))return null;
  const end=start+j.run+j.cleanup;
  for(let t=start;t<end;t++){extra[j.pool][t]++;extra.power[t]+=j.power}
  separate[j.pool]++;separate.power+=j.power;lower+=j.cost;upper+=j.cost;expected1000+=j.cost*1000;cl+=j.cashLow;ch+=j.cashHigh;n++;if(j.kind!=="paid")mission++;
  jobs.push({id:j.id,kind:j.kind,pool:j.pool,start,end});
 }
 if(policy==="DUAL"&&mission<s.minMission)return null;
 const combined=Object.fromEntries(R.map(k=>[k,base[k].map((x,t)=>x+extra[k][t])]));
 const peak=peaks(combined),basePeak=peaks(base);
 const reservation=policy==="DUAL"&&s.reservation==="PEAK"?Object.fromEntries(R.map(k=>[k,basePeak[k]+separate[k]])):peak;
 if(R.some(k=>reservation[k]>res[k]||combined[k].some(v=>v>res[k]))||upper>s.cash||upper>s.budget)return null;
 // Primary cash is identical for all plans, contingent on verified full primary delivery.
 return {policy,primary,jobs,lower,upper,expected1000,receiptLow:s.primaryCash+cl,receiptHigh:s.primaryCash+ch,mission,n,netLower:s.primaryCash+cl-upper,netUpper:s.primaryCash+ch-lower,base,combined,reservation,residual:res,key:JSON.stringify([modes,starts])};
}

function better(a,b){return b===null||a.netLower>b.netLower||a.netLower===b.netLower&&(a.upper<b.upper||a.upper===b.upper&&(a.n<b.n||a.n===b.n&&asc(a.key,b.key)<0))}

function solve(s,policy){
 if(!valid(s)||!POL.includes(policy))return {status:"INVALID"};
 if(R.some(k=>residual(s)[k]<0))return {status:"BLOCKED_EXISTING"};
 if(policy==="DUAL"&&s.reservation==="JOINT"&&s.jointProof!=="P")return {status:s.jointProof==="F"?"BLOCKED_JOINT":"UNRESOLVED_JOINT"};
 const menus=s.requests.map(q=>menu(q).filter(p=>policy!=="KEEP"||p.mode==="H").map(p=>p.mode)),js=s.jobs.map(j=>policy==="DUAL"?options(j):[null]);
 let best=null,known=0;
 function walk(i,a,b){if(i===menus.length+js.length){const v=inspect(s,policy,a,b);if(v){known++;if(better(v,best))best=v}return}
 if(i<menus.length)for(const m of menus[i])walk(i+1,[...a,m],b);else for(const t of js[i-menus.length])walk(i+1,a,[...b,t]);}
 walk(0,[],[]);
 return {status:best?"KNOWN_IN_CERTIFIED_MENU":"NO_CERTIFIED_PLAN",known,best};
}

function delta(base,trial){
 if(!base||!trial)return {status:"NO_COMPARABLE_BASELINE"};
 const lo=trial.netLower-base.netUpper,hi=trial.netUpper-base.netLower;
 return {status:lo>0?"STRICT_GAIN_BOUND":hi<0?"STRICT_LOSS_BOUND":lo===0&&hi===0?"TIE":"UNRESOLVED",lo,hi};
}

function settlement(s,policy,modes,starts,actual){
 // This is a separate realized ledger. Delivery and collection evidence are supplied by trusted authorities.
 const p=inspect(s,policy,modes,starts);
 if(!p||!rec(actual,["subject","cost","costProof","rows"])||actual.subject!==JSON.stringify([s,policy,modes,starts])||!nat(actual.cost,10000000)||!G.includes(actual.costProof)||!dense(actual.rows,1,4))return {status:"REJECTED"};
 const expected=[{id:"primary",low:s.primaryCash,high:s.primaryCash},...p.jobs.map(x=>{const j=s.jobs.find(j=>j.id===x.id);return {id:j.id,low:j.cashLow,high:j.cashHigh}})];
 if(!uniq(actual.rows.map(r=>r?.id))||!actual.rows.every(r=>rec(r,["id","delivery","collected","proof"])&&expected.some(x=>x.id===r.id)&&G.includes(r.delivery)&&G.includes(r.proof)&&nat(r.collected)))return {status:"REJECTED"};
 if(actual.costProof==="F"||actual.rows.some(r=>r.proof==="F"))return {status:"REJECTED"};
 if(actual.costProof==="U"||actual.rows.length!==expected.length||actual.rows.some(r=>r.proof==="U"||r.delivery==="U"))return {status:"UNKNOWN"};
 // Only verified delivered items can be credited to this earned-cash ledger.
 if(actual.rows.some(r=>r.collected>expected.find(x=>x.id===r.id).high||r.delivery!=="P"&&r.collected!==0))return {status:"REJECTED"};
 const received=actual.rows.reduce((a,r)=>a+r.collected,0),cash=s.cash+received-actual.cost;
 const breach=actual.cost>p.upper||actual.cost<p.lower||actual.rows.some(r=>r.delivery==="P"&&r.collected<expected.find(x=>x.id===r.id).low);
 return {status:breach?"BOUND_BREACH":actual.rows.some(r=>r.delivery==="F")?"PARTIAL_OR_FAILED":"DELIVERED",received,cost:actual.cost,cash,net:received-actual.cost,primaryDelivered:actual.rows.find(r=>r.id==="primary").delivery==="P"};
}

function q(p={}){return {id:"q0",common:"P",low:"P",high:"P",probe:"P",verify:"P",lowCost:2,highCost:10,reserve:1,lowTime:1,highTime:2,pUpper:200,deadline:4,budget:20,...p}}

function job(id,patch={}){return {id,pool:"high",kind:"paid",gate:"P",fit:"P",cleanupProof:"P",ready:0,deadline:6,run:2,cleanup:1,power:1,cost:3,cashLow:8,cashHigh:8,...patch}}

function fixture(p={}){return {revision:1,capacity:{low:1,high:1,power:2},holds:[],requests:[q()],jobs:[job("paid"),job("credit",{kind:"credit",run:1,cost:2,cashLow:0,cashHigh:0})],reservation:"JOINT",jointProof:"P",adapt:2,cash:50,budget:50,primaryCash:15,minMission:1,...p}}

function oracle(s,policy){
 const q=s.requests[0],j=s.jobs[0],out=[],cap=residual(s);
 for(const m of ["H","L","C"]){
  if(policy==="KEEP"&&m!=="H")continue;
  const L=m!=="H",H=m!=="L",hs=m==="C"?q.lowTime:0;
  if(q.common!=="P"||q.verify!=="P"||m==="L"&&q.low!=="P"||H&&q.high!=="P"||m==="C"&&(q.low==="F"||q.probe!=="P"))continue;
  const end=(L?q.lowTime:0)+(H?q.highTime:0);
  const upper=(L?q.lowCost:0)+(H?q.highCost+q.reserve:0);
  if(end>q.deadline||upper>q.budget)continue;
  for(let start=-1;start<T;start++){
   const use=start>=0;
   if(use&&(policy!=="DUAL"||start<j.ready||start+j.run+j.cleanup>j.deadline||[j.gate,j.fit,j.cleanupProof].some(x=>x!=="P")))continue;
   if(policy==="DUAL"&&(use&&j.kind!=="paid"?1:0)<s.minMission)continue;
   const cost=upper+(policy==="DUAL"?s.adapt:0)+(use?j.cost:0);
   if(cost>s.cash||cost>s.budget)continue;
   let ok=true;
   for(let t=0;t<T;t++){
    const l=+(L&&t<q.lowTime),h=+(H&&t>=hs&&t<hs+q.highTime),a=+(use&&t>=start&&t<start+j.run+j.cleanup);
    if(l+a*+(j.pool==="low")>cap.low||h+a*+(j.pool==="high")>cap.high||l+h+a*j.power>cap.power)ok=false;
   }
   if(policy==="DUAL"&&s.reservation==="PEAK"&&(+L+ +(use&&j.pool==="low")>cap.low||+H+ +(use&&j.pool==="high")>cap.high||1+(use?j.power:0)>cap.power))ok=false;
   if(ok)out.push({net:s.primaryCash+(use?j.cashLow:0)-cost,cost});
  }
 }
 return out.sort((a,b)=>b.net-a.net||a.cost-b.cost);
}

function tests(){
 const c={menu:0,search:0,delta:0,holds:0,settlement:0,scenarios:0,invalid:0};
 for(const common of G)for(const low of G)for(const high of G)for(const probe of G)for(const verify of G){
  const m=menu(q({common,low,high,probe,verify})).map(p=>p.mode),ok=common==="P"&&verify==="P";
  eq(m.includes("L"),ok&&low==="P");eq(m.includes("H"),ok&&high==="P");eq(m.includes("C"),ok&&low!=="F"&&high==="P"&&probe==="P");c.menu++;
 }
 for(const power of [1,2,3])for(const high of [1,2])for(const mode of ["PEAK","JOINT"])for(const fit of G)for(const budget of [5,12,30])for(const price of [0,8])for(const pol of POL){
  const s=fixture({capacity:{low:1,high,power},jobs:[job("j",{fit,cashLow:price,cashHigh:price})],minMission:0,reservation:mode,budget}),v=solve(s,pol),o=oracle(s,pol);
  eq(v.known,o.length);eq(v.best?.netLower??null,o[0]?.net??null);eq(v.best?.upper??null,o[0]?.cost??null);c.search++;
 }
 for(let a=-2;a<=2;a++)for(let b=a;b<=2;b++)for(let x=-2;x<=2;x++)for(let y=x;y<=2;y++){
  const d=delta({netLower:a,netUpper:b},{netLower:x,netUpper:y}),all=[];
  for(let i=a;i<=b;i++)for(let j=x;j<=y;j++)all.push(j-i);
  eq(d.lo,Math.min(...all));eq(d.hi,Math.max(...all));eq(d.status,all.every(v=>v>0)?"STRICT_GAIN_BOUND":all.every(v=>v<0)?"STRICT_LOSS_BOUND":all.every(v=>v===0)?"TIE":"UNRESOLVED");c.delta++;
 }
 for(const expired of [false,true])for(const proof of G)for(const match of [false,true]){
  const s=fixture({holds:[{grant:"old",peak:{low:0,high:1,power:1},expired,release:{grant:match?"old":"other",proof}}]});
  eq(residual(s).high,match&&proof==="P"?1:0);c.holds++;
 }
 const s=fixture(),keep=solve(s,"KEEP").best,od=solve(s,"ODIIP").best,d=solve(s,"DUAL").best;
 eq(keep.upper,11);eq(od.upper,2);eq(d.upper,9);eq(d.n,2);eq(delta(keep,d).lo,10);eq(delta(od,d).lo,1);c.scenarios++;
 const sep=solve({...s,reservation:"PEAK"},"DUAL").best;eq(sep.n,1);eq(sep.upper,6);eq(delta(od,sep).hi,-4);c.scenarios++;
 eq(solve({...s,jointProof:"U"},"DUAL").status,"UNRESOLVED_JOINT");c.scenarios++;
 const idle=fixture({jobs:[],minMission:0});eq(delta(solve(idle,"ODIIP").best,solve(idle,"DUAL").best).hi,-2);c.scenarios++;
 const costly={...s,adapt:10};eq(delta(solve(costly,"ODIIP").best,solve(costly,"DUAL").best).hi,-7);c.scenarios++;
 const locked=fixture({holds:[{grant:"old",peak:{low:0,high:1,power:1},expired:true,release:null}]});eq(solve(locked,"DUAL").status,"NO_CERTIFIED_PLAN");eq(solve(locked,"ODIIP").best.upper,2);c.scenarios++;
 const noBase=fixture({requests:[q({id:"q0",low:"U",highTime:1}),q({id:"q1",low:"U",highTime:1})],jobs:[],minMission:0});eq(solve(noBase,"KEEP").status,"NO_CERTIFIED_PLAN");eq(solve(noBase,"ODIIP").best.primary.length,2);eq(delta(null,solve(noBase,"ODIIP").best).status,"NO_COMPARABLE_BASELINE");c.scenarios++;
 const cash=fixture({cash:5});eq(solve(cash,"KEEP").status,"NO_CERTIFIED_PLAN");eq(solve(cash,"DUAL").status,"NO_CERTIFIED_PLAN");c.scenarios++;
 const g=menu(q({low:"U",budget:12}));eq(g.some(x=>x.mode==="C"),false);eq(menu(q({low:"U"})).find(x=>x.mode==="C").worst,13);c.scenarios++;
 const share=fixture({capacity:{low:1,high:1,power:1},jobs:[job("j",{ready:0,deadline:2,run:1,cleanup:1})],minMission:0});const r=solve(share,"DUAL").best;eq(r.n,0);c.scenarios++;
 const ms=d.primary.map(x=>x.mode),st=s.jobs.map(j=>d.jobs.find(x=>x.id===j.id)?.start??null),subject=JSON.stringify([s,"DUAL",ms,st]);
 const actual={subject,cost:9,costProof:"P",rows:[{id:"primary",delivery:"P",collected:15,proof:"P"},{id:"paid",delivery:"P",collected:8,proof:"P"},{id:"credit",delivery:"P",collected:0,proof:"P"}]};
 eq(settlement(s,"DUAL",ms,st,actual).net,14);c.settlement++;
 const failed=copy(actual);failed.rows[1].delivery="F";failed.rows[1].collected=0;eq(settlement(s,"DUAL",ms,st,failed).status,"PARTIAL_OR_FAILED");eq(settlement(s,"DUAL",ms,st,failed).net,6);c.settlement++;
 const short=copy(actual);short.rows[1].collected=0;eq(settlement(s,"DUAL",ms,st,short).status,"BOUND_BREACH");c.settlement++;
 eq(settlement(s,"DUAL",ms,st,{...actual,cost:10}).status,"BOUND_BREACH");c.settlement++;
 eq(settlement(s,"DUAL",ms,st,{...actual,subject:"old"}).status,"REJECTED");c.settlement++;
 eq(settlement(s,"DUAL",ms,st,{...actual,rows:actual.rows.slice(1)}).status,"UNKNOWN");c.settlement++;
 const bogus=copy(actual);bogus.rows[2].collected=1;eq(settlement(s,"DUAL",ms,st,bogus).status,"REJECTED");c.settlement++;
 for(const a of [null,{...s,cash:null},{...s,holds:[{grant:"g",peak:{low:0,high:1,power:1},expired:true,release:null},{grant:"g",peak:{low:0,high:1,power:1},expired:true,release:null}]},{...s,jobs:[job("x",{kind:"credit"})]},{...s,requests:[]},{...s,capacity:{low:1,high:1}}]){eq(solve(a,"DUAL").status,"INVALID");c.invalid++}
 return c;
}

function parent(source,names){return Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {"+names.join(",")+"};"))()}

function bridge(sources){
 const O=parent(sources[0],["plans","fixture"]),C=parent(sources[1],["solve","fixture"]),A=parent(sources[2],["fixture","init","event","checked","activate","held"]),E=parent(sources[3],["economics"]);
 let n=0;
 for(const low of G)for(const high of G)for(const probe of G)for(const budget of [8,12,20]){
  const x=q({low,high,probe,budget}),p=O.plans(x).filter(a=>a.mode!=="A");
  eq(same(menu(x).map(({lower,...a})=>a).sort((a,b)=>asc(a.mode,b.mode)),p),true);n++;
 }
 // Reproduce the SDIEB X02 scope error using actual 06/07 parent functions.
 const x=O.fixture("x"),p=O.plans({...x,lowTime:2,highTime:2,deadline:4}).find(p=>p.mode==="C");
 const old=C.fixture();old.nodes=old.nodes.map(z=>({...z,power:1}));old.holds=[{node:"a",epoch:1,lo:2,hi:4}];old.power=Array(T).fill(1);old.jobs=[{...old.jobs[0],run:1,cleanup:1,deadline:2}];
 const raw=C.solve(old);eq(raw.jobs,1);
 const remaining=old.power.map((v,t)=>v-(p.low.includes(t)?1:0)),guard=C.solve({...old,power:remaining});eq(guard.jobs,0);
 eq(raw.power.map((v,t)=>v+(p.low.includes(t)?1:0)).some((v,t)=>v>old.power[t]),true);
 const c=A.fixture(1,12),e=c.approved[0];let st=A.activate(c,A.init(c),e);st=A.checked(c,st,{type:"TICK",now:e.end});
 eq(A.held(st,c,"gpu-a"),1);eq(A.held(st,c,"power"),1);
 const s=fixture({holds:[{grant:"old",peak:{low:0,high:A.held(st,c,"gpu-a"),power:A.held(st,c,"power")},expired:true,release:null}]});eq(residual(s).high,0);eq(solve(s,"DUAL").status,"NO_CERTIFIED_PLAN");
 const econ=E.economics({fixedUpper:12,reasonLower:5,reuseUpper:1,demandLower:4,horizon:8});eq(econ.status,"CERTIFIED");eq(econ.first,4);
 return {odiip:n,car:1,lifetime:1,recipe:1,groups:n+3,x02:{raw:raw.power,low:p.low,remaining,backfillBefore:raw.jobs,backfillAfter:guard.jobs}};
}

console.log(tests());
```

| 檢查項目 | 通過分組案例 |
| --- | ---: |
| ODIIP 五維門檻 | 243 |
| 聯合候選與獨立時隙 oracle | 648 |
| 增量區間及具體差值核對 | 225 |
| 過期／grant／靜止剩餘守恆 | 12 |
| 實際交付與收款收據反例 | 7 |
| 合成經濟及容量情境 | 10 |
| 非法資料拒絕 | 6 |
| 本篇合計 | 1151 |
| 固定父篇橋接 | 84 |

以上為分組（可能重疊）規格檢查，不是市場樣本、實機 GPU、實際收款、真實資源交還或保證投資報酬。主程式及父來源橋接於隔離 JavaScript 執行，未運行實際 Node CLI 或付費服務。

## 8. 後續工程、觀測及研究邊界

本輪自主選定固定六時隙、三個資源身份、最多三個原服務與三個其他工作、固定開始規則、完整交付下界目標、PEAK 與有強前提 JOINT、非付費使命約束、先支出後收款及保守結算。不將未知證據視為可用容量，不假定模型能預知需求或自行授權支出，不將 HDSCF-08 技術資格提升為經濟實證。未建真實硬體適配、分布式資源交易、精度／通信 benchmark、可信物理靜止或完整供應商財務資料。SDIEB H1a～d、I1/I2 及全部現實觀測仍未判定；AIDCC G1/G2 與 HDSCF 跨域部署門檻仍阻斷。既有 Runtime、AIDCC、SDIEB 及前篇不變。

未來觀測至少分列：原服務固定需求及同契約交付、低階充分性及實際回退、各池實際峰值及未釋放時間、其他用途技術適配及完整準備清理費、外部有權需求與新收款、非付費使命及機會成本、完整資本和流動性負擔。用既有 SDIEB-09 M01～M12 作上位索引，建立同期間、同服務契約、同資產及權威的對照；禁止將合成行數當真實需求，禁止只報成功案例。對供應商的實際方案宜從經授權的小型研究配額、離峰批次與明示成本上限開始，若資源隔離、交還、品質或經濟證據不足即停止；本篇不進行洽談、採購、招募或申請外部帳號。

下一輪 HDSCF-10｜分階段工程原型及效能基準：將適合的固定工作負載、已核定分解、固定求解、跨世代收據及成本計量接入有限本機實作。保留 AIDCC-12 前綴和負控制，選擇真正有可分解計算量的負載，採同結果、同精度與合理單機基線。若缺乏授權雙主機、物理 GPU 或可信 G1/G2，標記 NOT_RUN，不把本機多程序或合成網路升格為跨洲實證。

## 9. 來源與追溯

- HDSCF-00～08 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/4100f8a6506d2d904cb5a0467ed6b45fc1dc2d52/research/HDSCF
- SDIEB-00～09 固定結案：https://github.com/EveMissLab/Frontier-Scaling-Lab/tree/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb
- AIDCC-00～12 固定結案：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC

本輪為既有固定研究的形式化耦合，未新增外部市場檢索或重新驗證全部父篇文獻，未完成同行評審、產業觀測或安全審計。

**真正值得開放的研究算力，不是帳面上看起來沒有被使用的資產，而是在原有承諾、物理守恆及完整代價都得到證明之後，仍然可以被另一個問題合法使用的那一份能力。**
