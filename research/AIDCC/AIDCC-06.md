# AIDCC-06｜集合體、定址與場語言耦合：保真交換契約與版本化構成

- English: Collective, Address and Field Semantics for AI-mediated Compute Constitution
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：候選交換契約、條件式形式化與有限參考模型；非原語言編譯器整合
- Canonical source: research/AIDCC/AIDCC-06.md
- 父篇：AIDCC-05 v0.1，commit 5800d8249d36aeac7597f65156f0a479dfa73310，blob 1f017fb09da02652a93d3685bc722b87ab788936

## 摘要

AIDCC-04 定義分片覆蓋與聚合；AIDCC-05 將邏輯工作映射至異質資源。本篇提出集合體、定址、場及結構程式圖的分層語義橋，使資源構成可以由具型別、可重播、有限授權的描述產生，而不必將每一種計算問題寫死在特定語言中。建立 AIDCC 專用候選交換契約，將成員、區域、能力、資料範圍、場身份、版本及有效窗保留至 placement 與 binding 雙重產物。實際驗證有限的合成整數分片案例、集合選擇、位址區間及舊版本拒絕。這是 AIDCC 層的參考語義模型，不聲稱已執行 MSSP、EML-ADDR、場／集合體語言或 NOVA 的真實編譯器。

## 1. 四種語義及權威邊界

| 語義 | 在 AIDCC 的候選責任 | 不應混同 |
| --- | --- | --- |
| 集合體 | 成員身份、可變群體、能力謂詞、候選節點集合 | 不能把有相同功能的節點視為同一物理資源 |
| 定址 | 受控資料域、範圍、讀寫權限、有效版本 | 位置不是存取授權；不是任意物理指標 |
| 場 | 持續身份、場 epoch、批次邊界、狀態及計算結構 | 場身份不同於單次 execution |
| EML-NOVA | 型別化結構運算圖及候選後端 lowering | 不建立另一份競爭的 canonical IR |
| MSSP | 經審查的跨語言介面、能力及版本協調 | 不能由語言名稱推導已完成整合 |

既有 EveComputeField 的場識別、DAG、邏輯記憶域與執行放置提供候選宿主；其 Go 參考執行器並非場語言的完整編譯器。EML-NOVA-Compute 的 README 明定 canonical typed program graph 由 NOVA-Core-Closure 保有權威；本篇不得修改或靜默重新定義之。相關語言的獨立 canonical 來源、公開權限、原語、型別及後端證據仍需逐一核定。MSSP 主分支可讀的 README 只有 bootstrap 說明；不足以證明其全部語言及介面現狀。本篇只提供本系列的交換語義，不擅自將欄位名稱宣告為既有語言的正式關鍵字。

## 2. 集合體語義：可見資源與可用資源

令 $N$ 為固定資源目錄的有限節點集合，$M\subseteq N$ 為明示可考慮的成員，$K$ 為允許的硬體種類集合，$o$ 為已審查能力版本，$z$ 為資料信任域，$W=[t_0,t_1)$ 為執行窗。候選成員定義：

$$
C=\{v\in M:\mathrm{kind}(v)\in K,\;
o\in\mathrm{ops}(v),\;\mathrm{allowed}(v),\;
\mathrm{zone}(v)=z,\;W\subseteq\mathrm{lease}(v)\}.
$$

此集合只代表個別必要條件，不代表共同放置可行。槽、記憶、雙向鏈路及總成本仍由 AIDCC-05 搜尋核算。每個 id 應有獨立的物理資源身份證據；本模型只檢查合成 id 唯一性，不能探測同一硬體的不同別名。成員集合與能力列表為無序集合；正規化按 ASCII id 排序。來源目錄中存在但不合格的成員可合法被排除；未知成員、重複 id、未知能力版本或過期的 collective catalogue revision 拒絕。空集合合法，若工作非空將由後續放置器判定不可行。

**命題 06-A（候選集合單調性）**：固定目錄、能力版本、政策及時間窗，若 $M'\subseteq M$、$K'\subseteq K$，則新候選集合 $C'\subseteq C$。證明：任意 $v\in C'$ 必屬原 M、原 K 且通過其餘不變謂詞，因此屬 C。此命題不代表資源目錄或授權改變時仍有同一單調性。

