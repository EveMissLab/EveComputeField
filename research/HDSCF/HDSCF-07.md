# HDSCF-07｜跨集群結果合併、精度與可驗證計算：依賴內容閉包及全域證據保真

- English: Inter-Cluster Result Composition, Numerical Precision and Verifiable Computation
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限精確 DAG、跨世代依賴內容繫結、區間誤差及證據政策模型；非生產驗證器
- Canonical source: research/HDSCF/HDSCF-07.md
- 父篇：HDSCF-06，commit e8280706860487f4c5947111422dbb21c97585a2，blob bdc52664f983999bfb65ba94b0c0b66d966f7b55

## 摘要

HDSCF-06 在固定純分片中建立故障重構、已驗證成果重用與資源靜止的分離。本篇延伸至具有序依賴的有限純算術 DAG：將當期執行 descriptor、逐埠依賴內容、不可變成果與明示跨世代 ADOPT 放入封閉批次驗證。完整覆蓋、逐節點精確 oracle、輸出投影及矛盾收據均受核對；缺失僅形成向下閉合的已驗證局部成果，不得冒稱全域完成。第二條路徑以精確整數端點的區間傳播建立全域誤差保守界，保留關聯導致區間過寬與浮點不具結合律的負控制。第三條路徑承接 AIDCC-08 證據分類，不將抽查、冗餘、可重現性或內容雜湊升格為精確正確性；以 union bound 核對事先核定的統計風險帳本。實際重播固定 01、06、AIDCC-08 的共同子域。沒有真實 GPU、浮點後端驗收、認證、分布式提交或生產可驗證計算協議。

## 1. 正確性不是計算機數量的函數

Higham 的浮點求和分析研究各種方法的誤差特性 [R1]；ReproBLAS 研究在明示浮點條件下的可重現歸約 [R2][R3]。本篇不宣稱發明區間算術、平行歸約、可重現浮點、證書或統計抽查。研究責任是將分割、異質後端、世代更換、來源、依賴內容、數值政策與全域投影連接至同一動態計算構成。

| 維度 | 需證明的對象 |
| --- | --- |
| 來源及授權 | 回覆是否來自當期具權限的 attempt |
| 依賴內容 | 工作是否對應原始指定的有序輸入 |
| 局部正確性 | 在指定數值語義下，節點輸出是否符合規格 |
| 全域正確性 | 全部必要工作、依賴及合併是否完整保真 |
| 可重現性 | 指定條件下是否得到相同位元或數學結果 |
| 資源靜止 | 全部外部物理作用是否停止並可釋放 |

同一錯誤實作可以高度可重現；通過來源簽章也可能回傳錯值。結果正確不證明物理靜止，仍沿用 05/06 的安全釋放責任。所有結論相對於已核定原問題，不能由數值驗證反推自然語言意圖正確。

## 2. 當期繫結、逐埠內容及封閉批次

沿用 HDSCF-01 的有限有序純算術 DAG，每個輸入埠保留唯一前驅與順序（允許同一來源重複），輸出投影亦有序、允許重複。接受已排序拓撲序、1～8 節點、絕對值至多 100 的整數常數、二元 add/sub/mul；精確整數運算採 BigInt，結果為 canonical 十進位字串。所有原圖節點均須驗證，包括未出現在最終投影者；不做死碼刪除、圖重寫或任意程式執行。

固定外部批准上下文 c 含 field、epoch、execution、policy、verification、完整 graph（含 ID/revision/input snapshot）及每節點 worker。當期 descriptor 繫結完整 scope、node、worker、grant、attempt。每節點單次 attempt，grant 由 execution 與 worker 形成；跨重啟唯一性、簽章、完整 ExecutionEnvelope、租約、fencing、後端及運算子版本等實際權威仍由 05/06 與 AIDCC G1/G2 核定。只有外部已認證批次及已核定資料；JSON 字串相等不是密碼學認證，亦不提供持久不可變儲存。

定義節點 v 的語義鍵 $k_v$ 包含原場、政策、驗證版本、整份原圖／輸入快照及節點身份。此保守全圖繫結拒絕某些其實可重用的未變更子圖；不自動推論不同原契約間的等價。值 $x_v$ 的內容身份：

$$
h_v=H(k_v,x_v).
$$

有限模型 H 僅為固定 JSON 組合字串，非雜湊。每份 fresh receipt 繫結當期 descriptor 及有序依賴內容

$$
D_v=(h_{u_{v,0}},\ldots,h_{u_{v,d_v-1}}).
$$

常數依賴序列為空。同一來源進入兩個埠仍需保留兩個位置。先按可信封閉批次收集唯一邏輯節點：逐字相同重送去重；同節點不同收據或 fresh/adopt 競爭則拒絕本批次，不以最後到達者覆蓋，不讓正確副本掩蓋已觀察的矛盾。原批次封閉後的異常須另有權稽核及撤銷流程；本輪純函數無持久 seal、晚到事件處理或跨收集者共識。

## 3. 依賴內容閉包與精確結果合成

先核對批次格式、當期 descriptor 及矛盾，再依拓撲序核對節點。若該節點或任一前驅缺失／資格未知，不進入已驗證集合。對全部前驅已核定的節點，逐埠核對 D，並以本地精確算術直接核對輸出。任何已觀察的格式、scope、權限拒絕、矛盾或可核對數值錯誤使批次拒絕，不產生新可信成果；未能核對者保持 UNKNOWN。上游未知可能遮蔽下游錯誤，故 UNKNOWN 不代表下游已正確。

