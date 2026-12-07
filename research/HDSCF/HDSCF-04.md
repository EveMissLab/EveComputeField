# HDSCF-04｜問題導向的集群構成及配置搜尋：語義、物理拓撲與時隙的聯合構成

- English: Problem-Driven Cluster Constitution and Placement Search — Joint Semantic, Physical and Temporal Scheduling
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限聯合搜尋、共同資源守恆及父篇介面復驗；非生產排程器、實體集群或真實模型規劃
- Canonical source: research/HDSCF/HDSCF-04.md
- 固定父提交：3a1ac8cfb309555547b74ede3487c699f4050d23
- 父篇 HDSCF-03 blob：dd45e132ac9cc6ba5d0511a9e71777df6ebc0046

## 摘要

HDSCF-01 將任務分割與逐埠語義保真繫結，02 建立物理身份與多維共同資源，03 建立時間化多跳通信與保管門檻。本篇將三者接入同一有限候選搜尋：對外部已核定且等價的分割方案，枚舉設備選擇、計算起始時隙、逐邊通信路徑及逐跳起始時隙，重新核算依賴、共同資源、資料資格、端點及中繼緩衝、時限與完整已列成本。提出跨計算／通信的同身份時隙守恆、有限菜單最優及搜尋未完成判準，並建立非支配時間／成本前沿。以獨立算術枚舉對照兩設備有限子域，另實際調用固定 01～03 原稿的參考函數做共同子域復驗。保留單機優勢、區塊融合優勢、跨域加速、硬預算、未知、共享功率超額及搜尋截斷等反例。未建立實際授權交易、模型自主分解、GPU、跨主機或全球網路的部署證據。

## 1. 問題構成集群不是任意挑選設備

異質 DAG 排程已有 HEFT、CPOP 等重要方法 [R1]；經典 job shop 模型亦以工作先後、設備互斥及 makespan 為核心 [R2]。本文不宣稱發明這些問題或精確枚舉。研究責任在於將原始意圖的等價證明、候選分割、物理身份與授權、共享通信及資源時間窗保留至同一份候選計算環境。有限精確求解器只作後續啟發式、CP/SAT/MILP 或智能規劃的基準，不宣稱勝過既有 HPC 排程器。

    trusted typed contract
      -> verified partition candidates (01)
      -> certified device profiles and physical identities (02)
      -> authorized message obligations and topology (03)
      -> joint finite placement / routing / scheduling (04)
      -> proposed reservations (05)
      -> actual execution / receipts / quiescence (06/07)

最後三個箭頭尚未取得生產驗收。即使圖無環、各節點有合適的硬體，也不代表共同排程可行；即使排程在模型內可行，也不代表資源所有者已批准派送。

## 2. 有界候選語義與聯合排程契約

固定原始契約 c，給定有限分割菜單，每個候選須由上游可信檢查器核定且具有相同結果、精度及原始投影。本輪不生成任意分割，也不自行接受模型聲稱的等價重寫。融合、不同摘要、改變 DAG 或移動資料須另有語義證明。若候選集不完整，已知菜單最優不代表一般問題全域最優。

每個分割有原子區塊 DAG、逐埠通信義務及設備 profile。區塊 j 在設備 d 的候選 profile 含時長 $p_{j,d}>0$、增量成本 $c_{j,d}$、資源需求向量 $a_{j,d,r}$ 與 P/F/U 資格。設備 CPU/GPU 種類不代替數值證據；需求依工作及設備核定。模型只接收已解析為唯一物理 backing 的設備 ID，不對別名二次計量。profile 的資源欄精確涵蓋目錄指定的必要欄；缺欄拒絕。明示零須有根據，不能用零代替缺測。目錄本身的完整性須由外部權威驗證。

每個候選選擇 $\phi(j)$ 與開始時間 $s_j$，完成時間

$$
e_j=s_j+p_{j,\phi(j)}.
$$

共同前處理、收尾各為 a、z，硬期限 D，要求 $a\leq s_j$ 且 $e_j\leq D-z$；候選完成時間

$$
T=\max_j e_j+z.
$$

a、z 的資源及成本須另經合法保留，已反映於剩餘容量及固定費。本輪 profile 時長包含輸入就緒後計算、局部驗證及必要清理。資料持久存放另有 buffer 或外部已核定儲存。無任意搶占或動態執行時間。若時長僅為保守上界，排序只比較候選預留長度，不是實測加速證書。

原始切割埠 e 若源、目的區塊合置同一 backing，仍需局部資料權利及有序依賴；額外局部搬移時間、費用假定已納入 profile。若不同設備，枚舉 03 的有向簡單路徑，固定消息量 $d_e>0$、速率 $r_e>0$、每跳非序列化時間 $\alpha_l$：

$$
q_{e,l}=\alpha_l+\lceil d_e/r_e\rceil .
$$

第一跳不得早於源區塊完成，每跳不得早於前跳完整到達，最後到達不得晚於目的區塊開始。局部合置要求源完成不晚於目的開始。不以提前部分輸出、cut-through 或流水線悄悄弱化原子區塊語義。不同協議須另立證書。

## 3. 共同物理資源的時間化守恆

令 R 為已核定物理資源帳本集合，資源 r 於整窗有固定剩餘容量 $K_r$；可對應局部槽、記憶體、主機 RAM、共享功率、方向鏈路、共同 fabric、資料緩衝等。不同維度不可直接相加。同一底層 backing 只能有一份相應守恆帳本，且其設備、主機、機櫃等多重容量限制均須核對。

令 $J_{r,t}$ 為計算 profile 在時隙 t 的需求總和，$L_{r,t}$ 為通信各 hop 在預留窗口內的需求總和（可包含共享電力等額外固定負載），$B_{r,t}$ 為另外已列的儲存等需求。逐資源逐時隙要求：

$$
J_{r,t}+L_{r,t}+B_{r,t}\leq K_r.
$$

