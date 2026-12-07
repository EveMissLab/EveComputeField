# HDSCF-01｜問題依賴圖、語義保真與可分解性：從原始計算契約到跨集群分割證書

- English: Problem Dependency Graphs, Semantic Fidelity and Decomposability — From Compute Contracts to Inter-Cluster Partition Certificates
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：有限純算術 DAG、分割證書、條件式保真命題與負控制；非生產編譯器或實體聯邦
- Canonical source: research/HDSCF/HDSCF-01.md
- 父篇：HDSCF-00，commit f98d4ac75681dd7852f25eb127f48b93b5ffb90d，blob e9e5abf6f5acb6260185a964bedf9b5beaf19fcf

## 摘要

本篇建立 HDSCF 的問題層：在選擇硬體及計算集群以前，必須先確定可分解的對象、原始數值與結果契約、依賴邊、跨區資料接口與合併證據。提出節點級 DAG 與原子區塊商圖的非等價性、逐運算元埠的精確分割證書、受限純算術拓撲保真，以及有序仿射變換摘要的可分解性。有限 JavaScript/BigInt 模型與遞迴整數 oracle、獨立可達閉包及直接序列遞推核對。保留商圖循環、輸入順序、重複來源埠、分片覆蓋缺失、版本改變及浮點重結合等負控制。未知重寫不准入；對原子區塊方案不適用的問題不宣告永久不可分解。未處理任意程式、自動自然語言轉譯、實際資源授權或跨主機執行。

## 1. 問題先於資源：三種不同的可分解性

HDSCF-00 的兩區域模型預先假定存在獨立同質分片。本篇不再將這一假定視為由 AI 自動取得的能力。AIDCC-02 的可信型別化意圖與獨立證據是上游邊界；模型僅可提出候選分解，不能自己簽發語義、資源或執行權威。

「可分解」至少具有三個不同含義：

| 層次 | 核心問題 | 本篇責任 |
| --- | --- | --- |
| 語義可分解 | 分解後的結果、精度及必要副作用是否等價 | 固定純算術 DAG；有序仿射摘要 |
| 執行可分解 | 子計算是否具有可滿足的依賴、接口及提交順序 | 原子區塊商圖；逐埠證書 |
| 經濟可分解 | 分割是否使時間、成本或可行性改善 | 不作判定，交 HDSCF-02～04 |

MapReduce 已提供資料分區與 map/reduce 的執行模型 [R1]；Blelloch 的平行前綴和研究展示了具結合律的運算及部分看似循序的遞推如何平行化 [R2]。本篇不宣稱新發明分散式分割、DAG、前綴掃描或仿射變換合成。研究重點是將其置於問題導向的多層聯邦構成，要求每次變更均有與原契約繫結的可重播證書。未完成全面文獻審查。

可分解性不是問題類型的永久二值屬性，應相對於契約、允許的演算法、可接受誤差、分割協議及證據模型定義。同一問題在某種分塊協議下需要循序交互，可能在另一協議或經證明的等價摘要下變得適合平行。即使存在可分解方案，也可能因通信或完整成本而不值得跨區。不得以拒絕某有限方案推論不存在任何其他演算法。

## 2. 固定原契約與逐埠依賴圖

令 $G=(V,E)$ 為原始有限 DAG。每個節點 v 具有唯一 ID、固定運算子 $f_v$、固定有序輸入埠及數值型別。對每個輸入埠 p 指定唯一來源 $u_{v,p}$，運算子輸出為

$$
x_v=f_v(x_{u_{v,0}},\ldots,x_{u_{v,d_v-1}}).
$$

常數節點沒有輸入埠。輸出投影為有序序列 $O=(o_0,\ldots,o_{m-1})$，其中允許明示重複輸出；不得將有序序列無聲轉為集合。邊不是只由來源與目的頂點構成的集合：同一來源可進入同一節點的多個不同埠，必須保留其位置與多重性。

本輪有限子域：

- 1～8 個節點，每個常數為絕對值至多 100 的整數；add、sub、mul 均為二元純運算。
- BigInt 精確整數語義；無任意程式、浮點、隨機性、資料庫、I/O、非決定性、外部狀態或副作用。
- 所有節點均須在原圖中有明確運算，即使不是最終輸出所依賴的節點；本輪不作死碼刪除。
- 輸出投影保留完整順序；原始 DAG 不得循環、缺少來源、重複 ID 或使用未核定運算子。