## 3. 定址語義：資料布局與最小範圍

採用 AIDCC-04 的非負整數模同餘工作負載作為候選橋接案例，限制 $0\leq n\leq125000$、最多 8 個合法不交分片，以符合 AIDCC-05 的有限放置模型。輸入表示為假設已核驗的 uint64 little-endian 元素陣列，輸出 staging buffer 每片有兩個 uint64（count、sum）。此處只檢查布局及權限描述，不真正配置 buffer、讀寫位元組，也未證明真實輸入內容等於整數 x。

對分片 $I_j=[l_j,h_j)$，其讀取及寫入位址區間：

$$
R_j=[8l_j,8h_j),\qquad O_j=[16j,16(j+1)).
$$

R 位於不可變輸入域，O 位於獨立結果域。不同域必須在真實記憶體／儲存層證明不會物理別名；本輪只驗證邏輯域 id 不同。每份 grant 精確涵蓋上述區間，且與 field id、epoch、contract、execution 同一外層上下文繫結並覆蓋整個時間窗。缺片、超界、重疊、過期、未知或重複 grant 均拒絕。首版採精確範圍，而不是更大但包含正確範圍的許可，以減少權限擴張。grant 為合成資料，不是 EML-ADDR 的實際 capability token。

**命題 06-B（布局不交及覆蓋）**：若來源分片符合 AIDCC-04 的連續不交半開區間，則讀取區間完整覆蓋 $[0,8n)$ 且兩兩不交；寫入區間完整覆蓋 $[0,16k)$ 且兩兩不交。證明：將來源邊界乘正整數 8，嚴格次序及接合保持；寫入區間的相鄰邊界相差 16。由有限區間聯集得結論。空域對應空分片與零長度布局。此命題只證明邏輯布局，物理別名、同步及未受控存取仍需獨立驗證。

## 4. 場語義：身份、版本與執行範圍

場身份可長期持續，而場狀態及成員快照可以有版本；每個執行批次另有 execution。候選場描述包含 field_id、epoch、contract、execution、policy、zone、start/end、budget。分片 execution 與地址權限上下文須一致；新的執行、epoch、策略、分片參數或目錄 revision 需要重新產生和核對橋接證據。

場語義的生命週期候選為 DECLARED → PROJECTED → RESERVED → RUNNING → SETTLED → RELEASED；撤銷或失效則停止或進入 UNKNOWN。這是未來協議建議，不是本輪實作的狀態機。PROJECTED 不等於 RESERVED，不能由語義描述直接取得算力、記憶體或網路權限。舊 epoch 證據不可直接承接新執行；原場 identity 並不因成員替換而必然消失。真實持久場的更新、epoch 單調性、原子保留及撤銷必須由外部 authority 實現。

## 5. 雙產物保真橋

輸入包含 field、AIDCC-04 partition、catalog、collective、address。輸出由兩個不可分割的部分構成：

    typed bridge source
      -> validated partition and collective selection
      -> logical address layout and scope check
      -> placement (AIDCC-05 candidate)
      + binding (identity, epoch, policy, partition and address obligations)
      -> recompute and compare before dispatch
      -> placement search / reservation / verified aggregation (future)

placement 使用 AIDCC-05 的 aidcc/place/v0.1 格式。節點保留原容量、成本、種類、能力、區域和租約；與候選節點關聯的直接鏈路保留原始限制，不能將被拒絕的鏈路改成允許。工作由分片確定性生成：每片一個抽象槽，傳輸輸入為區間位元組數、輸出 16 bytes，mem 為布局資料量向上取整 MiB。此 mem 是布局下界估算而不是實際執行器記憶體峰值；本輪只提供合成放置 fixture，正式工程必須另外提供可信上界。所選 op 為本系列的 mod-int-v1 合成能力版本，不是現有 EveComputeField 或 NOVA 已實作算子。

