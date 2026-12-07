# HDSCF-05｜聯邦資源權威、全鏈封套與跨域保留：由可行配置到受權構成

- English: Federated Resource Authority, Execution Envelopes and Cross-Domain Reservations
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限串行權威參考模型、分階段保留及介面核對；未部署分散式交易、真實資源或可信執行封套
- Canonical source: research/HDSCF/HDSCF-05.md
- 父篇：HDSCF-04，commit cf598cf9c57df939f9fb6af97dc7192ef21de255，blob 3b98de384fc7ba667ced2c8c24f9c05e20820871

## 摘要

HDSCF-04 建立固定有限菜單的聯合分割、設備、時隙與通信搜尋，但可行配置不等於資源使用權。本篇引入物理資源唯一核定權威、原契約與配置共同封套、局部 PREPARE、全域不可反轉 COMMIT/ABORT 決定、逐權威承諾確認、全員確認後的邏輯啟動、最壞預算保留及可信靜止後的補償釋放。採整個持有生命週期的峰值扣額作安全基線，避免逾時、失聯或工作跨出原定時隙時，尚未確認釋放的資源被超賣。有限同步 reducer 驗證競爭、部分提交、重複事件、撤權、版本／grant 不符、場世代不回退及預算不重置。從固定 04 原稿重建選中配置的逐時隙向量、核對峰值，再交合成權威模型。本文不是生產 2PC／Paxos 實作、不可繞過的安全控制、跨主機運算或實際交易；AIDCC G1/G2 仍阻斷部署。

## 1. 可行計畫、資源承諾與實際執行的分離

04 的 FEASIBLE_IN_MODEL 只描述在指定假設下可行的計畫。每個集群仍須以自身權威確認物理身份、授權、剩餘容量、資料與時間窗。共同電力、網路、費用或共享 backing 必須有一個不可繞過的權威，或具等價一致性保證的複製權威；不能讓局部控制器各自出售同一容量。模型與規劃器不簽發租約。

Gray 與 Lamport 比較了傳統 two-phase commit 的協調者故障阻塞與基於共識的 Paxos Commit [R1]；Gray 與 Cheriton 的租約研究提供時間限制權利的方法 [R2]。本篇借用問題意識，不宣稱實作持久 2PC、Paxos、分散式一致性或故障活性。實際 GPU 工作停止的物理語義不同於檔案快取租約。研究增量限於把交易／租約概念接到問題導向聯邦的封套、共同容量、硬預算、部分承諾及隔離。

| 層 | 責任 |
| --- | --- |
| 意圖及分割權威 | 核定原語義、資料、結果、能力版本及逐埠證書 |
| 聯邦規劃器 | 產生候選配置、時窗及需求向量，無直接派送權 |
| 各資源域權威 | 核定資源身份、epoch、容量、租約及 grant |
| 共同決策權威 | 記錄唯一 COMMIT 或 ABORT、全部局部確認及硬預算 |
| 執行與驗證權威 | 核對封套、局部有效 grant、實際進度、數值證據及靜止 |

本有限模型以單一受信串行狀態表示角色的抽象組合，沒有真正分布、認證、跨域時鐘及持久交易。安全條件不等同容錯進度。

## 2. 統一封套、資源權威與場世代

令 R 為固定已核定資源目錄，對每個 backing r 設唯一權威 $\omega(r)$、剩餘容量 $K_r$。設備、機櫃等不同共同限制需各記一次；同一底層容量不能另立別名出售。權威的真實身份與排他性須外部證明，本篇只用合成字串。

承接 AIDCC-12 的 ExecutionEnvelope 候選：

| 群組 | 有限欄位 |
| --- | --- |
| 問題與證據 | contract、input、partition、binding、policy、verification、backend、六門檻 S/E/V/P/B/T |
| 執行身份 | protocol、field、epoch、唯一 execution、catalog revision |
| 配置及資源 | placement、逐資源 owner／時隙需求、各權威 epoch |
| 生命周期 | start、end、最壞費用 charge、每域 grant |

固定 approved 註冊表由外部可信審查預核定。完整封套以順序敏感 JSON 字串比較，不是跨語言 canonical digest、簽章或認證。grant 由 execution 與 owner 的無混淆組合形成，本域每 execution 每 owner 一個聚合 grant。實際需持久不可重用的身份分配、完整摘要、fencing token、租約、worker/attempt 權利及認證；部分重試需要獨立新身份。字串相等不是對抗偽造的機制。

field 可持續；execution 及 (field,epoch) 不可重用。本輪一個 field 同時最多一個未 CLOSED 世代，後續開始必須大於既有世代並等前世代閉合。不同 field 可以競爭並行保留。固定表只能保證表內身份不重用，跨重啟、配置版本及真實全域持久註冊仍未實作。封套任何欄位變動須重新審查，不在活動 execution 靜默更換配置。釋放舊 grant 時，現任權威須能驗證其原始身份與可信靜止；不能把舊 authority epoch 的收據當現任權威的證據。

**命題 05-A（受限封套及身份隔離）。** 若固定註冊表可信且不可變、execution/grant 不重用、事件入口不可繞過、完整繫結與權威來源可信，則改變原契約、配置、epoch 等封套欄位的事件，或錯誤 grant／issuer epoch 的事件，不能改變該 execution 的保留狀態。證明：事件需先通過對應 subject 及身份檢查，任一不符保持原狀態。行政撤權、離線及時鐘事件由另行可信外部權威輸入。命題不證明真實身份認證、並行競態或入口安全。