**命題 07-A（精確依賴閉包與投影保真）。** 若固定原圖為有限 DAG，語義、當期身份及有序輸入已核定，可信 verifier 對每節點完整核對原始運算，且只在全部前驅證據通過時接受該節點，則已接受集合向下閉合，其中每個值等於原圖的數學值。若全部原節點接受且按原投影輸出，則全域結果等於原契約。證明：依原圖拓撲序歸納；常數直接核對，非葉節點的每個前驅已通過且內容一致，固定確定性運算決定唯一值。完整投影逐項相同。若節點缺失或未知，其後繼不可因數值看似合理越過閉包。此命題依賴 verifier 健全、可信身份及原規格正確。

跨世代重用：舊 artifact 必須來自已驗證且外部可信不可變的 vault，ID 不重用，舊 epoch 小於當期；當期 ADOPT 明示有權存取，重新核對相同語義鍵、同節點、數值及全部依賴內容，建立新的當期 artifact，保留來源 ID。禁止直接轉送舊 receipt 冒充當期 attempt。舊成果的真實來源、資料有效性、撤權及證據政策仍須外部核定。即使 vault 錯填資料，有限模型仍重新核對數值，但不能證明資料權利及來源真實。

**命題 07-B（固定 DAG 的跨世代重用不變性）。** 在 07-A 前提及固定語義、已驗證舊 artifact、新世代合法存取、逐埠依賴內容及數值重新核對下，任意節點選擇 fresh 或 ADOPT，若全部通過，原始輸出不變。證明：兩路徑皆要求同一局部語義及相同已核定前驅值，拓撲歸納得相同輸出。此模型重新核算所有局部純運算，沒有測量證書驗證比重算便宜；一般大規模研究仍需可檢查證書、有效內容承諾、等價重寫及持久證據。若更換輸入、運算子、政策、精度或原始依賴，須重新核定，不以 shard index 直接沿用。

## 4. 異質精度、區間證據與全域誤差

此路徑與精確 receipt 模型分離。真值以固定數學語義定義，不是某一 GPU 宣稱的浮點值。輸入可為可信來源核定的區間；常數及輸入端點為有界整數。區間端點以 BigInt 精確計算，無端點捨入。可涵蓋實數區間中的真值；測試只窮舉整數子域。不等同一般 binary32/binary64 誤差分析或 IEEE 區間實作。實際浮點區間須具可證明向外捨入或精確有理數界，明列 overflow、underflow、NaN、FMA、捨入模式、轉換與語義，不從硬體型號推論可靠界。

令 $X=[a,b],Y=[c,d]$，自然區間延伸：

$$
X+Y=[a+c,b+d],
$$

$$
X-Y=[a-d,b-c],
$$

$$
XY=[\min(ac,ad,bc,bd),\max(ac,ad,bc,bd)].
$$

若輸出真值 $y$ 被可靠區間 $[L,U]$ 包含，報告值為 $\hat y$，則

$$
|y-\hat y|\leq \max(|L-\hat y|,|U-\hat y|).
$$

**命題 07-C（全域絕對誤差充分證書）。** 若葉節點區間可靠、運算依原有序 DAG、區間運算包含所有可能真值，且每個輸出的右側不超過原契約容差 $\varepsilon_j$，則全部報告值同時符合各自絕對誤差契約。證明：加減極值由端點單調性取得，乘法在矩形的極值包含於四角；逐節點包含性歸納得到輸出界。絕對距離在閉區間的最大值位於端點。多個確定性界不需獨立性。若區間未完全被容差包含，不能斷言實際超差；僅當報告容許區間與可靠真值區間不交才判拒，否則 UNKNOWN。exact 契約容差零時，只有全部輸出區間為報告值單點，此路徑才取得精確證書，限數學輸出及明列信任前提，不證明實際執行覆蓋。

例：兩個局部數值都在 [9,11]，各報告 10、誤差上界 1。乘積真值在 [81,121]；報告 100 的全域誤差上界為 21，不能沿用局部誤差 1。容差 21 取得 BOUNDED_IN_SCOPE；容差 1 保持 UNKNOWN，不能宣稱必錯。另一例 $x\in[-1,1]$，原式 $x-x=0$，自然區間給 [-2,2]，安全但過寬；精確契約 UNKNOWN 不代表原式不等於零。可用經證實的依賴相關性、符號化簡或更細的可靠證書改善，不准未核定重寫。

浮點合併順序亦是契約一部分。binary64 下 (1e16+(-1e16))+1 得 1，而 1e16+((-1e16)+1) 得 0。位元可重現、精確數學值與誤差容許分別定義；不可把整數結合律直接移植到一般浮點。不同硬體皆證明符合相同數值契約才可合併。

## 5. 證據政策與統計風險不升格

承接 AIDCC-08，增加 BOUNDED_IN_SCOPE：確定性的數值誤差包含證書，而非統計信賴區間。

| 證據 | 主張 |
| --- | --- |
| EXACT_IN_SCOPE | 明示數學／數值語義、覆蓋及 verifier 前提內的精確結果 |
| BOUNDED_IN_SCOPE | 確定性可靠包含界滿足指定誤差契約 |
| QUORUM_MATCH | 明示認證失效域、故障界及原契約下的一致結果 |
| AUDITED | 固定承諾、抽樣及 oracle 條件下的指定漏檢上界 |
| UNKNOWN / REJECTED | 缺證／已知不合格，不得提交為成功 |

