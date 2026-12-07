# HDSCF-03｜跨區通信、延遲、資料位置與同步代價

- English: Inter-Cluster Communication, Data Locality and Synchronization Costs
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限有向多跳通信、資料保管資格與時隙守恆模型；非實體網路或完整聯邦排程器
- Canonical source: research/HDSCF/HDSCF-03.md
- 父篇：HDSCF-02，commit e9c8e063409c8eb1a9bb7828767ba8c6bb559573，blob 451a47cae43d20545ac77a758872180ae04eadee

## 摘要

HDSCF-01 建立逐埠語義與分割證書，02 建立物理資源身份、能力與共同容量約束。本篇將直接鏈路擴充為具有方向、逐跳保管資格、時間窗、共享 fabric、預留速率與中繼緩衝的有限多跳通信模型。分開資料移動與計算移動，建立完整消息存儲轉發的因果界、時隙共享容量守恆、同步屏障與可信比較條件。以獨立事件表及逐時隙檢查核對固定路徑排程，另枚舉單消息簡單路徑，實際讀取 02 固定原稿做有限接口核對。保留多跳比直接更快、來源與目的合法但中繼不合法、個別鏈路未超額而共同 WAN 超額、消息未到即啟動依賴及缺證等反例。本文未測量任何真實 WAN、GPU、MPI、延遲或費率，也不假設跨區域資料傳輸自動獲得授權。

## 1. 計算與通信的雙重構成

HDSCF 的 C0/C1/C2 並非愈大愈快的序列。局部計算可能使用高速互連和緊密同步，跨域集群則更適合已證實可用少量通信合併的問題。MPI 標準早已有點對點與集合通信，包括 barrier、broadcast、gather 等 [R1]；MapReduce 在工作配置中考慮資料位置，以減少網路傳輸 [R2]；Network Calculus 研究確定性排隊、服務曲線、延遲及積壓界 [R3]。本篇借用這些背景，而不宣稱發明存儲轉發、路由、屏障、資料局部性或確定性網路分析。有限時隙帳本不是完整 network calculus 或 MPI 實作。

三個不可混同的量：原始任務圖的切割埠數、實際消息 payload 及編碼後線上流量、資源權威可保證的速率／時間。01 的邊只提供語義依賴；02 的帶寬與延遲為外部核定的合成需求／界。不能由切割邊數推算 bytes，也不能將額定 Gbit/s 或平均 RTT 當成每次操作的服務保證。實際應包含編碼、協議開銷、傳輸、排隊、同步、重試、緩衝、清理及驗證，並避免在父模組與通信模組重複計時或計費。

## 2. 資料位置、權限及逐跳路徑

固定資源圖 $N=(V,L)$，V 為已核定物理網路端點，L 為有方向的直接鏈路。鏈路不必雙向；同一物理上行、交換資源或 NIC 可以被多條邏輯鏈路共同使用，沿用 02 的共享 fabric 身份。每份邏輯消息 m 綁定唯一 ID、資料內容／版本、來源 $o_m$、目的 $d_m$、有序原始埠義務、編碼與資料分類、消息依賴、最早可開始時間及最遲完整到達時間。正式環境還需內容摘要、授權、grant、租約及不可變 ExecutionEnvelope；本篇合成消息 ID 不代表上述安全認證。

候選路徑

$$
p_m=(v_0=o_m,v_1,\ldots,v_k=d_m)
$$

須每對相鄰端點存在已核定方向鏈路，且本輪要求簡單路徑（不重訪節點）。不搜索隧道、循環、複製或多路分流。每個節點與鏈路須具有對應存取及移轉資格。特別分開：來源的資料使用權、目的的接收／使用權、中繼的保管及轉發權、鏈路及共同 fabric 的資源權利。加密可能降低中繼接觸明文的風險，但不自動創造傳輸或儲存許可。對來源及目的皆 P、中繼為 F/U 的路徑，不准入。

本輪 custody 為每消息對目錄內每端點的 P/F/U 已核定保管資格，transfer 為整份跨端點轉移資格，gate 為其餘共同契約。F 表示已知拒絕，U 表示未取得證據。任何 F 或確定容量違反阻斷候選；只有 U 而無 F／違反，保持 UNRESOLVED。無已核定路徑不能宣稱物理不連通，也不能自動放寬地區、數據主權或目的權限。路徑引用不存在鏈路、方向錯誤、循環或終點不匹配屬結構拒絕。本輪只處理不同端點間的正大小消息；同設備交換義務仍屬原圖局部記憶體及權限契約，不是零成本的一般結論。

## 3. 完整消息存儲轉發及因果界

本輪以同一離散時間單位、payload 量單位及速率單位研究有界協議。每消息大小 $d_m>0$，固定預留速率 $r_m>0$。鏈路 l 的非序列化開銷 $\alpha_l\geq0$（含已核定協議、傳播、處理等固定項，不重複計入傳輸量）。在固定時長特例或已核定的保守上界下，每跳預留窗口長度