正規化依 ID 排序節點、固定欄位順序、保留運算元埠與輸出投影，包含契約 ID 及 revision。subject 是已核定普通資料的 JSON.stringify 正規字串，只作有限語義繫結；不是密碼學雜湊、簽章或真正不可變執行封套。驗證原始圖來源、授權、快照及跨語言規格仍需 AIDCC-02/12。

一般程式的副作用與依賴不能靠 AI 自述為純函數；須以編譯器、明示效果契約、獨立證據或限制執行環境建立。未知依賴不得當作無依賴。本篇不研究一般程式等價的自動裁決。

## 3. 分割證書與商圖的結構阻斷

候選分割是全覆蓋映射 $\pi:V\to B$，B 為非空區塊的集合。每個原節點恰好有一個邏輯歸屬。此為邏輯分割，不等同已獲得實體設備。實際重試及冗餘工作可存在，但只允許經驗證的唯一結果進入每個邏輯節點；物理重試與費用另列 HDSCF-06/07。

逐埠切割接口為

$$
C_\pi=\{(u_{v,p},v,p,\pi(u_{v,p}),\pi(v)):\pi(u_{v,p})\ne\pi(v)\}.
$$

固定圖及全覆蓋分配後，C 由可信檢查器重建，候選必須在本文正規序列內完全相符。每個五元組保留來源、目的、運算元埠及兩側區塊。相同來源與目的但埠不同仍為不同接口；傳輸實際可共享同一不可變資料，但不因此刪除邏輯埠。正式介面還須有輸入／輸出內容雜湊、版本、精度、完整 grant、認證及可用時窗，本篇不包含它們的實際權威。

令商圖 $Q_\pi=(B,F)$，對任一切割接口加入來源區塊指向目的區塊的邊。多重邊可在可達判定中合併，但證書不可省略。若採「每個區塊在所有外部入邊就緒後一次執行，所有出邊直到整個區塊完成才對外可見」的原子區塊協議，則區塊間必須存在拓撲序。

**命題 01-A（原子區塊排程的結構判準）。** 在原始 DAG 有限、各區塊內節點皆具確定性語義、外部初始輸入已就緒，且無其他資源、時限或權限約束的抽象協議下，原子區塊依賴可排序當且僅當商圖 Q 無環。證明：若存在可行完成順序，每條跨區邊的來源完成必須先於目的開始，因此順序必為 Q 的拓撲序，循環不可能滿足。反之若 Q 無環，依其拓撲序逐區塊執行；每個區塊的內部誘導子圖仍為原 DAG 的子圖，故可拓撲執行，且全部外部輸入已由前序區塊完成。這只證明依賴可排序，不保證設備、內存、期限或權威可行。循環可藉更細區塊、交錯執行、多階段通信或經證明重寫解除，不等於原問題不可平行。

負控制：原圖 a=8、b=3、c=a-b、d=c*b，輸出依序 (d,c)。令 a,b,d 屬 A，c 屬 B，則 a→c 與 c→d 形成 A→B→A 的商圖循環。原圖仍無環；若允許 A 先輸出 a 並等待 B，最後回到 A 執行 d，則節點級可行，但不符合一次完整原子區塊協議。本文回傳 INTERLEAVING_REQUIRED，不靜默變更協議。改為 A={a,b}、B={c,d} 後，商圖只有 A→B，跨區接口為 a→c 的埠 0、b→c 的埠 1 及 b→d 的埠 1，三條皆須保留。結果為 (15,5)。

## 4. 原始 DAG 的語義保真

分割不是演算法重寫：在首個保真橋中，僅改變純節點所在區塊，不改節點、運算子、常數、埠來源或輸出序列。不同區塊的中間值依原始邊傳遞。若實作將重複來源直接去重為單一埠、按 ID 重排減法運算元，或將輸出投影由 (d,c) 改為 (c,d)，即使仍為合法 DAG 也違反契約。