不是可任意相加的信任分數或全序。classGate 僅比較已獨立建立、同 scope 的證據類別；首版保守採明示相同類別，未實作一般證據蘊涵。已證不合格回 F，缺證或類別不匹配回 U，符合才 P。精確結果可在重新核對容差與 scope 後形成 bounded 證書，但不能直接轉換標籤。EXACT 契約不接受 AUDITED 或 QUORUM_MATCH。全部輸出單元通過 oracle 的 EXACT 仍需額外證明全圖依賴、覆蓋與投影，不能把局部證據當全域。

若批准統計性交付，須事先確立各驗證機會、錯誤規模、試驗範圍及上限。令 $E_i$ 為第 i 個指定錯誤接受事件、已核定 $P(E_i)\leq p_i$，則

$$
P(\cup_i E_i)\leq \min(1,\sum_i p_i).
$$

若各風險為相對歷史的條件上界，須對所有允許歷史有效，才能以全期望取得同樣無條件上界。不同 scope 的事件須共同覆蓋聲稱的失效情境；本篇不證明此覆蓋。不得假設集群或嘗試天然獨立，也不得將漏檢率當作觀察通過後的正確概率。riskLedger 以預定 ID、已核定向上取整整數 ppm 上界與硬限制核對 union bound；缺證不准入、拒絕重複及不合格。兩個各 600 ppm 上界在 1000 ppm 總上限下不能獲准（保守界 1200 ppm），不表示實際風險一定超標。不是抽樣、承諾、後驗概率或 verifier。

## 6. 固定來源復驗與反例總帳

| 固定來源 | Git blob |
| --- | --- |
| HDSCF-01 | 8e3093607e04b418d7fd166850434ebc6ccc976d |
| HDSCF-06 | bdc52664f983999bfb65ba94b0c0b66d966f7b55 |
| AIDCC-08 | 55172b7a97f2e00b6af91a51cd4060f36e1364d1 |

核對固定 blob，再抽取受信函數。01 四節點原圖經合法雙區塊分割，與 07 逐節點驗證輸出一致 (15,5)；另在本篇 fixture 保留重複輸出 (15,5,15)。06 完整合成工作流得到第一世代 lo=1 與第二世代 hi=5；核對原語義、固定區間及 06 oracle，在有限投影中將兩個純分片值視為已核定常數來源，建立 add 合併圖。第一世代只驗證 lo，第二世代 ADOPT lo 並接受 hi 與總和，輸出 6；直接轉交舊 receipt 拒絕。不是一般 checkpoint adapter，也沒有從 artifact 自動推導任意程式語義或權限。

AIDCC-08 原始 audit 在 N=4、d=1、k=3、風險上限 250000 ppm、全部抽中單元 P 的情境回 AUDITED，漏檢上界 250000 ppm；本篇 exact gate 不准入。四單元全部核對回 EXACT_IN_SCOPE，但若 07 原圖缺少必要節點，仍保持 UNKNOWN。

| 反例 | 本模型判定 |
| --- | --- |
| 重複相同收據 | 去重 |
| 不同值／不同依賴的同節點收據 | 拒絕批次 |
| 減法順序交換、重複埠省略 | 拒絕 |
| 父未驗證，子先回覆 | UNKNOWN，不能先建立子成果 |
| 舊 execution 的直接回覆 | 拒絕 |
| 舊 artifact 的 input 或依賴不符 | 拒絕 ADOPT |
| 局部誤差 1、乘積誤差界 21 | 不足以交付全域容差 1 |
| 自然區間過寬 | UNKNOWN |
| 抽查／quorum 欲替代 exact | 不准入 |
| 統計上界總和超過政策 | UNKNOWN |

首次測試發現證據類別映射將 UNKNOWN 與准入 U 混用，已修正為 P/F/U，保留拒絕及缺證區分。另加入八節點連續平方的 257 位十進位整數回歸；舊草案的 128 位格式上限不足。修正上限至 300 位數字，足以涵蓋本有限圖：第 j 個節點的絕對值上界可取 $100^{2^{j-1}}$，因前一界至少 100，兩個前驅的和、差與乘積均不超過其平方；j=8 時最多 257 位。這不保證任意規模 BigInt 的空間或成本安全。

## 7. 可重播有限模型及驗證

以下 JavaScript 接收已嚴格解碼、普通且不可變的受信配置、封閉且外部認證的事件及 vault。settle 使用 BigInt 局部 oracle，recursive 以原圖遞迴求值對照。圖保留固定拓撲序，不做任意等價；合法批次收據順序不影響結果。區間以精確端點運算，窮舉小整數極值及相關 DAG 具體取值，不是一般浮點測試。政策只消費已核定證據，riskLedger 只核算事先上界。不接受任意外部資料作安全權威。

