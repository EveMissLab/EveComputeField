# HDSCF-08｜智能規劃、最低充分介入與方案沉澱：可撤銷的計算構成能力

- English: Intelligent Planning, Minimum Sufficient Intervention and Reusable Constitution Capabilities
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限候選路由、版本資格、經濟判準及介入生命週期；非已部署智能控制面
- Canonical source: research/HDSCF/HDSCF-08.md
- 父篇：HDSCF-07，commit c0353c2d1decc5c556e34e0dc931aa48cba5bb69，blob 3b98dad2f54b7d45ef5a18f8bd842542bbbf3072

## 摘要

HDSCF-00～07 建立由問題分割、物理資源、通信、有限聯合配置、權威保留、失效重構至全域證據的候選計算構成架構。本篇研究可重用的構成方法，而非永久保存一次租約：將已核定有限 profile 與確定性方案規則登錄成不可變版本，以獨立排程 oracle 核對適用域，分離技術資格、經濟晉升、依賴撤銷及每次調用。先用有效已核定能力，再用獲准的固定求解器；只有未閉合的規劃缺口且具規劃權限及硬上限時，才接受有界模型候選。以 W0/W1/W2 區分本次 execution 的模型參與，另記全場累積規劃額度。以最壞支出占額、停止、所有權威閉合及新 execution 拒絕舊候選。實際執行有限模型、固定父篇 04/07 與 AIDCC-10 的共同子域核對；沒有調用 LLM、真實硬體、取得租約、證明模型自我改進或測量效能。

## 1. 計算構成能力不是一次計算配置

AIDCC-01 將 W0 定義為無模型參與、W1 為模型先規劃再退出、W2 為有界重新介入；不是智能高低等級，也不等同 CPU/GPU 或 R/C/D/H/A 選路。傳統求解器可以有高度複雜的搜索而仍屬 W0。HDSCF-04 的精確有限枚舉、05 的資源權威、06 的靜止與重構、07 的結果 verifier 均不必由語言模型持續參與。只有存在其確定性能力不能閉合的規劃或語義問題，才考慮模型；本篇假設原意圖已核定，僅研究規劃缺口，不處理自然語言消歧。

W3C PROV-DM 已分別描述 entity、activity、agent 與 derivation [R1]，可作來源追溯的工程背景。AIDCC-10 已研究有限功能資格、攤提及撤銷 [R4]。本篇不宣稱發明版本化工作流、證據快取、確定性排程或 provenance，研究增量是把構成方法的版本、原問題、依賴、資源快照與當期交易繫結。來源追溯不是語義正確或使用授權的充分證據。

| 可沉澱對象 | 可重用內容 | 不得繼承的權利 |
| --- | --- | --- |
| 問題分解 | 有限適用域內的等價證書及編譯規則 | 新輸入、資料使用權 |
| 資源構成 | 經核定的設備 profile、路徑選擇方法 | 舊容量、舊 grant、舊 epoch |
| 執行程序 | 已核定運算子、固定工作流、停止契約 | 舊 attempt 及物理狀態 |
| 驗證與合併 | verifier 版本、數值及證據政策 | 未核定的新輸出、已撤銷證據 |
| 經濟證據 | 固定口徑、需求窗、成本界與反例 | 新支出許可 |

能力庫應儲存方法、適用域、依賴、來源與已知反例；不能把上一次成功執行的物理計算機當作下一次仍可用的資源。UFA 是候選功能沉澱目標；本輪沒有讀取私有 UFA 實作或修改其正典。RSI/RAI 只涉及工作流選擇及可重用能力層的候選改進，不是模型權重、架構或通用智能已自我提升的證明。

## 2. 固定有限適用域與資格證明

本輪將 04 的兩區塊 fixture 固定為有限候選族：x 只在 A 計算，時間 3、成本 2；y 可於 A 執行（時間 l、成本 2）或 B（時間 r、成本 5），傳輸量 1、速率 1、非序列化時間 g、傳輸費 1。共享資源與緩衝在此 fixture 已給定足夠，兩工作為相依非搶占，沒有其他競爭。基準：

$$
T_A=3+l,\quad C_A=4,\qquad T_B=4+g+r,\quad C_B=8.
$$

profile 含已核定契約、input snapshot、policy、verifier、backend、catalog revision、時間及預算、局部適配與跨域權限 P/F/U。所有數值與成本為合成單位，時間只覆蓋此 fixture 固定規劃，非真實資料中心性能。上游 04 原 solver 與獨立時間窗枚舉作對照。局部直接成本不因無模型而變成零。F 或確定界違反使候選不准入；U 保留未知。沒有合格候選不代表物理世界無解。可行菜單的排序先時間再成本；若模型只提出可行方案，不能宣稱最優。

候選規則為 local、remote、adaptive（三者皆為受信固定函數，不允許輸入可執行任意程式）；前兩者各選固定策略，adaptive 依有限已認證菜單選最佳。登錄版本含 rule、明示有限 profile 清單、政策、到期時點、父版本及固定 manifest 的完整依賴。profile 正規鍵保留所有已列欄位；不從相同任務名稱推斷版本、預算、精度或輸入等價。本輪能力適用域是有限列舉清單，而不是由隨機樣本推得所有未見 profile。

令 $D_v$ 為版本 v 的有限域，$F_v(p)$ 為確定性規則，$O(p)$ 為可靠獨立參考求解器在固定候選集上的結果（或沒有已認證候選的 NONE）：

$$
Q(v)=1\Longleftrightarrow \forall p\in D_v,\ F_v(p)=O(p).
$$

