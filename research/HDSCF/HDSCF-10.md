# HDSCF-10｜分階段工程原型與效能基準：本機質數搜尋、完整驗證及失效重構

- English: Staged Engineering Prototype and Benchmark — Local Prime Search, Complete Verification and Failure Reconstitution
- 作者：Neo.K｜EveMissLab（人機協作研究）
- 日期：2026-12-07（Asia/Taipei）
- 版本：v0.1
- 狀態：E2 本機實際 CPU 工程證據；非跨主機、GPU 或生產聯邦驗收
- Canonical source: research/HDSCF/HDSCF-10.md
- 父篇：HDSCF-09，commit 3c00a15074a3b0fdbc8b746c7e117c7ce3bb7f3b，blob 55bf41a580d04d743375d3fecd17b4f8bd99ba2e

## 摘要

本篇首次在 HDSCF 系列中實際編譯並執行獨立 Go 本機原型，選擇完整質數位圖作為非單純閉式前綴和的可分片工作負載。比較直接篩法、串行分段篩、四 goroutine 分段篩、四冷啟動子程序與四常駐子程序。以獨立 Euler 線性篩產生完整參考位圖，每筆測量逐位元組比對全部結果，並計算質數數目、總和與 SHA-256。固定兩尺寸、每模式 30 筆、每輪隨機順序；修正版 300 筆均通過，另保留首輪 300 筆開發測量。實際注入子程序於計算後、回覆前退出的故障，從磁碟讀回第一片、重新驗證並在新世代完成其餘七片。四百萬整數的同程序平行分片快於本輪直接篩法基線；本機跨程序 IPC 模式仍較慢。此證據不支持全球聯邦、模型自主規劃、通用加速或經濟收益已成立。

## 1. 預定協議與工作負載

工作契約：對半開區間 [0,N) 交付 N bytes 完整位圖，0 表示質數，1 表示合數或小於 2；按索引輸出，另交付質數數量及總和。完整位圖不得降級為只核對計數或摘要。N 固定為 1,000,000 與 4,000,000；八個邏輯分片、最多四個工作者。分片 j 為

$$
I_j=[\lfloor jN/8\rfloor,\lfloor(j+1)N/8\rfloor),\quad j=0,\ldots,7.
$$

各片唯一覆蓋原區間。篩法由所有不大於平方根的質數標記倍數；每片對質數 p 自 max(p², ceil(lo/p)p) 開始標記，並排除 0、1。合數必有不大於其平方根的質因數，質數不會被較小質數的倍數標記。因此在整數運算無溢位、基礎質數完整且區間正確的前提下，分段位圖與原始 Eratosthenes 篩的數學語義相同。所有實際 N 遠低於 int64 溢位界。參考實作採 Euler 線性篩，並非由分段結果重建。兩者仍可能存在共同規格或實作錯誤；未機械形式驗證 Go 編譯器。SHA-256 只作收據及檔案身份，不取代每筆完整 bytes.Equal。

protocol.json 於首次測量前寫入固定測試計畫，沒有外部時間戳或獨立預註冊。首輪後修正成果重用接口，保持五模式、兩尺寸、30 筆、種子及驗證口徑不變，重新執行全部 300 筆。首輪全數資料與源碼另存 pilot/；不挑選兩輪中較佳數值。正文統一使用修正版資料。

## 2. 本機原型、基準與量測責任

| 模式 | 計算方式 | 生命週期 |
| --- | --- | --- |
| direct | 單程序直接 Eratosthenes 篩 | 合理直接基線，非全世界最佳篩法 |
| serial | 八片依序執行分段篩 | 相同分段核心之串行基線 |
| parallel | 四 goroutine 分派八片 | 同程序、共享本機記憶體 |
| cold | 四子程序，每程序兩片 | 每筆含程序啟動、IPC、Wait 及關閉 |
| warm | 四常駐子程序，每程序兩片 | 跨樣本重用，池建立／關閉另列 |

所有模式採同一輸出與驗證責任，分片模式額外核對 execution、epoch、attempt、範圍、唯一覆蓋及完整組裝。Gob 僅走本機 stdin/stdout pipe。固定受信 worker 二進位不提供任意程式派送。此為 HDSCF-01/06/07 的受限工程投影；沒有直接接入 04 通用求解器、05 原子交易或 08 LLM 路由，分配策略是事前寫定，不是 AI 自動發現的最佳拓撲。

每尺寸先生成獨立參考、測量建置時間，建立 warm 池，各模式一次初始 warm-up（不列正式樣本）；固定 seed 20261207，於每個 repetition 對五模式隨機排列，逐筆順序執行。所有正式樣本包含計畫構造、實際計算、全量驗證、統計與 digest，cold 另包含啟動與 Wait；warm 的建立／關閉及參考建置另列。工作階段含其內部 IPC、編解碼及程序等待；不是純核心時間。ParentCPU 是本程序 user+system 增量；WorkerCPU 是子程序每次 segment 周邊 rusage 增量和，不包含全部子程序 startup/cleanup 或閒置成本；不可稱為整個系統 CPU 或能耗。Wire 是實際計數的雙向本機 Gob 字節，不是 WAN 流量。未量測峰值 RAM、功率、外部資源費、CPU 拓撲或統計顯著性。每模式 30 筆為同一容器的重複測量，不是 30 個獨立硬體樣本。p95 採 inclusive 線性插值。