**命題 01-B（固定純 DAG 的分割保真）。** 若原 DAG 的數值語義確定、各區塊節點唯一覆蓋、逐埠接口與原圖完全相符、完整輸出投影不變，且執行遵守原依賴並精確傳遞值，則任何符合依賴的節點執行順序產生的輸出與原圖語義相同。證明：對原 DAG 的拓撲序歸納。常數節點直接相同；若每個前驅已與原圖相同，則運算子收到的每個有序埠值都相同，由確定性得到本節點輸出相同。於所有節點成立後，原有序投影逐項相同。若採原子區塊協議且 Q 無環，命題 01-A 提供其中一種符合依賴的順序。證畢。

此命題不能由證書形狀推出後端真的執行了指定運算子，也不能抵抗惡意值、傳輸錯誤、污染證據或未授權執行。實機驗證須另有數值及證據收據。有限 execute 直接以同一 BigInt 值表執行所有區塊，未建立網路或序列化跨節點值。oracle 以原始圖遞迴求值而非分區執行作對照，仍共享指定的數學運算子，不是獨立物理設備的正確性證明。

輸出契約若為 binary64 的逐位相同結果，整數或實數上的結合律不能直接許可重結合。例如 binary64 下 (1e16+(-1e16))+1 = 1，而 1e16+((-1e16)+1) = 0。對一般浮點應明示精度與誤差契約、舍入模式、運算次序、可重現性與區間證據；禁止用較弱精度製造加速。AIDCC-02 的有界 sum/mul 降低只在其已證明的輸入與中間結果範圍內適用，本篇 BigInt DAG 不自動獲得 float64 後端資格。

## 5. 不是所有循序依賴都必須逐步跨集群

節點分割保留原圖；更進階的演算法重寫需要額外證明。考慮一類明確可合成的整數遞推：

$$
x_{i+1}=a_i x_i+b_i,\qquad f_i(x)=a_ix+b_i.
$$

每個連續區間的全部轉換可用一組整數 $(A,B)$ 表示 $F(x)=Ax+B$。對兩個相鄰區塊，先執行 $F_1(x)=A_1x+B_1$ 再執行 $F_2$，其摘要合成為

$$
(A_2,B_2)\circ(A_1,B_1)=(A_2A_1,A_2B_1+B_2).
$$

**命題 01-C（有序仿射摘要的保真分解）。** 在精確整數、固定原始映射序列與固定初始值的條件下，若將序列完整切成不重疊、無缺口且順序保持的非空連續區塊，各區塊可獨立計算其摘要，再依原區塊順序合成並作用於初始值；所得最終值等於原序列遞推。證明：單一仿射映射即一個摘要。若區塊前綴摘要為 (A,B)，再接映射 (a,b)，合成為 (aA,aB+b)，故歸納得各區塊摘要。函數合成具結合律；依原順序重新加括號不改函數，因此全體合成與原序列一致。證畢。

此合成一般不具交換律。例如 f(x)=2x+1、g(x)=3x+4，g∘f 在 x=0 得 7，f∘g 得 9。因此區塊可在不同集群獨立求摘要，但不得依結果回傳時間任意交換合成順序。若契約要求全部中間狀態，僅輸出最後仿射摘要並不充分，須另提供有序 scan 與恢復中間值的證書。本篇只證明固定最終值與仿射摘要的有限子域，未宣稱任意循序演算法都能轉成低通信摘要；係數位長與摘要運算成本亦可能變大。實際是否值得分解仍要比較序列基線、平行掃描、傳輸及驗證。

另一反例是平均值：把不同大小區塊的平均值直接平均一般不等於全域平均；可用 (sum,count) 合併，最後才做除法，但浮點誤差、空集合及權重契約仍需明示。這是充分統計量的候選設計，不是本輪額外已實作算子。

## 6. 分解證據層級及後續准入

本篇將候選狀態分開，而不以單一「可平行」旗標代替全部責任：

| 狀態 | 意義 |
| --- | --- |
| INVALID / SUBJECT_MISMATCH | 輸入不符、原契約不同或非法圖 |
| COVERAGE_MISMATCH | 遺漏、重複或錯置邏輯節點 |
| BOUNDARY_MISMATCH / PROJECTION_MISMATCH | 接口埠或結果投影不保真 |
| INTERLEAVING_REQUIRED | 原子區塊商圖有環，需另立排程或更細分割 |
| ATOMIC_BLOCK_PLAN | 依賴與證書通過；未證明實體資源可行 |
| EXACT_IN_MODEL | 限定本地純整數模型得出結果；不是部署證書 |