**命題 08-A（有限域方案資格）。** 在原契約、實作、verifier、資源／成本模型及依賴版本完全相同、域完整枚舉且 oracle 可靠的前提下，資格通過可推出所有域內 profile 的規則符合參考菜單選擇。證明：任一域內 profile 已逐項驗證，由確定性及不變條件得到同一結果。這不保證域外、未知資源、真實成本或任意分割的最優性。NONE 只表示該有限已認證菜單沒有候選，不能推為全域無解。

每個新調用仍須重新計算有效 profile（包括剩餘預算）、確認所有版本／依賴、權限及容量，並重新驗證具體方案。資格不代替 05 的完整資源保留，亦不代替 07 的結果驗證。有限 oracle 可與原規則同等昂貴；不主張節省實際時間。

## 3. 版本晉升、經濟與撤銷

版本 PROPOSED→QUALIFIED 或 REJECTED，技術資格與部署經濟獨立。PROMOTE 要求 live、獨立資格紀錄、已核定經濟證據；後續同族版本需父版本曾晉升、包含父 profile 域，且在相同契約範圍重新核對。回滾只允許已晉升、當前仍有效的較舊版本，保持原適用域；不清除撤銷，不自動擴張。active 只是選擇指標，不是 dispatch permit。

對固定建置成本上界 $F_U$、每次重新規劃總成本下界 $r_L$、每次重用總成本上界 $c_U$，若 $d=r_L-c_U>0$，則嚴格節省的最小請求數

$$
N_*=\lfloor F_U/d\rfloor+1.
$$

須有可靠需求下界 $N_L\geq N_*$，且 $N_L$ 不大於資格窗可服務的請求數。沿 AIDCC-10，因 $Nd>F_U$ 可移項得 $F_U+Nc_U<Nr_L$。比較必須同語義、同證據、同交付與完整成本；無可靠需求、成本界或期限時保持 UNPROVEN。例 F=12、r=5、c=1，嚴格交叉點 4；需求下界只有 3 時，即使技術已通過仍不晉升。已沉澱的研究可以保存，不代表已生產部署。本輪以固定合成經濟證據驗證算術，不估算企業投資報酬。

依賴圖固定 DAG：root-v1 為共同根，local/remote/verifier 依賴它，solver 依賴兩策略；manifest 明示每個 rule 所需根。live 檢查全部傳遞依賴、版本及政策有效性。撤銷不可反轉。

**命題 08-B（撤銷閉包及回滾隔離）。** 若所有准入及回滾均檢查可信依賴閉包，撤銷集合只能增加，則撤銷依賴後，其任一傳遞依賴版本不能因切換 active 指標恢復新調用資格。證明：對任一包含被撤銷依賴的版本，live 的合取至少一項為假；切換指標不改變該依賴或撤銷狀態。此不保證已派送的遠端工作停止；須按 05/06 另行 fence、可信靜止及釋放。若撤銷揭示過去結果的證據無效，應另發可追溯撤回或更正，本輪不實作該流程。

## 4. 最低充分介入：W0、W1、W2 的因果邊界

先核對已批准意圖及當前六維門檻 S/E/V/P/B/T。本輪門檻為外部已核定上下文（允許的計算與驗證器、資源及停止條件），不是預先證明任意候選可行；具體方案仍需獨立檢查。任何 F 拒絕，U 等待可信證據。未授權的資源、資料或 verifier 不可透過要求模型「想辦法」取得。本輪只允許原語義已確定的規劃缺口。真實消歧需另有受權流程。

    current authorized context
      -> live qualified recipe matching effective profile -> W0 candidate
      -> otherwise approved deterministic solver -> W0 candidate / no certified plan
      -> only if solver path unavailable and planning gap authorized
           reserve bounded planning cost and one call opportunity
           -> externally supplied constrained proposal (W1 or W2)
           -> independent candidate check
      -> current scope + fresh reservation + worst budget check
      -> ACTIVE candidate execution
      -> independent result proof or STOP
      -> all authorities closed before a new execution

本輪 W0 優先能力庫，未匹配時用獲准且有效的 fixed solver。若完整有限 solver 已知無認證解或有未知，不因該結果自動呼叫模型。只有固定規劃路徑未獲准或不可用、外部已明示 PLAN 缺口、規劃權利 P、可用額度足夠才發出 PLAN_NEEDED。模型候選只能選 local/remote，不能修改目錄、策略、硬限制、證據或原契約。實際並未調用模型；ASK 代表一次合成規劃請求的額度消耗，OFFER 是外部測試 fixture 提供的選擇。接受 OFFER 只證明有限可行性，不宣稱其最佳。此 toy domain 的 verifier 可直接比較兩策略，故真實系統應優先採固定算法；不能以人工禁止固定路徑製造實際模型必要性的證據。

每次 execution 獨立標 W0/W1/W2：先規劃再退出的首次受權規劃為 W1；先前已存在 ACTIVE execution、停止且全部權威 CLOSED，新的 execution 又需規劃時標 W2；即使新世代 W0，整個計算場仍可能曾使用模型。沒有自動 W2 升級，也不在 ACTIVE 中讓模型直接修訂計畫。模型退出不等同控制權威退出。規劃後的完整執行、數值驗證、清理都需固定契約或已核定執行器，本篇只測抽象准入與結果標記。

## 5. 硬額度、當期繫結與重構

令場層總硬預算 B、最多規劃請求 M，累積已占最壞費用 Q、規劃計數 m。本輪不退款，ASK 先占額，ADMIT 另占核定執行費，拒絕不改狀態；有效 profile 的 budget 取當次限制與剩餘場額度之最小。規劃成本在此只是一個合成最壞費用，不是測得 token、時間或 API 價格。執行成本須涵蓋完整交易、失敗、驗證及清理；本輪 fixture 假定已列費用即其上界，非真實部署估計。真實模型時限、呼叫上限、網路、資源扣額、退款及跨域交易須另由外部不可繞過權威執行。