## 3. 局部保留、全域決定與啟動屏障

每 execution 的全域決定為 NONE、COMMIT 或 ABORT，局部 grant 為 NONE、PREPARED、COMMITTED 或 RELEASED；全域階段為 PREPARING、COMMITTING、ACTIVE、STOPPING、CLOSED。

    BEGIN (worst-cost budget commitment)
       -> PREPARE at each required owner
       -> DECIDE COMMIT only after all PREPARED
       -> ACK COMMIT at every required owner
       -> ACTIVATE only after all COMMITTED and live
       -> FINISH / ABORT / observed revoke or outage
       -> STOPPING
       -> verified RELEASE at each owner
       -> CLOSED only when no grant remains held

BEGIN 核對批准封套、當前所有權威與預算，不取得物理容量。PREPARE 對該域全部 claim 同時檢查成功後才原子保留峰值，任一不足則不改變該次狀態；其他已保留域不自動釋放。DECIDE 只在所有域 PREPARED 且有效時記 COMMIT。ACK 只在全域 COMMIT 後確認。ACTIVATE 必須全部 COMMITTED、授權仍有效且未錯過窗口起點。可在 start 之前進入 ACTIVE，這只是邏輯准入，不是物理派送；實際工作仍須核對每個核定時隙及當前 grant。FINISH 是停止請求而非結果驗證，且不接受早於 start 的 FINISH。06/07 再處理工作完成、結果提交與靜止。

若某域拒絕、失聯或不足，可在允許時重試尚未取得的保留，或中止。重複 BEGIN/PREPARE/ACK/RELEASE 在相應允許狀態不再次占額／釋放；其他重送可拒絕，不保證任何狀態都返回成功。已作 COMMIT 後遇撤權、ACK 失敗或取消，原 COMMIT 仍是歷史決定；進 STOPPING 並依證據補償，而非改寫為從未承諾。若尚無決定，串行權威可記 ABORT。觀測失聯使相關交易保守停止；真實遠端可能尚未收到停止，不能從邏輯狀態推知已靜止。

**命題 05-B（部分承諾不得升格為啟動）。** 若唯一決策權威不可繞過且啟動前核對完整封套、所有局部 COMMITTED 狀態、當前權威有效性及窗口，則部分 PREPARE、部分 ACK、無 COMMIT、逾期或已觀測撤權均不能新進 ACTIVE。證明：任一狀況違反 ACTIVATE 的必要合取條件。這不保證所有工作者同時收到指令或即時觀測撤權，不保證一定有進度；實機需持久決定、認證回覆、dispatch fencing 與故障處理。

## 4. 時隙與持有生命週期的雙重容量

04 的逐時隙計畫給出 execution e 對資源 r 的預留向量 $a_{e,r,t}$，峰值

$$
b_{e,r}=\max_{0\leq t<H}a_{e,r,t}.
$$

本輪 H=8、抽象控制時鐘 0～16，封套窗口 [start,end) 長 8。保留向量為相對時隙，實際執行須映射至絕對窗口。採刻意保守的安全基線：只要 grant 仍 PREPARED 或 COMMITTED，就在整個持有生命週期扣除其峰值，即使原排程已結束。對仍持有 r 的 execution 集合 $E_r$：

$$
U_r=\sum_{e\in E_r}b_{e,r}\leq K_r.
$$

兩個原計畫在時間上不重疊，也不能憑時間推進回收前一個未釋放的 grant。這比真正具可信強制窗口與終止的時間化租賃保守，可能拒絕可回填的合法方案。未來若所有後端都能強制窗口、確認靜止並原子更新保留，可逐步細化。若實際占用可超出已核定峰值，這個不變式不能保證物理安全，仍需隔離及執行限制。

**命題 05-C（保留守恆及可信釋放）。** 在初態空閒、身份可信、各權威 PREPARE 原子核對並增加其全部 claim、只有仍持有的 grant 在可信靜止後才釋放一次、其他事件不改變持有量的前提下，每次轉移保持 $0\leq U_r\leq K_r$。證明：對事件序列歸納。PREPARE 成功前核對新增峰值，失敗不改狀態；COMMIT/ACK/ACTIVATE、停止、逾期不增減持有量；釋放只移除一份仍持有的貢獻，重複釋放不再次扣減。其他事件不變，故每個有限前綴保持不變式。實際非原子競爭、錯誤靜止證據或未釋放即出售會破壞前提。

RELEASE 須在 STOPPING、權威在線、issuerEpoch 當前、grant 精確匹配及可信 quiet=P；已釋放的重送只返回不變。逾期非終止證據，權威離線不能代確認，恢復在線不自動重啟舊 execution。REVOKE 增加權威 epoch 並令相關交易停止；既有持有量不清空。現任權威可以重新核驗原 grant 靜止再釋放。CLOSED 只表示此模型資源帳本無持有，不等於計算成功、資料刪除或金融結算完成。

## 5. 預算、補償與活性界線

對已登錄 execution 集合 E，外部核定完整最壞增量費用上界 $F_e$（含保留、失敗、必要清理、補償及其他批准支出），全域硬預算 B：

$$
Q=\sum_{e\in E}F_e\leq B.
$$

BEGIN 一次占用 F_e；本輪不退款或重置，即使 ABORT 或完全沒有取得資源仍占額，待未來經驗證的財務對帳。committedBudget 是已承諾最壞預算，不是實際已扣款、企業收入或不可追回的支出。重複 BEGIN 不再占額。真實取消費、實付收據、退款及補償另立帳本；未確認不能當零。成本界若不涵蓋補償與重試，就不能宣稱完整預算保證。

