# HDSCF-06｜局部自治、故障恢復、提交與安全解散：跨世代計算連續性

- English: Local Autonomy, Failure Recovery, Commit and Safe Dissolution — Cross-Generation Computational Continuity
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：條件式命題、獨立事件日誌與有限故障重播；未部署真實分散式系統
- Canonical source: research/HDSCF/HDSCF-06.md
- 父篇：HDSCF-05，commit 2002e4b6d7fd1b9d1379113e9b7111d7a9ab98f8，blob 7f29b29981c9e1357b54b9b426a07bc28af7c29a

## 摘要

HDSCF-05 建立全員承諾屏障、峰值容量保留及可信釋放的串行參考模型。本篇進一步分離全域協調者與各局部執行域的觀測狀態，研究已發送但延遲的派送、不可重用 attempt、持久 fence、可重播結果收據、可信靜止及跨世代重用。核心目標不是使失效設備繼續存在，而是在原始問題契約不變、舊資源安全閉合及新世代重新取得權利後，保留經獨立核驗且仍有權使用的局部成果。建立三個獨立事件日誌的有限模型，以崩潰後捨棄記憶體狀態、重播已追加日誌、訊息延遲／重送、錯值、失聯、過期、舊 grant 與重用不符的正反情境驗證。保留協調者已停止但遠端尚未觀測 fence、成果已封存但物理資源未釋放等反例。本文不宣稱實作真實持久儲存、共識、GPU 終止、exactly-once 物理工作或一般 checkpoint 可攜性。

## 1. 計算機的身份、成果及資源並不相同

HDSCF 將計算機理解為依問題形成的受權暫態構成。失去部分資源後，原計算場的身份、問題語義、已驗證成果與既有物理配置可以分別演化。場身份不變並不意味執行世代不變；跨世代可以重新配置設備，但不能延續舊派送權利。

既有 MapReduce 已研究確定性工作的失敗重執行及中間結果位置 [R1]；Chubby 研究延遲操作與鎖世代，要求下游服務檢查 sequencer [R2]；交易提交文獻則保留協調者失效阻塞的可能性 [R3]。本文借用這些背景，並不宣稱發明故障恢復、write-ahead logging、fencing 或資料重用。研究增量是將其接入 AIDCC/HDSCF 的問題構成、獨立權威、全鏈封套、結果證據及安全解散。

| 對象 | 生命週期責任 |
| --- | --- |
| 持續計算場 | 原始意圖、問題契約及可追溯歷史 |
| 執行世代 | 當期配置、資源 grant、有效窗及權威 |
| 邏輯工作 | 固定分片身份、數值語義、依賴及結果義務 |
| 執行嘗試 | 唯一 attempt、指定 worker、當期授權及物理副作用 |
| 成果資產 | 不可變內容、來源、驗證及重用資格 |
| 資源釋放 | 禁止新工作、可信靜止、清理及權威確認 |

五個事件不能互代：發送停止、觀測停止、獲得正確值、封存完整結果、釋放全部資源。結果已正確不證明 GPU kernel、子程序、網路傳輸或背景工作已停止。資源已釋放也不證明結果存在。跨域共享功率及網路仍需其各自權威確認。

## 2. 獨立局部觀測及故障模型

本輪固定一個場、兩個世代、兩個 worker 域 A/B 及協調者 C。每個域有自己的抽象事件日誌、局部單調時鐘及揮發狀態。消息可延遲、重送、錯序、未送達；actor 崩潰時不可處理事件，恢復時只重播其自己的已追加日誌。不同 actor 不共享瞬時狀態。可信事件入口、完整資料、append 原子且持久、確定性重播與無分裂寫入者為明示前提。本模型用記憶體陣列模擬日誌，不進行 fsync、實際程序崩潰、磁碟故障、持久共識或跨主機傳輸。

外部輸入 OPEN 的 reservation=P 代表上一輪已核定當期所有必要資源與預算；同場新世代需前世代完整閉合，且最終結果尚未封存。有限 C 只聚合兩個 worker 域的 RELEASE，故其 CLOSED 是兩域子系統閉合，不等於 HDSCF-05 中其他共同權威已釋放。生產新世代的 OPEN 必須由外部 05 全部 grant CLOSED 及新 ACTIVE 共同保證；本篇的合成旗標不能代替這一條件。

C 的階段為 IDLE、ACTIVE、STOPPING、CLOSED，worker 為 EMPTY、INSTALLED、FENCED、CLOSED。ACTIVE 可以早於窗口起點；實際 ISSUE/START 需在本地窗口有效時進行。C 停止後拒絕新結果及新派送，發出每域的 FENCE，但遠端可能尚未收到。worker 已取得且尚在本地窗口內的延遲 START，在未觀測 fence 時仍可能被接受。此為實際負控制，不把邏輯停止描述為全世界瞬時停止。若要求撤權即時生效，必須另設不可繞過的同步權威或更強物理限制；網路分割時可能犧牲進度。

本輪不處理時鐘漂移、租約真實時間換算或拜占庭 actor。局部 TICK 由可信外部輸入，不能由遠端訊息擅自改寫。兩個固定窗口為 [2,10)、[10,18)，共享數字只作合成測試；實際跨域時鐘需保守誤差界。收到過期事件只停止本地新增派送，不能自動出具靜止證明。

