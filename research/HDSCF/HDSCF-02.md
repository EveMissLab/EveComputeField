# HDSCF-02｜多層資源圖、異質設備與拓撲：從邏輯區塊到物理資源的守恆構成

- English: Hierarchical Resource Graphs, Heterogeneous Devices and Topology — Conservation-Preserving Placement
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：條件式資源構成、有限拓撲驗證及跨篇接口核對；非真實硬體調度器
- Canonical source: research/HDSCF/HDSCF-02.md
- 父篇：HDSCF-01，commit c1553687c2335087b81554b3f73e073b42d928b2，blob 8e3093607e04b418d7fd166850434ebc6ccc976d

## 摘要

HDSCF-01 已證明在固定純算術子域與明列協議下，區塊分割可保留原任務依賴及語義。本篇研究其物理對偶：已獲准的邏輯區塊應如何映射至有身份、能力、局部記憶體、共享容量與拓撲的資源圖。提出物理身份去重、非重複集合聚合、異質能力門檻、分設備與跨設備的共享資源帳本，以及以逐埠需求繫結分割證書與配置模型的方法。有限模型保守保留所有工作於同一窗口，檢查設備容量、共享功率／主機記憶體、直接鏈路及共同 fabric 頻寬；以逐單位獨立 oracle、枚舉及父篇程式交叉核對。保留設備別名重複、總容量足夠但局部記憶體不足、精度不相容、共享電力及網路超額、資料轉移未知、目錄版本變更等反例。本文不是實際設備發現、驅動、權限或分散式交易的實作。

## 1. 從設備名單到多層資源圖

C0/C1/C2 不應成為三層可以直接相加的設備數。C0 表達有具體物理 backing 的可配置單元；C1 是局部集群及其高速互連和共享設施；C2 是由多個自治資源域構成的候選聯邦。高階層的成員應是較低層身份及資源約束的投影，不自動產生新物理容量。

既有 hwloc 可表達 NUMA、處理器、快取、GPU 與 I/O 的 locality [R1]；Kubernetes Dynamic Resource Allocation 以設備類別與資源 claim 協調設備配置 [R2]；NVIDIA MIG 支援部分 GPU 的硬體資源分區 [R3]。它們提供可參考的底層工程，不表示名稱相異的每個邏輯資源均為獨立物理容量，也不表示所有分區可取得相同運算精度、互連及軟體能力。本系列的增量是讓問題依賴與資源圖共同限制候選計算環境，保留物理身份、共享瓶頸及原契約證據。未宣稱發明資源分配或硬體拓撲。

| 圖層 | 核心對象 | 不能省略的限制 |
| --- | --- | --- |
| 邏輯工作圖 | 已核定區塊、逐埠依賴與輸出 | 原始語義及分割證書 |
| C0 | 可信設備或已隔離的物理分配單元 | 物理身份、能力、局部記憶體、峰值資源 |
| C1 | 主機、區域池、局部網路及設施 | NUMA、拓撲、共享功率、主機 RAM、互連 |
| C2 | 具局部權威的集群集合及跨域通道 | 自治權威、資料流向、跨區鏈路、交易及租約 |

本輪有限模型只使用最多四個互不重疊的實體分配單元，每個整體設備只有一個已核定 ID。別名只是同一 ID 的不同引用。真的 MIG 或其他分區若要加入，須先取得不重疊 backing 與父容量約束；不能將整台 GPU 與其切片同時當作獨立物理單元。本輪不實作動態切片或虛擬化發現，不以 ID 字串自行證明物理唯一性。

## 2. 多層聚合與物理身份守恆

令 D 為固定目錄中的已核定分配單元，A 為所有邏輯別名。可信映射 $\mu:A\to D$ 將每個別名解析為唯一 backing。資源池 P 由別名集合組成，其物理投影為

$$
\mathcal{D}(P)=\{\mu(a):a\in P\}.
$$

C1 區域池或 C2 聯邦的候選成員以集合聯集表示：

$$
\mathcal{D}(P_1,\ldots,P_m)=\bigcup_{j=1}^{m}\mathcal{D}(P_j).
$$

本輪允許池重疊，候選枚舉先按物理 ID 去重，再選固定排序的代表別名；別名只負責引用，不具有各自不同的授權及資源保留。真實系統若有別名特有權利，必須在其權威繫結與准入中另列，不能將一個別名的許可轉移至另一個。

**命題 02-A（已核定身份的非重複聚合）。** 若 D 中各分配單元對指定可加總維度具有互不重疊的 backing，容量 $c_d\geq0$，則任意池組合的該維度名義存量為

$$
C_{\rm union}=\sum_{d\in\cup_j\mathcal D(P_j)}c_d
\leq\sum_j\sum_{d\in\mathcal D(P_j)}c_d.
$$

證明：右側按 d 在各池的出現次數計量，左側每個 d 至多一次，非負容量直接得不等式。當所有正容量身份只出現於單一池時等號成立。此為名義存量守恆；不是可用吞吐、可同時分配容量或共享記憶體的加總證明。即使兩設備各自有獨立顯存，也不能直接將總顯存當作任一單獨區塊可使用的連續記憶體。

例：west 池有 d0、d1；rental 池有 d0 的另一別名與 d2。兩池各見兩個成員，聯集只有三個物理單元。若兩工作分別請求 d0 的 gpu-a 與 rent-a，各需要兩槽，d0 只有兩槽，則總需求四槽，必須拒絕。不同別名不提供兩次容量。目錄中有兩個不同字串但實際同一物理 backing 的錯誤，只有外部設備認證或資源權威能識別；本模型不具自動硬體認證能力。