$$
q_{m,l}=\alpha_l+\lceil d_m/r_m\rceil.
$$

此式成立的前提是速率在已核定窗口內確有保證、緩衝與端點處理足夠、所有固定項已入帳。本篇刻意在整個窗口內保守保留速率，連固定開銷時段也保留；不能以此推論網路總是最有效率。消息每一跳完整接收後，下一跳方可啟動，沒有 cut-through、分包流水線或傳輸／計算自動重疊。

若第 i 跳開始於 $s_i$，結束／可用時點 $e_i=s_i+q_i$，則

$$
s_1\geq a_m,\quad s_{i+1}\geq e_i,\quad A_m=e_k\leq D_m.
$$

其中 $a_m,D_m$ 分別為最早開始及最遲完整到達。若消息 n 依賴消息 m 的完整結果，則 n 的首跳不得早於 $A_m$；真實計算需再加上有界計算及驗證時間，本文的 after 僅表示通信完成依賴，ready 為外部已核定就緒時刻。為避免將零時間循環當作合法，本輪消息依賴須為 DAG。時隙用半開區間，前一跳在時點 t 結束，後一跳可在 t 開始。

**命題 03-A（固定協議下的有序傳輸界）。** 在每跳實際時長確為 q、完整消息順序轉發、無提前預置且遵守因果時窗時，$A_m-a_m\geq\sum_i q_i$。若無額外等待且各跳均取得資源，等號成立。證明由相鄰不等式逐項相加。若 q 只是上界，該加總只能作無等待候選保留長度，不能稱真實最短延遲；若獨立取得每跳可信下界，才可用下界加總形成物理／協議下界。跨消息因果鏈同理，只能加總確實順序且不可重疊的項。若採分包流水線、資料預置或重寫依賴，必須重建模型，不能任意沿用本下界。

## 4. 共享頻寬、緩衝與時隙守恆

每鏈路 l 有已核定剩餘速率上限 $B_l$，每共同 fabric h 有剩餘速率上限 $B_h$。令 $I_{m,i}=[s_i,e_i)$，鏈路與 fabric 的保留要求為

$$
\sum_{m,i:l_i=l,\ t\in I_{m,i}} r_m\leq B_l,
$$

$$
\sum_{m,i:h\in F(l_i),\ t\in I_{m,i}} r_m\leq B_h.
$$

F(l) 是鏈路所引用的所有已核定共同資源身份。每一跳的速率需求分別對適用鏈路及共享資源記帳一次；不同帳本用於不同瓶頸，不能把它們加總成實際傳輸 bytes。全域網路權威須先扣除其他工作、管理流量、既有保留及安全餘量，並驗證共同身份不被重複分配。本輪固定剩餘速率在整個窗口有效，不處理時變頻寬。節點的中繼 buffer 以整個窗口保守保留每個穿過該中繼的消息大小；對同一消息的簡單路徑，每個中繼只記一次。這可能拒絕實際可依時隙重用 buffer 的方案；後續可用完整生命週期細化。不計來源／目的的 buffer 重複費用，假定已由原工作契約獨立預留；如未預留則不能將本篇結果提升為可派送。真實序列化開銷、端點記憶體與傳輸中 buffer 尚需核定。

**命題 03-B（全窗口通信保留的條件式守恆）。** 若所有相關物理 backing、剩餘容量、時窗、保管權、緩衝上界及外部權威均已核定，且實際使用不超過每份保留並位於其窗口內，則上述逐時隙不等式與中繼容量約束保證這些已列維度不超配。證明：任一時隙的實際用量不大於該時隙保留量；逐共同資源求和即得。由於使用半開時窗，不相交保留可以安全共享同一份容量，前提是前一使用已在界內結束並取得必要的可信釋放。此命題不提供網路服務曲線的實際保證、工作活性、原子保留、終止或安全證書。若實際延遲超界、資源權威失效或窗口無法釋放，須停止新增派送並按 06 的隔離／恢復機制處理。

合成例：兩方向鏈路各有速率 4、共享 WAN 配額 4；兩消息同時各保留 3，則各鏈路符合，但共同占用 6。將其中一份移至前一份可信結束後，在其期限仍可滿足時，便可合法使用同一份 WAN。這是 02 整窗口保留的時間細化，不可同時將靜態容量與時隙容量當成兩個獨立資源池。

## 5. 同步、資料局部性與選擇判準

設一個後續區塊依賴所有 k 個已核驗完整結果，結果可用時點為 $a_i$。在僅考察 join 門檻、不含尚未計入的合併或屏障協議開銷時，最早可開始時點為

$$
J=\max_i a_i.
$$