## 3. 日誌、重送及唯一嘗試

每個可變更狀態的消息包含固定 descriptor：field、epoch、execution、grant、attempt、worker、shard、原契約、輸入快照、分割、運算子、驗證、政策、後端、區間及有效窗。消息由可信 actor 的已追加日誌產生；狀態和 outbox 以同一確定性轉移重建。測試 transport 透過重播來源 outbox 核對精確消息及方向，這只是模擬來源真實性的 oracle，實際接收者不能假定能直接讀取遠端全部日誌。正式入口必須驗證認證、完整封套、唯一身份與有效授權。

令單一 actor 初態為 $s_0$，已持久追加事件序列為 $L=(a_1,\ldots,a_n)$，確定性 reducer 為 R：

$$
s_i=R(s_{i-1},a_i).
$$

**命題 06-A（有限持久前綴重播一致性）。** 若初態、原始配置、事件順序、reducer 版本及所有已追加事件完整不變，且 R 確定，則由相同日誌重播得到的狀態及確定性 outbox 相同。證明：初態相同；若前綴狀態相同，由相同事件與 R 的確定性得到後一狀態相同，歸納即得。未追加的事件不可從揮發狀態推知已承諾。日誌追加之後、回覆之前崩潰，恢復後仍有原承諾；重送不得再次建立邏輯結果或重複扣除資源。此命題不保證真實磁碟耐久、共識線性一致性、跨版本 replay、日誌原子性或端到端 exactly-once。

worker 首次接受 START 時先記錄 POSSIBLY_RUNNING 及一份 launch intent。即使尚未觀測物理 launch，也視為可能已執行；崩潰重播不再次建立該 intent。真正後端可能在日誌記錄後、外部程序啟動前或啟動後崩潰，恢復者不能僅由日誌判定哪一種。必須以有身份的後端執行註冊、冪等 launch 或可信探查與終止解決。本篇不執行物理工作，因此 launchIntents 不是程序實際執行次數，也不宣稱避免所有重複副作用。

## 4. Fencing、失聯與安全解散

FENCE 在局部日誌中持久阻斷該 grant 的新 START。若 FENCE 先於 INSTALL 到達，可先寫入世代 tombstone；之後延遲 INSTALL 不得重新啟用已關閉權利。若收到較舊世代，直接拒絕；較新世代不能跨過未安全閉合的局部 grant。FENCE 即使在工作已回傳結果後仍必須執行。

令 $g$ 為精確 grant 身份，$F_g$ 為局部持久 fence 已建立的事件，$Q_g$ 為外部可信權威對同一 grant 全部物理副作用已終止、且後續不能再次 launch 的證明，$R_g$ 為釋放收據：

$$
R_g\Rightarrow F_g\land Q_g.
$$

**命題 06-B（先封鎖、再靜止、後釋放）。** 在身份不重用、局部 fence 持久且所有未來物理啟動及寫入都受其不可繞過約束、可信 Q 涵蓋全部作用、釋放權威驗證同一 grant 的前提下，舊派送不能在釋放後重新占用該 grant；重送同一釋放收據不能釋放另一世代。證明：釋放前已持久封鎖該身份，後續同身份啟動違反 fence，舊世代又不能通過新身份檢查；Q 保證先前已存在作用靜止。故在這些強前提下，釋放後舊作用不能復生。若實際 launch 已在外部佇列中且 fence 無法攔截，或 Q 不可信，結論不成立。

本輪 QUIET 僅接受外部受信 proof=P、精確 descriptor、FENCED 狀態；REPORTED 不等於 QUIET。C 必須在 STOPPING 且收齊兩域 RELEASE 才可 CLOSED。局部時鐘過期、遠端失聯、缺少回覆不會出具 RELEASE。未取得可信證據的實體容量繼續沿用 05 峰值保留，必要時隔離。若局部已確認靜止而收據未送達，可以從其持久 outbox 重送；不能推論協調者已經收到。真正權威 epoch 變更及共享設施的釋放沿用 05；本輪只有固定局部權威，未實作權威替換。

## 5. 跨世代成果保真與重新構成

本輪限定純確定性整數問題：求半開區間 [0,4) 的整數和，分為兩個不重疊分片 [0,2)、[2,4)，其值分別為 1、5。每世代分片邏輯語義相同，第二世代交換 worker 歸屬；計算場保持不變。第一次工作可能已取得部分結果後故障。C 對到達結果以固定小型精確 oracle 驗證，僅在當前 ACTIVE、未逾期、已發出相應嘗試、完整身份匹配且數值正確時，建立不可變分片 artifact。錯值或舊收據不納入成果。完整結果封存需所有邏輯分片都被接受，封存後立即進 STOPPING，但仍保留全部未釋放資源。

對每個分片定義語義鍵

$$
k_j=(c,i,p,o,v,\pi,l_j,h_j,j),
$$