```javascript
const OPS=["add","sub","mul"],CLASSES=["EXACT_IN_SCOPE","BOUNDED_IN_SCOPE","QUORUM_MATCH","AUDITED"];
function eq(a,b,msg=""){if(a!==b)throw Error("ASSERT "+msg+" "+String(a)+" != "+String(b))}

function own(x,k){return Object.prototype.hasOwnProperty.call(x,k)}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>own(x,k))}

function dense(a,min,max){return Array.isArray(a)&&a.length>=min&&a.length<=max&&Array.from({length:a.length},(_,i)=>own(a,i)).every(Boolean)}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,63}$/.test(x)&&!["constructor","prototype"].includes(x)}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function small(x){return Number.isSafeInteger(x)&&Math.abs(x)<=100}

function dec(x){return typeof x==="string"&&x.length<=301&&/^(0|-?[1-9][0-9]{0,299})$/.test(x)}

function uniq(a){return new Set(a).size===a.length}

function clone(x){return JSON.parse(JSON.stringify(x))}

function same(a,b){return JSON.stringify(a)===JSON.stringify(b)}

function graphOK(g,interval=false){
 if(!rec(g,["id","revision","input","nodes","outputs"])||!id(g.id)||!nat(g.revision,1000000)||g.revision===0||!id(g.input)||!dense(g.nodes,1,8)||!dense(g.outputs,1,8))return false;
 const seen=new Set();
 for(const n of g.nodes){
  if(!n||!id(n.id)||seen.has(n.id))return false;
  if(n.op==="const"){if(!rec(n,["id","op","value"])||!small(n.value))return false}
  else if(n.op==="input"&&interval){if(!rec(n,["id","op","lo","hi"])||!small(n.lo)||!small(n.hi)||n.lo>n.hi)return false}
  else if(!OPS.includes(n.op)||!rec(n,["id","op","args"])||!dense(n.args,2,2)||!n.args.every(x=>seen.has(x)))return false;
  seen.add(n.id);
 }
 return g.outputs.every(x=>seen.has(x));
}

function contextOK(c){
 return rec(c,["field","epoch","execution","policy","verification","graph","workers"])&&id(c.field)&&nat(c.epoch,1000000)&&c.epoch>0&&[c.execution,c.policy,c.verification].every(id)&&graphOK(c.graph)&&rec(c.workers,c.graph.nodes.map(n=>n.id))&&Object.values(c.workers).every(id);
}

function scope(c){return JSON.stringify(c)}

function descriptor(c,node){return {scope:scope(c),node,worker:c.workers[node],grant:c.execution+":"+c.workers[node],attempt:c.execution+":"+node+":1"}}

function semantic(c,node){return JSON.stringify([c.field,c.policy,c.verification,c.graph,node])}

function content(key,value){return JSON.stringify([key,value])}

function calc(op,a,b){if(op==="add")return a+b;if(op==="sub")return a-b;if(op==="mul")return a*b;throw Error("OP")}

function artifactOK(a){
 return rec(a,["id","epoch","node","semantic","value","deps","content","source"])&&typeof a.id==="string"&&a.id.length<=150&&nat(a.epoch,1000000)&&a.epoch>0&&id(a.node)&&typeof a.semantic==="string"&&a.semantic.length<=30000&&dec(a.value)&&dense(a.deps,0,2)&&a.deps.every(x=>typeof x==="string"&&x.length<=60000)&&a.content===content(a.semantic,a.value)&&typeof a.source==="string"&&a.source.length<=150;
}

function settle(c,batch,vault=[]){
 const rejected=reason=>({status:"REJECTED",reason,artifacts:[],outputs:null});
 if(!contextOK(c)||!dense(batch,0,32)||!dense(vault,0,32)||!vault.every(artifactOK)||!uniq(vault.map(a=>a.id)))return rejected("INVALID");
 const rows=new Map(),nodes=new Map(c.graph.nodes.map(n=>[n.id,n]));
 for(const r of batch){
  if(!r||!["FRESH","ADOPT"].includes(r.kind)||!r.descriptor||!nodes.has(r.descriptor.node))return rejected("INVALID_ROW");
  const n=r.descriptor.node;
  if(!same(r.descriptor,descriptor(c,n)))return rejected("SCOPE_MISMATCH");
  if(r.kind==="FRESH"){
   if(!rec(r,["kind","descriptor","access","deps","value"])||!["P","F","U"].includes(r.access)||!dec(r.value)||!dense(r.deps,0,2)||!r.deps.every(x=>typeof x==="string"&&x.length<=60000))return rejected("INVALID_ROW");
  }else if(!rec(r,["kind","descriptor","access","artifact"])||!["P","F","U"].includes(r.access)||typeof r.artifact!=="string"||r.artifact.length>150)return rejected("INVALID_ROW");
  if(rows.has(n)&&!same(rows.get(n),r))return rejected("CONFLICTING_ROWS");
  rows.set(n,r);
 }
 const verified=new Map(),missing=[];
 for(const n of c.graph.nodes){
  const r=rows.get(n.id),args=n.op==="const"?[]:n.args;
  if(r?.access==="F")return rejected("ACCESS_DENIED");
  if(!r||r.access==="U"||args.some(a=>!verified.has(a))){missing.push(n.id);continue}
  const deps=args.map(a=>verified.get(a).content),vals=args.map(a=>BigInt(verified.get(a).value));
  const value=String(n.op==="const"?BigInt(n.value):calc(n.op,...vals)),key=semantic(c,n.id);
  let source;
  if(r.kind==="FRESH"){
   if(!same(r.deps,deps))return rejected("DEPENDENCY_CONTENT_MISMATCH");
   if(r.value!==value)return rejected("ORACLE_MISMATCH");
   source=r.descriptor.attempt;
  }else{
   const a=vault.find(x=>x.id===r.artifact);
   if(!a)return rejected("ARTIFACT_NOT_IN_APPROVED_VAULT");
   if(a.epoch>=c.epoch||a.node!==n.id||a.semantic!==key||!same(a.deps,deps)||a.value!==value)return rejected("ADOPTION_MISMATCH");
   source=a.id;
  }
  verified.set(n.id,{id:c.execution+":"+n.id,epoch:c.epoch,node:n.id,semantic:key,value,deps,content:content(key,value),source});
 }
 return {status:missing.length?"UNKNOWN":"EXACT_IN_SCOPE",missing,artifacts:[...verified.values()],outputs:missing.length?null:c.graph.outputs.map(n=>verified.get(n).value)};
}

function recursive(g,node,inputs={}){
 const n=g.nodes.find(n=>n.id===node);
 if(n.op==="const")return BigInt(n.value);
 if(n.op==="input")return BigInt(inputs[node]);
 const a=recursive(g,n.args[0],inputs),b=recursive(g,n.args[1],inputs);
 if(n.op==="add")return a+b;if(n.op==="sub")return a-b;return a*b;
}

function receipts(c){return c.graph.nodes.map(n=>({kind:"FRESH",descriptor:descriptor(c,n.id),access:"P",deps:n.op==="const"?[]:n.args.map(a=>content(semantic(c,a),String(recursive(c.graph,a)))),value:String(recursive(c.graph,n.id))}))}

function context(g,epoch=1){return {field:"field",epoch,execution:"exec-"+epoch,policy:"policy-v1",verification:"exact-v1",graph:g,workers:Object.fromEntries(g.nodes.map((n,i)=>[n.id,(i+epoch)%2?"a":"b"]))}}

function fixture(){return {id:"demo",revision:1,input:"snapshot-v1",nodes:[{id:"a",op:"const",value:8},{id:"b",op:"const",value:3},{id:"c",op:"sub",args:["a","b"]},{id:"d",op:"mul",args:["c","b"]}],outputs:["d","c","d"]}}

function min(a){return a.reduce((x,y)=>x<y?x:y)}

function max(a){return a.reduce((x,y)=>x>y?x:y)}

function bounds(op,a,b){
 if(op==="add")return [a[0]+b[0],a[1]+b[1]];
 if(op==="sub")return [a[0]-b[1],a[1]-b[0]];
 if(op==="mul"){const z=[a[0]*b[0],a[0]*b[1],a[1]*b[0],a[1]*b[1]];return [min(z),max(z)]}
 throw Error("OP");
}

function enclose(g){
 if(!graphOK(g,true))return null;
 const v=new Map();
 for(const n of g.nodes)v.set(n.id,n.op==="const"?[BigInt(n.value),BigInt(n.value)]:n.op==="input"?[BigInt(n.lo),BigInt(n.hi)]:bounds(n.op,v.get(n.args[0]),v.get(n.args[1])));
 return g.outputs.map(n=>v.get(n));
}

function abs(x){return x<0n?-x:x}

function intervalVerify(g,kind,reports,tolerances){
 const b=enclose(g);
 if(!b||!["EXACT","BOUNDED"].includes(kind)||!dense(reports,b.length,b.length)||!reports.every(dec)||!dense(tolerances,b.length,b.length)||!tolerances.every(x=>dec(x)&&BigInt(x)>=0n)||kind==="EXACT"&&tolerances.some(x=>x!=="0"))return {status:"REJECTED",reason:"INVALID"};
 const checks=b.map(([lo,hi],i)=>{const v=BigInt(reports[i]),e=BigInt(tolerances[i]),err=max([abs(v-lo),abs(v-hi)]);return {lo:String(lo),hi:String(hi),errorUpper:String(err),ok:err<=e,disjoint:v+e<lo||v-e>hi}});
 return {status:checks.some(c=>c.disjoint)?"REJECTED":checks.every(c=>c.ok)?(kind==="EXACT"?"EXACT_IN_SCOPE":"BOUNDED_IN_SCOPE"):"UNKNOWN",checks};
}

function classGate(required,established){
 if(!CLASSES.includes(required))return "U";
 if(established==="REJECTED")return "F";
 return required===established?"P":"U";
}

function riskLedger(policy,claims){
 if(!rec(policy,["ids","limitPpm"])||!dense(policy.ids,1,16)||!policy.ids.every(id)||!uniq(policy.ids)||!nat(policy.limitPpm,1000000)||!dense(claims,0,16)||!claims.every(c=>rec(c,["id","upperPpm","established"])&&policy.ids.includes(c.id)&&nat(c.upperPpm,1000000)&&["P","F","U"].includes(c.established))||!uniq(claims.map(c=>c.id)))return {status:"REJECTED"};
 if(claims.some(c=>c.established==="F"))return {status:"REJECTED"};
 if(claims.length!==policy.ids.length||claims.some(c=>c.established==="U"))return {status:"UNKNOWN"};
 const upper=Math.min(1000000,claims.reduce((s,c)=>s+c.upperPpm,0));
 return {status:upper<=policy.limitPpm?"AUDITED_RISK_ACCOUNTED":"UNKNOWN",upperPpm:upper};
}

function permutations(a){return a.length===0?[[]]:a.flatMap((x,i)=>permutations(a.filter((_,j)=>i!==j)).map(p=>[x,...p]))}

function tests(){
 const counts={dag:0,receiptOrder:0,coverage:0,negative:0,reuse:0,interval:0,concrete:0,policy:0,risk:0,invalid:0};
 let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
 for(let i=0;i<512;i++){
  const n=1+rand(8),nodes=[];
  for(let j=0;j<n;j++){const id="n"+j;if(j===0||rand(3)===0)nodes.push({id,op:"const",value:rand(201)-100});else nodes.push({id,op:OPS[rand(3)],args:["n"+rand(j),"n"+rand(j)]})}
  const g={id:"rnd",revision:1,input:"snap",nodes,outputs:["n"+(n-1),"n"+rand(n),"n"+(n-1)]},c=context(g),r=receipts(c),v=settle(c,r);
  eq(v.status,"EXACT_IN_SCOPE");eq(same(v.outputs,g.outputs.map(n=>String(recursive(g,n)))),true);counts.dag++;
  eq(same(v,settle(c,r.slice().reverse())),true);counts.receiptOrder++;
 }
 const extreme={id:"extreme",revision:1,input:"snap",nodes:[{id:"n0",op:"const",value:100}],outputs:["n7"]};
 for(let i=1;i<8;i++)extreme.nodes.push({id:"n"+i,op:"mul",args:["n"+(i-1),"n"+(i-1)]});
 const ex=context(extreme),big=settle(ex,receipts(ex));eq(big.status,"EXACT_IN_SCOPE");eq(big.outputs[0],"1"+"0".repeat(256));counts.dag++;
 const g=fixture(),c=context(g),r=receipts(c),v=settle(c,r);eq(v.outputs.join(","),"15,5,15");
 for(const a of permutations(r)){eq(same(settle(c,a),v),true);counts.receiptOrder++}
 for(let mask=0;mask<16;mask++){
  const present=new Set(g.nodes.filter((_,i)=>mask&(1<<i)).map(n=>n.id));
  function ok(n){const x=g.nodes.find(x=>x.id===n);return present.has(n)&&(x.op==="const"||x.args.every(ok))}
  const p=settle(c,r.filter((_,i)=>mask&(1<<i)));eq(p.status,mask===15?"EXACT_IN_SCOPE":"UNKNOWN");
  eq(p.artifacts.map(a=>a.node).join(","),g.nodes.filter(n=>ok(n.id)).map(n=>n.id).join(","));counts.coverage++;
 }
 eq(same(settle(c,[...r,r[2]]),v),true);counts.receiptOrder++;
 for(const k of Object.keys(r[2].descriptor)){const bad=clone(r);bad[2].descriptor[k]+="-wrong";eq(settle(c,bad).status,"REJECTED");counts.negative++}
 for(const bad of [r.map((x,i)=>i===2?{...x,deps:x.deps.slice().reverse()}:x),r.map((x,i)=>i===2?{...x,value:"-5"}:x),[...r,{...r[2],value:"-5"}],r.map((x,i)=>i===3?{...x,deps:x.deps.slice(1)}:x),r.map((x,i)=>i===0?{...x,access:"F"}:x)]){
  const q=settle(c,bad),z=settle(c,bad.slice().reverse());eq(q.status,"REJECTED");eq(z.status,"REJECTED");eq(q.artifacts.length,0);counts.negative++;
 }
 const repeated={...g,nodes:g.nodes.map(n=>n.id==="c"?{...n,args:["a","a"]}:n)};
 const rc=context(repeated),rr=receipts(rc);eq(rr[2].deps.length,2);eq(settle(rc,rr).outputs.join(","),"0,0,0");eq(settle(rc,rr.map((x,i)=>i===2?{...x,deps:[x.deps[0]]}:x)).status,"REJECTED");counts.negative++;
 const c2=context(g,2),fresh=receipts(c2),vault=v.artifacts;
 const adopt=(n,a,access="P")=>({kind:"ADOPT",descriptor:descriptor(c2,n),artifact:a,access});
 for(let mask=0;mask<16;mask++){
  const rows=fresh.map((x,i)=>mask&(1<<i)?adopt(x.descriptor.node,vault[i].id):x);
  const z=settle(c2,rows,vault);eq(z.status,"EXACT_IN_SCOPE");eq(same(z.outputs,v.outputs),true);counts.reuse++;
 }
 eq(settle(c2,r,vault).status,"REJECTED");counts.reuse++;
 eq(settle(c2,[adopt("a",vault[0].id,"U"),...fresh.slice(1)],vault).status,"UNKNOWN");counts.reuse++;
 eq(settle(c2,[adopt("a",vault[1].id),...fresh.slice(1)],vault).status,"REJECTED");counts.reuse++;
 const changed=context({...g,input:"snapshot-v2"},2),changedRows=receipts(changed);
 eq(settle(changed,[{...adopt("a",vault[0].id),descriptor:descriptor(changed,"a")},...changedRows.slice(1)],vault).status,"REJECTED");counts.reuse++;
 const wrongVault=clone(vault);wrongVault[2].deps.reverse();eq(settle(c2,[...fresh.slice(0,2),adopt("c",vault[2].id),fresh[3]],wrongVault).status,"REJECTED");counts.reuse++;
 eq(settle(c2,[adopt("a",vault[0].id),...fresh],vault).status,"REJECTED");counts.reuse++;
 const ints=[];for(let lo=-3;lo<=3;lo++)for(let hi=lo;hi<=3;hi++)ints.push([lo,hi]);
 for(const op of OPS)for(const a of ints)for(const b of ints){
  const z=bounds(op,a.map(BigInt),b.map(BigInt)),all=[];
  for(let x=a[0];x<=a[1];x++)for(let y=b[0];y<=b[1];y++)all.push(BigInt(op==="add"?x+y:op==="sub"?x-y:x*y));
  eq(z[0],min(all));eq(z[1],max(all));counts.interval++;
 }
 for(let i=0;i<256;i++){
  const nodes=[{id:"x",op:"input",lo:-2,hi:2},{id:"y",op:"input",lo:-1,hi:2}];
  for(let j=2;j<6;j++)nodes.push({id:"n"+j,op:OPS[rand(3)],args:[nodes[rand(j)].id,nodes[rand(j)].id]});
  const g={id:"range",revision:1,input:"box",nodes,outputs:["n5","n4"]},b=enclose(g);
  for(let x=-2;x<=2;x++)for(let y=-1;y<=2;y++){for(let j=0;j<b.length;j++){const z=recursive(g,g.outputs[j],{x,y});eq(z>=b[j][0]&&z<=b[j][1],true)}counts.concrete++}
  const centers=b.map(([l,h])=>String((l+h)/2n)),eps=b.map(([l,h],j)=>String(max([abs(BigInt(centers[j])-l),abs(BigInt(centers[j])-h)])));
  eq(intervalVerify(g,"BOUNDED",centers,eps).status,"BOUNDED_IN_SCOPE");counts.interval++;
 }
 const corr={id:"correlated",revision:1,input:"box",nodes:[{id:"x",op:"input",lo:-1,hi:1},{id:"z",op:"sub",args:["x","x"]}],outputs:["z"]};
 eq(intervalVerify(corr,"EXACT",["0"],["0"]).status,"UNKNOWN");eq(intervalVerify(corr,"BOUNDED",["0"],["2"]).status,"BOUNDED_IN_SCOPE");counts.interval++;
 const mult={id:"product",revision:1,input:"box",nodes:[{id:"x",op:"input",lo:9,hi:11},{id:"y",op:"input",lo:9,hi:11},{id:"z",op:"mul",args:["x","y"]}],outputs:["z"]};
 const m=intervalVerify(mult,"BOUNDED",["100"],["1"]);eq(m.status,"UNKNOWN");eq(m.checks[0].errorUpper,"21");eq(intervalVerify(mult,"BOUNDED",["100"],["21"]).status,"BOUNDED_IN_SCOPE");eq(intervalVerify(mult,"BOUNDED",["150"],["1"]).status,"REJECTED");counts.interval++;
 eq((1e16+(-1e16))+1,1);eq(1e16+((-1e16)+1),0);counts.negative++;
 for(const required of CLASSES)for(const established of [...CLASSES,"UNKNOWN","REJECTED"]){eq(classGate(required,established),established==="REJECTED"?"F":required===established?"P":"U");counts.policy++}
 for(const a of [0,100,600,1000000])for(const b of [0,100,600,1000000])for(const limitPpm of [0,1000,1000000]){
  const p={ids:["a","b"],limitPpm},cs=[{id:"a",upperPpm:a,established:"P"},{id:"b",upperPpm:b,established:"P"}],z=riskLedger(p,cs),u=Math.min(1000000,a+b);
  eq(z.upperPpm,u);eq(z.status,u<=limitPpm?"AUDITED_RISK_ACCOUNTED":"UNKNOWN");counts.risk++;
 }
 const p={ids:["a","b"],limitPpm:1000},a={id:"a",upperPpm:600,established:"P"},b={id:"b",upperPpm:600,established:"P"};
 eq(riskLedger(p,[a,b]).status,"UNKNOWN");eq(riskLedger(p,[a]).status,"UNKNOWN");eq(riskLedger(p,[a,a]).status,"REJECTED");eq(riskLedger(p,[a,{...b,established:"U"}]).status,"UNKNOWN");eq(riskLedger(p,[a,{...b,established:"F"}]).status,"REJECTED");counts.risk+=5;
 for(const x of [null,{...c,epoch:0},{...c,graph:{...g,outputs:["unknown"]}},{...c,graph:{...g,nodes:g.nodes.slice().reverse()}},{...c,workers:{a:"a"}},{...c,graph:{...g,nodes:g.nodes.map(n=>n.id==="c"?{...n,args:["d","b"]}:n)}}]){eq(settle(x,r).status,"REJECTED");counts.invalid++}
 eq(settle(c,Array(4)).status,"REJECTED");eq(settle(c,r.map((x,i)=>i===0?{...x,value:"01"}:x)).status,"REJECTED");eq(intervalVerify(g,"EXACT",["15","5","15"],["1","0","0"]).status,"REJECTED");eq(intervalVerify(g,"EXACT",[],[]).status,"REJECTED");counts.invalid+=4;
 return counts;
}

function parent(source,names){return Function(source.match(/```javascript\n([\s\S]*?)\n```/)[1].replace(/console\.log\(tests\(\)\);\s*$/,"return {"+names.join(",")+"};"))()}

function bridge(sources){
 const A=parent(sources[0],["fixture","assignment","certificate","inspect","execute"]),B=parent(sources[1],["machine","workflow","spec","sem","oracle"]),C=parent(sources[2],["audit"]);
 const g=A.fixture(),p=A.certificate(g,A.assignment(g,[0,0,1,1])),v=A.execute(g,p);eq(v.status,"EXACT_IN_MODEL");
 const graph={...g,input:"snapshot-v1"},ctx=context(graph),s=settle(ctx,receipts(ctx));eq(s.status,"EXACT_IN_SCOPE");eq(same(s.outputs,v.outputs),true);
 const m=B.machine();for(const op of B.workflow())op(m);eq(m.cache.c.sealed.result,6);
 const artifacts=m.cache.c.artifacts,lo=artifacts.find(a=>a.id===B.spec(1,"lo").attempt),hi=artifacts.find(a=>a.id===B.spec(2,"hi").attempt);
 eq(lo.semantic,B.sem(B.spec(1,"lo")));eq(hi.semantic,B.sem(B.spec(2,"hi")));eq(lo.value,B.oracle(B.spec(1,"lo")));eq(hi.value,B.oracle(B.spec(2,"hi")));
 const sg={id:"sum-0-4",revision:1,input:"range-v1",nodes:[{id:"lo",op:"const",value:1},{id:"hi",op:"const",value:5},{id:"total",op:"add",args:["lo","hi"]}],outputs:["total"]};
 const e1=context(sg,1),r1=receipts(e1);r1[0].value=String(lo.value);const old=settle(e1,[r1[0]]);eq(old.status,"UNKNOWN");eq(old.artifacts.length,1);
 const e2=context(sg,2),r2=receipts(e2);r2[1].value=String(hi.value);r2[0]={kind:"ADOPT",descriptor:descriptor(e2,"lo"),artifact:old.artifacts[0].id,access:"P"};
 const now=settle(e2,r2,old.artifacts);eq(now.status,"EXACT_IN_SCOPE");eq(now.outputs[0],String(m.cache.c.sealed.result));
 eq(settle(e2,[r1[0],...r2.slice(1)],old.artifacts).status,"REJECTED");
 const audit=C.audit(4,1,3,250000,[0,1,2],[0,1,2].map(index=>({index,status:"P"})),true,true);
 eq(audit.status,"AUDITED");eq(classGate("EXACT_IN_SCOPE",audit.status),"U");eq(classGate("AUDITED",audit.status),"P");
 const all=C.audit(4,1,4,0,[0,1,2,3],[0,1,2,3].map(index=>({index,status:"P"})),true,true);eq(all.status,"EXACT_IN_SCOPE");
 eq(settle(ctx,receipts(ctx).slice(0,3)).status,"UNKNOWN");
 return {groups:5,exactGraph:s.outputs,crossEpoch:now.outputs[0],reused:1,auditClass:audit.status,missPpmUpper:audit.missPpmUpper,fullUnitAudit:all.status};
}

console.log(tests());
```