本輪所有邊界消息（含合置）在每個訪問設備均於整個八時隙窗口保守預留一份 payload 大小的專屬 buffer，包含源、目的與中繼；不同消息即使同源也不自行去重。如此源區塊完成後等待傳輸、消息到達後等待目的區塊時，不因計算活動窗結束而漏記 payload。局部工作記憶體與邊界 buffer 假定有不重疊 backing；若共享底層記憶體，須由外部權威增設共同容量及一致負載映射，本有限 schema 不自動導出。其他原始輸入、最終輸出、跨窗口持久儲存、協議、驗證及清理資源須在完整外部契約中保留。此模型可能過度保守，不是最小實際記憶體配置。

**命題 04-A（跨活動類別的條件式守恆）。** 在身份唯一、容量與需求界可信、所有共同資源已登錄、實際占用不超出其保留窗口及上界、原子預留成立的條件下，上述不等式保證已列維度不超配。證明：各實際負載均受相應預留上界限制，對固定 r,t 求和即得。不同活動各自不超配，不能推出合計不超配；只有在 backing 確認獨立或餘額正確傳遞時才可分開判定。若共同功率上限 4、計算占用 3、通信占用 2，各自通過但同時合計 5，須拒絕。本輪實際構造該反例。02 整窗保留是另一個保守政策；時隙重用仍須確認實際終止與資源釋放，兩種政策不能重複出售同一資產。

## 4. 聯合搜尋、非支配前沿與有限最優性

硬門檻先於目標：契約、能力、局部使用／跨域移轉／中繼保管、依賴、容量、期限及預算。F 或已知違反使候選 BLOCKED；只有 U 且其他已知約束通過，保持 UNRESOLVED；非法結構、錯路徑、過期 subject 拒絕。U 只適用外部資格旗標，不能代替未知時間或需求。U 候選不進入已核定菜單，但可能在取證後改善最優值。

令共同固定費 $F_0$、每跳固定費 $F_l$、payload 單位費 $w_l$。完整已列成本：

$$
C=F_0+\sum_j c_{j,\phi(j)}+\sum_e\sum_{l\in p_e}(F_l+w_l d_e).
$$

所有費用採同一貨幣／會計口徑，涵蓋必要保留、設備、電力、儲存、驗證、規劃及清理，避免重複。未核定費用在外部阻斷。本模型無真實費率。先最小化 T，再 C，再固定候選字串消除平手；另計時間／成本 Pareto 前沿。

最多三區塊、三設備、六邊、六方向鏈路、八時隙；工作不搶占，每區塊選單一 profile，跨設備邊只選簡單路徑、整消息存儲轉發。先依固定拓撲順序枚舉設備及開始時點，排除早於前驅完成者，再對每邊枚舉介於源完成與目的開始之間的所有路徑與逐跳起始時點。每個完整候選由 inspect 重建共同帳本。目錄中合法但長於窗口的鏈路或工作 profile 仍保留；僅排除其不可行時窗。

**命題 04-B（有限已核定菜單的最優與中止邊界）。** 在固定完整有限菜單及模型內，若未被截斷且至少一個已准入候選存在，依字典序選出者為全部已准入候選的最優值。證明：任一可行計畫的區塊設備及時點均在枚舉範圍，所有合法依賴的路徑與起始時點亦包含；前驅完成下界不排除合法計畫。完整候選經同一檢查器，故取最小值成立。若達搜尋上限，回 INCOMPLETE，只提供已核對的 incumbent，不得標記最優或無解；無已知可行但有未核定候選，回 UNRESOLVED；完整窮舉未有認證方案，只表示有限菜單無認證計畫，而非物理不可行。若未知路徑根本未列入目錄，無法對其狀態作結論。

**命題 04-C（有限非支配前沿）。** 對同一契約且通過硬限制的有限方案，按時間遞增、同時依成本遞增排序，只保留成本嚴格小於所有前序方案者，所保留的不同時間／成本點恰為非支配前沿。證明：被排除者具有前序時間、成本均不大之見證（相同點合併）；保留點無更早或同時且成本不大之不同點，較晚點不能支配其時間。此不證明未核定候選無更佳點；INCOMPLETE 僅有已探索的暫時前沿。資料或授權改變應重新求解。

## 5. 合成正反例與聯邦構成策略

固定兩設備 A、B。區塊 x 僅 A 可用、時長 3、成本 2；後續 y 在 A 時長 4、成本 2，在 B 時長 1、成本 5。依賴消息大小 1、速率 1、非序列化時間 1、通信費 1。共同前後處理本例為零，期限 8。

| 方案 | 工作與通信窗 | 時間 | 成本 |
| --- | --- | ---: | ---: |
| A 單設備 | x:[0,3)，y:[3,7) | 7 | 4 |
| A+B 聯邦 | x:[0,3)，A→B:[3,5)，y:[5,6) | 6 | 8 |

兩者皆非支配點，單設備較省錢，聯邦較快。硬預算 4 時選 A；跨域 lag 升至 3 時選 A；B 的適配資格 U 時仍有已知可行 A，但未知候選不得假定不存在。若另有經證明等價的融合候選，可能比聯邦更快、更省；本輪用假定 profile 展示，不當作真實量測。共享功率反例另加區塊 z 於 [3,5) 占 3，與通信占 2 合計 5 超過 4，固定排程拒絕；不推論無其他合法時序。取消直接路徑可採已核定第三設備中繼；若保管資格 U 或 buffer 不足，則保留單設備優勢。

## 6. 01～03 固定來源的整合驗證

本輪從固定父提交取得三篇原稿，核對 Git blob：

| 父篇 | 固定 blob SHA |
| --- | --- |
| HDSCF-01 | 8e3093607e04b418d7fd166850434ebc6ccc976d |
| HDSCF-02 | 451a47cae43d20545ac77a758872180ae04eadee |
| HDSCF-03 | dd45e132ac9cc6ba5d0511a9e71777df6ebc0046 |