依序為原契約、輸入版本、分割、運算子、驗證策略、政策、區間上下界及分片身份。本輪後端變更不在此鍵內，因使用精確整數 oracle 重新核驗並假定後端等價；若實際後端、精度或數值可重現性影響語義，必須納入鍵。key 不是內容雜湊、不可變儲存或權威。成果獨立保存於協調者的合成持久日誌。真實資料可能已遺失、不可讀、受撤權或依賴已失效；需重新取得內容、完整證據及新使用權。

**命題 06-C（固定純分片的跨世代保真重用）。** 在原契約及分片義務不變、各分片純確定、分片完整不重疊、舊成果已獨立驗證且不可變、新世代對該成果具合法讀取權、重新核對語義鍵及結果證據的前提下，採用已驗證舊分片與新計算分片的混合結果，與全量重新計算同一契約等價。證明：每個邏輯分片的值均等於原定義值，無論源自舊或新世代；每個分片只接受一次，按原合併規則計算即與全重算一致。此命題不適用於未核驗的中間 checkpoint、外部狀態、隨機性、依賴變更或浮點不同語義。一般 DAG 重用需要依賴內容閉包、版本與證據驗證；07 將研究。

ADOPT 是新的、有權的重用轉移，不是把舊 RESULT 收據當作新世代結果。禁止在當期已發出同一分片的工作後又用 ADOPT 覆蓋。本例第一世代已驗證 lo=1 後中止；兩域完成可信釋放，第二世代重新取得 grant；ADOPT lo、只計算 hi=5，最終封存 6。兩世代合成 launch intent 共 3 份（第一世代 2、第二世代 1），不代表實際重算節省率；舊 hi 是否物理完成不由此知曉。若沒有可信舊成果，必須重算或保持未閉合。

## 6. 固定父篇接口與實際反例

本輪讀回 05 固定 blob 7f29b29981c9e1357b54b9b426a07bc28af7c29a，抽取其 fixture、activate、事件及 held 原函數。05 的三個權威為 a、b、共同資源 s。以已 ACTIVE 的合成父交易作本輪 OPEN 的前置投影，06 完成第一個已驗證分片後中止。06 worker A 可信釋放後，05 對應 GPU-a 的峰值扣額變成 0，GPU-b 與共同功率仍為 1。worker B 釋放後，06 的兩域 CLOSED，但 05 仍 STOPPING 且共同功率為 1。只有共同資源 s 另有可信釋放旗標時，05 才 CLOSED。此反例防止把 worker 全員結束誤當全部權威已結束。橋接使用固定合成身份投影，並不生成完整父篇認證封套，也不實際驗證 s 的靜止，故不允許從此直接新開 05 世代。

| 正反情境 | 有限模型裁決 |
| --- | --- |
| 本地崩潰後重播 | 恢復已追加的狀態與 outbox |
| 已提交正確分片收據的重送 | 不重複建立成果 |
| 已發出停止但遠端尚未收到 | 延遲且仍有效的 START 可能被接受 |
| FENCE 早於 INSTALL | tombstone 阻止延遲安裝 |
| 局部過期、缺乏靜止證明 | 保持隔離，不出具 RELEASE |
| 偽造／改變 attempt、輸入或來源 | 拒絕 |
| 傳輸身份正確但數值錯誤 | 拒絕結果 |
| 第一世代 RELEASE 送往第二世代 | 拒絕，不影響新配置 |
| 舊成果語義不符或讀權未知 | 拒絕 ADOPT |
| 完整結果已封存，仍未釋放 | STOPPING，保留封存結果 |
| worker 全部 CLOSED，共同權威未釋放 | 05 仍 STOPPING |

上述只是有限純算術、可信事件來源與合成日誌的證據。未證明任意網路分割下可用性、物理工作活性、共識或故障轉移安全。

## 7. 可重播參考模型

以下 JavaScript 由三個 actor 的獨立 reducer 與日誌構成。append 在抽象原子追加後更新揮發 cache；crash 清除 cache；recover 由原始事件重新推導狀態。未調用檔案系統、實體程序或網路。transport harness 可以讀取所有抽象持久日誌驗證訊息來源，這是測試 oracle，不是生產協議。外部 reservation／quiet／access 旗標為可信前提，不是從 worker 自述產生的安全證據。只有固定兩世代、兩分片、固定窗口、單次 attempt、整數 oracle；完整 runtime 的版本及作用域需另核定。workflow 中各函數可能含多個事件，故 crashReplay 在 workflow 操作邊界注入，不宣稱所有細粒度崩潰點均已探索。