## 3. 異質性與向量容量

對工作區塊 j 給定已批准能力版本 $k_j$、允許資源池、區域限制及可信峰值需求向量 $(s_j,m_j,w_j,r_j)$，分別為局部運算槽、專屬局部記憶體、共享功率增量及共享主機 RAM。每個維度使用相同計量邊界；不得把不同精度、CPU 與 GPU 的槽當成等效 FLOPS。本輪槽是已核定特定設備的准入份額；工作在每個候選設備使用相同合成需求值，真實異質設備應使用 $s_{j,d},m_{j,d},w_{j,d},r_{j,d}$ 的候選別上界。

令 $\phi:J\to D$ 為每區塊單一設備配置。每個設備有局部容量 $S_d,M_d$，要求

$$
\sum_{j:\phi(j)=d}s_j\leq S_d,\qquad
\sum_{j:\phi(j)=d}m_j\leq M_d.
$$

每個共享資源組 $g\subseteq D$ 有功率及 RAM 剩餘配額 $W_g,R_g$；同一 d 可同時屬於主機、機櫃、區域等不同組。每項需求必須對所有適用的組記入一次：

$$
\sum_{j:\phi(j)\in g}w_j\leq W_g,\qquad
\sum_{j:\phi(j)\in g}r_j\leq R_g.
$$

同一實體資源若由不同描述共同引用，應由可信 backing 目錄指向同一守恆帳本；不可把兩個別名群組當成可獨立分配的資源。局部記憶體與共享 RAM 在本篇假定為不重疊的已預留部分；CPU 的本地記憶體額度也必須先完成切分，不可將其與主機自由 RAM 重複算入。本輪每區塊需求包含完整窗口內的峰值運算及必要緩衝；不是 AIDCC-06 的資料布局下界。若只能取得布局估計，不得當峰值。共享配額應已扣除其他工作、待命及管理基載；同一資源重複扣除亦不正確。

設備可見、可用、技術適配、區域／資料權威與共享組權威皆須通過 P/F/U 判準。設備種類 cpu/gpu 僅為描述。能力 exact-v1 或 fp64-v1 是合成的已審查工作負載版本，不表示一般 FP64 能精確表示任意 BigInt，亦不表示所有 GPU 支援相同精度。數值語義需由對應後端、運算子、版本及範圍獨立核定。U 不准入但不等於物理不可能；F 為已知阻斷。若同時有 F 與 U，F 足以拒絕本候選而保留未知診斷。本輪要求數值容量及需求界已知，缺失值拒絕而不填零。P/F/U 旗標是合成授權及相容性輸入，不能用程式自行認證真實資源。

**命題 02-B（共同配置的條件式容量守恆）。** 在固定窗口、物理身份正確、已核定需求上界及剩餘容量界、全部共享組已列出且原子保留的前提下，若每個設備與每個共享組均滿足上述不等式，則所有實際占用不超過各自上界時，對應維度不超配。證明：各工作實際占用不大於已列上界，逐組求和即得。局部容量全通過不能推出共享容量通過。此不保證存在實際排程、工作成功或可終止；本輪用同一整體窗口保守預留，未計時間上可依序重用的容量。若真正工作互斥，使用細時隙及可信釋放可以降低保留需求，交後續研究。

## 4. 拓撲不是連通性而已

從 01 的逐埠依賴證書取得跨區塊通信義務，將每個接口視為具方向、帶寬需求、最大可接受延遲與移轉資格的邏輯流。接口數不是 bytes、帶寬或通信時間；各欄必須由工作負載及可信實測／界提供。本輪每個流固定正整數帶寬份額、最大延遲及跨設備轉移資格；沒有跨設備傳遞時不消耗網路配額，局部交換與緩衝成本假設已包含於設備工作界。同一設備內仍須通過原資料與工作契約；不可藉合置逃避資料存取權限。crossGate 在本模型特指跨設備移轉權威，不是所有資料使用權。