不證明 atomic commit 的容錯活性、無死鎖或無限等待終止。兩交易各持部分容量可能互相等待；中止也須核定靜止。真正多域實作需處理協調者崩潰、重送、時鐘誤差、局部授權變化、持久恢復、共識或補償及不可逆外部副作用。不能把超時當成任何一方已完成補償。AIDCC-12 G1/G2 及 SDIEB-09 共享資源、唯一 grant 反例仍為部署阻斷；本篇只是抽象防護。

## 6. 固定父篇整合及正反情境

從固定 HDSCF-04 原稿抽取 fixture、solve、inspect、duration；重選兩設備時間優先方案。按工作 profile、起始時間、各 hop 及源／目的／中繼整窗 buffer 重建全部八時隙向量，逐資源峰值核對 04 原始 inspect。僅對此合成 fixture 依名稱指定 a、b 及共同權威 s；真實 owner 不可從名稱推導。保留原計畫、contract、variant、subject 並附合成 input／verification 等身份，窗口整體移至 [2,10) 供抽象准入。父篇模型時間 6、已列計畫成本 8；本輪另假設最壞額外費用 2，總保留預算 10。後者為合成假設，不是由 04 推導真實補償費。全部權威確認後 ACTIVE；改 placement 或 epoch 拒絕。不是通用 adapter 或實際授權。

合成兩個不同 field 的 execution 分別具有峰值 1、三權威及最壞費用 4。正反控制：

| 事件 | 模型處理 |
| --- | --- |
| 只有部分 PREPARE 或 ACK | 不得啟動 |
| COMMIT 後失聯 | STOPPING；原決定保留，容量仍持有 |
| 新交易仍依賴離線權威 | BEGIN 拒絕 |
| 恢復在線後新交易競爭舊持有容量 | PREPARE 容量不足即拒絕 |
| 到期或排程不重疊 | 未確認靜止仍扣峰值 |
| issuer epoch 舊、quiet 未知 | 拒絕釋放 |
| 現任權威核驗原 grant | 只釋放該份 |
| 重複 RELEASE | 不再減容量 |
| 已占滿預算、即使舊交易 ABORT | 新 BEGIN 拒絕 |
| 同一權威兩資源僅一項足夠 | 不取得任一份；局部原子性 |
| 同一場舊世代未閉合或世代回退 | 拒絕新 BEGIN |

首次編寫故障情境時，在 b 仍離線的狀態要求依賴 b 的新交易 BEGIN 成功，實際測試拒絕。修正測試：先驗證離線拒絕，再恢復 b 在線且保持舊 grant，於合法開始窗口內測試新交易因既有容量占用而拒絕。另測錯過開始窗口的獨立負例。沒有放寬 live 判準或提前回收容量；父篇不變。

## 7. 可重播有限模型

下列 JavaScript 只處理已嚴格解碼、不可變的可信合成配置及 reducer state。最多 48 資源、4 execution、8 相對時隙；權威初始 epoch=1。transition 不接受任意外部 state 作真實可信狀態，也未實作簽章、網路、資料存取、付費交易、持久恢復或物理工作。拒絕返回原狀態；invariant 逐單位重建持有峰值及預算並檢查決定不反轉。對全員準備／確認順序、容量競爭、欄位變更、固定種子事件序列及正反例實際重播。這不是無界狀態空間驗證。

