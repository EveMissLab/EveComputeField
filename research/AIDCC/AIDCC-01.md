# AIDCC-01｜推理與計算的本質區分及退出判準

- English: Operational Separation of Reasoning and Computing, and Criteria for Model Withdrawal
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1.1
- 狀態：條件式理論與有限門檻模型驗證；非已整合 runtime
- Canonical source: research/AIDCC/AIDCC-01.md
- 父篇：AIDCC-00，commit ac72242b11f6155ddae257da4aa0c12f474850fc，blob b49e78b180e4f1df196f2580d0a6722a7fb7cea0

## 摘要

AIDCC-00 提出 AI 可在意圖轉譯後退出計算。本篇將該假說收斂為一個可驗證的操作性判準：退出不取決於計算有多簡單，而取決於任務語義、演算法、驗證、授權、資源與停止控制是否充分閉合。建立六維三值門檻、條件式語義保真命題及有限狀態退出協議，區分無模型執行與無模型規劃，並提出重新激發及不得重新激發的事件分類。本篇附可重播的 729 組門檻真值窮舉；該測試只驗證決策邏輯，不是對真實模型、資源或安全性的驗證。

## 1. 操作性定義

在本系列，推理（R）是生成、選擇、修訂語義、假設、策略或契約的模型活動；計算（C/D）是執行一個預先限定的可執行契約。這是控制責任區分，不是本體二分：模型推理在物理上也是計算，傳統搜尋、SAT/SMT、規則推理與定理證明器亦可作為契約式後端。隨機演算法、迭代求解及非確定排程不因其非確定性而變成 R。

區分三個範圍：

- W0：無模型參與。以既有可信契約直接執行，無需模型規劃、執行監控或結果解說。
- W1：模型完成規劃後退出。從契約准入到結果驗證，模型呼叫數為零；末端可選擇模型解說，但不改寫驗證結果。
- W2：有界重新介入。計算期間因未解決的語義或策略問題停止當前計畫，模型在有限預算內提出新版本，經重新准入後再執行。

W0/W1/W2 描述模型參與生命週期，不取代 AIDCC-00 的 R/C/D/H/A 路由模式。W1 可用於 C 或 D；W2 通常屬 H。模型退出不等於控制面退出、停止稽核或免除人類授權。

## 2. 任務的六維判準

令 $q$ 為候選契約，$s$ 為目前環境與證據，$p$ 為政策，$b$ 為有限預算。定義六個門檻 $g_j(q,s,p,b)$，各取三值集合 $\{P,F,U\}$；P 為具有足夠範圍及版本的通過證據，F 為已有反證或違規，U 為未知或證據不足。

| 門檻 | 名稱 | 通過所需的證據 |
| --- | --- | --- |
| S | Semantic adequacy | 意圖已形成可接受的輸出關係；歧義已消除或經授權明示 |
| E | Executability | 演算法存在且型別、前置條件、精度及後端能力相容 |
| V | Verifiability | 預先固定的驗證契約可實際執行，且證據強度符合任務 |
| P | Permission | 資料、節點、運算子、租約及支出具有有效授權 |
| B | Budget | 具有可執行的時間、記憶體及成本上限與可行配置 |
| T | Termination control | 可終止、取消、失敗回報；重試與介入均受外部控制器限制 |

B=P 不是預言必能在期限內成功，T=P 也不是宣稱任意程式可被證明終止。首版只允許純有界運算或已審查且可強制停止的工作負載；逾時輸出 UNKNOWN，不假造結果。

退出准入函數定義為：

$$
W(q,s,p,b)=1\quad\Longleftrightarrow\quad
\bigwedge_{j\in\{S,E,V,P,B,T\}}(g_j=P).
$$

其他情況一律 $W=0$。其中門檻名稱 P 與值 P 由欄位位置區分。退出是對目前契約與狀態的判定，不是對問題永久分類。任一證據失效須重新檢查。

## 3. 意圖保真與計算正確性

令 $\mathcal I(x)$ 是使用者意圖對輸入 $x$ 所允許的輸出集合；$\mathcal Q(x)$ 是經確認契約所允許的輸出集合。二者可容許多個等效結果，例如同值最優解或在明定誤差內的數值解。

語義保真條件為：

$$
\forall x\in X,\qquad \mathcal Q(x)\subseteq\mathcal I(x).
$$