```javascript
const OWNERS=["a","b"],SHARDS=["lo","hi"],ACTORS=["c","a","b"];
function eq(a,b,msg=""){if(a!==b)throw Error("ASSERT "+msg+" "+String(a)+" != "+String(b))}

function copy(x){return JSON.parse(JSON.stringify(x))}

function same(a,b){return JSON.stringify(a)===JSON.stringify(b)}

function nat(x,n){return Number.isSafeInteger(x)&&x>=0&&x<=n}

function int(x){return Number.isSafeInteger(x)&&Math.abs(x)<=1000000}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>Object.prototype.hasOwnProperty.call(x,k))}

function spec(epoch,shard){
 const lo=shard==="lo"?0:2,owner=epoch===1?(shard==="lo"?"a":"b"):(shard==="lo"?"b":"a");
 return {field:"field-1",epoch,execution:"exec-"+epoch,grant:"exec-"+epoch+":"+owner,attempt:"exec-"+epoch+":"+shard+":1",worker:owner,shard,contract:"sum-0-4",input:"range-v1",partition:"two-disjoint-intervals",operator:"sum-int-v1",verification:"exact-v1",policy:"policy-v1",backend:"backend-v1",lo,hi:lo+2,start:epoch===1?2:10,end:epoch===1?10:18};
}

function ownSpec(epoch,owner){return SHARDS.map(sh=>spec(epoch,sh)).find(d=>d.worker===owner)}

function sem(d){return JSON.stringify([d.contract,d.input,d.partition,d.operator,d.verification,d.policy,d.lo,d.hi,d.shard])}

function oracle(d){let v=0;for(let i=d.lo;i<d.hi;i++)v+=i;return v}

function token(kind,d,value=null){return {kind,descriptor:copy(d),value}}

function validToken(m){
 if(!rec(m,["kind","descriptor","value"])||!["INSTALL","START","FENCE","RESULT","RELEASE"].includes(m.kind))return false;
 const d=m.descriptor;if(!d||![1,2].includes(d.epoch)||!SHARDS.includes(d.shard)||!same(d,spec(d.epoch,d.shard)))return false;
 return m.kind==="RESULT"?int(m.value):m.value===null;
}

function initial(actor){
 return actor==="c"?{now:0,epoch:0,phase:"IDLE",issued:[],accepted:{},artifacts:[],released:[],sealed:null,out:[]}:
 {now:0,epoch:0,phase:"EMPTY",attempt:"NONE",value:null,launchIntents:0,out:[]};
}

function emit(s,m){if(!s.out.some(x=>same(x,m)))s.out.push(m)}

function stopC(s){
 if(s.phase!=="ACTIVE")return;
 s.phase="STOPPING";for(const sh of SHARDS)emit(s,token("FENCE",spec(s.epoch,sh)));
}

function live(s){return s.epoch>0&&s.now<(s.epoch===1?10:18)}

function reduceC(old,a){
 const s=copy(old),no=()=>null;
 if(!a||typeof a!=="object")return no();
 if(a.type==="TICK"){
  if(!rec(a,["type","now"])||!nat(a.now,20)||a.now<=s.now)return no();s.now=a.now;if(!live(s))stopC(s);return s;
 }
 if(a.type==="OPEN"){
  if(!rec(a,["type","epoch","reservation"])||a.reservation!=="P"||a.epoch!==s.epoch+1||![1,2].includes(a.epoch)||!["IDLE","CLOSED"].includes(s.phase)||s.sealed!==null||s.now>=spec(a.epoch,"lo").end)return no();
  s.epoch=a.epoch;s.phase="ACTIVE";s.issued=[];s.accepted={};s.released=[];
  for(const sh of SHARDS)emit(s,token("INSTALL",spec(s.epoch,sh)));return s;
 }
 if(a.type==="STOP"){
  if(!rec(a,["type"])||s.phase!=="ACTIVE")return no();stopC(s);return s;
 }
 if(a.type==="ISSUE"){
  if(!rec(a,["type","shard"])||!SHARDS.includes(a.shard)||s.phase!=="ACTIVE"||!live(s)||s.now<spec(s.epoch,a.shard).start||s.accepted[a.shard]!==undefined)return no();
  if(!s.issued.includes(a.shard)){s.issued.push(a.shard);emit(s,token("START",spec(s.epoch,a.shard)))}return s;
 }
 if(a.type==="ADOPT"){
  if(!rec(a,["type","shard","artifact","access"])||s.phase!=="ACTIVE"||!live(s)||a.access!=="P"||!SHARDS.includes(a.shard)||s.issued.includes(a.shard)||s.accepted[a.shard]!==undefined)return no();
  const d=spec(s.epoch,a.shard),art=s.artifacts.find(x=>x.id===a.artifact);
  if(!art||art.epoch>=s.epoch||art.semantic!==sem(d)||art.value!==oracle(d))return no();
  s.accepted[a.shard]={source:"REUSED",artifact:art.id,value:art.value};return s;
 }
 if(a.type==="SEAL"){
  if(!rec(a,["type"])||s.phase!=="ACTIVE"||!live(s)||s.sealed!==null||!SHARDS.every(sh=>s.accepted[sh]!==undefined))return no();
  const vals=SHARDS.map(sh=>s.accepted[sh].value);
  s.sealed={epoch:s.epoch,contract:"sum-0-4",values:vals,result:vals.reduce((a,b)=>a+b,0)};
  stopC(s);return s;
 }
 if(a.type!=="MESSAGE"||!rec(a,["type","message"])||!validToken(a.message))return no();
 const m=a.message,d=m.descriptor;if(d.epoch!==s.epoch)return no();
 if(m.kind==="RESULT"){
  if(s.phase!=="ACTIVE"||!live(s)||!s.issued.includes(d.shard)||m.value!==oracle(d))return no();
  const id=d.attempt;
  if(s.accepted[d.shard]!==undefined)return s.accepted[d.shard].artifact===id&&s.accepted[d.shard].value===m.value?s:no();
  if(s.artifacts.some(x=>x.id===id))return no();
  s.artifacts.push({id,epoch:d.epoch,semantic:sem(d),value:m.value});
  s.accepted[d.shard]={source:"FRESH",artifact:id,value:m.value};return s;
 }
 if(m.kind==="RELEASE"){
  if(s.released.includes(d.worker)&&["STOPPING","CLOSED"].includes(s.phase))return s;
  if(s.phase!=="STOPPING")return no();s.released.push(d.worker);
  if(OWNERS.every(o=>s.released.includes(o)))s.phase="CLOSED";return s;
 }
 return no();
}

function reduceW(owner,old,a){
 const s=copy(old),no=()=>null;
 if(!a||typeof a!=="object")return no();
 if(a.type==="TICK"){
  if(!rec(a,["type","now"])||!nat(a.now,20)||a.now<=s.now)return no();s.now=a.now;
  if(s.phase==="INSTALLED"&&s.now>=ownSpec(s.epoch,owner).end)s.phase="FENCED";return s;
 }
 if(a.type==="COMPLETE"||a.type==="QUIET"){
  const keys=["type","descriptor",...(a.type==="COMPLETE"?["value"]:["proof"])];
  if(!rec(a,keys)||s.epoch===0||!same(a.descriptor,ownSpec(s.epoch,owner)))return no();
  const d=a.descriptor;
  if(a.type==="COMPLETE"){
   if(s.phase!=="INSTALLED"||s.now>=d.end||!int(a.value))return no();
   if(s.attempt==="REPORTED")return s.value===a.value?s:no();
   if(s.attempt!=="POSSIBLY_RUNNING")return no();
   s.attempt="REPORTED";s.value=a.value;emit(s,token("RESULT",d,a.value));return s;
  }
  if(a.proof!=="P")return no(); // external authority attests all effects stopped, not worker self-report
  if(s.phase==="CLOSED")return s;
  if(s.phase!=="FENCED")return no();
  s.phase="CLOSED";emit(s,token("RELEASE",d));return s;
 }
 if(a.type!=="MESSAGE"||!rec(a,["type","message"])||!validToken(a.message))return no();
 const m=a.message,d=m.descriptor;if(d.worker!==owner||d.epoch<s.epoch)return no();
 if(m.kind==="INSTALL"){
  if(d.epoch===s.epoch)return s.phase==="INSTALLED"&&s.now<d.end?s:no();
  if(!["EMPTY","CLOSED"].includes(s.phase)||s.now>=d.end)return no();
  s.epoch=d.epoch;s.phase="INSTALLED";s.attempt="NONE";s.value=null;return s;
 }
 if(m.kind==="FENCE"){
  if(d.epoch>s.epoch){if(!["EMPTY","CLOSED"].includes(s.phase))return no();s.epoch=d.epoch;s.attempt="NONE";s.value=null}
  if(s.phase!=="CLOSED"||d.epoch>old.epoch)s.phase="FENCED";return s;
 }
 if(m.kind==="START"){
  if(d.epoch!==s.epoch||s.phase!=="INSTALLED"||s.now<d.start||s.now>=d.end)return no();
  if(s.attempt!=="NONE")return s;
  s.attempt="POSSIBLY_RUNNING";s.launchIntents++;return s;
 }
 return no();
}

function reduce(actor,s,a){return actor==="c"?reduceC(s,a):reduceW(actor,s,a)}

function machine(){return {logs:Object.fromEntries(ACTORS.map(a=>[a,[]])),cache:Object.fromEntries(ACTORS.map(a=>[a,initial(a)]))}}

function replay(m,actor){
 let s=initial(actor);for(const a of m.logs[actor]){s=reduce(actor,s,a);if(s===null)throw Error("INVALID_JOURNAL")}return s;
}

function append(m,actor,a){
 if(m.cache[actor]===null)return false;
 const next=reduce(actor,m.cache[actor],a);if(next===null)return false;
 // Simulated atomic append before reply. No physical launch or fsync is performed.
 m.logs[actor].push(copy(a));m.cache[actor]=next;return true;
}

function crash(m,actor){m.cache[actor]=null}

function recover(m,actor){m.cache[actor]=replay(m,actor)}

function deliver(m,from,to,msg){
 // Harness provenance oracle: actual transport needs authenticated durable outbox records.
 if(!ACTORS.includes(from)||!ACTORS.includes(to)||!validToken(msg))return false;
 const d=msg.descriptor,down=["INSTALL","START","FENCE"].includes(msg.kind);
 if(down?(from!=="c"||to!==d.worker):(from!==d.worker||to!=="c"))return false;
 if(!replay(m,from).out.some(x=>same(x,msg)))return false;
 return append(m,to,{type:"MESSAGE",message:msg});
}

function send(m,kind,epoch,shard,value=null){
 const d=spec(epoch,shard),down=["INSTALL","START","FENCE"].includes(kind);
 return deliver(m,down?"c":d.worker,down?d.worker:"c",token(kind,d,value));
}

function invariant(m){
 const C=replay(m,"c");
 for(const a of ACTORS){if(m.cache[a]!==null)eq(same(m.cache[a],replay(m,a)),true,"replay "+a)}
 for(const a of C.released){const w=replay(m,a);eq(w.epoch,C.epoch);eq(w.phase,"CLOSED")}
 if(C.phase==="CLOSED"){eq(C.released.length,2);for(const o of OWNERS)eq(replay(m,o).phase,"CLOSED")}
 eq(new Set(C.artifacts.map(a=>a.id)).size,C.artifacts.length);
 for(const sh of SHARDS){const x=C.accepted[sh];if(x){const d=spec(C.epoch,sh),art=C.artifacts.find(a=>a.id===x.artifact);eq(!!art,true);eq(art.semantic,sem(d));eq(x.value,oracle(d));eq(art.value,x.value)}}
 if(C.sealed!==null){eq(C.sealed.result,6);eq(C.sealed.values.join(","),"1,5");eq(["STOPPING","CLOSED"].includes(C.phase),true)}
 for(const o of OWNERS){const w=replay(m,o);eq(w.launchIntents<=2,true);eq(w.epoch<=C.epoch,true)}
}

function must(m,actor,a){eq(append(m,actor,a),true,actor+":"+a.type)}

function tx(m,kind,e,sh,v=null){eq(send(m,kind,e,sh,v),true,kind+":"+e+":"+sh)}

function tick(m,n){for(const a of ACTORS)must(m,a,{type:"TICK",now:n})}

function open(m,e){must(m,"c",{type:"OPEN",epoch:e,reservation:"P"})}

function issue(m,e,sh){must(m,"c",{type:"ISSUE",shard:sh});tx(m,"START",e,sh)}

function complete(m,e,sh,val=oracle(spec(e,sh))){const d=spec(e,sh);must(m,d.worker,{type:"COMPLETE",descriptor:d,value:val})}

function quiet(m,e,sh){const d=spec(e,sh);must(m,d.worker,{type:"QUIET",descriptor:d,proof:"P"})}

function finish(m,e,sh){tx(m,"FENCE",e,sh);quiet(m,e,sh);tx(m,"RELEASE",e,sh)}

function workflow(){
 // Every operation is a separately durable local transition or authenticated delivery.
 return [
 m=>open(m,1),m=>tx(m,"INSTALL",1,"lo"),m=>tx(m,"INSTALL",1,"hi"),m=>tick(m,2),
 m=>issue(m,1,"lo"),m=>issue(m,1,"hi"),m=>complete(m,1,"lo"),m=>tx(m,"RESULT",1,"lo",1),
 m=>must(m,"c",{type:"STOP"}),m=>finish(m,1,"lo"),m=>finish(m,1,"hi"),
 m=>open(m,2),m=>tx(m,"INSTALL",2,"lo"),m=>tx(m,"INSTALL",2,"hi"),
 m=>must(m,"c",{type:"ADOPT",shard:"lo",artifact:spec(1,"lo").attempt,access:"P"}),
 m=>tick(m,10),m=>issue(m,2,"hi"),m=>complete(m,2,"hi"),m=>tx(m,"RESULT",2,"hi",5),
 m=>must(m,"c",{type:"SEAL"}),m=>finish(m,2,"hi"),m=>finish(m,2,"lo")
 ];
}

function tests(){
 const counts={crashReplay:0,deliveryOrder:0,identity:0,scenarios:0,invalid:0};
 const steps=workflow();
 // Crash/restart each actor after every workflow boundary, including after result append and before its delivery.
 for(let cut=0;cut<=steps.length;cut++)for(const actor of ACTORS){
  const m=machine();for(let i=0;i<=steps.length;i++){
   if(i===cut){const before=replay(m,actor);crash(m,actor);eq(append(m,actor,{type:"STOP"}),false);recover(m,actor);eq(same(m.cache[actor],before),true)}
   if(i<steps.length){steps[i](m);invariant(m)}
  }
  eq(m.cache.c.phase,"CLOSED");eq(m.cache.c.sealed.result,6);eq(m.cache.c.artifacts.length,2);eq(m.cache.a.launchIntents+m.cache.b.launchIntents,3);counts.crashReplay++;
 }
 // Arbitrary order of the two release deliveries, with duplicate messages and coordinator restart.
 for(const first of SHARDS)for(const duplicate of [false,true])for(const restart of [false,true]){
  const m=machine();for(const op of steps.slice(0,9))op(m);
  for(const sh of SHARDS){tx(m,"FENCE",1,sh);quiet(m,1,sh)}
  tx(m,"RELEASE",1,first);eq(m.cache.c.phase,"STOPPING");
  if(duplicate)tx(m,"RELEASE",1,first);
  if(restart){crash(m,"c");recover(m,"c")}
  eq(append(m,"c",{type:"OPEN",epoch:2,reservation:"P"}),false);
  tx(m,"RELEASE",1,SHARDS.find(x=>x!==first));eq(m.cache.c.phase,"CLOSED");invariant(m);counts.deliveryOrder++;
 }
 // Exact attempt/contract/input/placement bindings and source provenance.
 const a=machine();for(const op of steps.slice(0,7))op(a);
 const r=token("RESULT",spec(1,"lo"),1);
 for(const k of Object.keys(r.descriptor)){
  const bad=copy(r);bad.descriptor[k]=typeof bad.descriptor[k]==="number"?bad.descriptor[k]+1:bad.descriptor[k]+"-bad";
  eq(deliver(a,"a","c",bad),false);counts.identity++;
 }
 eq(deliver(a,"b","c",r),false);eq(deliver(a,"a","c",{...r,value:2}),false);counts.identity+=2;
 const m=machine();for(const op of steps.slice(0,8))op(m);tx(m,"RESULT",1,"lo",1);eq(m.cache.c.artifacts.length,1);counts.scenarios++;
 // Correct output is not quiescence. A missing proof prevents release and the next generation.
 must(m,"c",{type:"STOP"});tx(m,"FENCE",1,"lo");eq(append(m,"a",{type:"QUIET",descriptor:spec(1,"lo"),proof:"U"}),false);eq(send(m,"RELEASE",1,"lo"),false);eq(append(m,"c",{type:"OPEN",epoch:2,reservation:"P"}),false);counts.scenarios++;
 quiet(m,1,"lo");tx(m,"RELEASE",1,"lo");crash(m,"b");eq(send(m,"FENCE",1,"hi"),false);eq(m.cache.c.phase,"STOPPING");recover(m,"b");finish(m,1,"hi");eq(m.cache.c.phase,"CLOSED");counts.scenarios++;
 open(m,2);eq(send(m,"RESULT",1,"lo",1),false);eq(send(m,"RELEASE",1,"lo"),false);eq(send(m,"START",1,"hi"),false);counts.scenarios++;
 eq(append(m,"c",{type:"ADOPT",shard:"hi",artifact:spec(1,"lo").attempt,access:"P"}),false);
 eq(append(m,"c",{type:"ADOPT",shard:"lo",artifact:spec(1,"lo").attempt,access:"U"}),false);
 must(m,"c",{type:"ADOPT",shard:"lo",artifact:spec(1,"lo").attempt,access:"P"});eq(m.cache.c.accepted.lo.source,"REUSED");counts.scenarios++;
 // A delayed authorized START can arrive before a disconnected worker observes the fence.
 const d=machine();for(const op of steps.slice(0,4))op(d);must(d,"c",{type:"ISSUE",shard:"hi"});must(d,"c",{type:"STOP"});
 tx(d,"START",1,"hi");complete(d,1,"hi");eq(send(d,"RESULT",1,"hi",5),false);finish(d,1,"hi");eq(send(d,"START",1,"hi"),false);counts.scenarios++;
 // Fence overtakes INSTALL, persistent tombstone rejects the delayed grant.
 const f=machine();open(f,1);must(f,"c",{type:"STOP"});tx(f,"FENCE",1,"lo");quiet(f,1,"lo");tx(f,"RELEASE",1,"lo");eq(send(f,"INSTALL",1,"lo"),false);counts.scenarios++;
 // Expiry is a local fence, not a release.
 const l=machine();for(const op of steps.slice(0,6))op(l);must(l,"b",{type:"TICK",now:10});eq(l.cache.b.phase,"FENCED");eq(send(l,"RELEASE",1,"hi"),false);eq(l.cache.c.phase,"ACTIVE");must(l,"c",{type:"TICK",now:10});eq(l.cache.c.phase,"STOPPING");counts.scenarios++;
 // Wrong numeric result has valid transport provenance but cannot be admitted.
 const wrong=machine();for(const op of steps.slice(0,6))op(wrong);complete(wrong,1,"lo",9);eq(send(wrong,"RESULT",1,"lo",9),false);eq(wrong.cache.c.artifacts.length,0);eq(append(wrong,"c",{type:"SEAL"}),false);counts.scenarios++;
 // Re-delivered START after local crash cannot create another launch intent.
 const w=machine();for(const op of steps.slice(0,5))op(w);crash(w,"a");recover(w,"a");tx(w,"START",1,"lo");eq(w.cache.a.launchIntents,1);counts.scenarios++;
 const s=machine();for(const op of steps.slice(0,20))op(s);eq(s.cache.c.sealed.result,6);eq(s.cache.c.phase,"STOPPING");eq(s.cache.c.released.length,0);eq(append(s,"c",{type:"SEAL"}),false);crash(s,"c");recover(s,"c");eq(s.cache.c.sealed.result,6);counts.scenarios++;
 for(const ev of [null,{type:"OPEN",epoch:1,reservation:"U"},{type:"OPEN",epoch:2,reservation:"P"},{type:"SEAL"},{type:"TICK",now:-1},{type:"ISSUE",shard:"other"}]){eq(append(machine(),"c",ev),false);counts.invalid++}
 eq(deliver(machine(),"c","a",token("INSTALL",spec(1,"lo"))),false);counts.invalid++;
 return counts;
}

function bridge(source){
 const P=Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {fixture,init,event,activate,checked,held,owners};"))();
 const c=P.fixture(1,12),e=c.approved[0];let st=P.activate(c,P.init(c),e);
 const m=machine();eq(st.tx[e.execution].phase,"ACTIVE");open(m,1);
 // 06's a,b are worker domains; 05's s is separately retained infrastructure authority.
 tx(m,"INSTALL",1,"lo");tx(m,"INSTALL",1,"hi");tick(m,2);issue(m,1,"lo");complete(m,1,"lo");tx(m,"RESULT",1,"lo",1);
 must(m,"c",{type:"STOP"});st=P.checked(c,st,P.event(e,"ABORT"));finish(m,1,"lo");
 eq(m.cache.c.released.includes("a"),true);st=P.checked(c,st,P.event(e,"RELEASE","a",1,{quiet:"P"}));
 eq(P.held(st,c,"gpu-a"),0);eq(P.held(st,c,"gpu-b"),1);eq(P.held(st,c,"power"),1);
 finish(m,1,"hi");st=P.checked(c,st,P.event(e,"RELEASE","b",1,{quiet:"P"}));
 eq(m.cache.c.phase,"CLOSED");eq(st.tx[e.execution].phase,"STOPPING");eq(P.held(st,c,"power"),1);
 st=P.checked(c,st,P.event(e,"RELEASE","s",1,{quiet:"P"}));eq(st.tx[e.execution].phase,"CLOSED");
 return {groups:4,workerClosedBeforeShared:true,remainingSharedBeforeItsProof:1,parentClosed:st.tx[e.execution].phase,verifiedArtifacts:m.cache.c.artifacts.length,scope:"synthetic projection; separate shared-authority proof; not an execution adapter"};
}

console.log(tests());
```