AIDCC-05 placement 本身沒有 field epoch、完整分片條件及地址權限欄位，因此不能單獨作為完整執行契約。binding 保存來源正規表示、場身份／epoch、策略版本、目錄 revision、分片 n/m/r 及 grant 表；正式實作須用已認證的不可變內容摘要、簽章、已驗證物理域與真實資源證據，不可將來源字串當密碼學認證。正規化僅針對明定無序列表與 JSON 物件鍵排序；保留分片順序及所有已知限制。本參考橋對合法的來源與輸出資料執行確定性重建和比較，不接收任意主動物件、重複 JSON 鍵或不可信程式。

令 $\Pi(s)=(p,b)$ 表示來源 $s$ 的確定性雙產物投影。核對函數在指定正規化 $N$ 下判定：

$$
\mathrm{Check}(s,p,b)=1
\quad\Longleftrightarrow\quad
N((p,b))=N(\Pi(s)).
$$

**命題 06-C（受限橋接不靜默弱化）**：在來源固定、可信編譯器正確、正規化於本有限普通 JSON 域保留上述欄位且沒有外部繞過的條件下，任一改變輸出約束或其繫結資訊而使正規化表示不同的投影，不能通過 Check。證明：正規化不同即不滿足定義中的相等關係。此命題不等於完整語義等價定理，也不保證來源真實、外部後端遵守限制、跨語言 canonical serialization 或並行安全。若投影與 binding 被分離，該判準不成立。

## 6. 反例與拒絕原則

| 反例 | 處理 |
| --- | --- |
| 集合含不存在的節點或重複成員 | 拒絕 collective |
| CPU/GPU 名稱合格但能力版本不符 | 排除節點 |
| 跨區域、撤權或租約不足的成員 | 排除節點 |
| 正流量缺乏有效鏈路 | 保留原限制，由 AIDCC-05 判定 |
| 授權範圍跨越另一分片輸出區間 | 拒絕 grant |
| 不同邏輯域共享同一實體 buffer | 本模型無法判定；實機須另行拒絕或證明隔離 |
| 舊 epoch、舊執行、舊目錄的整份輸出 | 不通過新來源重建核對 |
| 將精確算子替成 fp32 或增加節點記憶體 | 投影被更改，拒絕 |
| 未能核定上游語言正式接口 | UNRESOLVED_SOURCE；不宣告原生整合 |

不應為了讓後端編譯成功而丟失來源身份、地址範圍或精度條件。對未支持的來源原語，未來應返回 UNSUPPORTED／CONDITIONAL，而不是將其靜默改寫為不等價的 sum/mul。

## 7. 可重播參考模型

以下 JavaScript 是本輪有限模型及測試，可存成 aidcc06.mjs 並用 Node.js 重播。本輪在 JavaScript 隔離環境執行，沒有實際編譯其他語言、調用 AI、配置設備或傳輸資料。來源與輸出限已嚴格解碼、無 getter／Proxy／原型操控的普通有限 JSON 資料；不實作 JSON 原始 bytes parser、數位簽章、執行租約、記憶體沙盒或真正的 AIDCC-05 dispatch。測試僅對照候選 placement 格式、選擇及布局語義，不執行上一輪放置器，亦不證明完整的上游語言 conformance。

