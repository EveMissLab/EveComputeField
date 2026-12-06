# AIDCC-11｜最小可行原型與基準測試：原版 Go 計算場、實際子程序與負效能結果

- English: Minimum Viable Prototype and Empirical Benchmarking
- 研究單位：EveMissLab／一言諾科技有限公司
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：實際單機 Go DAG 與本機子程序原型驗收；非端到端 AI 或跨主機超級計算機
- Canonical source: research/AIDCC/AIDCC-11.md
- 父篇及上游來源固定提交：1a70691bdb1038111c7f326c46285c17c5151da3

## 摘要

AIDCC-00 至 10 建立意圖契約、推理退出、路由、分片、資源構成、語義橋、成本、證據、生命週期及能力重用的候選理論。本輪跨越合成 JavaScript 參考模型，直接使用 EveComputeField 原版 Go field 核心，建立受限整數前綴和的型別意圖准入、DAG 生成、串行／goroutine／本機獨立子程序執行及完整結果核對。以同一輸出規格比較直接迴圈、閉式公式及三種 DAG 路徑。49 組正反例及 105 筆測量通過，包含 84 次經 PID 核對的實際子程序執行。對本工作負載，沒有觀察到多進程相對於串行 DAG 的延遲優勢；直接公式顯著更快。保留此負結果作為動態路由的重要控制。尚未調用 LLM、GPU、真實雙主機、網路或 UFA。

## 1. 受限原型與源碼追溯

原型位於 `aidcc11/main.go`，不修改現有 Runtime。由於執行容器無法解析 github.com，經受權 GitHub 介面取得固定提交的核心來源，再在容器重建原始 bytes；逐檔 Git blob 雜湊與上游一致。

| 上游檔案 | Git blob SHA-1 |
| --- | --- |
| go.mod | 1c25d660f91154a26a8e1d2c283375cf07d9bcad |
| LICENSE | e684e77f77fb0e570287ab8cfa8f83a00ff9f474 |
| internal/field/spec.go | c6e122850559a02b2447f5874e6ca1a3010a5cd7 |
| internal/field/runtime.go | 501d7b671336de543047b2a39db51f40d7ccaaf4 |
| internal/field/state.go | 93d244cf41363d2570db0714e34106602a784d84 |

這是上游 field 核心的精確子集，不是完整倉庫 clone；未測試其全部控制服務、mTLS、狀態持久性或其他上游測試。離線包保留上游 MIT 授權。新原型直接 import `internal/field`，調用原有 `NewState`、`ExecuteRun` 及 `LocalExecutor`；子程序路徑透過新建固定 Executor adapter 接入，而非聲稱現有 Runtime 已有此 adapter。新程式維持固定原始碼 bytes，未以 gofmt 重寫測量版本。

## 2. 工作負載、正確性與准入

對已批准的型別契約 `(N,K,Mode)`，限制 $1\leq N\leq10^6$、$1\leq K\leq\min(4,N)$。候選與批准值須完全相等。令 $b_j=\lfloor jN/K\rfloor$，第 j 片回傳區間整數和：

$$
s_j=\sum_{x=b_j}^{b_{j+1}-1}x,\qquad S=\sum_{j=0}^{K-1}s_j=\frac{N(N-1)}{2}.
$$

分片邊界依 AIDCC-04 不交且完整覆蓋。所有整數及部分和非負且至多 499999500000，小於 binary64 的精確整數界 $2^{53}$，在原有 `sum` 運算語義與正確捨入下可保持精確。每條路徑均交付相同的 K 個局部和及全域和；共用 BigInt 等差級數 oracle 逐片及全域核對。直接迴圈與公式使用不同算術路徑；公式候選與 oracle 共享數學定理，不能把不同整數實作誤稱為獨立的數學規格。一次成功的核對不證明真實語義轉譯或外部工作者誠實。

准入是受信呼叫者提供批准契約的本機示例，並非完整 S/E/V/P/B/T 證據權威；沒有自然語言模型、簽章、動態授權、原子資源租約或完整成本路由。`auto` 只依已知工作負載固定選取 formula，不是學得的策略，也沒有經濟晉升生命週期。程序的 20 秒 context 是本地參考時限，不宣稱可強制終止任意後端；已取消或過期請求不發布結果。Runtime 的狀態是每次執行的新建隔離物件；驗證失敗不返回成功結果，不代表生產級持久交易已成立。