| 驗證項目 | 通過分組案例 |
| --- | ---: |
| 三 actor 與 workflow 邊界崩潰重播 | 69 |
| 釋放順序、重送及協調者恢復 | 8 |
| 封套／嘗試身份與來源負控制 | 20 |
| 故障、fence、重用與封存正反例 | 11 |
| 非法或缺證事件 | 7 |
| 本篇合計 | 115 |
| 05→06 額外接口核對 | 4 |

每條完整崩潰重播情境均核對最終值 6、兩份已驗證 artifact、三份邏輯 launch intent 及 CLOSED。另有延遲 START、錯誤值、過期、舊成果權限、已封存未釋放等獨立負例。分組可能重疊，不是獨立真實故障、完整交錯狀態空間或持久資料庫測試。bridge(source) 僅可接受已核對固定 blob 的可信 05 原稿，會動態抽取執行其 JavaScript；不得用於任意第三方文本。本輪在隔離 JavaScript 實際執行 tests、bridge，並從正式原稿重新抽取復驗。

## 8. 未閉合問題、工程門檻及下一輪

本輪自主採用單場兩世代、兩 worker、固定分片、各 actor 獨立抽象日誌、單調局部時鐘、固定權威、無同世代重試、舊世代完全閉合後重構、精確整數 oracle。保留 AIDCC-12 G1/G2 及 SDIEB-09 X02/X03 的部署阻斷。不把串行模擬改稱真實分散式持久交易；未實作 disk WAL/fsync、共識、認證、後端 fencing、實際 launch 對帳、物理終止、真實資料儲存與權限撤銷、跨域共享設施的實測釋放。前篇及 Runtime 不變，沒有調用第三方計算資源。