```javascript
function eq(a,b){if(a!==b)throw Error("ASSERT:"+String(a)+" != "+String(b))}

function fail(code){throw Error(code)}

function record(o,keys){return o!==null&&typeof o==="object"&&!Array.isArray(o)&&Object.keys(o).length===keys.length&&keys.every(k=>Object.prototype.hasOwnProperty.call(o,k))}

function dense(a,max){return Array.isArray(a)&&a.length<=max&&Array.from({length:a.length},(_,i)=>Object.prototype.hasOwnProperty.call(a,i)).every(Boolean)}

function nat(x,max=1000000){return Number.isSafeInteger(x)&&x>=0&&x<=max}

function id(x){return typeof x==="string"&&x.length>=1&&x.length<=64&&/^[a-z0-9]/.test(x)&&! /[^a-z0-9-]/.test(x)}

function unique(a){return new Set(a).size===a.length}

function cmp(a,b){return a<b?-1:a>b?1:0}

function sorted(a,key){return a.slice().sort((x,y)=>cmp(key(x),key(y)))}

function canon(x){
  if(x===null||typeof x==="boolean"||typeof x==="string"||Number.isSafeInteger(x))return JSON.stringify(x);
  if(Array.isArray(x)){
    if(!dense(x,4096))fail("NON_JSON");
    return "["+x.map(canon).join(",")+"]";
  }
  if(x&&typeof x==="object")return "{"+Object.keys(x).sort(cmp).map(k=>JSON.stringify(k)+":"+canon(x[k])).join(",")+"}";
  fail("NON_JSON");
}

function windowValid(a){return typeof a.allowed==="boolean"&&nat(a.from)&&nat(a.until)&&a.from<a.until}

function active(a,f){return a.allowed===true&&a.zone===f.zone&&a.from<=f.start&&f.end<=a.until}

function partition(p,f){
  if(!record(p,["version","intent","revision","execution","n","m","r","shards"])||p.version!=="aidcc/partition/v0.1"||!id(p.intent)||!nat(p.revision,1000000000)||p.revision===0||p.execution!==f.execution||!nat(p.n,125000)||!nat(p.m,10000)||p.m===0||!nat(p.r,p.m-1)||!dense(p.shards,8))fail("PARTITION");
  let end=0;
  for(let i=0;i<p.shards.length;i++){
    const s=p.shards[i];
    if(!record(s,["index","lo","hi"])||s.index!==i||s.lo!==end||!nat(s.hi,p.n)||s.hi<=s.lo)fail("PARTITION");
    end=s.hi;
  }
  if(end!==p.n)fail("PARTITION");
}

function validateCatalog(c){
  if(!record(c,["revision","home","nodes","links"])||!id(c.revision)||!id(c.home)||!dense(c.nodes,6)||!dense(c.links,12))fail("CATALOG");
  if(!c.nodes.every(n=>record(n,["id","kind","zone","ops","allowed","from","until","slots","mem","price"])&&id(n.id)&&["cpu","gpu","npu"].includes(n.kind)&&id(n.zone)&&dense(n.ops,16)&&n.ops.every(id)&&unique(n.ops)&&windowValid(n)&&nat(n.slots,1024)&&nat(n.mem)&&nat(n.price,10000))||!unique(c.nodes.map(n=>n.id)))fail("CATALOG");
  const endpoints=new Set([c.home,...c.nodes.map(n=>n.id)]);
  if(!c.links.every(l=>record(l,["src","dst","zone","allowed","from","until","bytes","price"])&&endpoints.has(l.src)&&endpoints.has(l.dst)&&l.src!==l.dst&&(l.src===c.home||l.dst===c.home)&&id(l.zone)&&windowValid(l)&&nat(l.bytes)&&nat(l.price,10000))||!unique(c.links.map(l=>l.src+":"+l.dst)))fail("CATALOG");
}

function bridge(s){
  if(!record(s,["version","field","partition","catalog","collective","address"])||s.version!=="aidcc/bridge/v0.1")fail("ENVELOPE");
  const f=s.field,p=s.partition,c=s.catalog,g=s.collective,a=s.address;
  if(!record(f,["id","epoch","contract","execution","policy","zone","start","end","budget"])||![f.id,f.contract,f.execution,f.policy,f.zone].every(id)||!nat(f.epoch,1000000000)||!nat(f.start)||!nat(f.end)||f.start>=f.end||!nat(f.budget,1000000000000))fail("FIELD");
  partition(p,f);validateCatalog(c);
  if(!record(g,["catalog_revision","members","kinds","op"])||g.catalog_revision!==c.revision||g.op!=="mod-int-v1"||!dense(g.members,6)||!g.members.every(id)||!unique(g.members)||!dense(g.kinds,3)||!g.kinds.every(k=>["cpu","gpu","npu"].includes(k))||!unique(g.kinds)||!g.members.every(i=>c.nodes.some(n=>n.id===i)))fail("COLLECTIVE");
  if(!record(a,["field_id","epoch","contract","execution","read_domain","write_domain","read_bytes","write_bytes","grants"])||a.field_id!==f.id||a.epoch!==f.epoch||a.contract!==f.contract||a.execution!==f.execution||!id(a.read_domain)||!id(a.write_domain)||a.read_domain===a.write_domain||a.read_bytes!==8*p.n||a.write_bytes!==16*p.shards.length||!dense(a.grants,8)||a.grants.length!==p.shards.length)fail("ADDRESS");
  const grants=new Map();
  for(const t of a.grants){
    if(!record(t,["shard","read_lo","read_hi","write_lo","write_hi","allowed","from","until"])||!nat(t.shard,p.shards.length-1)||grants.has(t.shard)||!windowValid(t)||t.allowed!==true||t.from>f.start||t.until<f.end)fail("GRANT");
    const q=p.shards[t.shard];
    if(t.read_lo!==8*q.lo||t.read_hi!==8*q.hi||t.write_lo!==16*q.index||t.write_hi!==16*(q.index+1))fail("GRANT");
    grants.set(t.shard,t);
  }
  const nodes=sorted(c.nodes.filter(n=>g.members.includes(n.id)&&g.kinds.includes(n.kind)&&n.ops.includes(g.op)&&active(n,f)),n=>n.id).map(n=>({...n,ops:n.ops.slice().sort(cmp)}));
  const ids=new Set(nodes.map(n=>n.id));
  // Preserve link restrictions, even when a link itself is denied or expired.
  const links=sorted(c.links.filter(l=>(l.src===c.home&&ids.has(l.dst))||(l.dst===c.home&&ids.has(l.src))),l=>l.src+":"+l.dst).map(l=>({...l}));
  const jobs=p.shards.map(q=>({id:"j"+q.index,op:g.op,slots:1,mem:Math.ceil((8*(q.hi-q.lo)+16)/1048576),input:8*(q.hi-q.lo),output:16}));
  const placement={version:"aidcc/place/v0.1",snapshot:c.revision,contract:f.contract,execution:f.execution,zone:f.zone,home:c.home,start:f.start,end:f.end,budget:f.budget,jobs,nodes,links};
  // Canonicalize unordered lists; keep partition order, field identity and all constraints.
  const normalized={...s,field:{...f},partition:{...p,shards:p.shards.map(x=>({...x}))},
    catalog:{...c,nodes:sorted(c.nodes,n=>n.id).map(n=>({...n,ops:n.ops.slice().sort(cmp)})),links:sorted(c.links,l=>l.src+":"+l.dst).map(l=>({...l}))},
    collective:{...g,members:g.members.slice().sort(cmp),kinds:g.kinds.slice().sort(cmp)},
    address:{...a,grants:sorted(a.grants,t=>t.shard).map(t=>({...t}))}};
  const binding={source_subject:canon(normalized),field_id:f.id,epoch:f.epoch,contract:f.contract,execution:f.execution,policy:f.policy,catalog_revision:c.revision,
    partition_intent:p.intent,partition_revision:p.revision,n:p.n,m:p.m,r:p.r,member_ids:nodes.map(n=>n.id),read_domain:a.read_domain,write_domain:a.write_domain,read_bytes:a.read_bytes,write_bytes:a.write_bytes,grants:normalized.address.grants};
  return {version:"aidcc/bridge-output/v0.1",placement,binding};
}

function verify(source,output){
  try{return canon(bridge(source))===canon(output)}catch(_){return false}
}

function fixture(n=20,k=2){
  const f={id:"field-a",epoch:3,contract:"contract-1",execution:"exec-1",policy:"policy-1",zone:"lab",start:10,end:20,budget:1000};
  const shards=Array.from({length:k},(_,i)=>({index:i,lo:Math.floor(i*n/k),hi:Math.floor((i+1)*n/k)}));
  const p={version:"aidcc/partition/v0.1",intent:"synthetic-mod",revision:1,execution:f.execution,n,m:3,r:1,shards};
  const nodes=[{id:"hub",kind:"cpu",zone:"lab",ops:["mod-int-v1"],allowed:true,from:0,until:20,slots:2,mem:8,price:7},
    {id:"gpu",kind:"gpu",zone:"lab",ops:["mod-int-v1","fp32-v1"],allowed:true,from:0,until:20,slots:4,mem:8,price:1},
    {id:"npu",kind:"npu",zone:"lab",ops:["fp32-v1"],allowed:true,from:0,until:20,slots:4,mem:8,price:1}];
  const links=nodes.filter(q=>q.id!=="hub").flatMap(q=>[[ "hub",q.id],[q.id,"hub"]].map(([src,dst])=>({src,dst,zone:"lab",allowed:true,from:0,until:20,bytes:1000000,price:0})));
  return {version:"aidcc/bridge/v0.1",field:f,partition:p,catalog:{revision:"snap-1",home:"hub",nodes,links},collective:{catalog_revision:"snap-1",members:nodes.map(q=>q.id),kinds:["cpu","gpu","npu"],op:"mod-int-v1"},
    address:{field_id:f.id,epoch:f.epoch,contract:f.contract,execution:f.execution,read_domain:"input-u64",write_domain:"output-pairs",read_bytes:8*n,write_bytes:16*k,
      grants:shards.map(q=>({shard:q.index,read_lo:8*q.lo,read_hi:8*q.hi,write_lo:16*q.index,write_hi:16*(q.index+1),allowed:true,from:0,until:20}))}};
}

function tests(){
  const counts={membership:0,layout:0,projection:0,ordering:0,tamper:0,rejection:0,epoch:0};
  const copy=x=>JSON.parse(JSON.stringify(x));
  // Exhaustive selected-member subset, allowed bit and capability bit for 3 nodes.
  for(let m=0;m<8;m++)for(let a=0;a<8;a++)for(let o=0;o<8;o++){
    const s=fixture(),ns=s.catalog.nodes;
    s.collective.members=ns.filter((_,i)=>m&(1<<i)).map(n=>n.id);
    ns.forEach((n,i)=>{n.allowed=!!(a&(1<<i));n.ops=(o&(1<<i))?["mod-int-v1"]:["fp32-v1"]});
    const wanted=ns.filter((_,i)=>(m&a&o&(1<<i))!==0).map(n=>n.id).sort(cmp);
    const b=bridge(s);eq(canon(b.binding.member_ids),canon(wanted));eq(canon(b.placement.nodes.map(n=>n.id)),canon(wanted));counts.membership++;
  }
  for(let n=0;n<=32;n++)for(let k=n===0?0:1;k<=Math.min(n,8);k++){
    const s=fixture(n,k),b=bridge(s),read=Array(8*n).fill(0),write=Array(16*k).fill(0);
    for(const t of b.binding.grants){for(let i=t.read_lo;i<t.read_hi;i++)read[i]++;for(let i=t.write_lo;i<t.write_hi;i++)write[i]++}
    eq(read.every(x=>x===1),true);eq(write.every(x=>x===1),true);
    eq(b.placement.jobs.reduce((v,j)=>v+j.input,0),8*n);eq(b.placement.jobs.reduce((v,j)=>v+j.output,0),16*k);counts.layout++;
  }
  let seed=20261207;function rand(n){seed^=seed<<13;seed^=seed>>>17;seed^=seed<<5;return (seed>>>0)%n}
  for(let i=0;i<256;i++){
    const n=1+rand(125000),k=1+rand(Math.min(n,8)),s=fixture(n,k);
    s.catalog.nodes.forEach(q=>{q.allowed=rand(4)!==0;q.zone=rand(4)===0?"foreign":"lab";q.until=rand(4)===0?19:20});
    s.collective.kinds=s.collective.kinds.filter(()=>rand(3)!==0);
    const b=bridge(s),p=b.placement;
    // Independent direct selection and arithmetic oracle.
    const want=s.catalog.nodes.filter(q=>q.allowed&&q.zone==="lab"&&q.until>=20&&q.ops.indexOf("mod-int-v1")>=0&&s.collective.kinds.indexOf(q.kind)>=0).map(q=>q.id).sort(cmp);
    eq(canon(p.nodes.map(q=>q.id)),canon(want));
    eq(p.snapshot,s.catalog.revision);eq(p.contract,s.field.contract);eq(p.execution,s.field.execution);eq(p.budget,s.field.budget);
    for(let j=0;j<k;j++){
      const sh=s.partition.shards[j],job=p.jobs[j];
      eq(job.input,8*sh.hi-8*sh.lo);eq(job.output,16);eq(job.mem,1);eq(job.op,"mod-int-v1");
    }
    eq(p.links.length,s.catalog.links.filter(l=>want.includes(l.src==="hub"?l.dst:l.src)).length);
    eq(verify(s,b),true);counts.projection++;
    const shuffled=copy(s);shuffled.catalog.nodes.reverse();shuffled.catalog.nodes.forEach(q=>q.ops.reverse());shuffled.catalog.links.reverse();shuffled.collective.members.reverse();shuffled.collective.kinds.reverse();shuffled.address.grants.reverse();
    eq(canon(bridge(shuffled)),canon(b));counts.ordering++;
  }
  const s=fixture(),base=bridge(s);
  const boundary=bridge(fixture(125000,1));eq(boundary.placement.jobs[0].input,1000000);eq(boundary.placement.jobs[0].mem,1);counts.projection++;
  const denied=copy(s);denied.catalog.links[0].allowed=false;const d=bridge(denied);eq(d.placement.links.find(l=>l.src==="hub"&&l.dst==="gpu").allowed,false);counts.projection++;
  for(const mutate of [
    q=>q.binding.epoch++,q=>q.binding.field_id="other",q=>q.binding.policy="other",q=>q.binding.partition_revision++,
    q=>q.binding.r=2,q=>q.binding.n++,q=>q.binding.read_domain=q.binding.write_domain,q=>q.binding.grants[0].write_hi++,
    q=>q.binding.grants[0].allowed=false,q=>q.binding.source_subject="stale",q=>q.placement.jobs[0].input--,
    q=>q.placement.jobs[0].op="fp32-v1",q=>q.placement.nodes[0].mem++,q=>q.placement.nodes.pop(),
    q=>q.placement.links[0].allowed=false,q=>q.placement.links[0].bytes++,q=>q.placement.budget++,
    q=>q.placement.end++,q=>q.placement.snapshot="other",q=>q.placement.execution="other",q=>q.binding.extra=1
  ]){const q=copy(base);mutate(q);eq(verify(s,q),false);counts.tamper++}
  for(const mutate of [
    q=>q.field.epoch++,q=>q.field.execution="exec-2",q=>q.field.contract="other",q=>q.field.start=q.field.end,
    q=>q.partition.shards[0].hi++,q=>q.partition.shards[0].index=1,q=>q.partition.r=q.partition.m,q=>q.partition.n=125001,
    q=>q.collective.catalog_revision="stale",q=>q.collective.members.push("missing"),q=>q.collective.members.push(q.collective.members[0]),q=>q.collective.op="fp32-v1",
    q=>q.address.read_domain=q.address.write_domain,q=>q.address.read_bytes--,q=>q.address.write_bytes++,
    q=>q.address.grants[0].read_lo++,q=>q.address.grants[0].write_hi++,q=>q.address.grants[0].allowed=false,
    q=>q.address.grants[0].until=19,q=>q.address.grants[0].from=11,q=>q.address.grants.pop(),q=>q.address.grants[1]=q.address.grants[0],
    q=>q.catalog.nodes[0].allowed="true",q=>q.catalog.nodes.push(q.catalog.nodes[0]),q=>q.catalog.links.push(q.catalog.links[0]),
    q=>delete q.address.grants[0],q=>q.extra=true,q=>q.field.id="a\n"
  ]){const q=copy(s);mutate(q);let rejected=false;try{bridge(q)}catch(_){rejected=true}eq(rejected,true);counts.rejection++}
  for(const mutate of [
    q=>{q.field.epoch++;q.address.epoch++},
    q=>{q.field.execution="exec-2";q.partition.execution="exec-2";q.address.execution="exec-2"},
    q=>{q.catalog.revision="snap-2";q.collective.catalog_revision="snap-2"},
    q=>{q.field.policy="policy-2"},
    q=>{q.partition.r=2},
    q=>{q.partition.revision++},
    q=>{q.field.id="field-b";q.address.field_id="field-b"}
  ]){const q=copy(s);mutate(q);eq(verify(q,base),false);eq(verify(q,bridge(q)),true);counts.epoch++}
  return counts;
}

console.log(tests());
```