取 01 原始整數圖的雙區塊分割，以 02 bindPartition 繫結三個原始跨埠接口、工作及資源 profile；02 fixture 的 d0/d1 同域直接鏈路可行。將局部、主機、設施、鏈路與 fabric 身份轉接成 04 資源帳本；僅對此 fixture 明示 delay 是非序列化合成時間，不把任意延遲上界當作需再加序列化的固定項。04 枚舉雙設備完成時間 5、成本 7、三個消息 LAN 峰值 3；實際將選中時窗及方向交給 03 原始 check，回 FEASIBLE_IN_MODEL、峰值一致。通信費在該 fixture 設為零是明示合成假設，並不代表真實通信免費。02 靜態共同資源與 03 通信檢查僅是共同子域核對，不表示通用 lowering、動態交易及共享物理功率已閉合。新增 buffer 為合成擴展，未由父篇自動推導。

另取同一 01 圖的單區塊分割；兩分割 exact-in-model 輸出同為 (15,5)。外部給融合候選時長 4、成本 3，外層選融合。這只示範已核定分割可比較，不代表真實融合必然較快。chooseMenu 的共同 contract 字串並非等價證明，正式輸入必須重新核對分割證書、能力、資料與配置。另保留商圖循環拒絕與規格變更導致 STALE_SUBJECT。

第一次整合嘗試將合法鏈路的 lag 上限誤設為八時隙，父篇既有遠端鏈路時間 9 使整份目錄被拒絕。修正為合法目錄時長與候選窗口分離；同樣允許長於窗口的合法工作 profile，路徑及開始時間枚舉仍以期限排除不可行候選。此修正未改父篇，已新增回歸檢查。不能為使新模型可行而改寫舊鏈路時間。

## 7. 可重播有限參考模型

JavaScript 接收普通、已嚴格解碼合成資料；三設備、三區塊、八時隙、最多四分割候選及 48 資源；合法鏈路或工作時長可超出八時隙窗口。inspect 重建各帳本，不信任候選聲稱的峰值；subject 是固定資料 JSON 字串，非密碼學身份、完整 ExecutionEnvelope 或持久權威。solve 的 visited 記任務指派、路徑選擇及完整候選檢查節點，非硬體操作數；路徑局部生成為另有固定小上界的操作，並非實時牆鐘超時。known、blocked、unresolved 只計完成檢查的候選；因果／路徑結構提前排除的不計入。chooseMenu 要求相同外部可信原契約、前後處理及硬限制；不自行證明候選語義。兩設備直接鏈路 oracle 以獨立時間迴圈重建各資源占用，另以獨立非支配判斷驗證 Pareto 前沿。