環境：Go 1.23.2 linux/amd64，Linux 6.18.64，AMD EPYC 9V74；容器 CPU affinity 可見 5 個邏輯 CPU、cgroup cpu.max=400000 100000（約四核配額）、memory.max=4294967296；父程序 GOMAXPROCS=4。未發現 /dev/nvidia* 或 /dev/dri/*。只有一個本機容器，實體宿主身份未獨立核定。離線編譯使用 GOTOOLCHAIN=local、GOPROXY=off、GOSUMDB=off；go build 及 go vet 兩輪通過。沒有真實模型、付費服務、第二主機或 GPU 測試。

## 3. 修正版正式結果（300 筆）

時間單位 ms。各模式全部 30 筆通過，原始逐筆資料保留；階段各自取中位數，不能假設階段中位數之和等於總中位數。

| N | 模式 | 總時間中位 | p95 | Work 中位 | Verify 中位 |
| ---: | --- | ---: | ---: | ---: | ---: |
| 1000000 | direct | 2.5307 | 3.4363 | 1.2103 | 1.2304 |
| 1000000 | serial | 3.0576 | 6.8192 | 1.3284 | 1.5280 |
| 1000000 | parallel | 2.5606 | 3.6858 | 1.0048 | 1.4764 |
| 1000000 | cold | 6.8835 | 10.9886 | 2.7835 | 1.8594 |
| 1000000 | warm | 3.6302 | 5.3173 | 1.9117 | 1.6649 |
| 4000000 | direct | 9.9924 | 14.2739 | 4.9924 | 4.9649 |
| 4000000 | serial | 11.5282 | 14.1673 | 5.2087 | 6.0221 |
| 4000000 | parallel | 8.7050 | 10.3392 | 2.4804 | 5.8825 |
| 4000000 | cold | 16.4295 | 22.1610 | 7.0400 | 6.4092 |
| 4000000 | warm | 12.7170 | 18.6032 | 5.5435 | 6.7856 |

N=1,000,000 時，parallel 相對 serial 的總時間中位數比約 1.19 倍加速，但相對 direct 約 0.99 倍，未取得優勢。N=4,000,000 時，parallel 相對 serial 約 1.32 倍、相對 direct 約 1.15 倍；計算階段加速被組裝、驗證等共同成本壓縮。cold、warm 相對 direct 均較慢；4M 的 cold 約為 direct 的 1.64 倍時間，warm 約 1.27 倍。這只是指定樣本中位數比較，非普遍速度保證。warm 相較 cold 有局部延遲優勢，但未包含完整 pool lifetime 或閒置成本，且仍不勝 direct。1M/4M warm IPC 中位數為 1,001,082 / 4,001,082 bytes，cold 為 1,002,002 / 4,002,002 bytes。每筆完整回傳位圖使通信與驗證不可忽略。

| N | 質數數目 | 質數總和 | 參考建置 ms | warm 池建立／關閉 ms |
| ---: | ---: | ---: | ---: | ---: |
| 1000000 | 78498 | 37550402023 | 7.779878 | 1.075869 / 2.140651 |
| 4000000 | 283146 | 544501644261 | 27.399211 | 1.353977 / 1.860219 |

池建立為程序 Start 迴圈的時間，非 ready handshake；初始 warm-up 才確認所有 worker 可工作。若新問題的參考資料未預先存在，需另計建置；不把驗證 oracle 免費化。全量 oracle 的成本可能比求解本身更高，不能從本例推出分散式驗證更經濟。原 AIDCC-12 前綴和的直接公式勝過 DAG／多進程負控制仍成立；本例不以較弱輸出換取速度，也不聲稱 direct 是最佳可用 prime sieve。

## 4. 真實本機子程序故障與成果重用

本輪受信子程序在收到 fault-1:1、完成該分片計算之後、編碼回覆之前實際 os.Exit(17)。此前 fault-1:0 的 125000 bytes 已完整核對並寫入檔案，File.Sync 與 Close 成功。控制器收到缺失回覆，核對 exit code 17，對舊兩個直接子程序 Wait；不把未知的故障片計作已驗證。故障與 reap 約 0.697009 ms；checkpoint 寫入及 sync 約 1.493348 ms（單次觀測）。新世代 fault-2：新四程序計算七片，舊片的檔案 bytes 與舊受信收據、固定語義及參考位圖核對，經專門 recoverOutput 採用；自新池建立後至組裝及 Wait 約 4.565871 ms。不同計時邊界不可相加為完整故障恢復延遲。重構結果 count=78498、sum=37550402023、SHA-256=af41676f4160539650d79092e2c0330f26e536ad2288b5f3e6d012bfed80f5b7，與完整本機基準一致。

初次原型將核驗後的舊成果投影成新 Reply，雖數值正確，卻混淆新執行身份與成果來源。修正版改用獨立 recoverOutput 路徑，舊收據不改寫，驗證跨世代 artifact 後才複製位圖；七個新 Reply 必須符合當期各自身份。首輪原型及收據保留為 pilot/，不得當作完整跨世代語義保真實作。修正版實際通過八項拒絕控制：舊世代收據、重複片、缺片、fresh 位圖錯值、錯範圍、artifact 錯值、artifact 截斷及錯 artifact 身份。兩世代所有本輪直接子程序已 Wait；這不證明任意後端無殘留程序或外部作用。本輪 worker 不衍生其他程序。磁碟文件保存的是位圖、身份資料仍由存活的控制器保持；沒有測試控制器崩潰、目錄 fsync、完整持久 journal 或真實跨域權威。收據中 adopted_job 僅記錄新世代義務，不是偽造的新 worker 收據。新世代尚未實際實現資源交易／grant 及通用 ADOPT 權利核對。

## 5. 工程驗收與反證總帳

| Gate | 本輪狀態 |
| --- | --- |
| E2-local | PASS_IN_SCOPE：真實 CPU、分片、全量驗證、IPC、受控子程序退出 |
| G1 ExecutionEnvelope | PARTIAL：本機 job/attempt 繫結；完整跨域全鏈未實作 |
| G2 持久資源交易及 fencing | NOT_RUN：只測直接子程序退出與 Wait、局部檔案 Sync |
| G3 基準與成本 | PARTIAL：五模式、兩尺寸、每組30筆；未量測能源、實際費用及完整 RAM |
| G4 真實模型 | NOT_RUN |
| G5 授權雙實體主機 | NOT_RUN |
| G6 物理 GPU／異質精度 | NOT_RUN |
| G7 UFA／能力晉升 | NOT_RUN |
| G8 長期穩定與安全 | NOT_RUN |

**工程判準 10-A。** 若候選分片完整、不重疊、每片與獨立可靠完整參考相等，則按原始索引組裝的位圖亦相等；證明為逐索引唯一覆蓋。此不是對任意有限搜尋結果的普遍定理證明，仍依本契約及 oracle 健全。**工程判準 10-B。** 在相同輸出、精度、證據及計量邊界下，比較完整總時間而非只比較 work；若採可信確定性區間，候選上界低於基準下界才構成 00-C 的嚴格優勢證書。本篇只有實測樣本統計，沒有此種全域可信時間界。

未完成實際多集群、交易、可證明終止、GPU 或新算力獲取。未取得 SDIEB 市場或成本資料。既有 Runtime、AIDCC、SDIEB 與所有父篇保持不變。下一輪 HDSCF-11 進行固定來源、反例總帳、工程門檻及擴張條件總審查，不把局部 E2 升格為全球超級計算聯邦。

## 6. 可重現產物與校驗

正式程式以單一 Go 標準函式庫檔 main.go 提供。離線包另附 protocol.json、benchmark.jsonl、setup.json、fault.json、summary.json、environment.json、audit.py、SHA256SUMS 與 pilot/。GitHub 保存正式原稿及原型來源／摘要；完整逐筆原始測量與 pilot 由本輪離線包提供，未宣稱逐筆資料已全部上傳 GitHub。重播使用新目錄，避免覆寫本輪原始收據：

    python3 audit.py
    GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go build -o /tmp/hdscf10 main.go
    go vet main.go
    /tmp/hdscf10 ./new-run

資料校驗（SHA-256）：

| 檔案 | SHA-256 |
| --- | --- |
| main.go | 7e3833820f0ee58fd8ddacee97c112139f632e5df610b0d8590dbe27774b07c5 |
| protocol.json | aeb61035988aeb0c96fba974bfaf60d4c919ece7163908b6092e0c95ac111896 |
| benchmark.jsonl | bffacf4269a1884176d1f6b7b8efa119ecd3560a8fcd09b44b2489e58b7098d9 |
| setup.json | a224eb421da4ef60d240d4baa586222159b46d03c08d458576dfe978da9f9538 |
| fault.json | 590f7d4dbdae4b17b4b8bd0be68ffc1ac050d63f1ab1cbc35b6cea2bfb411974 |
| summary.json | 257f9ac30505d257c263a674c407d962583aa7f3614c3208cf0a281392f47769 |
| environment.json | de70f5acdd5e63c6aa758445832990935687c6228fbeb6e69399d3d84b60afe5 |

來源：HDSCF-00～09 固定父提交 https://github.com/EveMissLab/EveComputeField/tree/3c00a15074a3b0fdbc8b746c7e117c7ce3bb7f3b/research/HDSCF ；AIDCC-12 固定結案 https://github.com/EveMissLab/EveComputeField/blob/b52fc0845c8fde0d30cd093864dcd3150713e4c1/research/AIDCC/AIDCC-12.md ；SDIEB 固定結案 https://github.com/EveMissLab/Frontier-Scaling-Lab/tree/a65346cd0a637f0433fa6e6b9801b7efe94630f6/docs/sdieb 。本輪為固定研究的本機工程延伸，未新增外部文獻審查或同行評審。

**真正的計算構成能力，除了知道何時擴大計算機，也必須以完整的證據承認：有時不構成更大的計算機，才是更好的計算。**