## 8. 驗證結果

| 類型 | 通過案例 |
| --- | ---: |
| 三節點成員／授權／能力位元組合窮舉 | 512 |
| 分片讀寫布局逐位元組覆蓋 | 229 |
| 直接選擇及布局算術 oracle、邊界與鏈路限制 | 258 |
| 無序來源列表反轉、正規表示不變性 | 256 |
| 投影及 binding 欄位篡改拒絕 | 21 |
| 非法來源、範圍、版本及權限拒絕 | 28 |
| 不同 epoch／執行／目錄／策略／分片版本拒絕舊產物 | 7 |
| 合計 | 1311 |

窮舉包含三個候選節點的成員選擇、授權及能力三組位元遮罩，共 512 組，與位元交集直接 oracle 一致。另測 n=0 至 32、合法片數不超過 8 的所有平衡布局；256 組固定種子來源及最大 125000 元素的單分片輸入（1000000 bytes）；不應丟掉鏈路拒絕標記；目錄及成員／grant 列表反轉不影響正規結果。篡改測試只是在可信來源固定前提下的重建比較，不是攻擊者同時控制來源、認證器及輸出的安全測試。案例可能重疊，不是上游編譯成功率或真實設備能力的量測。

## 9. 後續耦合、開放事項與下一輪