候選分解可由智能提出，也可由固定可信編譯器生成。若提出新的運算子或圖重寫，須另有已審查的語義等價證明；本輪沒有一般重寫器，只獨立驗證仿射序列公式。對不支援或證據未知的任務，應保留 UNKNOWN 或返回 AIDCC 有界再轉譯，不把模型信心當作充分性。

後續 HDSCF-02 可接受通過結構檢查的圖及區塊接口，但需要另外取得工作負載型別、峰值資源、數值精度、數據位置、通信量與時限等真實或可信外部證據。切割埠數不是傳輸 bytes、吞吐量或通信成本；共享來源可能合併傳輸，單埠也可能傳輸巨大資料。資源容量、grant、驗證器、數據主權與成本未知時，不得使用本篇 EXACT_IN_MODEL 作實機許可。

## 7. 有限參考模型及驗證

下方程式只接受普通、已嚴格解碼的資料，graph 最多八節點、block label 為 0～7、整數常數絕對值至多 100。canonical 按節點 ID 排序並保留輸入埠及結果序列；certificate 從原圖與分配建出候選；inspect 重新計算覆蓋、逐埠接口、投影及商圖拓撲序，不相信候選提供的排程。execute 以本地 BigInt 求值；沒有分散式提交、租約、模型、網路或外部權威。仿射摘要接受最多八個整數映射、正規有序連續區間與有界初始值，使用 BigInt 精確合成；不宣稱其他數值型別的保真。程式碼區塊可擷取重播。