計算驗證器 $V_q(x,y,e)$ 接收輸入、輸出與證據。若其在聲明的前提與信任基礎下可靠，則：

$$
V_q(x,y,e)=P\quad\Longrightarrow\quad y\in\mathcal Q(x).
$$

**定理 01-A（條件式退出保真）**：若語義保真成立、輸入位於契約域、執行結果由可靠驗證器接受，且全部相關政策及證據仍有效，則返回的結果符合原始意圖在該契約域內的輸出關係。

證明：驗證接受推出 $y\in\mathcal Q(x)$；由集合包含推出 $y\in\mathcal I(x)$。其餘條件確保此推導適用於指定輸入及執行版本。證畢。

此定理是條件式且不保證存在結果、求解必然完成、意圖自動可形式化或所有門檻可被決定。S 的證據不能由 E 或 V 取代。如果自然語言仍有多義，應取得明確接受的解釋或限定任務，不可由模型自評分數宣稱集合包含已被證明。

相關工作：CompCert 的語義保存將已形式化的來源程式與目標程式行為連結，不能單獨保證自然語言需求正確；proof-carrying code 則把可機器檢查的證明與事先規定的安全政策連結。兩者提供可借用的設計原則，不是 AIDCC 已完成之能力。

## 4. 語義錯誤反例與閉合層次

反例 CE-01：意圖要求計算整數 1 至 10（含端點）之和。生成的契約誤定義為半開區間 [1,10)，執行器與獨立 oracle 都依錯誤契約得到 45。正確意圖答案為 55。此時 V 可相對於錯誤契約通過，S 卻失敗。增加節點、重算與雜湊不能修復語義缺口。

反例 CE-02：意圖要求最短路徑，圖含負權邊但無負環；契約選用一般不重新開啟已確定節點的 Dijkstra。圖邊 s→a=2、s→b=5、b→a=-4；該演算法可能給出 a=2，正確值為 1。即使 S 已明確，E 仍不成立，不能以多次運行代替前置條件檢查。

反例 CE-03：驗證器只檢查回傳的因數乘積等於原數，卻未檢查各因數皆為質數。要求完全質因數分解 12 時，[4,3] 通過乘積檢查，但非合格輸出。V 的證據範圍不足。

反例 CE-04：某個問題可分解為大量完全獨立的工作，但唯一候選遠端 Worker 無資料存取授權。D 路由不准入；可考慮合法本機 C，否則 A。不能因演算法可執行而跨越 P。

反例 CE-05：任意外部程式可能在停止請求後繼續產生副作用。即使有 snapshot，亦不代表副作用回滾。T 未知，不適用首版退出。

反例 CE-06：有完整演算法與理論證書，但工作量超過時限，B 不通過。應換合法計畫、縮小已授權範圍或回報未完成；不能用較弱驗證冒充同一交付。

這六例分別揭示六門檻的設計動機；不主張它們在所有模型中邏輯獨立，也不主張此六維對真實世界的所有風險充分。

## 5. 任務分類與路由示例

| 任務 | 候選路由／參與 | 判準 |
| --- | --- | --- |
| 固定整數運算、已核准公式 | C/W0 | 無需推理，但仍需輸入與溢位規格 |
| 公開區間的指定純謂詞計數 | C 或 D/W1 | 全域覆蓋、分片合併及獨立驗證；D 需另行符合資源成本 |
| 形式命題的已核准證明檢查 | C/W0 | 固定形式命題、可信 kernel、證據可檢查 |
| 已定義目標但未知演算法 | R/H | E 未閉合；可探索，不准直接執行任意生成程式 |
| Monte Carlo 估計 | C 或 D/W1 | 固定分布、種子策略、誤差及信心水準；不可稱精確真值 |
| 創建新的研究假說 | R/H | 原始探索無充分機器驗證時，不標 VERIFIED；可轉為可檢查子問題 |
| 含歧義的高影響操作 | A，必要時澄清 | S/P 不足，不猜測或擴權 |
| 資源租約撤銷或驗證器失效 | 停止或 A | 先隔離結果並撤回執行許可，再依授權重新規劃 |

「需要推理」不是永久標籤。可重用的已審查契約能將未來同類任務由 W2 變成 W1 或 W0；版本、輸入域與驗證證據必須仍適用。相反，任務環境改變可使既有 W0 失效。