資源圖的直接方向鏈路 $l=(d,d')$ 具有已核定可保留帶寬 $B_l$、延遲上界 $\tau_l$ 與資格。雙向鏈路需分別核定，不能從一個方向推論另一方向。鏈路還可引用共同 fabric 資源（例如 NIC、交換上行或 WAN 剩餘配額）；同一鏈路可屬多個共享組。本輪不搜尋多跳路徑；目錄沒有某直接鏈路表示 UNKNOWN，不宣稱物理完全不可達。若延遲上界無法證明符合服務門檻，即本候選不能獲准；不表示實際延遲一定過高。合成固定數值在本輪以保守預留界解釋。

對跨設備流 e 的帶寬預留 $\beta_e$、最大可接受延遲 $\delta_e$，選定直接鏈路 $\lambda(e)$ 後要求

$$
\tau_{\lambda(e)}\leq\delta_e,\qquad
\sum_{e:\lambda(e)=l}\beta_e\leq B_l.
$$

若共享 fabric h 的鏈路集合為 $L_h$、剩餘帶寬配額為 $B_h$，則

$$
\sum_{e:\lambda(e)\in L_h}\beta_e\leq B_h.
$$

**命題 02-C（多鏈路共享瓶頸的非等價性）。** 各直接鏈路分別滿足容量不推出共同 fabric 滿足容量。反例：兩條各容量 4 的鏈路共享剩餘配額 4，每條流預留 3，兩條各自可行但合計 6 超額。加入全部共同 fabric 約束，且資源身份與上界已可信核定時，與命題 02-B 相同的逐組加總保證不超配。多跳路由、物理距離、排隊、協議開銷、消息大小、流水線及網路延遲／吞吐的證據化留待 03。本輪沒有以名義帶寬除以切割埠數估算真實時間。

## 5. 有限配置、證書轉接及合成反例

目錄保存 revision、設備、別名、池、共享組、fabric 與直接鏈路；snapshot 將無序資料列與成員正規化，保留所有容量、方向、能力及版本。配置計畫繫結完整目錄正規字串、工作至別名映射；check 接受獨立給定的固定規格及計畫，重新解析實體 ID 並建立容量帳本。snapshot 不是數位簽章或不可變執行封套；本輪比較的是傳入的受信資料，不實作對原始使用者契約、配置及 grant 的完整認證。若規格變更應重新審查；不能用目錄比對代替規格繫結。

狀態 FEASIBLE_IN_MODEL 表示明列有限模型的容量及門檻通過，不是實際資源租約；BLOCKED 表示已知不合格或保守界不滿足，UNRESOLVED 保留未知，INVALID 或 STALE_CATALOG 拒絕。enumerate 枚舉每區塊的已知池成員物理 ID 組合，不優化時間或成本；只取得首個見證與合格／阻斷／未知數。最多四區塊、四單元，有限候選最多 $4^4$。僅能宣稱有限菜單中的存在性與拒絕狀態，不代表其他路由、時序或硬體不存在。

合成目錄：西域主機 h0 含 d0（GPU，2 槽、8 局部記憶體單位）、d1（CPU，2 槽、12 記憶體）；東域 h1 含 d2（GPU，2 槽、16 記憶體）。三者不是特定實物型號。d0 有兩個別名且只取得 exact-v1 資格，fp64-v1 不合格；d1,d2 兩者皆 P。h0 共享功率配額 6、RAM 16；h1 為 6/16；全設施另有 9/24 配額。域內鏈路帶寬 8、延遲上界 1；跨域鏈路帶寬 4、延遲上界 9，所有跨域鏈路共用 WAN 配額 4。

| 反例或配置 | 判定 |
| --- | --- |
| d0 的兩別名各請求兩槽 | BLOCKED；同一 backing 共四槽 |
| 一區塊需 13 局部記憶體，指派 d1 | BLOCKED；d1 僅 12，不能借用別處總和 |
| fp64-v1 區塊指派 d0 | BLOCKED；能力資格不符 |
| d0、d1 各使用功率 4 | BLOCKED；h0 共用配額 6 |
| 跨區最大容許延遲 2、鏈路上界 9 | BLOCKED；保守時限未核定 |
| d0→d2 與 d1→d2 各需 3 帶寬 | BLOCKED；各鏈路可行但共同 WAN=6>4 |
| 缺乏指定直接鏈路證據 | UNRESOLVED |
| 全部設備資格 U | UNRESOLVED；沒有已核定可行方案 |
| 目錄 revision 改變，重用原計畫 | STALE_CATALOG |

真正的分解到配置橋接以 HDSCF-01 的固定 blob 為入口：從已核定 graph 與分割重跑 inspect，只有 ATOMIC_BLOCK_PLAN 才接受；profile 對完整分割證書正規字串繫結，逐一核對原區塊 ID 及跨埠來源、目的、埠號，再產生工作需求及有向流。資源需求仍為外部提供的合成上界，並非由算術 DAG 自動推論，也不取代原本的授權。bindPartition 的 inspection 必須由受信的 01 檢查器提供，不能接收任意偽造的 inspection 作安全憑證。跨域配置保留重複埠，多個流可能共用傳輸，除非另有可證明的資料去重協議，否則不刪減其預留。01 的四節點示例在合法分割中有 3 個切割埠，分別指定帶寬 1，配置到 d0/d2 時共同 WAN 占用 3，合成可行。遺漏埠、錯埠、缺區塊、改分割及商圖有環皆拒絕。本篇只轉接合法結構，不執行原始數值圖、不推導真實傳輸量。

## 6. 可重播有限模型與測試

下列程式只處理嚴格解碼普通合成資料。設備至多四個、工作至多四個、跨區塊流至多十六個；所有時間、資源與份額有界整數。共享組可能重疊，每份工作對每個相關組各計一次；同一 fabric 的共享預留按直接方向鏈路中的流計量。獨立 oracle 對完全已知的合成場景逐單位展開運算槽、記憶體、功率及帶寬，與聚合帳本核對。固定種子枚舉包含不同資源上界、精度、區域、池、鏈路及共同 fabric。沒有執行任何真實 GPU、網路、LLM、資源取得或程式派送。

```javascript
const G=["P","F","U"],CAP=["exact-v1","fp64-v1"];
function eq(a,b){if(a!==b)throw Error("ASSERT "+String(a)+" != "+String(b))}

function rec(x,k){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===k.length&&k.every(y=>Object.prototype.hasOwnProperty.call(x,y))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)}

function uniq(a){return new Set(a).size===a.length}

function sorted(a){return a.slice().sort()}

function ids(a){return a.map(x=>x.id)}

function validList(a,min,max,f){return dense(a,min,max)&&a.every(f)&&uniq(ids(a))}

function validCatalog(c){
 if(!rec(c,["revision","devices","aliases","pools","groups","fabrics","links"])||!nat(c.revision,1000000)||c.revision===0)return false;
 if(!validList(c.devices,1,4,d=>rec(d,["id","host","region","kind","gate","fit","slots","mem"])&&[d.id,d.host,d.region].every(id)&&["cpu","gpu"].includes(d.kind)&&G.includes(d.gate)&&rec(d.fit,CAP)&&CAP.every(k=>G.includes(d.fit[k]))&&nat(d.slots,8)&&nat(d.mem,64)))return false;
 const ds=ids(c.devices);
 if(!validList(c.aliases,1,12,a=>rec(a,["id","device"])&&id(a.id)&&ds.includes(a.device)))return false;
 const as=ids(c.aliases);
 if(!validList(c.pools,1,8,p=>rec(p,["id","members"])&&id(p.id)&&dense(p.members,1,12)&&p.members.every(a=>as.includes(a))&&uniq(p.members)))return false;
 if(!validList(c.groups,1,8,g=>rec(g,["id","members","power","ram","gate"])&&id(g.id)&&dense(g.members,1,4)&&g.members.every(d=>ds.includes(d))&&uniq(g.members)&&nat(g.power,64)&&nat(g.ram,128)&&G.includes(g.gate)))return false;
 if(!ds.every(d=>c.groups.some(g=>g.members.includes(d))))return false;
 if(!validList(c.fabrics,0,8,f=>rec(f,["id","band","gate"])&&id(f.id)&&nat(f.band,64)&&G.includes(f.gate)))return false;
 if(!validList(c.links,0,12,l=>rec(l,["id","from","to","band","delay","gate","fabrics"])&&id(l.id)&&ds.includes(l.from)&&ds.includes(l.to)&&l.from!==l.to&&nat(l.band,64)&&nat(l.delay)&&G.includes(l.gate)&&dense(l.fabrics,1,8)&&l.fabrics.every(f=>ids(c.fabrics).includes(f))&&uniq(l.fabrics)))return false;
 return uniq(c.links.map(l=>l.from+":"+l.to));
}

function task(t){return rec(t,["id","pool","cap","region","gate","slots","mem","power","ram"])&&id(t.id)&&id(t.pool)&&CAP.includes(t.cap)&&(t.region===null||id(t.region))&&G.includes(t.gate)&&nat(t.slots,8)&&t.slots>0&&nat(t.mem,64)&&nat(t.power,64)&&nat(t.ram,128)}

function flow(f,ts){return rec(f,["id","from","to","band","delay","crossGate"])&&id(f.id)&&ts.includes(f.from)&&ts.includes(f.to)&&f.from!==f.to&&nat(f.band,64)&&f.band>0&&nat(f.delay)&&G.includes(f.crossGate)}

function validSpec(s){return rec(s,["tasks","flows"])&&validList(s.tasks,1,4,task)&&validList(s.flows,0,16,f=>flow(f,ids(s.tasks)))}

function expand(c,poolIds){
 if(!validCatalog(c)||!dense(poolIds,1,8)||!poolIds.every(p=>ids(c.pools).includes(p)))return null;
 const am=new Map(c.aliases.map(a=>[a.id,a.device])),pm=new Map(c.pools.map(p=>[p.id,p.members]));
 return sorted([...new Set(poolIds.flatMap(p=>pm.get(p).map(a=>am.get(a))))]);
}

function snapshot(c){return JSON.stringify({revision:c.revision,devices:c.devices.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(d=>[d.id,d.host,d.region,d.kind,d.gate,d.fit[CAP[0]],d.fit[CAP[1]],d.slots,d.mem]),aliases:c.aliases.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(a=>[a.id,a.device]),pools:c.pools.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(p=>[p.id,sorted(p.members)]),groups:c.groups.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(g=>[g.id,sorted(g.members),g.power,g.ram,g.gate]),fabrics:c.fabrics.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(f=>[f.id,f.band,f.gate]),links:c.links.slice().sort((a,b)=>a.id.localeCompare(b.id)).map(l=>[l.id,l.from,l.to,l.band,l.delay,l.gate,sorted(l.fabrics)])})}

function check(c,s,p){
 if(!validCatalog(c)||!validSpec(s)||!rec(p,["catalog","placements"])||!dense(p.placements,s.tasks.length,s.tasks.length)||!p.placements.every(x=>rec(x,["task","alias"])&&id(x.task)&&id(x.alias))||!uniq(p.placements.map(x=>x.task)))return {status:"INVALID"};
 if(p.catalog!==snapshot(c))return {status:"STALE_CATALOG"};
 if(!s.tasks.every(t=>ids(c.pools).includes(t.pool)))return {status:"INVALID"};
 const am=new Map(c.aliases.map(a=>[a.id,a.device])),dm=new Map(c.devices.map(d=>[d.id,d])),pm=new Map(p.placements.map(x=>[x.task,x.alias]));
 if(!s.tasks.every(t=>pm.has(t.id)&&am.has(pm.get(t.id))))return {status:"INVALID"};
 const assigned=new Map(),dev=new Map(c.devices.map(d=>[d.id,{slots:0,mem:0}])),groups=new Map(c.groups.map(g=>[g.id,{power:0,ram:0}])),links=new Map(c.links.map(l=>[l.id,0])),fabric=new Map(c.fabrics.map(f=>[f.id,0]));
 const fail=[],unknown=[];
 function gate(v,reason){if(v==="F")fail.push(reason);else if(v==="U")unknown.push(reason)}
 for(const t of s.tasks){
  const a=pm.get(t.id),d=dm.get(am.get(a));
  assigned.set(t.id,d.id);
  if(!expand(c,[t.pool]).includes(d.id))fail.push("pool:"+t.id);
  if(t.region!==null&&d.region!==t.region)fail.push("region:"+t.id);
  gate(t.gate,"task:"+t.id);gate(d.gate,"device:"+d.id);gate(d.fit[t.cap],"cap:"+t.id);
  const v=dev.get(d.id);v.slots+=t.slots;v.mem+=t.mem;
  for(const g of c.groups)if(g.members.includes(d.id)){gate(g.gate,"group:"+g.id);const w=groups.get(g.id);w.power+=t.power;w.ram+=t.ram}
 }
 for(const d of c.devices){const v=dev.get(d.id);if(v.slots>d.slots||v.mem>d.mem)fail.push("local:"+d.id)}
 for(const g of c.groups){const v=groups.get(g.id);if(v.power>g.power||v.ram>g.ram)fail.push("shared:"+g.id)}
 let cross=0;
 for(const f of s.flows){
  const a=assigned.get(f.from),b=assigned.get(f.to);if(a===b)continue;
  cross++;gate(f.crossGate,"transfer:"+f.id);
  const l=c.links.find(x=>x.from===a&&x.to===b);
  if(!l){unknown.push("direct-link:"+a+":"+b);continue}
  gate(l.gate,"link:"+l.id);if(l.delay>f.delay)fail.push("latency:"+f.id);
  links.set(l.id,links.get(l.id)+f.band);
  for(const z of l.fabrics){gate(c.fabrics.find(f=>f.id===z).gate,"fabric:"+z);fabric.set(z,fabric.get(z)+f.band)}
 }
 for(const l of c.links)if(links.get(l.id)>l.band)fail.push("band:"+l.id);
 for(const f of c.fabrics)if(fabric.get(f.id)>f.band)fail.push("fabric-band:"+f.id);
 return {status:fail.length?"BLOCKED":unknown.length?"UNRESOLVED":"FEASIBLE_IN_MODEL",fail:sorted([...new Set(fail)]),unknown:sorted([...new Set(unknown)]),assigned:Object.fromEntries([...assigned].sort()),dev:Object.fromEntries([...dev].sort()),groups:Object.fromEntries([...groups].sort()),links:Object.fromEntries([...links].sort()),fabric:Object.fromEntries([...fabric].sort()),cross};
}

function plan(c,s,aliases){return {catalog:snapshot(c),placements:s.tasks.map((t,i)=>({task:t.id,alias:aliases[i]}))}}

function enumerate(c,s){
 if(!validCatalog(c)||!validSpec(s)||!s.tasks.every(t=>ids(c.pools).includes(t.pool)))return {status:"INVALID"};
 const menu=s.tasks.map(t=>expand(c,[t.pool]).map(d=>sorted(c.aliases.filter(a=>a.device===d).map(a=>a.id))[0]));
 let feasible=0,blocked=0,unresolved=0,witness=null;
 function scan(i,arr){if(i===menu.length){const p=plan(c,s,arr),r=check(c,s,p);if(r.status==="FEASIBLE_IN_MODEL"){feasible++;if(!witness)witness=p}else if(r.status==="BLOCKED")blocked++;else if(r.status==="UNRESOLVED")unresolved++;else throw Error("unexpected");return}
  for(const a of menu[i])scan(i+1,[...arr,a]);
 }
 scan(0,[]);return {status:feasible?"KNOWN_FEASIBLE":unresolved?"UNRESOLVED":"NO_FEASIBLE_IN_MENU",feasible,blocked,unresolved,witness};
}

function fixture(){
 const d=(id,host,region,kind,exact,fp64,mem)=>({id,host,region,kind,gate:"P",fit:{"exact-v1":exact,"fp64-v1":fp64},slots:2,mem});
 const devices=[d("d0","h0","west","gpu","P","F",8),d("d1","h0","west","cpu","P","P",12),d("d2","h1","east","gpu","P","P",16)];
 const aliases=[{id:"gpu-a",device:"d0"},{id:"rent-a",device:"d0"},{id:"cpu-b",device:"d1"},{id:"gpu-c",device:"d2"}];
 const pools=[{id:"west",members:["gpu-a","cpu-b"]},{id:"rental",members:["rent-a","gpu-c"]},{id:"federation",members:aliases.map(a=>a.id)}];
 const groups=[{id:"host0",members:["d0","d1"],power:6,ram:16,gate:"P"},{id:"host1",members:["d2"],power:6,ram:16,gate:"P"},{id:"facility",members:["d0","d1","d2"],power:9,ram:24,gate:"P"}];
 const fabrics=[{id:"lan",band:8,gate:"P"},{id:"wan",band:4,gate:"P"}];
 const links=[];for(const a of devices)for(const b of devices)if(a.id!==b.id){const same=a.region===b.region;links.push({id:a.id+"-"+b.id,from:a.id,to:b.id,band:same?8:4,delay:same?1:9,gate:"P",fabrics:[same?"lan":"wan"]})}
 return {revision:1,devices,aliases,pools,groups,fabrics,links};
}

function t(id,patch={}){return {id,pool:"federation",cap:"exact-v1",region:null,gate:"P",slots:1,mem:4,power:3,ram:4,...patch}}

function f(id,from,to,patch={}){return {id,from,to,band:2,delay:10,crossGate:"P",...patch}}

function clone(x){return JSON.parse(JSON.stringify(x))}

function oracle(c,s,a){
 const D=s.tasks.map((t,i)=>c.devices.find(d=>d.id===c.aliases.find(z=>z.id===a[i]).device));
 for(let i=0;i<D.length;i++){const t=s.tasks[i],d=D[i];if(!c.pools.find(p=>p.id===t.pool).members.some(x=>c.aliases.find(y=>y.id===x).device===d.id)||t.region!==null&&t.region!==d.region||t.gate!=="P"||d.gate!=="P"||d.fit[t.cap]!=="P")return false}
 for(const d of c.devices){const x=s.tasks.filter((_,i)=>D[i].id===d.id);if(x.flatMap(t=>Array(t.slots).fill(1)).length>d.slots||x.flatMap(t=>Array(t.mem).fill(1)).length>d.mem)return false}
 for(const g of c.groups){const x=s.tasks.filter((_,i)=>g.members.includes(D[i].id));if(x.length&&g.gate!=="P"||x.flatMap(t=>Array(t.power).fill(1)).length>g.power||x.flatMap(t=>Array(t.ram).fill(1)).length>g.ram)return false}
 const sent=[];
 for(const f of s.flows){const a=D[s.tasks.findIndex(t=>t.id===f.from)].id,b=D[s.tasks.findIndex(t=>t.id===f.to)].id;if(a===b)continue;const l=c.links.find(l=>l.from===a&&l.to===b);if(!l||l.gate!=="P"||f.crossGate!=="P"||l.delay>f.delay||l.fabrics.some(k=>c.fabrics.find(x=>x.id===k).gate!=="P"))return false;for(let i=0;i<f.band;i++)sent.push(l)}
 return c.links.every(l=>sent.filter(x=>x.id===l.id).length<=l.band)&&c.fabrics.every(f=>sent.filter(l=>l.fabrics.includes(f.id)).length<=f.band);
}

function bindPartition(inspection,profile){
 if(!inspection||inspection.status!=="ATOMIC_BLOCK_PLAN"||!rec(profile,["partition","tasks","ports"]))return {status:"INVALID_OR_UNRESOLVED"};
 if(profile.partition!==JSON.stringify(inspection.certificate))return {status:"PARTITION_MISMATCH"};
 if(!validList(profile.tasks,1,4,task)||!dense(profile.ports,0,16)||!dense(inspection.blocks,1,4)||!uniq(inspection.blocks)||!inspection.blocks.every(b=>nat(b,7))||!inspection.certificate||!dense(inspection.certificate.boundary,0,16))return {status:"INVALID_OR_UNRESOLVED"};
 if(JSON.stringify(sorted(ids(profile.tasks)))!==JSON.stringify(sorted(inspection.blocks.map(b=>"b"+b))))return {status:"BLOCK_COVERAGE_MISMATCH"};
 const edges=inspection.certificate.boundary;
 if(profile.ports.length!==edges.length)return {status:"PORT_MISMATCH"};
 const flows=[];
 for(let i=0;i<edges.length;i++){
  const e=edges[i],p=profile.ports[i];
  if(!rec(p,["from","to","port","band","delay","crossGate"])||p.from!==e.from||p.to!==e.to||p.port!==e.port)return {status:"PORT_MISMATCH"};
  flows.push(f("f"+i,"b"+e.sourceBlock,"b"+e.targetBlock,{band:p.band,delay:p.delay,crossGate:p.crossGate}));
 }
 const s={tasks:profile.tasks,flows};
 return validSpec(s)?{status:"BOUND_IN_MODEL",spec:s}:{status:"INVALID_OR_UNRESOLVED"};
}

function bridge(source){
 const code=source.match(/```javascript\n([\s\S]*?)\n```/)[1];
 const a=Function(code.replace(/console\.log\(tests\(\)\);\s*$/,"return {fixture,assignment,certificate,inspect};"))();
 const g=a.fixture(),p=a.inspect(g,a.certificate(g,a.assignment(g,[0,0,1,1])));
 const profile={partition:JSON.stringify(p.certificate),tasks:[t("b0"),t("b1")],ports:p.certificate.boundary.map(e=>({from:e.from,to:e.to,port:e.port,band:1,delay:10,crossGate:"P"}))};
 const bound=bindPartition(p,profile);eq(bound.status,"BOUND_IN_MODEL");eq(bound.spec.flows.length,3);
 const c=fixture(),v=check(c,bound.spec,plan(c,bound.spec,["gpu-a","gpu-c"]));eq(v.status,"FEASIBLE_IN_MODEL");eq(v.fabric.wan,3);
 eq(bindPartition(p,{...profile,ports:profile.ports.slice(1)}).status,"PORT_MISMATCH");
 eq(bindPartition(p,{...profile,tasks:[profile.tasks[0]]}).status,"BLOCK_COVERAGE_MISMATCH");
 eq(bindPartition(p,{...profile,ports:profile.ports.map((x,i)=>i===0?{...x,port:1-x.port}:x)}).status,"PORT_MISMATCH");
 const changed=a.inspect(g,a.certificate(g,a.assignment(g,[0,1,1,1])));eq(bindPartition(changed,profile).status,"PARTITION_MISMATCH");
 const cycle=a.inspect(g,a.certificate(g,a.assignment(g,[0,0,1,0])));eq(bindPartition(cycle,profile).status,"INVALID_OR_UNRESOLVED");
 return {groups:6,cutPorts:3,wan:3,status:v.status};
}

function tests(){
 const counts={alias:0,placement:0,enumeration:0,permutation:0,tri:0,scenarios:0,invalid:0},c=fixture();
 const ps=ids(c.pools);
 for(let i=1;i<8;i++){const p=ps.filter((_,j)=>i&(1<<j)),known=new Set();for(const x of p)for(const a of c.pools.find(y=>y.id===x).members)known.add(c.aliases.find(y=>y.id===a).device);eq(JSON.stringify(expand(c,p)),JSON.stringify(sorted([...known])));counts.alias++}
 let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
 const al=["gpu-a","cpu-b","gpu-c"];
 for(let i=0;i<384;i++){
  const d=clone(c);for(const x of d.devices){x.slots=rand(4);x.mem=rand(17);x.fit["fp64-v1"]=rand(2)?"P":"F"}for(const x of d.groups){x.power=rand(13);x.ram=rand(25)}for(const x of d.links){x.band=rand(7);x.delay=rand(11)}for(const x of d.fabrics)x.band=rand(9);
  const n=1+rand(3),s={tasks:Array.from({length:n},(_,j)=>t("b"+j,{pool:ps[rand(3)],cap:CAP[rand(2)],region:[null,null,"west","east"][rand(4)],slots:1+rand(3),mem:rand(11),power:1+rand(5),ram:rand(9)})),flows:[]};
  for(let j=1;j<n;j++)s.flows.push(f("f"+j,"b"+(j-1),"b"+j,{band:1+rand(4),delay:rand(12)}));
  let nfeas=0,nblocked=0;
  const menus=s.tasks.map(t=>expand(d,[t.pool]));
  for(let z=0;z<3**n;z++){
   let k=z;const a=Array.from({length:n},()=>{const x=al[k%3];k=Math.floor(k/3);return x});
   const got=check(d,s,plan(d,s,a));eq(got.status,oracle(d,s,a)?"FEASIBLE_IN_MODEL":"BLOCKED");counts.placement++;
   if(a.every((x,j)=>menus[j].includes(d.aliases.find(y=>y.id===x).device))){if(got.status==="FEASIBLE_IN_MODEL")nfeas++;else nblocked++}
  }
  const e=enumerate(d,s);eq(e.feasible,nfeas);eq(e.blocked,nblocked);eq(e.unresolved,0);counts.enumeration++;
  const rev=clone(d);for(const k of ["devices","aliases","pools","groups","fabrics","links"])rev[k].reverse();for(const p of rev.pools)p.members.reverse();for(const g of rev.groups)g.members.reverse();for(const l of rev.links)l.fabrics.reverse();
  eq(snapshot(d),snapshot(rev));eq(JSON.stringify(enumerate(rev,s)),JSON.stringify(e));counts.permutation++;
 }
 for(const tg of G)for(const dg of G)for(const fit of G)for(const group of G)for(const transfer of G){
  const d=clone(c);d.devices[0].gate=dg;d.devices[0].fit["exact-v1"]=fit;d.groups[0].gate=group;
  const s={tasks:[t("a",{gate:tg}),t("b")],flows:[f("x","a","b",{crossGate:transfer})]};
  const g=[tg,dg,fit,group,transfer],v=check(d,s,plan(d,s,["gpu-a","gpu-c"]));
  eq(v.status,g.includes("F")?"BLOCKED":g.includes("U")?"UNRESOLVED":"FEASIBLE_IN_MODEL");counts.tri++;
 }
 const dual={tasks:[t("a",{slots:2}),t("b",{slots:2})],flows:[]};
 const duplicate=check(c,dual,plan(c,dual,["gpu-a","rent-a"]));eq(duplicate.status,"BLOCKED");eq(duplicate.dev.d0.slots,4);counts.scenarios++;
 eq(expand(c,["west","rental"]).length,3);counts.scenarios++;
 const base={tasks:[t("a"),t("b")],flows:[f("x","a","b")]};
 eq(check(c,base,plan(c,base,["gpu-a","gpu-c"])).status,"FEASIBLE_IN_MODEL");counts.scenarios++;
 const precision={...base,tasks:[t("a",{cap:"fp64-v1"}),t("b")]};eq(check(c,precision,plan(c,precision,["gpu-a","gpu-c"])).status,"BLOCKED");counts.scenarios++;
 const memory={tasks:[t("a",{mem:13})],flows:[]};eq(check(c,memory,plan(c,memory,["cpu-b"])).status,"BLOCKED");counts.scenarios++;
 const power={...base,tasks:[t("a",{power:4}),t("b",{power:4})]};eq(check(c,power,plan(c,power,["gpu-a","cpu-b"])).status,"BLOCKED");counts.scenarios++;
 const tight={...base,flows:[f("x","a","b",{delay:2})]};eq(check(c,tight,plan(c,tight,["gpu-a","gpu-c"])).status,"BLOCKED");eq(check(c,tight,plan(c,tight,["gpu-a","cpu-b"])).status,"FEASIBLE_IN_MODEL");counts.scenarios++;
 const shared={tasks:[t("a"),t("b"),t("c")],flows:[f("x","a","c",{band:3}),f("y","b","c",{band:3})]};const w=check(c,shared,plan(c,shared,["gpu-a","cpu-b","gpu-c"]));eq(w.status,"BLOCKED");eq(w.fabric.wan,6);eq(w.links["d0-d2"],3);eq(w.links["d1-d2"],3);counts.scenarios++;
 const missing=clone(c);missing.links=missing.links.filter(l=>l.id!=="d0-d2");eq(check(missing,base,plan(missing,base,["gpu-a","gpu-c"])).status,"UNRESOLVED");counts.scenarios++;
 const uncertain=clone(c);uncertain.devices.forEach(d=>d.gate="U");eq(enumerate(uncertain,base).status,"UNRESOLVED");counts.scenarios++;
 const newRev={...c,revision:2};eq(check(newRev,base,plan(c,base,["gpu-a","gpu-c"])).status,"STALE_CATALOG");counts.scenarios++;
 const coloc={...base,flows:[f("x","a","b",{crossGate:"F"})]};eq(check(c,coloc,plan(c,coloc,["gpu-a","rent-a"])).status,"FEASIBLE_IN_MODEL");counts.scenarios++;
 const bad=clone(c);bad.devices[1].id="d0";eq(validCatalog(bad),false);counts.invalid++;
 for(const p of [null,{...c,revision:0},{...c,devices:Array(3)},{...c,aliases:[...c.aliases,{id:"bad",device:"missing"}]},{...c,links:[...c.links,{...c.links[0],id:"duplicate"}]},{...c,groups:[]},{...c,fabrics:[]},{...c,extra:1}]){eq(validCatalog(p),false);counts.invalid++}
 eq(check(c,base,{catalog:snapshot(c),placements:[{task:"a",alias:"gpu-a"},{task:"a",alias:"gpu-c"}]}).status,"INVALID");counts.invalid++;
 eq(check(c,{...base,flows:[f("x","a","z")]},plan(c,base,["gpu-a","gpu-c"])).status,"INVALID");counts.invalid++;
 eq(expand(c,["missing"]),null);counts.invalid++;
 return counts;
}

console.log(tests());
```

| 驗證類型 | 通過分組案例 |
| --- | ---: |
| 多池身份去重 | 7 |
| 配置與獨立逐單位 oracle | 4980 |
| 有限候選枚舉 | 384 |
| 目錄無序列反轉不變性 | 384 |
| 三值資格及拒絕優先 | 243 |
| 合成正反情境 | 12 |
| 非法／未知資料拒絕 | 12 |
| 本篇合計 | 6022 |
| 01→02 額外接口核對 | 6 |

本篇主程式末尾直接重播 tests；bridge(source) 另以固定 HDSCF-01 原稿抽取 JavaScript 取得可信 fixture 與 inspect，僅可傳入已核對固定 blob 的受信來源，不得執行任意第三方文本。本輪實際讀回固定提交、核對父 blob、執行 bridge，並在封存前從本篇完整原稿重新抽取程式核對兩種結果。本輪分組可能重疊，不是所有可能圖或真實設備測試、物理容量認證或安全審計。

## 7. 接口責任、未閉合問題與下一輪

本輪自主選定設備級整體分配、單窗口保守保留、兩種合成能力版本、重疊池去重、共享功率／RAM 及直接鏈路／fabric 的有限模型。正式設備目錄應增加可信硬體 UUID 與 backing 分區、epoch、資源所有者、租約、時間窗、版本化精度與運算子能力、共享電力／冷卻／NUMA、資料域、儲存及網路、計量單位與可信界、證據來源及未知原因。主機與 region 在本模型是已給定標籤；共享組成員必須由外部權威核定，本程式不自行從 host 標籤推導所有必需約束。實體身份、跨域認證、資源排程、原子交易、可信終止及共同預算仍待 AIDCC G1/G2 閉合。任何局部 P 不得代替全聯邦許可。

HDSCF-03 將研究跨區通信、延遲、資料位置及同步代價：以逐埠邊為起點，加入具方向的多跳路徑、消息傳輸與因果鏈、共享瓶頸、跨域資料權威及保守延遲／成本界，保留多跳可行、直接鏈路缺證、跨區因頻寬或延遲更慢等反例。03 不將本篇的合成帶寬／延遲當真實量測；04 才研究完整候選配置與排程的搜尋目標。

## 8. 來源及研究邊界

- [R1] Open MPI, Portable Hardware Locality (hwloc). https://www.open-mpi.org/projects/hwloc/ （檢索 2026-12-07）。拓撲及 locality 背景。
- [R2] Kubernetes, Dynamic Resource Allocation. https://kubernetes.io/docs/concepts/resource-management/dynamic-resource-allocation/ （檢索 2026-12-07）。設備類別、claim 及驅動權威背景。
- [R3] NVIDIA Multi-Instance GPU User Guide, Introduction. https://docs.nvidia.com/datacenter/tesla/mig-user-guide/latest/introduction.html （檢索 2026-12-07）。硬體分區示例；不外推所有分區／硬體的互連、精度或性能。
- [R4] HDSCF-00～01 固定研究版本：https://github.com/EveMissLab/EveComputeField/tree/c1553687c2335087b81554b3f73e073b42d928b2/research/HDSCF
- [R5] AIDCC-05/06/12 固定結案版本：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R6] SDIEB-09 固定結案版本：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

本文未完成系統性文獻審查、物理設備或網路測量、真實 GPU 驅動、分區及 NUMA 配置。未修改前篇、AIDCC、SDIEB 或 EveComputeField Runtime。研究原稿中的有限可行證書不是物理資源的租約。

**真正的超級計算機並不是設備數量的總和，而是每一份資源都能在其物理身份、能力與共同限制之內，為同一個問題形成可核驗的協作關係。**