本輪自主選擇明示成員集合、固定資料布局、雙產物及保守重建比較。正式 adapter 前須先確認每個來源的公開授權、版本、原語及測試；為 EML-ADDR 建立實際資料域與 capability 檢查；為集合體與場語言建立版本化來源契約；為 NOVA 建立不改 canonical IR 的 lowering；為 MSSP 核定其介面而非假定已有整合。須比較直接 AIDCC-05 基線與四語義橋的功能一致性及成本，保留不支援、失敗與降級案例。現有 runtime 與其他倉庫未修改。

下一輪 AIDCC-07：推理成本與計算成本最佳化。以已分離的意圖、規劃、分片、放置、資料傳輸、計算、驗證及重試作成本帳本，研究何時智能退出能降低總成本、何時分散式配置反而較昂貴。應明確區分合成估計、實測延遲、費率與未知成本。

## 10. 來源與版本邊界

1. AIDCC-02：https://github.com/EveMissLab/EveComputeField/blob/b88eccb26aa27aee7811dae6c53a91eb5b0aefac/research/AIDCC/AIDCC-02.md
2. AIDCC-04：https://github.com/EveMissLab/EveComputeField/blob/2c22252eef585877e68c794e64f066972864baad/research/AIDCC/AIDCC-04.md
3. AIDCC-05：https://github.com/EveMissLab/EveComputeField/blob/5800d8249d36aeac7597f65156f0a479dfa73310/research/AIDCC/AIDCC-05.md
4. EveComputeField README（讀取 blob 11400fc50c2e9bb6bbf1dc17920e9a3e753c5946）：https://github.com/EveMissLab/EveComputeField
5. EML-NOVA-Compute README（讀取 blob 3ecdfc762b2a47f2d31678d8dcc679f30fd44280）：https://github.com/EveMissLab/EML-NOVA-Compute
6. 既有四語義研究的候選分工為設計參考；本篇不複製其他倉庫原始程式、未公開規格或私有資料。未核定獨立 canonical 來源者仍保留 UNRESOLVED_SOURCE。

**集合體決定哪些資源可以共同存在，定址決定它們有權觸及什麼，場語義決定這些關係如何持續；智能則在保留這三種約束的前提下，為問題構成計算世界。**