正式工程應先以受信本機程序與可故障注入持久 journal 驗證 append、reply、launch、stop、seal、release 各崩潰點；持久化 fencing 必須延伸至外部作用權威，不能僅在協調者內存在。再取得授權的雙主機環境，測試失聯、恢復、訊息延遲、重放、共享容量及真正的物理靜止。若終止證據不足，維持隔離；若缺少新 grant，維持原問題未完成。不得以有限重播結果替代這些測試。

下一輪 HDSCF-07｜跨集群結果合併、精度與可驗證計算：延伸本篇純整數 oracle 與兩片覆蓋，研究一般有序分片證據、依賴內容閉包、重複／矛盾收據、精度與數值誤差界、融合順序及證據等級。不同精度、抽查或冗餘不得無證升格為精確證明。

## 9. 來源與追溯

- [R1] Dean, J. & Ghemawat, S. (2004). MapReduce: Simplified Data Processing on Large Clusters. OSDI 2004. https://www.usenix.org/legacy/publications/library/proceedings/osdi04/tech/full_papers/dean/dean_html/ 。工作失效、重執行及中間結果背景。
- [R2] Burrows, M. (2006). The Chubby lock service for loosely-coupled distributed systems. OSDI 2006, 335–350. https://www.usenix.org/legacy/event/osdi06/tech/full_papers/burrows/burrows_html/ 。延遲操作、鎖世代及 sequencer 背景，不等同物理 GPU fencing。
- [R3] Gray, J. & Lamport, L. (2006). Consensus on Transaction Commit. ACM Transactions on Database Systems, 31(1), 133–160. https://www.microsoft.com/en-us/research/publication/consensus-on-transaction-commit/ 。交易提交及阻塞背景。
- [R4] HDSCF-00～05 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/2002e4b6d7fd1b9d1379113e9b7111d7a9ab98f8/research/HDSCF
- [R5] AIDCC-09/12 固定版本：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R6] SDIEB-09：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

未完成系統性文獻審查、同行評審、安全審計或真實部署。

**計算機可以失去構成自己的設備，卻不必失去已經被證明的成果；真正的計算連續性，在於每一次重構都能保留真實的證據，而不繼承已經失效的權力。**