```javascript
const OPS=["const","add","sub","mul"];
function eq(a,b){if(a!==b)throw Error("ASSERT "+String(a)+" != "+String(b))}

function rec(x,ks){return x!==null&&typeof x==="object"&&!Array.isArray(x)&&Object.keys(x).length===ks.length&&ks.every(k=>Object.prototype.hasOwnProperty.call(x,k))}

function dense(x,min,max){return Array.isArray(x)&&x.length>=min&&x.length<=max&&Array.from({length:x.length},(_,i)=>Object.prototype.hasOwnProperty.call(x,i)).every(Boolean)}

function id(x){return typeof x==="string"&&/^[a-z][a-z0-9-]{0,31}$/.test(x)}

function nat(x,max){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function small(x){return Number.isSafeInteger(x)&&Math.abs(x)<=100}

function asc(a,b){return a<b?-1:a>b?1:0}

function topo(nodes,edges){
 const d=new Map(nodes.map(n=>[n,0])),adj=new Map(nodes.map(n=>[n,[]]));
 for(const [u,v] of edges){if(!d.has(u)||!d.has(v))return null;d.set(v,d.get(v)+1);adj.get(u).push(v)}
 const ready=nodes.filter(n=>d.get(n)===0).sort(asc),order=[];
 while(ready.length){const u=ready.shift();order.push(u);for(const v of adj.get(u)){d.set(v,d.get(v)-1);if(d.get(v)===0){ready.push(v);ready.sort(asc)}}}
 return order.length===nodes.length?order:null;
}

function canonical(g){
 if(!rec(g,["id","revision","nodes","outputs"])||!id(g.id)||!nat(g.revision,1000000)||g.revision===0||!dense(g.nodes,1,8)||!dense(g.outputs,1,8))return null;
 const nodes=[];
 for(const n of g.nodes){
   if(!n||!id(n.id)||!OPS.includes(n.op))return null;
   if(n.op==="const"){if(!rec(n,["id","op","value"])||!small(n.value))return null;nodes.push({id:n.id,op:n.op,value:n.value})}
   else{if(!rec(n,["id","op","args"])||!dense(n.args,2,2)||!n.args.every(id))return null;nodes.push({id:n.id,op:n.op,args:n.args.slice()})}
 }
 nodes.sort((a,b)=>asc(a.id,b.id));
 const ids=nodes.map(n=>n.id),known=new Set(ids);
 if(known.size!==ids.length||!g.outputs.every(x=>id(x)&&known.has(x)))return null;
 const edges=nodes.flatMap(n=>n.op==="const"?[]:n.args.map(u=>[u,n.id]));
 if(topo(ids,edges)===null)return null;
 return {id:g.id,revision:g.revision,nodes,outputs:g.outputs.slice()};
}

function labelsFor(g,assignment){
 if(!dense(assignment,g.nodes.length,g.nodes.length)||!assignment.every(x=>rec(x,["node","block"])&&id(x.node)&&nat(x.block,7)))return null;
 const m=new Map(assignment.map(x=>[x.node,x.block]));
 if(m.size!==g.nodes.length||!g.nodes.every(n=>m.has(n.id)))return null;
 return g.nodes.map(n=>({node:n.id,block:m.get(n.id)}));
}

function derive(g,assignment){
 const a=labelsFor(g,assignment);if(a===null)return null;
 const m=new Map(a.map(x=>[x.node,x.block])),boundary=[];
 for(const n of g.nodes)if(n.op!=="const")n.args.forEach((u,p)=>{if(m.get(u)!==m.get(n.id))boundary.push({from:u,to:n.id,port:p,sourceBlock:m.get(u),targetBlock:m.get(n.id)})});
 return {subject:JSON.stringify(g),assignment:a,boundary,projection:g.outputs.slice()};
}

function certificate(graph,assignment){
 const g=canonical(graph);return g===null?null:derive(g,assignment);
}

function inspect(graph,c){
 const g=canonical(graph);
 if(g===null||!rec(c,["subject","assignment","boundary","projection"]))return {status:"INVALID"};
 if(c.subject!==JSON.stringify(g))return {status:"SUBJECT_MISMATCH"};
 const d=derive(g,c.assignment);
 if(d===null)return {status:"COVERAGE_MISMATCH"};
 const ks=["from","to","port","sourceBlock","targetBlock"];
 // Boundary is in canonical (destination node, operand port) order, including duplicate sources.
 if(!dense(c.boundary,d.boundary.length,d.boundary.length)||!c.boundary.every((r,i)=>rec(r,ks)&&ks.every(k=>r[k]===d.boundary[i][k])))return {status:"BOUNDARY_MISMATCH"};
 if(!dense(c.projection,g.outputs.length,g.outputs.length)||!c.projection.every((x,i)=>x===g.outputs[i]))return {status:"PROJECTION_MISMATCH"};
 const blocks=[...new Set(d.assignment.map(x=>x.block))].sort(asc);
 const edges=d.boundary.map(x=>[x.sourceBlock,x.targetBlock]);
 const order=topo(blocks,edges);
 return {status:order===null?"INTERLEAVING_REQUIRED":"ATOMIC_BLOCK_PLAN",blocks,order,cutPorts:d.boundary.length,certificate:d};
}

function apply(op,a,b){if(op==="add")return a+b;if(op==="sub")return a-b;if(op==="mul")return a*b;throw Error("OP")}

function execute(graph,c){
 const p=inspect(graph,c);if(p.status!=="ATOMIC_BLOCK_PLAN")return {status:p.status};
 const g=canonical(graph),m=new Map(p.certificate.assignment.map(x=>[x.node,x.block])),values=new Map();
 for(const b of p.order){
   const ns=g.nodes.filter(n=>m.get(n.id)===b),ids=ns.map(n=>n.id),edges=ns.flatMap(n=>n.op==="const"?[]:n.args.filter(u=>m.get(u)===b).map(u=>[u,n.id]));
   const order=topo(ids,edges);
   for(const u of order){const n=ns.find(n=>n.id===u);
     values.set(u,n.op==="const"?BigInt(n.value):apply(n.op,values.get(n.args[0]),values.get(n.args[1])));
   }
 }
 return {status:"EXACT_IN_MODEL",outputs:g.outputs.map(u=>String(values.get(u)))};
}

function oracle(graph){
 const m=new Map(graph.nodes.map(n=>[n.id,n]));
 function v(id){const n=m.get(id);if(n.op==="const")return BigInt(n.value);const l=v(n.args[0]),r=v(n.args[1]);switch(n.op){case "add":return l+r;case "sub":return l-r;case "mul":return l*r;default:throw Error("OP")}}
 return graph.outputs.map(x=>String(v(x)));
}

function quotientOracle(graph,as){
 const m=new Map(as.map(x=>[x.node,x.block])),ids=[...new Set(m.values())],z=ids.map(()=>ids.map(()=>false));
 for(const n of graph.nodes)if(n.op!=="const")for(const a of n.args){const u=m.get(a),v=m.get(n.id);if(u!==v)z[ids.indexOf(u)][ids.indexOf(v)]=true}
 for(let k=0;k<ids.length;k++)for(let i=0;i<ids.length;i++)for(let j=0;j<ids.length;j++)z[i][j]=z[i][j]||(z[i][k]&&z[k][j]);
 return !z.some((r,i)=>r[i]);
}

function assignment(g,ls){return g.nodes.map((n,i)=>({node:n.id,block:ls[i]}))}

function fixture(){
 return {id:"demo",revision:1,nodes:[{id:"a",op:"const",value:8},{id:"b",op:"const",value:3},{id:"c",op:"sub",args:["a","b"]},{id:"d",op:"mul",args:["c","b"]}],outputs:["d","c"]};
}

function affinePartition(maps,ranges,x){
 if(!dense(maps,1,8)||!maps.every(m=>dense(m,2,2)&&m.every(small))||!small(x)||!dense(ranges,1,8)||!ranges.every(r=>dense(r,2,2)&&nat(r[0],maps.length)&&nat(r[1],maps.length)&&r[0]<r[1]))return {status:"INVALID"};
 let next=0;const summaries=[];
 for(const [lo,hi] of ranges){
   if(lo!==next)return {status:"COVERAGE_OR_ORDER_MISMATCH"};
   let A=1n,B=0n;
   for(let i=lo;i<hi;i++){const [a,b]=maps[i].map(BigInt);A=a*A;B=a*B+b}
   summaries.push([A,B]);next=hi;
 }
 if(next!==maps.length)return {status:"COVERAGE_OR_ORDER_MISMATCH"};
 let A=1n,B=0n;
 for(const [a,b] of summaries){A=a*A;B=a*B+b}
 return {status:"EXACT_IN_MODEL",summary:[String(A),String(B)],value:String(A*BigInt(x)+B)};
}

function rangesFromMask(n,mask){const a=[];let lo=0;for(let i=1;i<=n;i++)if(i===n||(mask&(1<<(i-1)))){a.push([lo,i]);lo=i}return a}

function tests(){
 const c={graphs:0,partitions:0,negative:0,affine:0,permutation:0,scenarios:0,invalid:0};
 // Enumerate all three-node DAGs in the fixed topological order, with constants or ordered binary operations.
 const a={id:"a",op:"const",value:2};
 const bs=[{id:"b",op:"const",value:-1},...OPS.slice(1).map(op=>({id:"b",op,args:["a","a"]}))];
 const cs=[{id:"c",op:"const",value:3}];
 for(const op of OPS.slice(1))for(const u of ["a","b"])for(const v of ["a","b"])cs.push({id:"c",op,args:[u,v]});
 for(const b of bs)for(const d of cs){
  const g={id:"tiny",revision:1,nodes:[a,b,d],outputs:["c","b","c"]};eq(canonical(g)!==null,true);c.graphs++;
  for(let code=0;code<27;code++){
   const ls=[code%3,Math.floor(code/3)%3,Math.floor(code/9)],as=assignment(g,ls),cert=certificate(g,as),ok=quotientOracle(g,as),r=inspect(g,cert);
   eq(r.status,ok?"ATOMIC_BLOCK_PLAN":"INTERLEAVING_REQUIRED");
   const run=execute(g,cert);eq(run.status,ok?"EXACT_IN_MODEL":"INTERLEAVING_REQUIRED");
   if(ok)eq(JSON.stringify(run.outputs),JSON.stringify(oracle(g)));
   c.partitions++;
  }
 }
 let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return(seed>>>0)%n}
 for(let i=0;i<512;i++){
  const n=1+rand(8),nodes=[];
  for(let j=0;j<n;j++){const id="n"+j;if(j===0||rand(4)===0)nodes.push({id,op:"const",value:rand(201)-100});else nodes.push({id,op:OPS[1+rand(3)],args:["n"+rand(j),"n"+rand(j)]})}
  const g={id:"random",revision:1,nodes,outputs:["n"+rand(n),"n"+(n-1)]},as=assignment(g,nodes.map(()=>rand(4))),cert=certificate(g,as),r=inspect(g,cert),ok=quotientOracle(g,as);
  eq(r.status,ok?"ATOMIC_BLOCK_PLAN":"INTERLEAVING_REQUIRED");if(ok)eq(JSON.stringify(execute(g,cert).outputs),JSON.stringify(oracle(g)));c.partitions++;
  eq(JSON.stringify(certificate({...g,nodes:nodes.slice().reverse()},as.slice().reverse())),JSON.stringify(cert));c.permutation++;
 }
 const g=fixture(),as=assignment(g,[0,0,1,1]),cert=certificate(g,as);eq(inspect(g,cert).status,"ATOMIC_BLOCK_PLAN");eq(execute(g,cert).outputs.join(","),"15,5");eq(cert.boundary.length,3);c.scenarios++;
 const cyclic=certificate(g,assignment(g,[0,0,1,0]));eq(inspect(g,cyclic).status,"INTERLEAVING_REQUIRED");eq(oracle(g).join(","),"15,5");c.scenarios++;
 // Exact boundary/port checks; preserve repeated source occurrences.
 const repeated={id:"repeat",revision:1,nodes:[{id:"a",op:"const",value:4},{id:"b",op:"sub",args:["a","a"]}],outputs:["b"]};
 const r=certificate(repeated,assignment(repeated,[0,1]));eq(r.boundary.length,2);eq(execute(repeated,r).outputs[0],"0");c.scenarios++;
 for(const b of [cert.boundary.slice(1),[...cert.boundary,cert.boundary[0]],cert.boundary.map((e,i)=>i===0?{...e,port:1-e.port}:e),cert.boundary.map((e,i)=>i===0?{...e,from:"b"}:e),cert.boundary.map((e,i)=>i===0?{...e,sourceBlock:7}:e),cert.boundary.slice().reverse()]){eq(inspect(g,{...cert,boundary:b}).status,"BOUNDARY_MISMATCH");c.negative++}
 for(const a of [as.slice(1),[as[0],as[0],...as.slice(2)],[...as.slice(0,3),{node:"z",block:1}]]){eq(inspect(g,{...cert,assignment:a}).status,"COVERAGE_MISMATCH");c.negative++}
 eq(inspect(g,{...cert,projection:["c","d"]}).status,"PROJECTION_MISMATCH");c.negative++;
 eq(inspect({...g,revision:2},cert).status,"SUBJECT_MISMATCH");c.negative++;
 const reordered={...g,nodes:g.nodes.map(n=>n.id==="c"?{...n,args:["b","a"]}:n)};eq(inspect(reordered,cert).status,"SUBJECT_MISMATCH");eq(oracle(reordered).join(","),"-15,-5");c.negative++;
 eq(inspect(repeated,{...r,boundary:r.boundary.slice(0,1)}).status,"BOUNDARY_MISMATCH");c.negative++;
 // Ordered contiguous affine summaries: compare to a direct scalar recurrence at many initial values.
 const choices=[[-2,-1],[0,2],[1,-1],[2,3]];
 for(let n=1;n<=4;n++)for(let code=0;code<4**n;code++){
  const maps=[];let z=code;for(let j=0;j<n;j++){maps.push(choices[z%4]);z=Math.floor(z/4)}
  for(let mask=0;mask<2**(n-1);mask++)for(const x of [-3,0,4]){
   const got=affinePartition(maps,rangesFromMask(n,mask),x);let direct=BigInt(x);
   for(const [a,b] of maps)direct=BigInt(a)*direct+BigInt(b);
   eq(got.status,"EXACT_IN_MODEL");eq(got.value,String(direct));c.affine++;
  }
 }
 eq(affinePartition([[2,1],[3,4]],[[0,1],[1,2]],0).value,"7");eq(affinePartition([[3,4],[2,1]],[[0,1],[1,2]],0).value,"9");c.scenarios++;
 for(const r of [[[0,1]],[[1,2],[0,1]],[[0,2],[1,2]]]){eq(affinePartition([[2,1],[3,4]],r,0).status,"COVERAGE_OR_ORDER_MISMATCH");c.negative++}
 // Mathematical reassociation of binary64 is not justified by integer identities.
 eq((1e16 + (-1e16))+1,1);eq(1e16+((-1e16)+1),0);c.scenarios++;
 const cycle={...g,nodes:g.nodes.map(n=>n.id==="c"?{...n,args:["d","b"]}:n)};
 for(const x of [null,cycle,{...g,nodes:[...g.nodes,g.nodes[0]]},{...g,outputs:["missing"]},{...g,nodes:g.nodes.map(n=>n.id==="c"?{...n,args:["a","missing"]}:n)},{...g,nodes:g.nodes.map(n=>n.id==="a"?{...n,value:101}:n)},{...g,nodes:g.nodes.map(n=>n.id==="a"?{...n,op:"eval"}:n)},{...g,nodes:Array(4)},{...g,revision:0},{...g,extra:1}]){eq(canonical(x),null);c.invalid++}
 eq(affinePartition([[2,1]],[[0,1]],null).status,"INVALID");c.invalid++;
 eq(affinePartition([[2,1]],[[0,0]],1).status,"INVALID");c.invalid++;
 eq(inspect(g,null).status,"INVALID");c.invalid++;
 return c;
}

console.log(tests());
```