$$
0\leq Q\leq B,\qquad 0\leq m\leq M.
$$

**命題 08-C（介入額度及執行身份隔離）。** 在不可變可信場狀態、單調且唯一 execution/epoch、原子檢查與增加、所有請求必經控制器前提下，ASK 僅在剩餘額度及次數足夠時增加 Q、m；ADMIT 僅在剩餘額度足夠、當期 scope、profile、目錄／registry revision、候選及新保留均核對通過時增加 Q。其他事件不減 Q 或 m，故歸納保持上述界。重送不能增加一個已離開相應狀態的事件，也不能冒用舊候選。停止不釋放物理資源；只有外部全部權威已閉合才能開下一世代。不證明真實資源交易的原子性、分散式活性、跨重啟唯一性或後端實際成本不超界。

本輪以普通 JSON 串行快照繫結候選 ticket：當期 q、有效 profile、registry revision、策略、模式及版本。任何版本時間、政策、撤銷、目錄或當期權威 snapshot 變化，須重新核對；即使數值結果相同也不接受原 ticket。registry revision 每次成功修改均增加，是保守的全量失效策略，可能拒絕無關變更；尚未實作更細的依賴版本向量。ADMIT 的 reservation=P、CLOSE 的 allAuthorities=P 及 RESULT 的 verdict=P 皆為外部已核定合成事件，不是本篇能簽發租約、驗證靜止或數值真實性的機制。RESULT 只保存外部精確證據的執行身份，未實作結果內容的真正持久封存。正式接入須先以 05、06、07 的完整實際證據作來源，不能讓 planner 自行提供 P。

## 6. 正反例、固定父篇對照與研究結果

固定 p（lag=1、local=4、remote=1、deadline=8、budget=12）選遠端，時間 6、成本 8；lag=3 則選本地，時間 7、成本 4。已核定 adaptive 版本的重用不需新合成規劃呼叫，但 input、catalog、budget、deadline、適配或 transfer 改變，不能直接命中既有有限 profile；若固定 solver 有效，則重新 W0 求解。失去 verifier 不能以模型替代；已撤銷的共享依賴也不能透過 rollback 恢復。

合成有界 W1/W2 例：總預算 20、最多 2 次 ASK、每次規劃費 2。第一次 W1 規劃費 2、局部方案費 4，累積 6；STOP 且全部權威 CLOSED 後新 execution，第二次 W2 規劃費 2、遠端方案費 8，累積 16；第三次即使還有 4 預算仍因規劃次數達上限拒絕。沒有真實模型、資源或費用；不推論 W2 比全重算快。若在第二次 OFFER 前失聯或 scope 改變，原 ticket 不得派送。已封存成功的場不開新 execution；實際成果撤回或獨立新任務另立契約。

| 反例 | 本輪處理 |
| --- | --- |
| 固定 local 規則在含更快遠端的域 | 技術資格 REJECTED |
| 技術通過但需求下界不足 | 不晉升 |
| 新 profile 未列入能力域 | 不沿用舊計畫；固定求解或保持未閉合 |
| 共同根撤銷 | 回滾也不恢復資格 |
| 當期授權 U、舊 ticket、缺少全域保留 | 不准入 |
| 已有完整固定求解器但沒有可行解 | 不自動激發模型 |
| 模型候選錯 scope 或任意程式 | 拒絕 |
| 規劃／執行已占額 | 失敗不重置 |
| 上世代未全權威 CLOSED | 不開始下一世代 |
| AUDITED 結果欲當 EXACT | 不准入 |

固定父來源 blob（依序 04、07、AIDCC-10）：

- 3b98de384fc7ba667ced2c8c24f9c05e20820871
- 3b98dad2f54b7d45ef5a18f8bd842542bbbf3072
- 3c94a481b2303acca7c0b4e6c612bfcbf317882c

本輪實際抽取 04 的 fixture、solve、inspect；36 組完全已知的時間與預算 profile 對照最優時間、成本、設備數及原檢查器。07 原始精確 DAG 模型及 classGate 核對 exact 與 audited 之別。AIDCC-10 economics 原函數 12 組逐值比對；不是完整 AIDCC/HDSCF 生產介面。固定資料中的模型回覆、資源權威、經濟需求與 verifier 旗標均是合成受信前提。未將前篇任何局部 PASS 擴大為全鏈部署證書。

## 7. 可重播有限參考模型

程式接受普通、嚴格解碼、不可變的受信資料。固定 profile 使用 1～8 時間窗、兩設備、兩工作區塊；版本數最多八、每版本最多 256 個明示 profile，場最多四世代；測試 session 的 budget/cap 由可信測試初始化，不是外部任意資料驗證器。獨立 oracle 逐開始時間、通信時間枚舉。state reducer 為串行純函數，拒絕返回 null；測試輸出僅表示有限判準。bridge(sources) 需先核對固定父 blob，動態抽取原稿的受信 JavaScript，不得用於任意第三方文本。