```javascript
const H=8,G=["P","F","U"];
function eq(a,b){if(a!==b)throw Error("ASSERT "+String(a)+" != "+String(b))}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>Object.prototype.hasOwnProperty.call(x,k))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)}

function uniq(a){return new Set(a).size===a.length}

function list(a,min,max,f){return dense(a,min,max)&&a.every(f)&&uniq(a.map(x=>x.id))}

function asc(a,b){return a<b?-1:a>b?1:0}

function validCatalog(c){
 if(!rec(c,["revision","resources","devices","links"])||!nat(c.revision,1000000)||!c.revision)return false;
 if(!list(c.resources,1,48,r=>rec(r,["id","cap","gate"])&&id(r.id)&&nat(r.cap,128)&&G.includes(r.gate)))return false;
 const R=c.resources.map(r=>r.id),keys=a=>dense(a,1,16)&&a.every(k=>R.includes(k))&&uniq(a);
 if(!list(c.devices,1,3,d=>rec(d,["id","region","gate","req","buffer"])&&id(d.id)&&id(d.region)&&G.includes(d.gate)&&keys(d.req)&&R.includes(d.buffer)&&!d.req.includes(d.buffer)))return false;
 const D=c.devices.map(d=>d.id);
 if(!uniq(c.devices.map(d=>d.buffer)))return false;
 // A valid link may be slower than the planning horizon. Only candidate routes are time-limited.
 return list(c.links,0,6,l=>rec(l,["id","from","to","gate","lag","fee","unit","rateKeys","extra"])&&id(l.id)&&D.includes(l.from)&&D.includes(l.to)&&l.from!==l.to&&G.includes(l.gate)&&nat(l.lag,1000)&&nat(l.fee)&&nat(l.unit)&&keys(l.rateKeys)&&l.extra!==null&&typeof l.extra==="object"&&!Array.isArray(l.extra)&&Object.keys(l.extra).every(k=>R.includes(k)&&!l.rateKeys.includes(k)&&nat(l.extra[k],128)))&&uniq(c.links.map(l=>l.from+":"+l.to));
}

function order(s){
 const done=new Set(),out=[];
 for(let i=0;i<s.tasks.length;i++)for(const t of s.tasks.slice().sort((a,b)=>asc(a.id,b.id)))if(!done.has(t.id)&&s.edges.filter(e=>e.to===t.id).every(e=>done.has(e.from))){done.add(t.id);out.push(t.id)}
 return out.length===s.tasks.length?out:null;
}

function validSpec(c,s){
 if(!rec(s,["contract","variant","gate","open","close","deadline","budget","fixed","tasks","edges"])||typeof s.contract!=="string"||s.contract.length<1||s.contract.length>50000||!id(s.variant)||!G.includes(s.gate)||!nat(s.open,H)||!nat(s.close,H)||!nat(s.deadline,H)||s.open+s.close>=s.deadline||!nat(s.budget,1000000)||!nat(s.fixed,1000000))return false;
 const D=c.devices.map(d=>d.id);
 if(!list(s.tasks,1,3,t=>rec(t,["id","gate","options"])&&id(t.id)&&G.includes(t.gate)&&dense(t.options,1,3)&&uniq(t.options.map(o=>o?.device))&&t.options.every(o=>{if(!rec(o,["device","gate","dur","cost","use"])||!D.includes(o.device)||!G.includes(o.gate)||!nat(o.dur,1000)||!o.dur||!nat(o.cost,1000000))return false;const d=c.devices.find(d=>d.id===o.device);return rec(o.use,d.req)&&d.req.every(k=>nat(o.use[k],128))})))return false;
 const T=s.tasks.map(t=>t.id);
 return list(s.edges,0,6,e=>rec(e,["id","from","to","size","rate","gate","localGate","transfer","custody"])&&id(e.id)&&T.includes(e.from)&&T.includes(e.to)&&e.from!==e.to&&nat(e.size,32)&&e.size>0&&nat(e.rate,64)&&e.rate>0&&[e.gate,e.localGate,e.transfer].every(g=>G.includes(g))&&rec(e.custody,D)&&D.every(d=>G.includes(e.custody[d])))&&order(s)!==null;
}

function subject(c,s){return JSON.stringify([c,s])}

function duration(e,l){return l.lag+Math.ceil(e.size/e.rate)}

function plan(c,s,tasks,routes){return {subject:subject(c,s),tasks,routes}}

function inspect(c,s,p){
 if(!validCatalog(c)||!validSpec(c,s)||!rec(p,["subject","tasks","routes"])||!list(p.tasks,s.tasks.length,s.tasks.length,t=>rec(t,["id","device","start"])&&id(t.id)&&id(t.device)&&nat(t.start,H))||!list(p.routes,s.edges.length,s.edges.length,r=>rec(r,["id","path","starts"])&&id(r.id)&&dense(r.path,0,2)&&r.path.every(id)&&dense(r.starts,r.path.length,r.path.length)&&r.starts.every(x=>nat(x,H))))return {status:"INVALID"};
 if(p.subject!==subject(c,s))return {status:"STALE_SUBJECT"};
 const tm=new Map(p.tasks.map(t=>[t.id,t])),rm=new Map(p.routes.map(r=>[r.id,r])),dm=new Map(c.devices.map(d=>[d.id,d])),lm=new Map(c.links.map(l=>[l.id,l])),rr=new Map(c.resources.map(r=>[r.id,r]));
 if(!s.tasks.every(t=>tm.has(t.id))||!s.edges.every(e=>rm.has(e.id)))return {status:"INVALID"};
 const uses=new Map(c.resources.map(r=>[r.id,Array(H).fill(0)])),ends=new Map(),fail=[],unknown=[];
 let cost=s.fixed;
 function gate(g,reason){if(g==="F")fail.push(reason);if(g==="U")unknown.push(reason)}
 function reserve(k,lo,hi,n){
   if(n===0)return;
   gate(rr.get(k).gate,"resource:"+k);
   if(lo<0||hi>H||lo>hi){fail.push("window:"+k);return}
   for(let t=lo;t<hi;t++)uses.get(k)[t]+=n;
 }
 gate(s.gate,"contract");
 for(const t of s.tasks){
   const a=tm.get(t.id),o=t.options.find(o=>o.device===a.device);if(!o)return {status:"INVALID_OPTION"};
   const d=dm.get(a.device),end=a.start+o.dur;
   if(a.start<s.open||end>s.deadline-s.close)fail.push("task-window:"+t.id);
   gate(t.gate,"task:"+t.id);gate(o.gate,"option:"+t.id);gate(d.gate,"device:"+d.id);
   for(const [k,n] of Object.entries(o.use))reserve(k,a.start,end,n);
   cost+=o.cost;ends.set(t.id,end);
 }
 for(const e of s.edges){
   const a=tm.get(e.from),b=tm.get(e.to),r=rm.get(e.id);let at=a.device,end=ends.get(e.from),seen=new Set([at]);
   gate(e.gate,"edge:"+e.id);gate(e.custody[at],"custody:"+e.id+":"+at);gate(dm.get(at).gate,"device:"+at);
   reserve(dm.get(at).buffer,0,H,e.size);
   if(at===b.device){if(r.path.length)return {status:"INVALID_PATH"};gate(e.localGate,"local:"+e.id)}
   else{
     if(!r.path.length)return {status:"INVALID_PATH"};gate(e.transfer,"transfer:"+e.id);
     for(let i=0;i<r.path.length;i++){
       const l=lm.get(r.path[i]),start=r.starts[i];if(!l||l.from!==at||seen.has(l.to))return {status:"INVALID_PATH"};
       if(start<end)fail.push("causality:"+e.id);
       end=start+duration(e,l);gate(l.gate,"link:"+l.id);
       for(const k of l.rateKeys)reserve(k,start,end,e.rate);
       for(const [k,n] of Object.entries(l.extra))reserve(k,start,end,n);
       cost+=l.fee+l.unit*e.size;
       at=l.to;seen.add(at);gate(dm.get(at).gate,"device:"+at);gate(e.custody[at],"custody:"+e.id+":"+at);reserve(dm.get(at).buffer,0,H,e.size);
     }
   }
   if(at!==b.device)return {status:"INVALID_PATH"};
   if(end>b.start)fail.push("dependency:"+e.id);
 }
 for(const r of c.resources)if(uses.get(r.id).some(n=>n>r.cap))fail.push("capacity:"+r.id);
 if(cost>s.budget)fail.push("budget");
 const time=Math.max(...ends.values())+s.close;
 return {status:fail.length?"BLOCKED":unknown.length?"UNRESOLVED":"FEASIBLE_IN_MODEL",time,cost,fail:[...new Set(fail)].sort(),unknown:[...new Set(unknown)].sort(),peaks:Object.fromEntries([...uses].map(([k,a])=>[k,Math.max(...a)])),usedDevices:[...new Set(p.tasks.map(t=>t.device))].sort()};
}

function routes(c,e,a,b,ready,deadline){
 if(ready>deadline)return [];
 if(a===b)return [{id:e.id,path:[],starts:[]}];
 const out=[];
 function walk(at,seen,path,starts,end){
   if(at===b){out.push({id:e.id,path,starts});return}
   for(const l of c.links.filter(x=>x.from===at&&!seen.includes(x.to)).sort((a,b)=>asc(a.id,b.id)))
     for(let st=end;st+duration(e,l)<=deadline;st++)walk(l.to,[...seen,l.to],[...path,l.id],[...starts,st],st+duration(e,l));
 }
 walk(a,[a],[],[],ready);return out;
}

function score(a,b){return a.time-b.time||a.cost-b.cost||asc(a.key,b.key)}

function frontier(xs){
 const a=xs.slice().sort(score),out=[];let best=Infinity;
 for(const v of a)if(v.cost<best){out.push(v);best=v.cost}
 return out;
}

function solve(c,s,limit=100000){
 if(!validCatalog(c)||!validSpec(c,s)||!nat(limit,1000000)||!limit)return {status:"INVALID"};
 const ord=order(s),T=new Map(s.tasks.map(t=>[t.id,t])),es=s.edges.slice().sort((a,b)=>asc(a.id,b.id)),chosen=new Map(),selected=[];
 let visited=0,truncated=false,known=0,unresolved=0,blocked=0,best=null;const byTime=new Map();
 function tick(){if(visited>=limit){truncated=true;return false}visited++;return true}
 function routeScan(i){
   if(truncated)return;
   if(i===es.length){
     if(!tick())return;
     const p=plan(c,s,[...chosen.values()].map(x=>x.row).sort((a,b)=>asc(a.id,b.id)),selected.slice()),v=inspect(c,s,p);
     if(v.status==="BLOCKED"){blocked++;return}if(v.status==="UNRESOLVED"){unresolved++;return}eq(v.status,"FEASIBLE_IN_MODEL");known++;
     const a={time:v.time,cost:v.cost,key:JSON.stringify([p.tasks,p.routes]),plan:p,usedDevices:v.usedDevices};
     if(best===null||score(a,best)<0)best=a;
     if(!byTime.has(a.time)||score(a,byTime.get(a.time))<0)byTime.set(a.time,a);return;
   }
   const e=es[i],a=chosen.get(e.from),b=chosen.get(e.to);
   for(const r of routes(c,e,a.row.device,b.row.device,a.end,b.row.start)){if(!tick())return;selected.push(r);routeScan(i+1);selected.pop();if(truncated)return}
 }
 function taskScan(i){
   if(truncated)return;
   if(i===ord.length){routeScan(0);return}
   const t=T.get(ord[i]),ready=Math.max(s.open,...s.edges.filter(e=>e.to===t.id).map(e=>chosen.get(e.from).end));
   for(const o of t.options.slice().sort((a,b)=>asc(a.device,b.device)))for(let start=ready;start+o.dur<=s.deadline-s.close;start++){
     if(!tick())return;chosen.set(t.id,{row:{id:t.id,device:o.device,start},end:start+o.dur});taskScan(i+1);chosen.delete(t.id);if(truncated)return;
   }
 }
 taskScan(0);
 return {status:truncated?"INCOMPLETE":known?"KNOWN_OPTIMAL_IN_CERTIFIED_MENU":unresolved?"UNRESOLVED":"NO_CERTIFIED_PLAN_IN_MENU",visited,known,unresolved,blocked,best,pareto:frontier([...byTime.values()]).map(v=>({time:v.time,cost:v.cost,key:v.key}))};
}

function chooseMenu(c,specs,limit=100000){
 if(!validCatalog(c)||!dense(specs,1,4)||!specs.every(s=>validSpec(c,s))||!uniq(specs.map(s=>s.variant))||!specs.every(s=>s.contract===specs[0].contract&&s.open===specs[0].open&&s.close===specs[0].close&&s.deadline===specs[0].deadline&&s.budget===specs[0].budget))return {status:"INVALID"};
 const results=specs.map(s=>({variant:s.variant,result:solve(c,s,limit)}));if(results.some(x=>x.result.status==="INVALID"))return {status:"INVALID"};
 const eligible=results.filter(x=>x.result.best).map(x=>({variant:x.variant,...x.result.best})).sort((a,b)=>a.time-b.time||a.cost-b.cost||asc(a.variant,b.variant)||asc(a.key,b.key));
 return {status:results.some(x=>x.result.status==="INCOMPLETE")?"INCOMPLETE":eligible.length?"KNOWN_OPTIMAL_IN_CERTIFIED_MENU":results.some(x=>x.result.status==="UNRESOLVED")?"UNRESOLVED":"NO_CERTIFIED_PLAN_IN_MENU",best:eligible[0]||null,unresolved:results.reduce((s,x)=>s+x.result.unresolved,0),results:results.map(x=>({variant:x.variant,status:x.result.status,known:x.result.known,unresolved:x.result.unresolved,visited:x.result.visited}))};
}

function fixture(){
 const resources=[{id:"slot-a",cap:1,gate:"P"},{id:"slot-b",cap:1,gate:"P"},{id:"mem-a",cap:8,gate:"P"},{id:"mem-b",cap:8,gate:"P"},{id:"buf-a",cap:8,gate:"P"},{id:"buf-b",cap:8,gate:"P"},{id:"power",cap:4,gate:"P"},{id:"wire",cap:2,gate:"P"}];
 const devices=["a","b"].map(id=>({id,region:id,gate:"P",req:["slot-"+id,"mem-"+id,"power"],buffer:"buf-"+id}));
 const links=[{id:"ab",from:"a",to:"b",gate:"P",lag:1,fee:1,unit:0,rateKeys:["wire"],extra:{power:2}},{id:"ba",from:"b",to:"a",gate:"P",lag:1,fee:1,unit:0,rateKeys:["wire"],extra:{power:2}}];
 const c={revision:1,resources,devices,links},o=(device,dur,cost)=>({device,gate:"P",dur,cost,use:{["slot-"+device]:1,["mem-"+device]:2,power:2}});
 const s={contract:"trusted-demo",variant:"split",gate:"P",open:0,close:0,deadline:8,budget:100,fixed:0,tasks:[{id:"x",gate:"P",options:[o("a",3,2)]},{id:"y",gate:"P",options:[o("a",4,2),o("b",1,5)]}],edges:[{id:"e",from:"x",to:"y",size:1,rate:1,gate:"P",localGate:"P",transfer:"P",custody:{a:"P",b:"P"}}]};
 return {c,s};
}

function clone(x){return JSON.parse(JSON.stringify(x))}

function oracle(c,s){
 const x=s.tasks[0],y=s.tasks[1],e=s.edges[0],out=[];
 for(const a of x.options)for(const b of y.options)for(let i=s.open;i+a.dur<=s.deadline-s.close;i++)for(let j=s.open;j+b.dur<=s.deadline-s.close;j++){
   const same=a.device===b.device,l=same?null:c.links.find(l=>l.from===a.device&&l.to===b.device);
   if(!same&&!l)continue;
   for(let k=i+a.dur;k<=j;k++){
     if(same&&k!==i+a.dur)continue;
     const finish=k+(same?0:l.lag+Math.ceil(e.size/e.rate));if(finish>j)continue;
     const cost=s.fixed+a.cost+b.cost+(same?0:l.fee+l.unit*e.size);if(cost>s.budget)continue;
     let ok=true;
     for(const r of c.resources)for(let t=0;t<H;t++){
       let load=(i<=t&&t<i+a.dur?(a.use[r.id]||0):0)+(j<=t&&t<j+b.dur?(b.use[r.id]||0):0);
       if(!same&&k<=t&&t<finish)load+=(l.rateKeys.includes(r.id)?e.rate:0)+(l.extra[r.id]||0);
       for(const dev of new Set([a.device,b.device]))if(c.devices.find(d=>d.id===dev).buffer===r.id)load+=e.size;
       if(load>r.cap)ok=false;
     }
     if(ok)out.push({time:Math.max(i+a.dur,j+b.dur)+s.close,cost});
   }
 }
 return out.sort((a,b)=>a.time-b.time||a.cost-b.cost);
}

function tests(){
 const counts={exact:0,pareto:0,monotonic:0,gates:0,scenarios:0,invalid:0};const {c,s}=fixture();
 for(const lag of [0,1,3])for(const local of [2,4])for(const remote of [1,3])for(const power of [1,2,4])for(const budget of [4,8,12])for(const bytes of [1,3]){
   const C=clone(c),S=clone(s);C.links[0].lag=lag;C.resources.find(r=>r.id==="power").cap=power;S.tasks[1].options[0].dur=local;S.tasks[1].options[1].dur=remote;S.budget=budget;S.edges[0].size=bytes;
   const o=oracle(C,S),v=solve(C,S);eq(v.known,o.length);eq(v.status,o.length?"KNOWN_OPTIMAL_IN_CERTIFIED_MENU":"NO_CERTIFIED_PLAN_IN_MENU");
   if(o.length){eq(v.best.time,o[0].time);eq(v.best.cost,o[0].cost);eq(inspect(C,S,v.best.plan).status,"FEASIBLE_IN_MODEL")}counts.exact++;
   const want=[...new Set(o.map(x=>x.time+":"+x.cost))].map(x=>x.split(":").map(Number)).filter(([t,c],_,all)=>!all.some(([t2,c2])=>t2<=t&&c2<=c&&(t2<t||c2<c))).sort((a,b)=>a[0]-b[0]);
   eq(JSON.stringify(v.pareto.map(x=>[x.time,x.cost])),JSON.stringify(want));counts.pareto++;
   const w=solve(C,{...S,budget:budget+1});eq(w.known>=v.known,true);if(v.best)eq(w.best.time<=v.best.time,true);counts.monotonic++;
 }
 for(const tg of G)for(const og of G)for(const eg of G)for(const lg of G)for(const cg of G){
   const C=clone(c),S=clone(s);S.tasks[1].options=S.tasks[1].options.slice(1);S.tasks[0].gate=tg;S.tasks[1].options[0].gate=og;S.edges[0].transfer=eg;C.links[0].gate=lg;S.edges[0].custody.b=cg;
   const v=solve(C,S),gs=[tg,og,eg,lg,cg];eq(v.status,gs.includes("F")?"NO_CERTIFIED_PLAN_IN_MENU":gs.includes("U")?"UNRESOLVED":"KNOWN_OPTIMAL_IN_CERTIFIED_MENU");counts.gates++;
 }
 const a=solve(c,s);eq(a.best.time,6);eq(a.best.cost,8);eq(a.pareto.map(x=>x.time+":"+x.cost).join("|"),"6:8|7:4");counts.scenarios++;
 const cheap=solve(c,{...s,budget:4});eq(cheap.best.time,7);eq(cheap.best.usedDevices.join(","),"a");counts.scenarios++;
 const slow=clone(c);slow.links[0].lag=3;eq(solve(slow,s).best.usedDevices.join(","),"a");counts.scenarios++;
 const short=solve(c,s,1);eq(short.status,"INCOMPLETE");eq(short.best,null);counts.scenarios++;
 const full=clone(s);full.tasks=[{id:"all",gate:"P",options:[{...s.tasks[0].options[0],dur:5,cost:3}]}];full.edges=[];full.variant="fused";
 eq(chooseMenu(c,[s,full]).best.variant,"fused");eq(chooseMenu(c,[s,{...full,contract:"different"}]).status,"INVALID");counts.scenarios++;
 const shared=clone(s);shared.tasks.push({id:"z",gate:"P",options:[{device:"b",gate:"P",dur:2,cost:0,use:{"slot-b":1,"mem-b":2,power:3}}]});
 shared.tasks[1].options=shared.tasks[1].options.slice(1);
 const p=plan(c,shared,[{id:"x",device:"a",start:0},{id:"y",device:"b",start:5},{id:"z",device:"b",start:3}],[{id:"e",path:["ab"],starts:[3]}]);
 const w=inspect(c,shared,p);eq(w.status,"BLOCKED");eq(w.peaks.power,5);eq(w.fail.join(","),"capacity:power");counts.scenarios++;
 const revised=clone(c);revised.revision++;eq(inspect(revised,s,a.best.plan).status,"STALE_SUBJECT");counts.scenarios++;
 const unk=clone(s);unk.tasks[1].options[1].gate="U";const u=solve(c,unk);eq(u.best.time,7);eq(u.unresolved>0,true);counts.scenarios++;
 const C=clone(c);C.resources.push({id:"slot-c",cap:1,gate:"P"},{id:"mem-c",cap:8,gate:"P"},{id:"buf-c",cap:8,gate:"P"});C.devices.push({id:"c",region:"c",gate:"P",req:["slot-c","mem-c","power"],buffer:"buf-c"});C.links=C.links.filter(l=>l.id!=="ab");C.links.push({...c.links[0],id:"ac",to:"c",lag:0},{...c.links[0],id:"cb",from:"c",lag:0});
 const S=clone(s);S.edges[0].custody.c="P";const v=solve(C,S);eq(v.best.plan.routes[0].path.join(","),"ac,cb");eq(v.best.time,6);counts.scenarios++;
 const U=clone(S);U.edges[0].custody.c="U";eq(solve(C,U).best.time,7);counts.scenarios++;
 const B=clone(C);B.resources.find(r=>r.id==="buf-c").cap=0;eq(solve(B,S).best.time,7);counts.scenarios++;
 const wait=clone(s);wait.tasks[1].options=wait.tasks[1].options.slice(1);wait.edges[0].size=9;eq(solve(c,wait).status,"NO_CERTIFIED_PLAN_IN_MENU");counts.scenarios++;
 // Regression: valid but unusably slow hardware/link must not invalidate the entire catalogue.
 const long=clone(c);long.links[0].lag=9;eq(validCatalog(long),true);eq(solve(long,s).best.time,7);counts.scenarios++;
 const tooLong=clone(s);tooLong.tasks[1].options[1].dur=9;eq(solve(c,tooLong).best.time,7);counts.scenarios++;
 // Deadline and setup/cleanup are part of the same horizon.
 eq(solve(c,{...s,open:1,close:1}).best.time,8);counts.scenarios++;
 // An incumbent never becomes a certificate of optimality merely because the search stops.
 const partial=solve(c,s,8);eq(partial.status,"INCOMPLETE");if(partial.best)eq(inspect(c,s,partial.best.plan).status,"FEASIBLE_IN_MODEL");counts.scenarios++;
 for(const x of [null,{...s,budget:null},{...s,edges:[{...s.edges[0],from:"y",to:"y"}]},{...s,tasks:Array(2)},{...s,tasks:[{...s.tasks[0],options:[{...s.tasks[0].options[0],use:{"slot-a":1,"mem-a":2}}]},s.tasks[1]]}]){eq(solve(c,x).status,"INVALID");counts.invalid++}
 eq(solve(c,s,0).status,"INVALID");counts.invalid++;
 eq(inspect(c,s,{...a.best.plan,routes:[]}).status,"INVALID");counts.invalid++;
 eq(inspect(c,s,{...a.best.plan,routes:[{id:"e",path:["ba"],starts:[3]}]}).status,"INVALID_PATH");counts.invalid++;
 return counts;
}

function parent(source,names){return Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {"+names.join(",")+"};"))()}

function bridge(sources){
 const A=parent(sources[0],["fixture","assignment","certificate","inspect","execute"]),B=parent(sources[1],["fixture","t","f","bindPartition","check","plan"]),C=parent(sources[2],["check","plan","msg"]);
 const g=A.fixture(),cert=A.certificate(g,A.assignment(g,[0,0,1,1])),q=A.inspect(g,cert);eq(q.status,"ATOMIC_BLOCK_PLAN");
 const profile={partition:JSON.stringify(q.certificate),tasks:[B.t("b0"),B.t("b1")],ports:q.certificate.boundary.map(e=>({from:e.from,to:e.to,port:e.port,band:1,delay:10,crossGate:"P"}))};
 const b=B.bindPartition(q,profile);eq(b.status,"BOUND_IN_MODEL");
 const pc=B.fixture(),old=B.check(pc,b.spec,B.plan(pc,b.spec,["gpu-a","cpu-b"]));eq(old.status,"FEASIBLE_IN_MODEL");
 const resources=[],add=(id,cap,gate="P")=>resources.push({id,cap,gate});
 for(const d of pc.devices){add("slot-"+d.id,d.slots);add("mem-"+d.id,d.mem);add("buf-"+d.id,16)}
 for(const g of pc.groups){add("power-"+g.id,g.power,g.gate);add("ram-"+g.id,g.ram,g.gate)}
 for(const l of pc.links)add("link-"+l.id,l.band,l.gate);
 for(const f of pc.fabrics)add("fabric-"+f.id,f.band,f.gate);
 const devices=pc.devices.map(d=>({id:d.id,region:d.region,gate:d.gate,req:["slot-"+d.id,"mem-"+d.id,...pc.groups.filter(g=>g.members.includes(d.id)).flatMap(g=>["power-"+g.id,"ram-"+g.id])],buffer:"buf-"+d.id}));
 const c={revision:pc.revision,resources,devices,links:pc.links.map(l=>({id:l.id,from:l.from,to:l.to,gate:l.gate,lag:l.delay,fee:0,unit:0,rateKeys:["link-"+l.id,...l.fabrics.map(x=>"fabric-"+x)],extra:{}}))};
 const opt=(t,dur,dev,cost)=>{const D=devices.find(d=>d.id===dev),cap=pc.devices.find(d=>d.id===dev);return {device:dev,gate:cap.fit[t.cap],dur,cost,use:Object.fromEntries(D.req.map(k=>[k,k.startsWith("slot-")?t.slots:k.startsWith("mem-")?t.mem:k.startsWith("power-")?t.power:t.ram]))}};
 const spec={contract:q.certificate.subject,variant:"split",gate:"P",open:0,close:0,deadline:8,budget:100,fixed:0,tasks:[{id:"b0",gate:"P",options:[opt(b.spec.tasks[0],2,"d0",2)]},{id:"b1",gate:"P",options:[opt(b.spec.tasks[1],5,"d0",2),opt(b.spec.tasks[1],1,"d1",5)]}],edges:b.spec.flows.map(f=>({id:f.id,from:f.from,to:f.to,size:1,rate:f.band,gate:"P",localGate:"P",transfer:f.crossGate,custody:Object.fromEntries(devices.map(d=>[d.id,"P"]))}))};
 eq(validCatalog(c),true);eq(validSpec(c,spec),true);
 const v=solve(c,spec);eq(v.status,"KNOWN_OPTIMAL_IN_CERTIFIED_MENU");eq(v.best.time,5);eq(v.best.usedDevices.join(","),"d0,d1");
 const checked=inspect(c,spec,v.best.plan);eq(checked.peaks["fabric-lan"],old.fabric.lan);
 const nc={revision:pc.revision,nodes:pc.devices.map(d=>({id:d.id,gate:d.gate,buffer:16})),fabrics:pc.fabrics.map(f=>({id:f.id,gate:f.gate,cap:f.band})),links:pc.links.map(l=>({id:l.id,from:l.from,to:l.to,gate:l.gate,cap:l.band,lag:l.delay,fee:0,unit:0,fabrics:l.fabrics}))};
 const tasks=new Map(v.best.plan.tasks.map(t=>[t.id,t]));
 const ns={messages:spec.edges.map(e=>C.msg(nc,e.id,{from:tasks.get(e.from).device,to:tasks.get(e.to).device,size:e.size,rate:e.rate,ready:tasks.get(e.from).start+spec.tasks.find(t=>t.id===e.from).options.find(o=>o.device===tasks.get(e.from).device).dur,deadline:tasks.get(e.to).start,transfer:e.transfer,custody:e.custody})),budget:100};
 const nv=C.check(nc,ns,C.plan(nc,ns,v.best.plan.routes));eq(nv.status,"FEASIBLE_IN_MODEL");eq(nv.fabricPeak.lan,checked.peaks["fabric-lan"]);eq(nv.cost,0);
 const single=A.inspect(g,A.certificate(g,A.assignment(g,[0,0,0,0])));eq(single.status,"ATOMIC_BLOCK_PLAN");eq(A.execute(g,single.certificate).outputs.join(","),A.execute(g,q.certificate).outputs.join(","));
 const fused={...spec,variant:"fused",tasks:[{id:"b0",gate:"P",options:[opt(B.t("b0"),4,"d0",3)]}],edges:[]};
 const m=chooseMenu(c,[spec,fused]);eq(m.best.variant,"fused");eq(m.best.time,4);
 const cyc=A.inspect(g,A.certificate(g,A.assignment(g,[0,0,1,0])));eq(cyc.status,"INTERLEAVING_REQUIRED");eq(B.bindPartition(cyc,profile).status,"INVALID_OR_UNRESOLVED");
 eq(inspect(c,{...spec,budget:99},v.best.plan).status,"STALE_SUBJECT");
 return {groups:7,splitTime:v.best.time,splitCost:v.best.cost,ports:spec.edges.length,lan:nv.fabricPeak.lan,fusedTime:m.best.time,scope:"pinned 01 semantics; 02 static resource fixture; 03 direct communication only"};
}

console.log(tests());
```