| 檢查類型 | 通過分組案例 |
| --- | ---: |
| 三節點有限圖構造 | 52 |
| 分割、獨立可達閉包及遞迴求值核對 | 1916 |
| 接口、覆蓋、順序及版本負控制 | 16 |
| 有序仿射分段與直接遞推 | 7020 |
| 節點與分配列舉順序不變性 | 512 |
| 合成正反情境 | 5 |
| 非法資料拒絕 | 13 |
| 合計 | 9534 |

三節點固定先後序的圖窮舉含常數或指定二元運算元，分配枚舉三個標籤；另 512 組固定種子最多八節點圖及分配。商圖由獨立 Floyd-Warshall 式可達閉包判定循環，節點值由未分區遞迴 oracle 求得。仿射測試枚舉最多四個映射的序列、全部連續切點及三個初始值，以直接標量遞推核對。負控制含缺失、重複、錯埠、順序、版本、原圖循環及浮點重結合。分組可能重疊，並非通用程式等價性、模型分解準確率、真實硬體或安全認證。原子區塊循環是預期拒絕，不是數值測試失敗。

## 8. 研究邊界與下一輪

本輪自主選定純整數有限 DAG、固定有序埠、原子區塊協議與仿射遞推作語義保真起點。既未修改 HDSCF-00、AIDCC 或 EveComputeField Runtime，也未宣稱完成跨語言 lowering、真實 LLM 規劃、實體主機或 GPU 執行。subject 僅是普通資料的規範化比對；實際唯一 grant、認證、輸入與運算子版本、不可變快照、原子交易、可驗證終止仍受 AIDCC-12 G1/G2 阻斷。本篇不將合成分割證書提升為實際執行授權。