```javascript
const G=["P","F","U"],GATES=["S","E","V","P","B","T"],RULES=["local","remote","adaptive"],DEPS={"root-v1":[],"verifier-v1":["root-v1"],"local-v1":["root-v1"],"remote-v1":["root-v1"],"solver-v1":["local-v1","remote-v1"]},MANIFEST={"local":["verifier-v1","local-v1"],"remote":["verifier-v1","remote-v1"],"adaptive":["verifier-v1","solver-v1"]};
function eq(a,b,msg=""){if(a!==b)throw Error("ASSERT "+msg+" "+String(a)+" != "+String(b))}

function copy(x){return JSON.parse(JSON.stringify(x))}

function same(a,b){return JSON.stringify(a)===JSON.stringify(b)}

function own(x,k){return Object.prototype.hasOwnProperty.call(x,k)}

function rec(x,k){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===k.length&&k.every(y=>own(x,y))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>own(a,i)).every(Boolean)}

function nat(n,max){return Number.isSafeInteger(n)&&n>=0&&n<=max}

function id(s){return typeof s==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(s)}

function uniq(a){return new Set(a).size===a.length}

function profile(p={}){
 return {contract:"trusted-demo",input:"snapshot-v1",policy:"policy-v1",verifier:"exact-v1",backend:"backend-v1",catalog:1,lag:1,local:4,remote:1,deadline:8,budget:12,localFit:"P",remoteFit:"P",transfer:"P",...p};
}

function validProfile(p){
 return rec(p,Object.keys(profile()))&&p.contract==="trusted-demo"&&id(p.input)&&id(p.policy)&&p.verifier==="exact-v1"&&p.backend==="backend-v1"&&nat(p.catalog,1000)&&p.catalog>0&&nat(p.lag,3)&&[2,3,4].includes(p.local)&&[1,2,3].includes(p.remote)&&nat(p.deadline,8)&&p.deadline>0&&nat(p.budget,12)&&[p.localFit,p.remoteFit,p.transfer].every(g=>G.includes(g));
}

function pk(p){return JSON.stringify(Object.keys(profile()).map(k=>p[k]))}

function candidate(p,kind){
 if(!validProfile(p)||!["local","remote"].includes(kind))return null;
 const time=kind==="local"?3+p.local:4+p.lag+p.remote,cost=kind==="local"?4:8,gs=kind==="local"?[p.localFit]:[p.remoteFit,p.transfer];
 return {kind,time,cost,status:time>p.deadline||cost>p.budget||gs.includes("F")?"F":gs.includes("U")?"U":"P"};
}

function compare(a,b){return a.time-b.time||a.cost-b.cost||(a.kind<b.kind?-1:a.kind>b.kind?1:0)}

function best(p){
 const a=["local","remote"].map(k=>candidate(p,k));
 return {best:a.filter(x=>x.status==="P").sort(compare)[0]||null,unresolved:a.filter(x=>x.status==="U").length};
}

function rule(p,k){return k==="adaptive"?best(p).best?.kind||"NONE":candidate(p,k)?.status==="P"?k:"NONE"}

function oracle(p){
 const a=[];
 for(const k of ["local","remote"]){
  const dur=k==="local"?p.local:p.remote,cost=k==="local"?4:8,g=k==="local"?p.localFit:[p.remoteFit,p.transfer].every(x=>x==="P")?"P":"F";
  if(g!=="P"||cost>p.budget)continue;
  for(let i=0;i+3<=p.deadline;i++)for(let j=0;j+dur<=p.deadline;j++){
   if(k==="local"){if(j>=i+3)a.push({kind:k,time:j+dur,cost,status:"P"})}
   else for(let z=i+3;z+1+p.lag<=j;z++)a.push({kind:k,time:j+dur,cost,status:"P"});
  }
 }
 a.sort(compare);return a[0]||null;
}

function registry(){return {revision:1,now:0,policy:"policy-v1",revoked:[],versions:[],active:null}}

function depLive(r,k,seen=[]){return own(DEPS,k)&&!seen.includes(k)&&!r.revoked.includes(k)&&DEPS[k].every(x=>depLive(r,x,[...seen,k]))}

function ruleLive(r,k){return RULES.includes(k)&&MANIFEST[k].every(d=>depLive(r,d))}

function economics(e){
 if(!rec(e,["fixedUpper","reasonLower","reuseUpper","demandLower","horizon"])||!Object.values(e).every(x=>nat(x,1000000))||e.demandLower>e.horizon)return {status:"REJECTED",first:null};
 const d=e.reasonLower-e.reuseUpper;
 if(d<=0)return {status:"UNPROVEN",first:null};
 const first=Number(BigInt(e.fixedUpper)/BigInt(d)+1n);
 return {status:first<=e.demandLower?"CERTIFIED":"UNPROVEN",first};
}

function version(r,n){return nat(n,r.versions.length)&&n>0?r.versions[n-1]:null}

function live(r,v){return !!v&&!v.revoked&&v.status==="QUALIFIED"&&v.d.policy===r.policy&&r.now<v.d.until&&ruleLive(r,v.d.rule)&&v.evidence?.subject===JSON.stringify(v.d)&&v.evidence.checked===v.d.domain.length&&v.evidence.bad.length===0}

function regStep(old,a){
 if(!a||typeof a!=="object")return null;
 const r=copy(old),done=()=>{r.revision++;return r};
 if(a.type==="REGISTER"){
  const d=a.d;
  if(!rec(a,["type","d"])||!rec(d,["version","parent","rule","domain","policy","until"])||d.version!==r.versions.length+1||d.version>8||d.parent!==(d.version===1?null:r.active)||d.version>1&&!version(r,d.parent)||!RULES.includes(d.rule)||!dense(d.domain,1,256)||!d.domain.every(p=>validProfile(p)&&p.policy===d.policy)||!uniq(d.domain.map(pk))||d.policy!==r.policy||!nat(d.until,30)||d.until<=r.now)return null;
  r.versions.push({d:copy(d),status:"PROPOSED",evidence:null,revoked:false,promoted:false});return done();
 }
 if(a.type==="TICK"){if(!rec(a,["type","now"])||!nat(a.now,30)||a.now<=r.now)return null;r.now=a.now;return done()}
 if(a.type==="POLICY"){if(!rec(a,["type","policy"])||!id(a.policy)||a.policy===r.policy)return null;r.policy=a.policy;return done()}
 if(a.type==="REVOKE_DEP"){if(!rec(a,["type","dependency"])||!own(DEPS,a.dependency)||r.revoked.includes(a.dependency))return null;r.revoked.push(a.dependency);return done()}
 const v=version(r,a.version);if(!v)return null;
 if(a.type==="QUALIFY"){
  if(!rec(a,["type","version"])||v.status!=="PROPOSED"||v.revoked||v.d.policy!==r.policy||v.d.until<=r.now||!ruleLive(r,v.d.rule))return null;
  const bad=v.d.domain.filter(p=>rule(p,v.d.rule)!==(oracle(p)?.kind||"NONE")).map(pk);
  v.evidence={subject:JSON.stringify(v.d),checked:v.d.domain.length,bad};v.status=bad.length?"REJECTED":"QUALIFIED";return done();
 }
 if(a.type==="PROMOTE"){
  if(!rec(a,["type","version","econ"])||!live(r,v)||v.promoted||economics(a.econ).status!=="CERTIFIED")return null;
  if(v.d.parent!==null){const p=version(r,v.d.parent);if(!p?.promoted||r.active!==v.d.parent||!p.d.domain.every(x=>v.d.domain.some(y=>pk(x)===pk(y))))return null}
  v.promoted=true;r.active=v.d.version;return done();
 }
 if(a.type==="REVOKE"){if(!rec(a,["type","version"])||v.revoked)return null;v.revoked=true;return done()}
 if(a.type==="ROLLBACK"){if(!rec(a,["type","version"])||!v.promoted||!live(r,v)||r.active===null||v.d.version>=r.active)return null;r.active=v.d.version;return done()}
 return null;
}

function approved(r,ruleName,domain,econ={fixedUpper:12,reasonLower:5,reuseUpper:1,demandLower:4,horizon:8}){
 const d={version:r.versions.length+1,parent:r.active,rule:ruleName,domain,policy:r.policy,until:20};
 for(const a of [{type:"REGISTER",d},{type:"QUALIFY",version:d.version},{type:"PROMOTE",version:d.version,econ}]){r=regStep(r,a);if(!r)return null}
 return r;
}

function request(epoch=1,p=profile(),extra={}){return {execution:"exec-"+epoch,epoch,profile:p,gates:Object.fromEntries(GATES.map(g=>[g,"P"])),fixed:true,planGate:"P",gap:"PLAN",planCost:2,...extra}}

function requestOK(q){return rec(q,["execution","epoch","profile","gates","fixed","planGate","gap","planCost"])&&id(q.execution)&&nat(q.epoch,4)&&q.epoch>0&&validProfile(q.profile)&&rec(q.gates,GATES)&&GATES.every(g=>G.includes(q.gates[g]))&&typeof q.fixed==="boolean"&&G.includes(q.planGate)&&["PLAN","NONE"].includes(q.gap)&&nat(q.planCost,12)&&q.planCost>0}

function session(budget=30,cap=2){return {budget,cap,committed:0,calls:0,used:[],epoch:0,phase:"IDLE",q:null,ticket:null,call:null,hadDispatch:false,mode:null,sealed:null}}

function effective(s){return {...s.q.profile,budget:Math.min(s.q.profile.budget,s.budget-s.committed)}}

function gates(q){return GATES.some(g=>q.gates[g]==="F")?"F":GATES.some(g=>q.gates[g]==="U")?"U":"P"}

function admissionContext(r,q){return q.profile.policy===r.policy&&gates(q)==="P"&&depLive(r,"verifier-v1")}

function ticket(r,s,kind,mode,version=null){return {subject:JSON.stringify(s.q),profile:pk(effective(s)),revision:r.revision,kind,mode,version}}

function route(r,s){
 if(s.phase!=="OPEN")return {status:"WRONG_PHASE"};
 if(gates(s.q)==="F")return {status:"REJECTED"};
 if(!admissionContext(r,s.q))return {status:"WAIT_EVIDENCE"};
 const p=effective(s),v=version(r,r.active);
 if(live(r,v)&&v.promoted&&v.d.domain.some(x=>pk(x)===pk(p))){
  const k=rule(p,v.d.rule);
  if(k!=="NONE"&&candidate(p,k).status==="P")return {status:"READY",ticket:ticket(r,s,k,"W0",v.d.version)};
 }
 if(s.q.fixed&&ruleLive(r,"adaptive")){
  const a=best(p);return a.best?{status:"READY",ticket:ticket(r,s,a.best.kind,"W0")}:{status:a.unresolved?"WAIT_EVIDENCE":"NO_CERTIFIED_PLAN"};
 }
 if(s.q.gap!=="PLAN"||s.q.planGate!=="P")return {status:"WAIT_EVIDENCE"};
 if(s.calls>=s.cap||s.committed+s.q.planCost>s.budget)return {status:"PLAN_LIMIT"};
 return {status:"PLAN_NEEDED"};
}

function step(r,old,a){
 if(!a||typeof a!=="object")return null;
 const s=copy(old);
 if(a.type==="OPEN"){
  const q=a.q;
  if(!rec(a,["type","q"])||!requestOK(q)||!["IDLE","CLOSED"].includes(s.phase)||s.sealed!==null||q.epoch!==s.epoch+1||s.used.includes(q.execution))return null;
  s.q=copy(q);s.epoch=q.epoch;s.used.push(q.execution);s.phase="OPEN";s.ticket=null;s.call=null;s.mode=null;return s;
 }
 if(a.type==="ROUTE"){
  if(!rec(a,["type"]))return null;const v=route(r,s);
  if(v.status!=="READY")return null;s.ticket=v.ticket;s.mode="W0";s.phase="PROPOSED";return s;
 }
 if(a.type==="ASK"){
  if(!rec(a,["type"])||route(r,s).status!=="PLAN_NEEDED")return null;
  s.committed+=s.q.planCost;s.calls++;s.mode=s.hadDispatch?"W2":"W1";s.call={id:s.q.execution+":call:"+s.calls,subject:JSON.stringify(s.q),profile:pk(effective(s)),revision:r.revision};
  s.phase="WAIT_PROPOSAL";return s;
 }
 if(a.type==="OFFER"){
  if(!rec(a,["type","call","kind"])||s.phase!=="WAIT_PROPOSAL"||!same(a.call,s.call)||s.call.revision!==r.revision||s.call.profile!==pk(effective(s))||!admissionContext(r,s.q)||!["local","remote"].includes(a.kind)||!ruleLive(r,a.kind)||candidate(effective(s),a.kind).status!=="P")return null;
  s.ticket=ticket(r,s,a.kind,s.mode);s.phase="PROPOSED";return s;
 }
 if(a.type==="ADMIT"){
  // current is a fresh authority snapshot. P is an externally established full reservation proof.
  if(!rec(a,["type","current","ticket","reservation"])||s.phase!=="PROPOSED"||!same(a.current,s.q)||!same(a.ticket,s.ticket)||a.reservation!=="P"||a.ticket.revision!==r.revision||a.ticket.subject!==JSON.stringify(s.q)||a.ticket.profile!==pk(effective(s))||!admissionContext(r,s.q)||!ruleLive(r,a.ticket.kind))return null;
  if(a.ticket.version!==null){const v=version(r,a.ticket.version);if(!live(r,v)||!v.promoted||r.active!==v.d.version||!v.d.domain.some(x=>pk(x)===pk(effective(s)))||rule(effective(s),v.d.rule)!==a.ticket.kind)return null}
  const x=candidate(effective(s),a.ticket.kind);if(x.status!=="P"||s.committed+x.cost>s.budget)return null;
  s.committed+=x.cost;s.hadDispatch=true;s.phase="ACTIVE";return s;
 }
 if(a.type==="RESULT"){
  if(!rec(a,["type","subject","evidence","verdict"])||s.phase!=="ACTIVE"||a.subject!==JSON.stringify(s.q)||a.evidence!=="EXACT_IN_SCOPE"||a.verdict!=="P"||!admissionContext(r,s.q)||s.ticket.revision!==r.revision)return null;
  // Result identity, not physical quiescence. External exact verifier carries the actual result.
  s.sealed={execution:s.q.execution,subject:a.subject,evidence:a.evidence};s.phase="STOPPING";return s;
 }
 if(a.type==="STOP"){
  if(!rec(a,["type"])||!["OPEN","WAIT_PROPOSAL","PROPOSED","ACTIVE"].includes(s.phase))return null;
  s.phase="STOPPING";return s;
 }
 if(a.type==="CLOSE"){
  if(!rec(a,["type","subject","allAuthorities"])||s.phase!=="STOPPING"||a.subject!==JSON.stringify(s.q)||a.allAuthorities!=="P")return null;
  s.phase="CLOSED";return s;
 }
 return null;
}

function must(r,s,a){const n=step(r,s,a);if(n===null)throw Error("STEP "+a.type);eq(n.committed<=n.budget,true);eq(n.calls<=n.cap,true);eq(n.committed>=s.committed,true);return n}

function regMust(r,a){const n=regStep(r,a);if(n===null)throw Error("REG "+a.type);return n}

function runW0(r,q,budget=30){let s=must(r,session(budget),"OPEN"===q.type?q:{type:"OPEN",q});s=must(r,s,{type:"ROUTE"});return s}

function admit(r,s){return {type:"ADMIT",current:s.q,ticket:s.ticket,reservation:"P"}}

function tests(){
 const counts={menu:0,gate:0,economics:0,registry:0,scope:0,lifecycle:0,invalid:0};
 // Finite truth and independent schedule enumeration, including unknown eligibility.
 for(let lag=0;lag<=3;lag++)for(const local of [2,4])for(const remote of [1,3])for(const deadline of [5,7,8])for(const budget of [3,4,8,12])for(const fit of G)for(const tr of G){
  const p=profile({lag,local,remote,deadline,budget,remoteFit:fit,transfer:tr});
  eq(same(best(p).best,oracle(p)),true);counts.menu++;
 }
 const p=profile(),p2=profile({lag:3}),r=approved(registry(),"adaptive",[p,p2]);eq(!!r,true);
 for(let i=0;i<3**6;i++){
  let z=i;const gs={};for(const g of GATES){gs[g]=G[z%3];z=Math.floor(z/3)}
  const q=request(1,p,{gates:gs}),s=must(r,session(),{type:"OPEN",q}),v=route(r,s),g=Object.values(gs);
  eq(v.status,g.includes("F")?"REJECTED":g.includes("U")?"WAIT_EVIDENCE":"READY");counts.gate++;
 }
 for(const f of [0,12,20])for(const a of [0,5,10])for(const b of [1,5,10])for(let n=0;n<=10;n++){
  const e={fixedUpper:f,reasonLower:a,reuseUpper:b,demandLower:n,horizon:10},v=economics(e),oracle=f+n*b<n*a;
  eq(v.status,oracle?"CERTIFIED":"UNPROVEN");counts.economics++;
 }
 let bad=regMust(registry(),{type:"REGISTER",d:{version:1,parent:null,rule:"local",domain:[p,p2],policy:"policy-v1",until:20}});bad=regMust(bad,{type:"QUALIFY",version:1});eq(bad.versions[0].status,"REJECTED");counts.registry++;
 const narrow=approved(registry(),"local",[p2]);eq(!!narrow,true);const upgraded=approved(narrow,"adaptive",[p,p2]);eq(!!upgraded,true);
 const rolled=regMust(upgraded,{type:"ROLLBACK",version:1});eq(rolled.active,1);counts.registry++;
 const revoked=regMust(upgraded,{type:"REVOKE_DEP",dependency:"root-v1"});eq(live(revoked,version(revoked,1)),false);eq(regStep(revoked,{type:"ROLLBACK",version:1}),null);counts.registry++;
 const expired=regMust(r,{type:"TICK",now:20});eq(live(expired,version(expired,1)),false);counts.registry++;
 const poor=regMust(regMust(registry(),{type:"REGISTER",d:{version:1,parent:null,rule:"adaptive",domain:[p],policy:"policy-v1",until:20}}),{type:"QUALIFY",version:1});
 eq(regStep(poor,{type:"PROMOTE",version:1,econ:{fixedUpper:12,reasonLower:5,reuseUpper:1,demandLower:3,horizon:10}}),null);counts.registry++;
 const shrink=regMust(upgraded,{type:"REGISTER",d:{version:3,parent:2,rule:"adaptive",domain:[p],policy:"policy-v1",until:20}});const qual=regMust(shrink,{type:"QUALIFY",version:3});
 eq(regStep(qual,{type:"PROMOTE",version:3,econ:{fixedUpper:0,reasonLower:2,reuseUpper:1,demandLower:1,horizon:1}}),null);counts.registry++;
 const s=runW0(r,request());eq(s.ticket.kind,"remote");eq(s.ticket.version,1);eq(s.calls,0);counts.lifecycle++;
 for(const patch of [{input:"snapshot-v2"},{catalog:2},{lag:0},{budget:4},{deadline:7},{remoteFit:"U"},{transfer:"F"}]){
  const q=request(1,profile(patch)),a=runW0(r,q);eq(a.ticket.version,null);eq(a.ticket.kind,oracle(q.profile).kind);counts.scope++;
 }
 eq(step(r,s,{...admit(r,s),current:{...s.q,gates:{...s.q.gates,P:"U"}}}),null);counts.scope++;
 eq(step(r,s,{...admit(r,s),ticket:{...s.ticket,kind:"local"}}),null);counts.scope++;
 eq(step(r,s,{...admit(r,s),reservation:"U"}),null);counts.scope++;
 eq(step(regMust(r,{type:"REVOKE",version:1}),s,admit(r,s)),null);counts.scope++;
 const active=must(r,s,admit(r,s));eq(active.committed,8);eq(step(r,active,admit(r,s)),null);counts.lifecycle++;
 eq(step(r,active,{type:"RESULT",subject:JSON.stringify(active.q),evidence:"AUDITED",verdict:"P"}),null);counts.lifecycle++;
 const sealed=must(r,active,{type:"RESULT",subject:JSON.stringify(active.q),evidence:"EXACT_IN_SCOPE",verdict:"P"});eq(sealed.phase,"STOPPING");eq(step(r,sealed,{type:"CLOSE",subject:JSON.stringify(sealed.q),allAuthorities:"U"}),null);counts.lifecycle++;
 const closed=must(r,sealed,{type:"CLOSE",subject:JSON.stringify(sealed.q),allAuthorities:"P"});eq(step(r,closed,{type:"OPEN",q:request(2)}),null);counts.lifecycle++;
 // W1 proposal path uses no actual model: an external simulated choice from the fixed menu.
 const none=registry(),q=request(1,p,{fixed:false}),o=must(none,session(20,2),{type:"OPEN",q});eq(route(none,o).status,"PLAN_NEEDED");
 let w=must(none,o,{type:"ASK"});eq(w.mode,"W1");eq(w.committed,2);eq(step(none,w,{type:"ASK"}),null);counts.lifecycle++;
 eq(step(none,w,{type:"OFFER",call:w.call,kind:"arbitrary-code"}),null);eq(step(none,w,{type:"OFFER",call:{...w.call,id:"wrong"},kind:"remote"}),null);counts.scope++;
 w=must(none,w,{type:"OFFER",call:w.call,kind:"local"});w=must(none,w,admit(none,w));eq(w.committed,6);eq(w.calls,1);counts.lifecycle++;
 w=must(none,w,{type:"STOP"});eq(step(none,w,{type:"OPEN",q:request(2,p,{fixed:false})}),null);counts.lifecycle++;
 w=must(none,w,{type:"CLOSE",subject:JSON.stringify(w.q),allAuthorities:"P"});eq(step(none,w,{type:"OPEN",q:request(2,p,{execution:q.execution,fixed:false})}),null);
 w=must(none,w,{type:"OPEN",q:request(2,p,{fixed:false})});w=must(none,w,{type:"ASK"});eq(w.mode,"W2");eq(w.calls,2);eq(w.committed,8);
 w=must(none,w,{type:"OFFER",call:w.call,kind:"remote"});w=must(none,w,admit(none,w));eq(w.committed,16);counts.lifecycle++;
 w=must(none,w,{type:"STOP"});w=must(none,w,{type:"CLOSE",subject:JSON.stringify(w.q),allAuthorities:"P"});w=must(none,w,{type:"OPEN",q:request(3,p,{fixed:false})});eq(route(none,w).status,"PLAN_LIMIT");counts.lifecycle++;
 const low=must(none,session(3,1),{type:"OPEN",q});const ask=must(none,low,{type:"ASK"});eq(step(none,ask,{type:"OFFER",call:ask.call,kind:"local"}),null);counts.lifecycle++;
 const noPlan=must(none,session(),{type:"OPEN",q:request(1,profile({budget:3}))});eq(route(none,noPlan).status,"NO_CERTIFIED_PLAN");eq(step(none,noPlan,{type:"ASK"}),null);counts.lifecycle++;
 const noAuth=must(none,session(),{type:"OPEN",q:{...q,planGate:"U"}});eq(route(none,noAuth).status,"WAIT_EVIDENCE");counts.lifecycle++;
 const dead=must(revoked,session(),{type:"OPEN",q});eq(route(revoked,dead).status,"WAIT_EVIDENCE");counts.lifecycle++;
 for(const x of [null,{...q,epoch:0},{...q,profile:profile({lag:9})},{...q,gates:{S:"P"}},{...q,planCost:0}]){eq(step(none,session(),{type:"OPEN",q:x}),null);counts.invalid++}
 return counts;
}

function parent(source,names){return Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {"+names.join(",")+"};"))()}

function bridge(sources){
 const P=parent(sources[0],["fixture","solve","inspect"]),V=parent(sources[1],["fixture","context","receipts","settle","classGate"]),E=parent(sources[2],["economics"]);
 let placements=0;
 for(const lag of [0,1,3])for(const local of [2,4])for(const remote of [1,3])for(const budget of [4,8,12]){
  const p=profile({lag,local,remote,budget}),{c,s}=P.fixture();c.links[0].lag=lag;s.tasks[1].options[0].dur=local;s.tasks[1].options[1].dur=remote;s.budget=budget;
  const v=P.solve(c,s),b=best(p).best;
  eq(v.best?.time??null,b?.time??null);eq(v.best?.cost??null,b?.cost??null);
  if(v.best){eq(P.inspect(c,s,v.best.plan).status,"FEASIBLE_IN_MODEL");eq(v.best.usedDevices.length===2?"remote":"local",b.kind)}placements++;
 }
 const g=V.fixture(),c=V.context(g),v=V.settle(c,V.receipts(c));eq(v.status,"EXACT_IN_SCOPE");eq(V.classGate("EXACT_IN_SCOPE",v.status),"P");
 eq(V.classGate("EXACT_IN_SCOPE","AUDITED"),"U");
 let econ=0;for(const fixedUpper of [0,12,1200])for(const demandLower of [0,3,4,16]){
  const e={fixedUpper,reasonLower:90,reuseUpper:10,demandLower,horizon:20};eq(same(E.economics(e),economics(e)),true);econ++;
 }
 return {placements,econ,evidence:2,groups:placements+econ+2,scope:"fixed 04 fixture, 07 evidence gate, AIDCC-10 economic arithmetic"};
}

console.log(tests());
```