## 6. 退出、重新激發與停止的協議

建議狀態序列為 PROPOSED → ADMITTED → RUNNING → VERIFIED；終止分支包括 REJECTED、UNKNOWN、CANCELLED。可在 VERIFIED 前使用獨立 verification stage，而不新增 AIDCC-00 的持久狀態列舉。只有六門檻全通過才能以模型退出方式 ADMITTED。執行中不使用模型作為唯一監視器，租約、資源、驗證及停止指令由外部控制器處理。

事件分級：

- M0：正常執行、重複純回覆、可確定性重試。按已固定策略處理，不呼叫模型。
- M1：後端失聯、超時、已知精度不符。先停止受影響的工作；允許已審查的等價替代計畫重新准入，未必需要模型。
- M2：新反例、契約前提不成立、找不到等價替代。封存不合格結果，若允許且剩餘預算足夠，再呼叫模型提出修訂。
- M3：意圖需要新價值判斷、授權撤銷、資料政策拒絕或不可消除的高風險。停止相應工作，必要時提交有權裁決者；不得用模型重推理繞過限制。

每次重規劃建立新 contract version、驗證契約與 execution ID，保留父版本和失敗原因。相同純任務的安全重試保留 idempotency key，不重複計入邏輯任務完成量。舊結果只有在版本相容及證據適用時才能復用。禁止為取得 PASS 而事後降低驗證門檻。

## 7. 有限狀態退出與介入上界

定義剩餘模型介入額度 $r\in\mathbb N$。凡 M2 導致重新呼叫模型時，外部控制器先原子保留一個額度並遞減；額度為零則結束或 UNKNOWN。無模型的重試另有獨立上限 $k$，不得偷偷重置 $r$。外層總時限 $d$ 採單調時鐘控制。

**命題 01-B（有界介入）**：在不允許額度重新補充、每次模型呼叫都先消耗一個非負整數額度的假設下，模型重新介入次數最多為初始額度 $r_0$。同理，受同一固定重試計數器管理的重試次數不超過 $k_0$。

證明：每次重新介入將非負整數 $r$ 減一，不可發生於零，因此其次數不超過 $r_0$。重試同理。證畢。

此命題不保證操作系統成功終止任意遠端程序；不保證網路訊息立即送達。對不可取消的外部資源，控制面只能回報停止已請求、實際狀態未知，並拒絕後續准入，不能宣稱物理執行已停止。未實作租約或強制上限的後端，不符合首版門檻。

## 8. 研究級門檻驗證

修訂 v0.1.1：拒絕稀疏陣列、非陣列及非布林 true 的授權；原 v0.1 保留於 Git 歷史（5a5cebd90f00ecd50dd36e21b6c155dc0aba12c0）。

以下程式以 Node.js 內建 assert 驗證六維三值模型。單純遍歷所有 $3^6=729$ 組門檻狀態，對照獨立的失敗／未知數量判定，並測試單一門檻 F/U、非法輸入、事件分流以及重新介入額度。無外部套件、資料、網路或模型。

    const assert = require("node:assert/strict");
    const values = ["P", "F", "U"];
    function exitGate(g) {
      return Array.isArray(g) && g.length === 6 &&
        Array.from({length:6}, (_,i) => i).every(i =>
          Object.prototype.hasOwnProperty.call(g,i) && g[i] === "P");
    }
    let admitted = 0, denied = 0;
    for (let n = 0; n < 729; n++) {
      let z = n;
      const g = Array.from({length:6}, () => {
        const v = values[z % 3];
        z = Math.floor(z / 3);
        return v;
      });
      const oracle = g.filter(v => v === "F").length === 0 &&
                     g.filter(v => v === "U").length === 0;
      assert.equal(exitGate(g), oracle);
      if (exitGate(g)) admitted++; else denied++;
    }
    assert.equal(admitted, 1);
    assert.equal(denied, 728);
    for (let i = 0; i < 6; i++) {
      for (const v of ["F", "U"]) {
        const g = Array(6).fill("P");
        g[i] = v;
        assert.equal(exitGate(g), false);
      }
    }
    for (const g of [[], Array(5).fill("P"), Array(7).fill("P"),
      ["P","P","P","P","P",null], ["P","P","P","P","P","X"], null, Array(6),
      ["P","P","P","P","P",,], {length:6}])
      assert.equal(exitGate(g), false);
    function eventRoute(event, r, authorized) {
      if (!Number.isSafeInteger(r) || r < 0) return "STOP";
      if (authorized !== true || event === "M3") return "STOP";
      if (event === "M0") return "FIXED";
      if (event === "M1") return "READMIT";
      if (event === "M2" && r > 0) return "REASON";
      return "STOP";
    }
    const expected = {
      M0:["FIXED","FIXED"], M1:["READMIT","READMIT"],
      M2:["STOP","REASON"], M3:["STOP","STOP"],
      X:["STOP","STOP"]
    };
    for (const e of Object.keys(expected))
      for (const r of [0,1])
        for (const a of [false,true])
          assert.equal(eventRoute(e,r,a), a ? expected[e][r] : "STOP");
    for (const [r,a] of [[-1,true],[0.5,true],[Infinity,true],
      [1,"true"],[1,1],[1,undefined]])
      assert.equal(eventRoute("M2",r,a), "STOP");
    for (const r0 of [0,1,2,10]) {
      let r = r0, calls = 0;
      while (eventRoute("M2", r, true) === "REASON") {
        r--; calls++;
      }
      assert.equal(calls, r0);
      assert.equal(r, 0);
    }
    console.log({admitted,denied,isolatedGateCases:12,
      malformedGateCases:9,eventCases:20,malformedEventCases:6,budgetCases:4});