## 3. 五條計算路徑

| 路徑 | 實作與邊界 |
| --- | --- |
| loop | 每片直接 int64 累加 |
| formula | 由前綴閉式公式求每片 |
| field-serial | 原版 Go DAG，parallel=1 |
| field-parallel | 原版 Go DAG，parallel=K，以 goroutine 執行同層工作 |
| field-process | 原版 Go DAG、每片啟動同一可執行檔的固定 worker 子程序，JSON stdin/stdout；本地 result 節點聚合 |

子程序只接受有界非負整數 `sum` 輸入，回覆結果及 PID；父程序核對 PID 與實際啟動程序一致且不同於父 PID，並要求 K 個相異子程序 PID。使用 `exec.CommandContext` 而非 shell。此為受信同一二進位檔之程序間通訊，不是敵對 worker 沙盒、認證協定或任意 JSON 的安全解析器；輸入由受信父程序產生。PID 驗證不證明物理失效域獨立或一般運算的正確性。多進程仍位於同一容器、同一主機環境，不能稱為跨主機或 GPU 執行。

## 4. 執行環境、實驗程序與資料口徑

- Linux x86_64，kernel 6.18.64，AMD EPYC 9V74 80-Core Processor（宿主 CPU 型號，不代表本容器取得全部 80 核）。Go 1.23.2 linux/amd64；cgroup CPU 配額 400000/100000（相當於 4 核）、記憶體上限 4294967296 bytes；GOMAXPROCS=4。
- n=1000、100000、1000000，各 K=4；五條路徑每組先一次不計入統計的 warm-up，後 7 次測量，以 rep 循環輪替模式次序，共 105 筆。每次重新建立契約／DAG／狀態（非預編譯或 persistent worker benchmark）。
- 時間為單一已啟動父程序內 `check` 完整 elapsed time（含意圖准入、資料構造、NewState、ExecuteRun、子程序啟動與 JSON、oracle 核對等適用階段）；不含 Go 建置、父程序啟動、計時外主動 GC、MemStats 讀取及收據輸出。測量前執行 GC。沒有細分各階段時間，因此不能把差距完全歸因於某一階段。
- parent_alloc_bytes 是父 Go 程序 `TotalAlloc` 差值（累計 heap 配置量），不是峰值 RAM、常駐記憶體或父子程序總配置。子程序 CPU ns 為已等待退出的子程序 user+system CPU time 總和，可能大於 elapsed time；未測父 CPU time 或完整能源。
- wire_bytes 為子程序 JSON 輸入及輸出 bytes 總和，不是網路流量或帶寬。105 筆均核對正確總和，程序路徑另核對四個相異 PID；未在公開收據保存實際 PID 值。

## 5. 實測結果（毫秒，七次樣本中位數）

| N | loop | formula | field-serial | field-parallel | field-process |
| ---: | ---: | ---: | ---: | ---: | ---: |
| 1000 | 0.005749 | 0.005128 | 0.287570 | 0.246449 | 2.334107 |
| 100000 | 0.062042 | 0.005939 | 20.571715 | 18.580589 | 37.081641 |
| 1000000 | 0.574640 | 0.007071 | 197.191565 | 202.293594 | 301.621312 |

百萬元素時，三條 DAG 路徑的實測最小至最大延遲分別為 164.859894–225.748607 ms（串行）、183.632858–231.831523 ms（平行）、263.149388–323.405624 ms（子程序）；7 次樣本不足以作穩健的尾延遲或一般化推論。子程序中位數為串行 DAG 的約 1.530 倍；其他兩個尺寸約 8.117、1.803 倍。平行 DAG 在前兩個尺寸的中位數較低，但最大尺寸為串行的約 1.026 倍；沒有穩定加速結論，也未進行統計顯著性檢定。