| 檢查項目 | 通過分組案例 |
| --- | ---: |
| 精確 DAG 與遞迴 oracle（含位長回歸） | 513 |
| 收據順序及相同重送 | 537 |
| 依賴覆蓋與局部閉包 | 16 |
| 內容、版本、矛盾及浮點負控制 | 12 |
| 跨世代重用及拒絕 | 22 |
| 區間極值與全域容差 | 2610 |
| 相關 DAG 的具體取值包含核對 | 5120 |
| 證據類別不升格 | 24 |
| 統計風險帳本 | 53 |
| 非法資料拒絕 | 10 |
| 本篇合計 | 8917 |
| 固定 01、06、AIDCC-08 跨篇核對 | 5 |

分組可能重疊，非獨立實體樣本、故障率、效能或一般證書健全性驗證。bridge(sources) 僅可接受已核對固定 blob 的三份受信原稿；動態抽取 JavaScript 不得用於任意第三方文本。本輪已在隔離 JavaScript 執行 tests 與 bridge，並從正式原稿抽取重播。未運行 Node CLI、浮點 HPC 或真實跨域服務。

## 8. 工程邊界及下一輪

本輪自主選定有限有序純整數 DAG、封閉批次、全圖保守語義鍵、單次 attempt、可信 vault、整數端點區間、絕對誤差及嚴格類別比較。局部算術重驗可能與原工作同樣昂貴；不宣稱實際效能收益。未建立一般圖重寫、浮點向外捨入、異質硬體數值契約、證書／承諾密碼學、原子結果封存、多收集者共識或物理終止。AIDCC G1/G2、06 全部權威安全閉合及實機門檻仍阻斷部署。原 Runtime、前篇及其他倉庫不變。