```javascript
const H=8,MAXTIME=16,HELD=["PREPARED","COMMITTED"],GATES=["S","E","V","P","B","T"];
function eq(a,b,msg=""){if(a!==b)throw Error("ASSERT "+msg+" "+String(a)+" != "+String(b))}

function own(x,k){return Object.prototype.hasOwnProperty.call(x,k)}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>own(x,k))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>own(a,i)).every(Boolean)}

function nat(x,max=1000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)&&!["constructor","prototype"].includes(x)}

function uniq(a){return new Set(a).size===a.length}

function copy(x){return JSON.parse(JSON.stringify(x))}

function subject(e){return JSON.stringify(e)}

function owners(e){return [...new Set(e.claims.map(c=>c.owner))].sort()}

function validEnvelope(c,e){
 const k=["protocol","field","epoch","execution","contract","input","partition","placement","binding","policy","verification","backend","catalog","start","end","charge","gates","epochs","claims"];
 if(!rec(e,k)||e.protocol!=="hdscf-reservation-v1"||!id(e.field)||!nat(e.epoch)||!e.epoch||!id(e.execution)||!["contract","input","partition","placement","binding","policy","verification","backend"].every(k=>typeof e[k]==="string"&&e[k].length>0&&e[k].length<=200000)||e.catalog!==c.revision||!nat(e.start,MAXTIME)||!nat(e.end,MAXTIME)||e.end!==e.start+H||!nat(e.charge)||!rec(e.gates,GATES)||!GATES.every(k=>e.gates[k]==="P")||!dense(e.claims,1,48))return false;
 const rm=new Map(c.resources.map(r=>[r.id,r]));
 if(!e.claims.every(q=>rec(q,["resource","owner","slots"])&&rm.has(q.resource)&&rm.get(q.resource).owner===q.owner&&dense(q.slots,H,H)&&q.slots.every(v=>nat(v,128))&&q.slots.some(v=>v>0))||!uniq(e.claims.map(q=>q.resource)))return false;
 const os=owners(e);return rec(e.epochs,os)&&os.every(o=>nat(e.epochs[o])&&e.epochs[o]>0);
}

function validConfig(c){
 return rec(c,["revision","budget","resources","approved"])&&nat(c.revision)&&c.revision>0&&nat(c.budget)&&dense(c.resources,1,48)&&c.resources.every(r=>rec(r,["id","owner","cap"])&&id(r.id)&&id(r.owner)&&nat(r.cap,128))&&uniq(c.resources.map(r=>r.id))&&dense(c.approved,1,4)&&c.approved.every(e=>validEnvelope(c,e))&&uniq(c.approved.map(e=>e.execution))&&uniq(c.approved.map(e=>e.field+":"+e.epoch));
}

function init(c){
 if(!validConfig(c))return null;
 return {now:0,committedBudget:0,owners:Object.fromEntries([...new Set(c.resources.map(r=>r.owner))].sort().map(o=>[o,{online:true,epoch:1}])),tx:{}};
}

function peak(q){return Math.max(...q.slots)}

function grantId(e,o){return e.execution+":"+o}

function getTx(s,e){return own(s.tx,e.execution)?s.tx[e.execution]:null}

function live(s,e){return s.now<e.end&&owners(e).every(o=>s.owners[o].online&&s.owners[o].epoch===e.epochs[o])}

function held(s,c,k){
 let sum=0;
 for(const e of c.approved){const t=getTx(s,e);if(!t)continue;for(const q of e.claims)if(q.resource===k&&HELD.includes(t.grants[q.owner]))sum+=peak(q)}
 return sum;
}

function stop(t){if(t.phase==="CLOSED")return;if(t.decision==="NONE")t.decision="ABORT";t.phase="STOPPING"}

function closeIfEmpty(t){if(t.phase==="STOPPING"&&!Object.values(t.grants).some(g=>HELD.includes(g)))t.phase="CLOSED"}

function transition(c,s,a){
 // c and s are previously validated immutable configuration and trusted reducer state.
 const no=(reason)=>({ok:false,reason,state:s});
 if(!a||typeof a!=="object"||Array.isArray(a)||typeof a.type!=="string")return no("INVALID");
 const n=copy(s),type=a.type;
 const yes=(reason="OK")=>({ok:true,reason,state:n});
 if(type==="TICK"){
  if(!rec(a,["type","now"])||!nat(a.now,MAXTIME)||a.now<=s.now)return no("INVALID_TIME");
  n.now=a.now;
  for(const e of c.approved){const t=getTx(n,e);if(t&&t.phase!=="CLOSED"&&(n.now>=e.end||(t.phase!=="ACTIVE"&&n.now>e.start))){stop(t);closeIfEmpty(t)}}
  return yes();
 }
 if(type==="OFFLINE"||type==="ONLINE"||type==="REVOKE"){
  if(!rec(a,["type","owner"])||!id(a.owner)||!own(n.owners,a.owner))return no("INVALID_OWNER");
  const o=n.owners[a.owner];
  if(type==="ONLINE"){o.online=true;return yes()}
  if(type==="OFFLINE")o.online=false;else {if(o.epoch>=1000000)return no("EPOCH_LIMIT");o.epoch++}
  for(const e of c.approved){const t=getTx(n,e);if(t&&owners(e).includes(a.owner)){stop(t);closeIfEmpty(t)}}
  return yes();
 }
 const e=c.approved.find(e=>e.execution===a.execution);
 if(!e||a.subject!==subject(e))return no("BINDING_MISMATCH");
 let t=getTx(n,e);
 if(type==="BEGIN"){
  if(!rec(a,["type","execution","subject"]))return no("INVALID");
  if(t)return yes("DUPLICATE_NO_CHANGE");
  if(!live(n,e)||n.now>e.start)return no("NOT_LIVE");
  // One held generation per field; history never moves backwards.
  if(c.approved.some(p=>p.field===e.field&&getTx(n,p)&&(p.epoch>=e.epoch||getTx(n,p).phase!=="CLOSED")))return no("FIELD_GENERATION");
  if(n.committedBudget+e.charge>c.budget)return no("BUDGET");
  n.committedBudget+=e.charge;n.tx[e.execution]={decision:"NONE",phase:"PREPARING",grants:Object.fromEntries(owners(e).map(o=>[o,"NONE"]))};
  return yes();
 }
 if(!t)return no("NO_BEGIN");
 if(["ABORT","DECIDE","ACTIVATE","FINISH"].includes(type)){
  if(!rec(a,["type","execution","subject"]))return no("INVALID");
  if(type==="ABORT"){stop(t);closeIfEmpty(t);return yes()}
  if(type==="FINISH"){if(t.phase!=="ACTIVE"||n.now<e.start)return no("NOT_ACTIVE_WINDOW");stop(t);closeIfEmpty(t);return yes()}
  if(!live(n,e)||n.now>e.start)return no("NOT_LIVE");
  if(type==="DECIDE"){
   if(t.phase==="COMMITTING"&&t.decision==="COMMIT")return yes("DUPLICATE_NO_CHANGE");
   if(t.phase!=="PREPARING"||t.decision!=="NONE"||!Object.values(t.grants).every(g=>g==="PREPARED"))return no("NOT_ALL_PREPARED");
   t.decision="COMMIT";t.phase="COMMITTING";return yes();
  }
  if(t.phase==="ACTIVE")return yes("DUPLICATE_NO_CHANGE");
  if(t.phase!=="COMMITTING"||t.decision!=="COMMIT"||!Object.values(t.grants).every(g=>g==="COMMITTED"))return no("NOT_ALL_COMMITTED");
  t.phase="ACTIVE";return yes();
 }
 if(!["PREPARE","ACK","RELEASE"].includes(type))return no("INVALID");
 const keys=["type","execution","subject","owner","grant","issuerEpoch",...(type==="RELEASE"?["quiet"]:[])];
 if(!rec(a,keys)||!owners(e).includes(a.owner)||a.grant!==grantId(e,a.owner))return no("GRANT_MISMATCH");
 const o=n.owners[a.owner];
 if(!o.online||a.issuerEpoch!==o.epoch)return no("ISSUER_NOT_CURRENT");
 const st=t.grants[a.owner];
 if(type==="RELEASE"){
  if(a.quiet!=="P")return no("NO_QUIESCENCE");
  if(st==="RELEASED")return yes("DUPLICATE_NO_CHANGE");
  if(t.phase!=="STOPPING"||!HELD.includes(st))return no("NOT_RELEASABLE");
  t.grants[a.owner]="RELEASED";closeIfEmpty(t);return yes();
 }
 if(!live(n,e)||n.now>e.start)return no("NOT_LIVE");
 if(type==="PREPARE"){
  if(t.phase!=="PREPARING"||t.decision!=="NONE")return no("NOT_PREPARING");
  if(st==="PREPARED")return yes("DUPLICATE_NO_CHANGE");
  if(st!=="NONE")return no("BAD_STATE");
  for(const q of e.claims.filter(q=>q.owner===a.owner)){const r=c.resources.find(r=>r.id===q.resource);if(held(s,c,q.resource)+peak(q)>r.cap)return no("CAPACITY")}
  t.grants[a.owner]="PREPARED";return yes();
 }
 if(t.phase!=="COMMITTING"||t.decision!=="COMMIT")return no("NO_COMMIT_DECISION");
 if(st==="COMMITTED")return yes("DUPLICATE_NO_CHANGE");
 if(st!=="PREPARED")return no("BAD_STATE");
 t.grants[a.owner]="COMMITTED";return yes();
}

function event(e,type,owner,epoch=1,extra={}){
 const a={type,execution:e.execution,subject:subject(e)};
 if(owner!==undefined)Object.assign(a,{owner,grant:grantId(e,owner),issuerEpoch:epoch});
 return {...a,...extra};
}

function invariant(c,s){
 let reserved=0;const openFields=[];
 for(const e of c.approved){
  const t=getTx(s,e);if(!t)continue;reserved+=e.charge;
  eq(Object.keys(t.grants).sort().join(","),owners(e).join(","));
  if(t.phase!=="CLOSED")openFields.push(e.field);
  if(t.phase==="ACTIVE"){eq(t.decision,"COMMIT");eq(Object.values(t.grants).every(g=>g==="COMMITTED"),true);eq(live(s,e),true)}
  if(t.phase==="PREPARING")eq(t.decision,"NONE");
  if(t.phase==="COMMITTING"){eq(t.decision,"COMMIT");eq(Object.values(t.grants).every(g=>HELD.includes(g)),true)}
  if(t.phase==="CLOSED")eq(Object.values(t.grants).some(g=>HELD.includes(g)),false);
  if(t.decision==="ABORT")eq(["STOPPING","CLOSED"].includes(t.phase),true);
 }
 eq(uniq(openFields),true);eq(s.committedBudget,reserved);eq(reserved<=c.budget,true);
 // Independent count of outstanding allocation units, including expired grants.
 for(const r of c.resources){
  const units=[];
  for(const e of c.approved){const t=getTx(s,e);if(!t||!HELD.includes(t.grants[r.owner]))continue;for(const q of e.claims.filter(q=>q.resource===r.id)){let max=0;for(const v of q.slots)if(v>max)max=v;for(let j=0;j<max;j++)units.push(e.execution)}}
  eq(units.length,held(s,c,r.id));eq(units.length<=r.cap,true);
 }
 return true;
}

function envelope(c,execution,field,epoch,start,claims,charge=4,patch={}){
 return {protocol:"hdscf-reservation-v1",field,epoch,execution,contract:"contract-1",input:"input-1",partition:"partition-1",placement:"placement-1",binding:"binding-1",policy:"policy-1",verification:"verify-1",backend:"backend-1",catalog:c.revision,start,end:start+H,charge,gates:Object.fromEntries(GATES.map(k=>[k,"P"])),epochs:Object.fromEntries([...new Set(claims.map(q=>q.owner))].sort().map(o=>[o,1])),claims,...patch};
}

function fixture(cap=2,budget=12){
 const c={revision:1,budget,resources:[{id:"gpu-a",owner:"a",cap},{id:"gpu-b",owner:"b",cap},{id:"power",owner:"s",cap}],approved:[]};
 const claims=c.resources.map(r=>({resource:r.id,owner:r.owner,slots:[1,1,0,0,0,0,0,0]}));
 c.approved=[envelope(c,"exec-a","field-a",1,2,claims),envelope(c,"exec-b","field-b",1,6,claims.map(q=>({...q,slots:[0,0,0,0,1,1,0,0]})))];return c;
}

function perms(a){return a.length===0?[[]]:a.flatMap((x,i)=>perms(a.filter((_,j)=>j!==i)).map(p=>[x,...p]))}

function apply(c,s,a){const v=transition(c,s,a);if(!v.ok)eq(v.state,s);invariant(c,v.state);for(const k of Object.keys(s.tx)){eq(own(v.state.tx,k),true);const d=s.tx[k].decision;if(d!=="NONE")eq(v.state.tx[k].decision,d)}return v}

function checked(c,s,a){const v=apply(c,s,a);eq(v.ok,true,a.type+":"+v.reason);return v.state}

function activate(c,s,e){
 for(const a of [event(e,"BEGIN"),...owners(e).map(o=>event(e,"PREPARE",o)),event(e,"DECIDE"),...owners(e).map(o=>event(e,"ACK",o)),event(e,"ACTIVATE")])s=checked(c,s,a);
 return s;
}

function tests(){
 const counts={orders:0,capacity:0,mutations:0,traces:0,events:0,scenarios:0,invalid:0};
 for(const prep of perms(["a","b","s"]))for(const ack of perms(["a","b","s"])){
  const c=fixture(),e=c.approved[0];let s=init(c);const go=a=>{s=checked(c,s,a)};
  go(event(e,"BEGIN"));
  for(const o of prep){go(event(e,"PREPARE",o));eq(apply(c,s,event(e,"ACTIVATE")).ok,false)}
  go(event(e,"DECIDE"));
  for(let i=0;i<ack.length;i++){go(event(e,"ACK",ack[i]));if(i<ack.length-1)eq(apply(c,s,event(e,"ACTIVATE")).ok,false)}
  go(event(e,"ACTIVATE"));eq(s.tx[e.execution].phase,"ACTIVE");
  eq(apply(c,s,event(e,"FINISH")).ok,false);go({type:"TICK",now:2});go(event(e,"FINISH"));
  for(const o of ack)go(event(e,"RELEASE",o,1,{quiet:"P"}));eq(s.tx[e.execution].phase,"CLOSED");counts.orders++;
 }
 for(let cap=0;cap<=4;cap++)for(let x=1;x<=3;x++)for(let y=1;y<=3;y++)for(const seq of [[0,1],[1,0]]){
  const c=fixture(cap);for(let i=0;i<2;i++)for(const q of c.approved[i].claims)q.slots=Array(H).fill(i===0?x:y);
  let s=init(c),remaining=cap;
  for(const i of seq){const e=c.approved[i];s=checked(c,s,event(e,"BEGIN"));const v=apply(c,s,event(e,"PREPARE","a")),req=i===0?x:y;eq(v.ok,req<=remaining);if(v.ok)remaining-=req;s=v.state}
  eq(held(s,c,"gpu-a"),cap-remaining);counts.capacity++;
 }
 const c=fixture(),e=c.approved[0];let base=checked(c,init(c),event(e,"BEGIN"));
 for(const k of Object.keys(e)){const changed=copy(e);if(typeof changed[k]==="string")changed[k]+="-changed";else if(typeof changed[k]==="number")changed[k]++;else changed[k]=null;eq(apply(c,base,{...event(e,"PREPARE","a"),subject:subject(changed)}).reason,"BINDING_MISMATCH");counts.mutations++}
 for(const k of ["grant","issuerEpoch","owner"]){const a=event(e,"PREPARE","a");a[k]=k==="issuerEpoch"?2:"wrong";eq(apply(c,base,a).ok,false);counts.mutations++}
 let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
 for(let i=0;i<256;i++){
  const C=fixture(i%3,4+4*(i%3));let s=init(C);
  for(let j=0;j<32;j++){
   const E=C.approved[rand(2)],o=["a","b","s"][rand(3)],kind=rand(12),types=["BEGIN","PREPARE","DECIDE","ACK","ACTIVATE","ABORT","FINISH","RELEASE","TICK","OFFLINE","ONLINE","REVOKE"];
   const type=types[kind];let a;
   if(type==="TICK")a={type,now:Math.min(MAXTIME,s.now+1)};
   else if(kind>=9)a={type,owner:o};
   else if(["PREPARE","ACK","RELEASE"].includes(type))a=event(E,type,o,s.owners[o].epoch,type==="RELEASE"?{quiet:rand(3)?"P":"U"}:{});
   else a=event(E,type);
   s=apply(C,s,a).state;counts.events++;
  }counts.traces++;
 }
 const C=fixture(1,12),A=C.approved[0],B=C.approved[1];let s=init(C);
 const go=a=>{s=checked(C,s,a)};
 go(event(A,"BEGIN"));for(const o of owners(A))go(event(A,"PREPARE",o));go(event(A,"DECIDE"));go(event(A,"ACK","a"));
 eq(apply(C,s,event(A,"ACTIVATE")).ok,false);counts.scenarios++;
 go({type:"OFFLINE",owner:"b"});eq(s.tx[A.execution].decision,"COMMIT");eq(s.tx[A.execution].phase,"STOPPING");eq(held(s,C,"gpu-b"),1);counts.scenarios++;
 go({type:"TICK",now:4});eq(apply(C,s,event(B,"BEGIN")).reason,"NOT_LIVE");counts.scenarios++;
 eq(apply(C,s,event(A,"RELEASE","b",1,{quiet:"P"})).ok,false);counts.scenarios++;
 go({type:"ONLINE",owner:"b"});go(event(B,"BEGIN"));eq(apply(C,s,event(B,"PREPARE","a")).reason,"CAPACITY");counts.scenarios++;
 go({type:"REVOKE",owner:"a"});eq(apply(C,s,event(A,"RELEASE","a",1,{quiet:"P"})).ok,false);go(event(A,"RELEASE","a",2,{quiet:"P"}));counts.scenarios++;
 eq(apply(C,s,event(A,"RELEASE","b",1,{quiet:"U"})).ok,false);go(event(A,"RELEASE","b",1,{quiet:"P"}));go(event(A,"RELEASE","s",1,{quiet:"P"}));eq(s.tx[A.execution].phase,"CLOSED");counts.scenarios++;
 const before=held(s,C,"gpu-b");go(event(A,"RELEASE","b",1,{quiet:"P"}));eq(held(s,C,"gpu-b"),before);counts.scenarios++;
 eq(apply(C,s,event(B,"PREPARE","b",1)).ok,false);counts.scenarios++;
 const D=fixture(1),X=D.approved[0];let d=activate(D,init(D),X);d=checked(D,d,{type:"TICK",now:10});
 eq(d.tx[X.execution].phase,"STOPPING");eq(held(d,D,"gpu-a"),1);counts.scenarios++;
 const dis=fixture(1);let ds=init(dis);for(const a of [event(dis.approved[0],"BEGIN"),event(dis.approved[0],"PREPARE","a"),event(dis.approved[1],"BEGIN")])ds=checked(dis,ds,a);
 eq(apply(dis,ds,event(dis.approved[1],"PREPARE","a")).reason,"CAPACITY");counts.scenarios++;
 const budget=fixture(2,4),p=budget.approved;let bs=checked(budget,init(budget),event(p[0],"BEGIN"));bs=checked(budget,bs,event(p[0],"ABORT"));eq(apply(budget,bs,event(p[1],"BEGIN")).reason,"BUDGET");counts.scenarios++;
 const E=fixture(2),es=E.approved;let z=activate(E,activate(E,init(E),es[0]),es[1]);eq(held(z,E,"power"),2);z=checked(E,z,event(es[0],"ABORT"));z=checked(E,z,event(es[0],"RELEASE","s",1,{quiet:"P"}));eq(held(z,E,"power"),1);eq(z.tx[es[1].execution].phase,"ACTIVE");counts.scenarios++;
 const atomic=fixture();atomic.resources.push({id:"ram-a",owner:"a",cap:0});atomic.approved[0].claims.push({resource:"ram-a",owner:"a",slots:Array(H).fill(1)});
 let at=checked(atomic,init(atomic),event(atomic.approved[0],"BEGIN"));eq(apply(atomic,at,event(atomic.approved[0],"PREPARE","a")).reason,"CAPACITY");eq(held(at,atomic,"gpu-a"),0);counts.scenarios++;
 const gen=fixture();gen.approved[1].field=gen.approved[0].field;gen.approved[1].epoch=2;
 let gs=checked(gen,init(gen),event(gen.approved[0],"BEGIN"));eq(apply(gen,gs,event(gen.approved[1],"BEGIN")).reason,"FIELD_GENERATION");gs=checked(gen,gs,event(gen.approved[0],"ABORT"));gs=checked(gen,gs,event(gen.approved[1],"BEGIN"));eq(gs.tx["exec-a"].phase,"CLOSED");counts.scenarios++;
 const gen2=checked(gen,init(gen),event(gen.approved[1],"BEGIN"));eq(apply(gen,gen2,event(gen.approved[0],"BEGIN")).reason,"FIELD_GENERATION");counts.scenarios++;
 const late=checked(c,init(c),{type:"TICK",now:3});eq(apply(c,late,event(e,"BEGIN")).reason,"NOT_LIVE");counts.scenarios++;
 const dupBegin=apply(c,base,event(e,"BEGIN"));eq(dupBegin.state.committedBudget,base.committedBudget);counts.scenarios++;
 for(const a of [null,{type:"TICK",now:0},{type:"TICK",now:17},{type:"OFFLINE",owner:"x"},{type:"BEGIN",execution:"x",subject:"x"},{...event(e,"BEGIN"),extra:1},{...event(e,"PREPARE","a"),extra:1}]){eq(apply(c,base,a).ok,false);counts.invalid++}
 for(const patch of [{gates:{...e.gates,S:"U"}},{epoch:0},{catalog:2},{end:3},{claims:[]},{execution:"constructor"}]){const a=copy(c);Object.assign(a.approved[0],patch);eq(init(a),null);counts.invalid++}
 const dup=copy(c);dup.approved[1].execution=dup.approved[0].execution;eq(init(dup),null);counts.invalid++;
 return counts;
}

function parentModule(source){return Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {fixture,solve,inspect,duration};"))()}

function bridge(source){
 const P=parentModule(source),{c,s}=P.fixture(),v=P.solve(c,s),p=v.best.plan,r=P.inspect(c,s,p);eq(r.status,"FEASIBLE_IN_MODEL");
 const vectors=Object.fromEntries(c.resources.map(r=>[r.id,Array(H).fill(0)])),tasks=new Map(p.tasks.map(t=>[t.id,t]));
 function add(k,lo,hi,n){for(let t=lo;t<hi;t++)vectors[k][t]+=n}
 for(const t of s.tasks){const x=tasks.get(t.id),o=t.options.find(o=>o.device===x.device);for(const [k,n] of Object.entries(o.use))add(k,x.start,x.start+o.dur,n)}
 for(const e of s.edges){const a=tasks.get(e.from),b=tasks.get(e.to),route=p.routes.find(x=>x.id===e.id);let at=a.device;
  add(c.devices.find(d=>d.id===at).buffer,0,H,e.size);
  for(let i=0;i<route.path.length;i++){const l=c.links.find(l=>l.id===route.path[i]),st=route.starts[i],en=st+P.duration(e,l);for(const k of l.rateKeys)add(k,st,en,e.rate);for(const [k,n] of Object.entries(l.extra))add(k,st,en,n);at=l.to;add(c.devices.find(d=>d.id===at).buffer,0,H,e.size)}
  eq(at,b.device);
 }
 for(const k of Object.keys(vectors))eq(Math.max(...vectors[k]),r.peaks[k]);
 const owner=k=>k.endsWith("-a")?"a":k.endsWith("-b")?"b":"s";
 const C={revision:c.revision,budget:20,resources:c.resources.map(r=>({id:r.id,owner:owner(r.id),cap:r.cap})),approved:[]};
 const claims=Object.entries(vectors).filter(([k,a])=>a.some(x=>x>0)).map(([k,slots])=>({resource:k,owner:owner(k),slots}));
 const E=envelope(C,"bridge-a","bridge",1,2,claims,r.cost+2,{contract:s.contract,partition:s.variant,placement:JSON.stringify(p),binding:p.subject,input:"synthetic-input",verification:"synthetic-verifier"});
 C.approved=[E];let state=init(C);eq(state!==null,true);state=activate(C,state,E);eq(state.tx[E.execution].phase,"ACTIVE");eq(state.committedBudget,r.cost+2);
 const altered=copy(E);altered.placement+=" ";eq(apply(C,state,{...event(E,"ACTIVATE"),subject:subject(altered)}).ok,false);
 const changed=copy(E);changed.epoch++;eq(apply(C,state,{...event(E,"ACTIVATE"),subject:subject(changed)}).ok,false);
 return {groups:4,resources:claims.length,authorities:owners(E),time:r.time,cost:r.cost,worstBudget:E.charge,peaks:r.peaks,scope:"fixed 04 plan; slot vectors and synthetic authority registry"};
}

console.log(tests());
```