本輪以 JavaScript 同邏輯重播（內建 assert 以等值斷言替代，非逐字 Node 執行），結果為 admitted=1、denied=728；以下所有分組案例通過。本輪驗收只涵蓋這個有限決策模型：729 組門檻、12 組單點阻斷、9 組格式異常、20 組事件／授權／額度組合、6 組事件格式異常、4 組介入額度，共 780 個分組案例（單點阻斷與窮舉有重疊，不是 771 個獨立狀態）。預期一組六門檻全通過、728 組拒絕。此模型未實作門檻的證據產生，也未實作並行原子保留、租約、強制取消或完整編譯器。

## 9. 可反駁的後續實驗

AIDCC-03 與 11 應測量模型退出後的模型呼叫數、錯誤准入率、錯誤拒絕率、語義缺口、證據強度、端到端成本、延遲及重新介入率。對固定標註的案例集，錯誤准入是本應禁止退出卻被允許，錯誤拒絕是本可安全退出卻被拒絕；真值標註須由獨立規格、oracle 或有權審查者決定。未能確定真值的案例單獨計數，不混入任一成功率分母。

保留負控制：錯誤區間、非法運算子、負權圖、無效證書、撤銷租約、超出資源配額、無法取消的後端。計算路徑相對於同輸入、同輸出與同驗證要求的基準比較，不以 token 減少直接推論總成本下降。若語義錯誤率上升、驗證無法滿足或外部執行成本抵銷節省，P1/P2 的適用範圍必須收縮。

## 10. 下一輪與研究邊界

本輪建立的是保守的充分候選門檻，而非通用可判定性定理。尚未證明每一個 gate 的實作可靠、自然語言意圖可以完全形式化、或大規模分散運算能提升速度。有限真值窮舉不等同真實模型準確率，條件式定理不替代其前提驗證。

AIDCC-02 將建立具型別的意圖契約與證據結構，將六個門檻所需的證據、來源、版本、有效期限、拒絕原因和未閉合欄位顯式化，對應 EveComputeField 的 DAG／純運算邊界。暫不修改 runtime、整合其他倉庫、開放不可信遠端節點或新增硬體採購。

## 11. 參考與追溯

1. AIDCC-00，https://github.com/EveMissLab/EveComputeField/blob/ac72242b11f6155ddae257da4aa0c12f474850fc/research/AIDCC/AIDCC-00.md
2. CompCert C manual, Semantic preservation, https://compcert.org/man/manual001.html
3. Necula, G. C. & Lee, P. (1996). Safe Kernel Extensions Without Run-Time Checking, OSDI. https://static.usenix.org/publications/library/proceedings/osdi96/full_papers/necula/html/osdi.html

**智能退出不是放棄控制，而是將仍需智能判斷的部分與已可交由可信契約執行的部分分離。**