百萬元素的主程序累計 heap 配置量中位數：loop/formula 各 816 bytes、串行 53513776 bytes、平行 70291176 bytes、多進程 85812432 bytes。多進程每次 JSON 傳輸中位數 6889028 bytes，子程序 CPU 時間總和中位數 226.753 ms。這些是單次環境量測，不能換算通用資源效率、API 費用、電力或商業報酬。原始 105 筆資料位於 `aidcc11/benchmark.json`；每列欄位順序由其 fields 陣列明示，保留所有測量，包括較慢與較快結果。

**負結果及路由意涵：** 對具有封閉公式的這類求和，直接採公式更合理。分片列舉、JSON 序列化、規格雜湊、排程及程序啟動等成本可能掩蓋平行收益；本輪未做階段消融，不能量化各因素貢獻。這支持以同口徑成本實驗決定路由的研究必要性，但不證明 AIDCC 一定比其他系統更省成本。未測量模型推理，不能給出 AI Token 節省、推理加速或真實成本交叉點。閉式公式時間非常短，定時器及控制開銷可能占很大比例。

## 6. 驗收與可重播

| 驗收 | 結果 |
| --- | --- |
| 固定上游五個 blob 校驗 | PASS 5/5 |
| Go 編譯（本機、GOPROXY=off） | PASS |
| Go vet（本原型及 core field 子集） | PASS |
| 6 尺寸 × 6 路徑（含 auto） | PASS 36/36 |
| 非法模式、尺寸、意圖、錯值、缺片、取消、未註冊後端／非法算子等負控制 | PASS 13/13 |
| 基準測量及逐片、全域 oracle | PASS 105/105 |
| 基準子程序 PID 與數量核對 | PASS，21 次多進程計畫、84 個子程序 |
| 完整 AI→契約→動態資源組織 | NOT_RUN |
| 真正兩台主機／mTLS 遠端 Worker | NOT_RUN |
| 物理 GPU／異質後端 | NOT_RUN |
| 真實成本、功耗及一般負載加速 | NOT_RUN |

原型已在 Linux 本機實際執行；以下命令可由倉庫根目錄或離線包根目錄重播（Go 1.23+；Windows 請使用 .exe 檔名）：

```bash
go build -o aidcc11 ./research/AIDCC/aidcc11
./aidcc11 selftest
./aidcc11 bench > replay-benchmark.jsonl
```

原始測量收據採 JSON 陣列封裝；重播 stdout 每行為相同欄位順序的 JSON array，便於重新分組比較，但不要求時間或記憶體數據逐位一致。不得把測量環境的數字當成其他設備的預期性能。源碼及證據雜湊：

| 檔案 | SHA-256 |
| --- | --- |
| aidcc11/main.go | c893f10ed719f9c569a8ef92d46654ee1d4e3c2343e350a22f85802e034560ac |
| aidcc11/benchmark.json | 4320136a24076196ad6dba955edb52ce7b9e0223b6b9ed09c2a8daf7f656eacc |

`aidcc11/selftest.json` 保存正反例測試摘要。49 組為獨立命名測試計數，不是上游完整測試套件，也不是全部狀態空間；105 筆為本次基準測量，不含 warm-up 或額外自測執行。資料重新整理時由獨立 Python 程式核對每組 7 筆、所有全域和、子程序數量及收據欄位約束；表中數值由原始測量計算。

## 7. 尚未閉合與下一輪

本輪自主選擇前綴和作為負效能控制，並採原版 Go field 核心加本機子程序 adapter；沒有變更上游核心，也未整合 AIDCC-01 至 10 全部實作。原型不是任意程式執行服務，不可開放未授權輸入或外部節點。未取得真實雙主機、GPU、模型 API、可靠終止證明、租約原子保留、完整證據及成本收據；這些保持 NOT_RUN。下一輪 AIDCC-12 將逐項稽核 00–11、建立已驗證／未驗證界線與工程驗收路線，評估何時值得進入後續完整實作，並把較昂貴、可平行且驗證成本較低的合適工作負載、暖態 DAG／常駐程序、跨主機與異質後端列為未來有條件的驗收項。

**計算架構真正的價值，不在於證明每一次都應該聚合算力，而在於能用證據區分何時值得構成一台計算機，以及何時根本不必構成它。**