**命題 03-C（完整依賴 join 的時間判準）。** 只要每個輸入確為必要且完整可用，任何合法後續區塊開始時點均不早於 J；若已滿足全部其他先決條件，J 是抽象依賴門檻。證明：所有 $a_i$ 皆為下界，故其最大值為共同下界。部分結果已到達不等於完整任務可提交；若契約可流式處理、使用有界摘要或允許不同同步協議，應重新證明其依賴。MPI barrier 的實際通信與完成語義不等同此最大值函數；本篇 chain 只是合成就緒比較器。

資料在 A、程式已在 B、輸出必須回 A 時，可在同一固定計算契約下比較兩個候選：將資料移到 B 後執行並回傳結果；或將已審查的程式及必要執行狀態移到 A，在資料所在地執行。候選也可使用已在 A 的能力庫以避免程式轉移。不能用遷移程式繞過數據域、執行程式權威或資料讀取權限，亦不能把模型傳遞的摘要默認為等價輸入。

合成例（僅固定直接雙向鏈路特例，與下方路由 fixture 分開）：速率 2、每消息非序列化時間 1；輸入資料 12、程式 1、輸出 1；B 計算 2、A 計算 6。全部其他準備、驗證及清理假定已計入各時長或為零。移動資料的完整順序時間為 7+2+2=11；移動程式的時間為 2+6=8。若資料較小、A 的適配能力不足或計算更慢，另一方案可更有利；若資料跨域 F/U，移動資料不因價格低而獲准。此例是條件算術，不是程式遷移引擎或實測。本篇不自動選擇計算位置。

比較實際效益仍沿用 00 的保守界：對相同完整契約，候選時間上界嚴格小於基準下界時才證明時間優勢；只有兩個上界不能證明實際加速。通信費用亦須完整合併至 AIDCC-07 的資源帳本。本文有限 cost 僅為每跳固定費加每單位消息量費用，假定已核定為固定或保守增量通信成本，非總計算服務成本；端點執行、緩衝儲存的額外費用、驗證、能耗與重試等未計入的項須另列。硬 budget 在程式中僅約束此通信組件。

## 6. 有限多跳模型、合成反例及 02 橋接

有限模型使用固定 24 個時隙，最多四個端點、十二條方向鏈路、八個共同 fabric 及八份正大小消息；每條鏈路須至少引用一個 fabric。路徑最多三跳。check 重新核對完整目錄和消息規格的 JSON 字串、每份唯一消息路徑、起訖時窗、節點保管資格、因果及預算，輸出每條鏈路與 fabric 的峰值及中繼 buffer。本輪只接受普通嚴格解碼資料；subject 是原始資料順序敏感的字串比對，不是跨語言 canonical hash、認證、grant 或不可變快照。目錄或規格任何變更需重新核對。

routeOne 只枚舉單一消息、固定預留速率、無其他消息競爭、固定已核定窗口中的簡單路徑，以無等待的最早候選開始每一跳。先檢查每份候選，選已准入菜單中最早到達者，平手取低通信成本再取固定 ASCII 路徑字串。固定容量及資格不隨時隙變動、無其他競爭時，對同一路徑額外等待不會改善容量或費用，因此此有限最早選擇涵蓋該子域；無已准入方案返回 NO_CERTIFIED_ROUTE 或 UNRESOLVED，不宣告物理不可達或所有算法皆不可能。超出窗口的前綴不再擴展，candidates 只計已到目的的候選；不把數目當作全球路徑總數。多消息 check 是給定排程的可行性驗證，不是全域求解器；04 才研究聯合配置搜尋。

合成 fixture：a→b 的非序列化開銷 1，b→c 為 2，a→c 為 8；每鏈路速率上限 4，消息大小 4、預留速率 2。a→b→c 所需時間 3+4=7，直接 a→c 需 10；兩跳費用為 10、直接 5。因此較快路徑反而較貴。若 b 的資料保管為 F 或中繼 buffer 不足，則多跳候選拒絕，直接路徑仍可能可行；若沒有直接鏈路且中繼保管 U，保持未閉合。以下圖示在聊天介面不作正式 source，所有參數以本文為準。

02→03 橋接：從固定 02 原稿抽取 fixture、task/flow、check、plan；只在六個完全指定的合成直接鏈路案例中比較兩個模型。將父篇帶寬預留值保留，並特別在該 fixture 假設父篇 delay 數值為本篇固定非序列化開銷；額外提供消息大小 1，加入序列化時間，消息同步於 0 啟動。此不是任意 02 延遲上界至 03 的通用 lowering；必須獨立確認延遲定義，不能重複加入已包含的序列化開銷。核對父篇直接鏈路／共同 WAN 合成判定與 03 峰值，包含共享超額。其餘 02 的設備、功率、精度、RAM、分割及原契約不由此重建，實機仍需各層全部通過。從直接鏈路 U 改採多跳需新路徑及中繼授權，並重新核對上游全部非網路約束；不以多跳候選自動解除上游未知。

## 7. 可重播參考模型及驗證