| 驗證類型 | 通過分組案例 |
| --- | ---: |
| 有限求解器與獨立時間窗 oracle | 216 |
| Pareto 前沿與獨立非支配核對 | 216 |
| 硬預算放寬的可行性弱單調性 | 216 |
| 三值資格與拒絕優先 | 243 |
| 合成正反情境及回歸 | 16 |
| 非法或缺失資料拒絕 | 8 |
| 本篇合計 | 915 |
| 01～03 額外整合檢查 | 7 |

獨立 oracle 僅涵蓋兩設備、一依賴邊、直接鏈路、資格已知的固定子域；多跳、共同功率、整窗 buffer、不同分割、截斷、長鏈路與長工作 profile 另有正反情境。分組可能重疊，非獨立實體測試、真實效能或通用演算法最優。bridge(sources) 需固定三篇父原稿完整 UTF-8 字串，先核對上述 Git blob 再執行；會動態抽取父篇 JavaScript，不得傳入不可信文本。本輪在隔離 JavaScript 實際重播，未運行 GPU、網路、LLM 或生產排程。

## 8. 研究邊界與下一輪

本輪自主選定有限設備與時間窗、非搶占、整消息轉發、整窗 payload buffer、共同物理資源帳本及時間優先／成本次優目標。未建立一般 DAG 分解器、真實效能量測、物理 GPU、網路交易、可信資源發現、跨時鐘同步、原子保留、失敗恢復或部署。真實使用權、資源生命週期及計費須由各域權威處理。未修改前篇、AIDCC、SDIEB 或 EveComputeField Runtime。