| 檢查項目 | 通過分組案例 |
| --- | ---: |
| 有限菜單與獨立排程 oracle | 1728 |
| 六維門檻窮舉 | 729 |
| 攤提及需求下界 | 297 |
| 版本資格、晉升及撤銷 | 6 |
| profile、ticket 及身份拒絕 | 12 |
| W0/W1/W2、預算及生命周期 | 14 |
| 非法輸入 | 5 |
| 本篇合計 | 2791 |
| 固定父來源核對 | 50 |

分組可能重疊。主程式與固定來源橋接均於隔離 JavaScript 中執行；未運行真實 LLM、Node CLI、GPU、網路或服務。上述是能力路由與有界介入的合成規格測試，不是模型選擇準確率、實際模型調用成本、物理運行時間或自主智能增長的實驗。

## 8. 後續工程驗收及下一輪

本輪自主選定固定二策略 fixture、完整有限 profile 白名單、時間優先排序、保守 active 及全 registry revision 失效、單場硬額度、不退款、固定策略名的合成規劃候選。未實作自然語言轉譯、真實 LLM 規劃、通用編譯器、可信版本簽章、實際依賴發現、持久 registry、完整 05 資源交易、06 終止與 07 結算接口或 UFA 原生整合。AIDCC G1/G2/G4/G7 仍未完成生產驗收。