以下 JavaScript 在隔離環境實際執行。獨立 oracle 對已知資格、合法固定路徑，逐消息扣除 payload 直到完成，再逐時隙重建活動事件及共享容量，與聚合帳本核對；不驗證任意不受信路徑。另以三節點 fixture 的全部兩條簡單 a→c 路徑獨立排序核對 routeOne。所有整數有界；中間量在安全整數範圍。消息 custody 及容量是外部合成旗標與界，不是實體測量。未執行網路或任意程式。

```javascript
const H=24,G=["P","F","U"];
function eq(a,b){if(a!==b)throw Error("ASSERT "+String(a)+" != "+String(b))}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>Object.prototype.hasOwnProperty.call(x,k))}

function dense(x,min,max){return Array.isArray(x)&&x.length>=min&&x.length<=max&&Array.from({length:x.length},(_,i)=>Object.prototype.hasOwnProperty.call(x,i)).every(Boolean)}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)}

function uniq(a){return new Set(a).size===a.length}

function list(x,min,max,f){return dense(x,min,max)&&x.every(f)&&uniq(x.map(y=>y.id))}

function validCatalog(c){
 if(!rec(c,["revision","nodes","links","fabrics"])||!nat(c.revision,1000000)||c.revision===0)return false;
 if(!list(c.nodes,1,4,n=>rec(n,["id","gate","buffer"])&&id(n.id)&&G.includes(n.gate)&&nat(n.buffer,64)))return false;
 const ns=c.nodes.map(n=>n.id);
 if(!list(c.fabrics,0,8,f=>rec(f,["id","gate","cap"])&&id(f.id)&&G.includes(f.gate)&&nat(f.cap,64)))return false;
 const fs=c.fabrics.map(f=>f.id);
 return list(c.links,0,12,l=>rec(l,["id","from","to","gate","cap","lag","fee","unit","fabrics"])&&id(l.id)&&ns.includes(l.from)&&ns.includes(l.to)&&l.from!==l.to&&G.includes(l.gate)&&nat(l.cap,64)&&nat(l.lag,H)&&nat(l.fee,1000)&&nat(l.unit,1000)&&dense(l.fabrics,1,8)&&l.fabrics.every(f=>fs.includes(f))&&uniq(l.fabrics))&&uniq(c.links.map(l=>l.from+":"+l.to));
}

function acyclic(ms){
 const done=new Set();
 for(let i=0;i<ms.length;i++)for(const m of ms)if(m.after.every(d=>done.has(d)))done.add(m.id);
 return done.size===ms.length;
}

function validSpec(c,s){
 if(!rec(s,["messages","budget"])||!nat(s.budget,1000000))return false;
 const ns=c.nodes.map(n=>n.id);
 if(!list(s.messages,1,8,m=>rec(m,["id","from","to","size","rate","ready","deadline","gate","transfer","custody","after"])&&id(m.id)&&ns.includes(m.from)&&ns.includes(m.to)&&m.from!==m.to&&nat(m.size,32)&&m.size>0&&nat(m.rate,64)&&m.rate>0&&nat(m.ready,H)&&nat(m.deadline,H)&&m.ready<m.deadline&&G.includes(m.gate)&&G.includes(m.transfer)&&rec(m.custody,ns)&&ns.every(n=>G.includes(m.custody[n]))&&dense(m.after,0,7)&&m.after.every(id)&&uniq(m.after)))return false;
 const ids=s.messages.map(m=>m.id);
 return s.messages.every(m=>m.after.every(a=>ids.includes(a)&&a!==m.id))&&acyclic(s.messages);
}

function subject(c,s){return JSON.stringify([c,s])}

function duration(m,l){return l.lag+Math.ceil(m.size/m.rate)}

function check(c,s,p){
 if(!validCatalog(c)||!validSpec(c,s)||!rec(p,["subject","routes"])||!list(p.routes,s.messages.length,s.messages.length,r=>rec(r,["id","path","starts"])&&id(r.id)&&dense(r.path,1,3)&&r.path.every(id)&&dense(r.starts,r.path.length,r.path.length)&&r.starts.every(t=>nat(t,H))))return {status:"INVALID"};
 if(p.subject!==subject(c,s))return {status:"STALE_SUBJECT"};
 const rm=new Map(p.routes.map(r=>[r.id,r]));
 if(!s.messages.every(m=>rm.has(m.id)))return {status:"INVALID"};
 const lm=new Map(c.links.map(l=>[l.id,l])),nm=new Map(c.nodes.map(n=>[n.id,n])),fm=new Map(c.fabrics.map(f=>[f.id,f]));
 const link=new Map(c.links.map(l=>[l.id,Array(H).fill(0)])),fabric=new Map(c.fabrics.map(f=>[f.id,Array(H).fill(0)])),buffer=new Map(c.nodes.map(n=>[n.id,0])),arrivals={},fail=[],unknown=[];let cost=0;
 function gate(v,reason){if(v==="F")fail.push(reason);else if(v==="U")unknown.push(reason)}
 for(const m of s.messages){
  const r=rm.get(m.id),seen=new Set([m.from]);let from=m.from,end=m.ready;
  gate(m.gate,"message:"+m.id);gate(m.transfer,"transfer:"+m.id);gate(nm.get(from).gate,"node:"+from);gate(m.custody[from],"custody:"+m.id+":"+from);
  for(let i=0;i<r.path.length;i++){
   const l=lm.get(r.path[i]),start=r.starts[i];
   if(!l||l.from!==from||seen.has(l.to))return {status:"INVALID_PATH"};
   if(start<end)fail.push("causality:"+m.id);
   end=start+duration(m,l);if(end>H)fail.push("horizon:"+m.id);
   gate(l.gate,"link:"+l.id);gate(nm.get(l.to).gate,"node:"+l.to);gate(m.custody[l.to],"custody:"+m.id+":"+l.to);
   for(const f of l.fabrics)gate(fm.get(f).gate,"fabric:"+f);
   for(let t=start;t<Math.min(end,H);t++){link.get(l.id)[t]+=m.rate;for(const f of l.fabrics)fabric.get(f)[t]+=m.rate}
   cost+=l.fee+l.unit*m.size;
   if(i<r.path.length-1)buffer.set(l.to,buffer.get(l.to)+m.size);
   seen.add(l.to);from=l.to;
  }
  if(from!==m.to)return {status:"INVALID_PATH"};
  arrivals[m.id]=end;if(end>m.deadline)fail.push("deadline:"+m.id);
 }
 for(const m of s.messages)if(m.after.some(a=>arrivals[a]>rm.get(m.id).starts[0]))fail.push("dependency:"+m.id);
 for(const l of c.links)if(link.get(l.id).some(x=>x>l.cap))fail.push("band:"+l.id);
 for(const f of c.fabrics)if(fabric.get(f.id).some(x=>x>f.cap))fail.push("fabric-band:"+f.id);
 for(const n of c.nodes)if(buffer.get(n.id)>n.buffer)fail.push("buffer:"+n.id);
 if(cost>s.budget)fail.push("budget");
 return {status:fail.length?"BLOCKED":unknown.length?"UNRESOLVED":"FEASIBLE_IN_MODEL",fail:[...new Set(fail)].sort(),unknown:[...new Set(unknown)].sort(),arrivals,cost,linkPeak:Object.fromEntries([...link].map(([k,v])=>[k,Math.max(...v)])),fabricPeak:Object.fromEntries([...fabric].map(([k,v])=>[k,Math.max(...v)])),buffer:Object.fromEntries(buffer)};
}

function plan(c,s,routes){return {subject:subject(c,s),routes}}

function routeOne(c,s){
 if(!validCatalog(c)||!validSpec(c,s)||s.messages.length!==1)return {status:"INVALID"};
 const m=s.messages[0],candidates=[];
 function walk(at,seen,path,starts,end){
  if(at===m.to){const p=plan(c,s,[{id:m.id,path,starts}]),v=check(c,s,p);candidates.push({path,starts,...v});return}
  if(end>H)return;
  for(const l of c.links.filter(l=>l.from===at&&!seen.includes(l.to)))walk(l.to,[...seen,l.to],[...path,l.id],[...starts,end],end+duration(m,l));
 }
 walk(m.from,[m.from],[],[],m.ready);
 const feasible=candidates.filter(x=>x.status==="FEASIBLE_IN_MODEL").sort((a,b)=>a.arrivals[m.id]-b.arrivals[m.id]||a.cost-b.cost||(a.path.join("|")<b.path.join("|")?-1:a.path.join("|")>b.path.join("|")?1:0));
 return {status:feasible.length?"KNOWN_FEASIBLE":candidates.some(x=>x.status==="UNRESOLVED")?"UNRESOLVED":"NO_CERTIFIED_ROUTE",best:feasible[0]||null,candidates:candidates.length};
}

function fixture(){
 const nodes=["a","b","c"].map(id=>({id,gate:"P",buffer:16}));
 const fabrics=[{id:"lan",gate:"P",cap:4},{id:"wan",gate:"P",cap:4}];
 const e=(id,from,to,lag,fabric)=>({id,from,to,gate:"P",cap:4,lag,fee:1,unit:1,fabrics:[fabric]});
 return {revision:1,nodes,fabrics,links:[e("ab","a","b",1,"lan"),e("bc","b","c",2,"wan"),e("ac","a","c",8,"wan"),e("ca","c","a",2,"wan"),e("ba","b","a",1,"lan"),e("cb","c","b",2,"wan")]};
}

function msg(c,id,patch={}){return {id,from:"a",to:"c",size:4,rate:2,ready:0,deadline:24,gate:"P",transfer:"P",custody:Object.fromEntries(c.nodes.map(n=>[n.id,"P"])),after:[],...patch}}

function clone(x){return JSON.parse(JSON.stringify(x))}

function oracle(c,s,rs){
 const events=[],arrivals={},buf={},out={cost:0};let ok=true;
 for(const m of s.messages){
  const r=rs.find(r=>r.id===m.id);let last=m.ready;
  for(let i=0;i<r.path.length;i++){
   const l=c.links.find(l=>l.id===r.path[i]);let finish=r.starts[i]+l.lag,remaining=m.size;
   while(remaining>0){remaining-=m.rate;finish++}
   if(r.starts[i]<last||finish>H)ok=false;
   events.push({l,lo:r.starts[i],hi:finish,rate:m.rate});last=finish;
   out.cost+=l.fee+m.size*l.unit;
   if(i!==r.path.length-1)buf[l.to]=(buf[l.to]||0)+m.size;
  }
  arrivals[m.id]=last;if(last>m.deadline)ok=false;
 }
 for(const m of s.messages)if(m.after.some(a=>arrivals[a]>rs.find(r=>r.id===m.id).starts[0]))ok=false;
 for(let t=0;t<H;t++){
  const active=events.filter(e=>e.lo<=t&&t<e.hi);
  for(const l of c.links)if(active.filter(e=>e.l.id===l.id).reduce((a,b)=>a+b.rate,0)>l.cap)ok=false;
  for(const f of c.fabrics)if(active.filter(e=>e.l.fabrics.includes(f.id)).reduce((a,b)=>a+b.rate,0)>f.cap)ok=false;
 }
 if(c.nodes.some(n=>(buf[n.id]||0)>n.buffer)||out.cost>s.budget)ok=false;
 return {ok,cost:out.cost,arrivals};
}

function chain(arrivals){
 if(!dense(arrivals,1,8)||!arrivals.every(x=>nat(x,H)))return null;
 return Math.max(...arrivals);
}

function tests(){
 const c=fixture(),counts={schedule:0,routes:0,gates:0,barrier:0,scenario:0,invalid:0};
 // Both flows use the same physical WAN even when their directed links differ.
 for(const cap of [2,4,6])for(const size of [1,4,8])for(const rate of [1,2,3])for(let a=0;a<5;a++)for(let b=0;b<5;b++)for(const buf of [2,8]){
  const d=clone(c);d.fabrics[1].cap=cap;d.nodes[1].buffer=buf;
  const s={messages:[msg(d,"m0",{size,rate}),msg(d,"m1",{from:"b",size,rate,deadline:12})],budget:50};
  const rs=[{id:"m0",path:["ab","bc"],starts:[a,a+duration(s.messages[0],d.links[0])]},{id:"m1",path:["bc"],starts:[b]}],v=check(d,s,plan(d,s,rs)),o=oracle(d,s,rs);
  eq(v.status,o.ok?"FEASIBLE_IN_MODEL":"BLOCKED");eq(v.cost,o.cost);eq(JSON.stringify(v.arrivals),JSON.stringify(o.arrivals));counts.schedule++;
 }
 // Independent fixed menu of all simple paths in the three-node fixture.
 for(const direct of [0,1,4,8])for(const first of [0,1,3])for(const second of [0,2,5])for(const size of [1,4,8])for(const rate of [1,2,4])for(const budget of [3,10,30]){
  const d=clone(c);d.links[0].lag=first;d.links[1].lag=second;d.links[2].lag=direct;
  const s={messages:[msg(d,"m",{size,rate})],budget},m=s.messages[0],opts=[];
  for(const ids of [["ac"],["ab","bc"]]){
   let at=m.ready;const starts=[];for(const id of ids){starts.push(at);at+=duration(m,d.links.find(l=>l.id===id))}
   const o=oracle(d,s,[{id:"m",path:ids,starts}]);if(o.ok)opts.push({path:ids,arrival:o.arrivals.m,cost:o.cost});
  }
  opts.sort((a,b)=>a.arrival-b.arrival||a.cost-b.cost||(a.path.join("|")<b.path.join("|")?-1:1));
  const r=routeOne(d,s);eq(r.status,opts.length?"KNOWN_FEASIBLE":"NO_CERTIFIED_ROUTE");if(opts.length){eq(r.best.arrivals.m,opts[0].arrival);eq(r.best.cost,opts[0].cost);eq(r.best.path.join("|"),opts[0].path.join("|"))}counts.routes++;
 }
 for(const a of G)for(const b of G)for(const l of G)for(const f of G)for(const n of G){
  const d=clone(c);d.links[0].gate=l;d.fabrics[1].gate=f;d.nodes[1].gate=n;
  const s={messages:[msg(d,"m",{gate:a,custody:{a:"P",b,c:"P"}})],budget:100};
  const p=plan(d,s,[{id:"m",path:["ab","bc"],starts:[0,3]}]),v=check(d,s,p),g=[a,b,l,f,n];
  eq(v.status,g.includes("F")?"BLOCKED":g.includes("U")?"UNRESOLVED":"FEASIBLE_IN_MODEL");counts.gates++;
 }
 for(let a=0;a<=8;a++)for(let b=0;b<=8;b++)for(let d=0;d<=8;d++){const x=[a,b,d],t=Array.from({length:H+1},(_,i)=>i).find(i=>x.every(v=>v<=i));eq(chain(x),t);counts.barrier++}
 const one={messages:[msg(c,"m")],budget:100},best=routeOne(c,one);eq(best.best.path.join("|"),"ab|bc");eq(best.best.arrivals.m,7);eq(best.best.cost,10);counts.scenario++;
 const d=clone(c);d.links=d.links.filter(l=>l.id!=="ac");eq(routeOne(d,one).status,"KNOWN_FEASIBLE");counts.scenario++;
 const denied={messages:[msg(d,"m",{custody:{a:"P",b:"F",c:"P"}})],budget:100};eq(routeOne(d,denied).status,"NO_CERTIFIED_ROUTE");counts.scenario++;
 const unk={messages:[msg(d,"m",{custody:{a:"P",b:"U",c:"P"}})],budget:100};eq(routeOne(d,unk).status,"UNRESOLVED");counts.scenario++;
 const directOnly={messages:[msg(c,"m",{custody:{a:"P",b:"F",c:"P"}})],budget:100};eq(routeOne(c,directOnly).best.path.join("|"),"ac");counts.scenario++;
 const dep={messages:[msg(c,"m0"),msg(c,"m1",{from:"c",to:"a",after:["m0"]})],budget:100};
 const r0=[{id:"m0",path:["ab","bc"],starts:[0,3]},{id:"m1",path:["ca"],starts:[6]}];
 eq(check(c,dep,plan(c,dep,r0)).fail.includes("dependency:m1"),true);r0[1].starts=[7];eq(check(c,dep,plan(c,dep,r0)).status,"FEASIBLE_IN_MODEL");counts.scenario++;
 const overlap={messages:[msg(c,"m0",{rate:3}),msg(c,"m1",{from:"b",rate:3})],budget:100};
 const rs=[{id:"m0",path:["ac"],starts:[0]},{id:"m1",path:["bc"],starts:[0]}];
 const o=check(c,overlap,plan(c,overlap,rs));eq(o.status,"BLOCKED");eq(o.fabricPeak.wan,6);eq(o.linkPeak.ac,3);eq(o.linkPeak.bc,3);counts.scenario++;
 rs[1].starts=[10];eq(check(c,overlap,plan(c,overlap,rs)).status,"FEASIBLE_IN_MODEL");counts.scenario++;
 const b=clone(c);b.nodes[1].buffer=3;eq(routeOne(b,one).best.path.join("|"),"ac");counts.scenario++;
 eq(check({...c,revision:2},one,plan(c,one,[{id:"m",path:["ac"],starts:[0]}])).status,"STALE_SUBJECT");counts.scenario++;
 eq(check(c,{...one,budget:99},plan(c,one,[{id:"m",path:["ac"],starts:[0]}])).status,"STALE_SUBJECT");counts.scenario++;
 for(const s of [null,{...one,budget:null},{...one,messages:[msg(c,"m",{rate:0})]},{...one,messages:[msg(c,"m",{size:0})]},{...one,messages:[msg(c,"m",{custody:{a:"P",c:"P"}})]},{...one,messages:[msg(c,"m",{after:["m"]})]},{messages:[msg(c,"a",{after:["b"]}),msg(c,"b",{after:["a"]})],budget:10}]){eq(routeOne(c,s).status,"INVALID");counts.invalid++}
 for(const p of [null,{subject:subject(c,one),routes:[]},plan(c,one,[{id:"m",path:["ac"],starts:Array(1)}])]){eq(check(c,one,p).status,"INVALID");counts.invalid++}
 for(const rs of [[{id:"m",path:["ab","ba","ac"],starts:[0,3,6]}],[{id:"m",path:["bc"],starts:[0]}],[{id:"m",path:["ab"],starts:[0]}],[{id:"m",path:["missing"],starts:[0]}]]){eq(check(c,one,plan(c,one,rs)).status,"INVALID_PATH");counts.invalid++}
 eq(chain(Array(2)),null);counts.invalid++;
 return counts;
}

function bridge(source){
 const a=Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {fixture,t,f,check,plan};"))();
 let c=a.fixture(),counts=0;
 for(const rate of [1,2,3])for(const two of [false,true]){
  const tasks=[a.t("b0"),a.t("b1"),a.t("b2")],flows=[a.f("f0","b0","b2",{band:rate})];
  if(two)flows.push(a.f("f1","b1","b2",{band:rate}));
  const s={tasks,flows},v=a.check(c,s,a.plan(c,s,["gpu-a","cpu-b","gpu-c"]));
  // Synthetic bridge: parent delay is deliberately interpreted as a fixed nonserialization overhead.
  // This is not a generic adapter from unknown latency upper bounds.
  const n={revision:c.revision,nodes:c.devices.map(d=>({id:d.id,gate:d.gate,buffer:32})),fabrics:c.fabrics.map(f=>({id:f.id,gate:f.gate,cap:f.band})),links:c.links.map(l=>({id:l.id,from:l.from,to:l.to,gate:l.gate,cap:l.band,lag:l.delay,fee:0,unit:0,fabrics:l.fabrics}))};
  const spec={messages:flows.map(f=>msg(n,f.id,{from:v.assigned[f.from],to:v.assigned[f.to],size:1,rate:f.band,deadline:f.delay+1,transfer:f.crossGate})),budget:100};
  const r=check(n,spec,plan(n,spec,spec.messages.map(m=>({id:m.id,path:[m.from+"-"+m.to],starts:[0]}))));
  eq(r.status,v.status);eq(r.fabricPeak.wan,v.fabric.wan);counts++;
 }
 return {groups:counts,scope:"direct simultaneous synthetic communication projection only"};
}

console.log(tests());
```