下一輪 HDSCF-05｜聯邦資源權威、全鏈封套與跨域保留：將候選計畫繫結原始契約、分割、物理身份、版本、完整資源與時間窗、唯一 grant、預算及局部權威，研究跨域 prepare/commit、部分承諾及補償、過期撤銷的拒絕規則。AIDCC-12 G1/G2 與 SDIEB-09 X02/X03 仍為部署阻斷；不因精確搜尋結果宣告已完成分散式交易。

## 9. 來源及追溯

- [R1] Topcuoglu, H., Hariri, S., & Wu, M.-Y. (2002). Performance-Effective and Low-Complexity Task Scheduling for Heterogeneous Computing. IEEE Transactions on Parallel and Distributed Systems, 13(3), 260–274. https://doi.org/10.1109/71.993206 。既有異質 DAG 啟發式排程背景；本篇未比較 HEFT 實際效能。
- [R2] Google OR-Tools, The Job Shop Problem. https://developers.google.com/optimization/scheduling/job_shop （檢索 2026-12-07）。先後限制、設備互斥及 makespan 的既有求解背景；本文未使用 OR-Tools。
- [R3] HDSCF-00～03 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/3a1ac8cfb309555547b74ede3487c699f4050d23/research/HDSCF
- [R4] AIDCC-00～12：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R5] SDIEB-09：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

未完成系統性文獻審查、同行評審、實體性能及安全審計，不宣稱既有算法為全球首創。

**真正值得構成的超級計算機，不是能夠包含最多設備的計算機，而是在問題的語義、時間、資源與代價都被核驗之後，仍然值得被構成的那一台。**