真實比較應凍結同一組任務、證據與資源許可，分列固定最小方法、每次模型規劃、資格化重用及有界再介入；保留冷暖態、模型時間與 token、構成、保留、運行、驗證、清理及失敗成本。測量不同版本適用域命中、錯誤准入、錯誤拒絕、未知、實際需求及後端結果。不得把合成 W0 的零模型呼叫推為真實加速或把語義錯誤排除在分母之外。既有前篇、Runtime 及其他倉庫不變。

下一輪 HDSCF-09｜聯邦經濟、ODIIP 與 CAR 耦合：以 04 的完整計畫與 05 的保守保留、08 的能力重用，研究不同設備世代、服務等級、外部研究／內部服務、共享資源及失效隔離的共同帳本；保留無需求、轉用成本過高、模型規劃不經濟及不可安全回填的負控制。不假定現有 AI 訂閱包含算力租賃權或資產轉用必然有利。

## 9. 來源與追溯

- [R1] W3C (2013). PROV-DM: The PROV Data Model. https://www.w3.org/TR/prov-dm/ 。來源、活動、責任及衍生關係背景；本文未實作 PROV 相容格式。
- [R2] HDSCF-00～07 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/c0353c2d1decc5c556e34e0dc931aa48cba5bb69/research/HDSCF
- [R3] AIDCC-01：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-01.md
- [R4] AIDCC-10：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-10.md
- [R5] AIDCC-12：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-12.md
- [R6] SDIEB-00～09：https://github.com/EveMissLab/Frontier-Scaling-Lab/tree/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb

未完成系統性文獻審查、同行評審、實體性能、安全及部署審計。

**智能成熟的標誌，未必是它每一次都能更昂貴地推理，而是它能將已被證明的構成能力保存下來，並知道何時不必再次推理、何時必須重新思考。**