| 驗證項目 | 通過分組案例 |
| --- | ---: |
| 固定排程與獨立逐時隙事件核對 | 1350 |
| 單消息路徑與有限菜單核對 | 972 |
| 三值保管、鏈路及資源資格 | 243 |
| 完整依賴 join 時點 | 729 |
| 正反情境與版本繫結 | 11 |
| 非法資料拒絕 | 15 |
| 本篇合計 | 3320 |
| 02→03 額外接口核對 | 6 |

重播 tests 不需網路或外部資料。bridge(source) 只可使用已核對固定 blob 的受信 02 原稿，其內部動態抽取父篇 JavaScript；不可執行任意第三方文本。本輪使用 GitHub 固定版本實際執行 bridge，再從本篇完整原稿抽取程式重播兩種結果。分組案例可能重疊；不是獨立實體網路樣本、通信安全證書、所有可能拓撲的驗證或資料轉移權威。

## 8. 研究邊界及下一輪

本輪自主採用整消息存儲轉發、固定預留速率、簡單路徑、逐時隙鏈路／fabric、全窗中繼 buffer、外部已核定資料資格、有限通信費用。未實作切片流水線、集合通信演算法、物理量測、分散式時鐘、共享網路交易、故障恢復或真實資料權限。保留 AIDCC-12 G1/G2 與 SDIEB-09 共享資源／唯一 grant 的部署阻斷。未修改前篇、既有 Runtime 或其他倉庫。不得將合成 P 與 FEASIBLE_IN_MODEL 解讀為可合法使用任何第三方網路或硬體。