| 檢查項目 | 通過分組案例 |
| --- | ---: |
| 三權威 PREPARE／ACK 順序組合 | 36 |
| 競爭保留與容量界 | 90 |
| 封套及 grant／epoch 變更負控制 | 22 |
| 固定種子狀態軌跡 | 256 |
| 軌跡內事件及不變式檢查 | 8192 |
| 部分提交、過期、釋放、預算及世代反例 | 18 |
| 非法資料拒絕 | 14 |
| 本篇分組合計（軌跡與事件有重疊） | 8628 |
| 04→05 額外接口核對 | 4 |

bridge(source) 僅接受固定 HDSCF-04 blob 的受信原稿；內部動態抽取 JavaScript，不得傳入任意第三方文本。本輪實際執行主程式與橋接，再從完整本篇原稿重新抽取並核對結果。分組計數有重疊，不是獨立硬體樣本、安全審計或分布式活性證明。

## 8. 研究邊界與下一輪

本輪自主選定串行合成權威、固定註冊表、每域聚合 grant、生命週期峰值扣額、全員確認後啟動、同場世代順序、不退款最壞預算與觀測失聯即停止。犧牲回填效率以建立保守安全基線。未驗證實際認證、持久日誌、共識、跨域時鐘、跨語言 canonical bytes、跨重啟唯一性、不可繞過 dispatch、物理靜止、實際費用與資源對帳。不宣稱 AIDCC G1/G2 已閉合。未修改前篇、AIDCC、SDIEB 或 EveComputeField Runtime；無外部採購或第三方資源權利變更。