下一輪 HDSCF-02｜多層資源圖、異質設備與拓撲。將通過本篇依賴與語義檢查的區塊連接 C0 設備、C1 區域集群、C2 聯邦，建立物理身份去重、資源維度、數值精度、記憶體及互連、共享瓶頸與 P/F/U 相容性門檻。保留區塊雖可分解但不存在適配實體拓撲、同一設備被兩個池重複計量、以及未知資源不能使用的反例。

## 9. 來源與追溯

- [R1] Dean, J. & Ghemawat, S. (2004). MapReduce: Simplified Data Processing on Large Clusters. OSDI 2004. https://www.usenix.org/conference/osdi-04/mapreduce-simplified-data-processing-large-clusters 。既有 map/reduce、資料分割及合併背景。
- [R2] Blelloch, G. E. (1990). Prefix Sums and Their Applications. CMU-CS-90-190. https://www.cs.cmu.edu/afs/cs.cmu.edu/project/scandal/public/papers/CMU-CS-90-190.html 。平行前綴與有序結合運算背景；本文不主張仿射組合為新演算法。
- [R3] HDSCF-00：https://github.com/EveMissLab/EveComputeField/blob/f98d4ac75681dd7852f25eb127f48b93b5ffb90d/research/HDSCF/HDSCF-00.md
- [R4] AIDCC-02（固定結案版本，blob 6d1ca6be019004b61faaf04bb08ec15dbbc91a35）：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-02.md
- [R5] AIDCC-12：https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-12.md
- [R6] SDIEB-09：https://github.com/EveMissLab/Frontier-Scaling-Lab/blob/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb/SDIEB-09.md

本文證明與驗證均限定明列子域。未完成系統性文獻審查、同行評審或部署驗收。

**真正的分散式智能計算，不是將一個問題打碎之後交給更多機器，而是讓每一個碎片在離開原問題時，仍然攜帶足以讓原問題被正確重建的理由。**