HDSCF-04｜問題導向的集群構成及配置搜尋：將 01 的分割、02 的局部與共同資源約束、03 的時間化通信計畫接到同一有限候選與排程目標。研究多維資源、任務依賴、傳輸時間、共享權威與預算下的可行性、有限最優及不可判定邊界；保留單區域更優、成本／時間權衡、不同分割及部分未知候選。不得將 02 靜態保留與 03 時隙保留重複出售或計費。

## 9. 來源及追溯

- [R1] MPI Forum (2023). MPI: A Message-Passing Interface Standard, Version 4.1. https://www.mpi-forum.org/docs/mpi-4.1/mpi41-report/mpi41-report.htm ；集合通信概覽：https://www.mpi-forum.org/docs/mpi-4.1/mpi41-report/node114.htm 。標準背景，不是本文協議或性能驗證。
- [R2] Dean, J. & Ghemawat, S. (2004). MapReduce: Simplified Data Processing on Large Clusters. OSDI 2004, §3.4 Locality. https://www.usenix.org/legacy/publications/library/proceedings/osdi04/tech/full_papers/dean/dean_html/ 。既有資料局部性研究。
- [R3] Le Boudec, J.-Y. & Thiran, P. (2001). Network Calculus: A Theory of Deterministic Queuing Systems for the Internet. LNCS 2050. https://leboudec.github.io/netcal/ 。服務曲線、延遲及積壓界背景；本文有限時隙模型並非完整 network calculus。
- [R4] HDSCF-00～02 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/e9c8e063409c8eb1a9bb7828767ba8c6bb559573/research/HDSCF
- [R5] AIDCC-00～12：https://github.com/EveMissLab/EveComputeField/tree/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC
- [R6] SDIEB-09：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

未完成系統性文獻審查、真實網路基準或安全審計。命題與程式只在明列子域成立。

**當計算可以跨越地理邊界，真正值得移動的未必是資料或機器，而是那一份能以最少通信、完整保留原問題語義的計算結構。**