HDSCF-08｜智能規劃、最低充分介入與方案沉澱：研究何時需要模型規劃、何時可用已核定固定功能、何時再介入，以及配置、verifier 與證據政策如何晉升。承接 AIDCC W2/W1/W0 及能力沉澱，不把模型自述視為新能力驗證，不降低證據要求取得速度，不把有限路由實驗升格為真正模型自我提升。

## 9. 來源與追溯

- [R1] Higham, N. J. (1993). The Accuracy of Floating Point Summation. SIAM Journal on Scientific Computing, 14(4), 783–799. https://doi.org/10.1137/0914050
- [R2] Ahrens, P., Nguyen, H. D., & Demmel, J. (2016). Efficient Reproducible Floating Point Summation and BLAS. UCB/EECS-2016-121. https://www2.eecs.berkeley.edu/Pubs/TechRpts/2016/EECS-2016-121.html
- [R3] ReproBLAS, University of California, Berkeley. https://bebop.cs.berkeley.edu/reproblas/ 。可重現歸約背景；本文未使用或 benchmark ReproBLAS。
- [R4] HDSCF-00～06 固定父提交：https://github.com/EveMissLab/EveComputeField/tree/e8280706860487f4c5947111422dbb21c97585a2/research/HDSCF
- [R5] AIDCC-08：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-08.md
- [R6] AIDCC-12：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-12.md

未完成系統性文獻審查、同行評審、實機效能及安全審計。

**真正可以被不同計算機共同構成的，不只是答案，而是每一個局部答案為何仍然屬於同一個問題的完整證據。**