下一輪 HDSCF-06｜局部自治、故障恢復、提交與安全解散：由本篇串行權威抽象推進至各域可獨立觀測的持久狀態、重送、失聯的不確定狀態、唯一 attempt/worker、fencing、已驗證結果與物理靜止分離、恢復及新世代重構。研究協調者／局部權威崩潰後哪些決定可重播、哪些結果不可提交、哪些資源必須隔離；不保證任意網路分割下仍有進度。

## 9. 來源及追溯

- [R1] Gray, J., & Lamport, L. (2006). Consensus on Transaction Commit. ACM Transactions on Database Systems, 31(1), 133–160. https://www.microsoft.com/en-us/research/publication/consensus-on-transaction-commit/ 。交易提交、阻塞與容錯背景，本篇未實作 Paxos Commit。
- [R2] Gray, C. G., & Cheriton, D. R. (1989). Leases: An Efficient Fault-Tolerant Mechanism for Distributed File Cache Consistency. SOSP, 202–210. https://doi.org/10.1145/74850.74870 。租約背景，不等同物理 GPU 終止證明。
- [R3] HDSCF-04 固定原稿：https://github.com/EveMissLab/EveComputeField/blob/cf598cf9c57df939f9fb6af97dc7192ef21de255/research/HDSCF/HDSCF-04.md
- [R4] AIDCC-09（blob cf51acde4b7cb40e43a439971f33586ce18e3cbc）及 AIDCC-12（blob 051b1082a78675cc0582918b4658a089b158e1fd）固定結案目錄：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R5] SDIEB-09 固定結案版本：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

未完成系統性文獻審查、同行評審、安全審計或實機部署。有限命題均依明列前提成立。

**一台由多個自治集群構成的計算機，並不是在智能畫出架構圖時誕生，而是在每一份資源都能獨立證明自己的承諾、權限與退出條件之後，才真正取得存在的資格。**
