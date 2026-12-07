# HDSCF-G1-01｜本機統一執行封套與強制准入入口

> 最新本機工程基準：[G3-01 完整本機成本基準](G3-01.md)；G1/G2 外部部署阻斷仍成立。

> 後續工程：[G1-02 持久成果、ADOPT 與局部重構](G1-02.md)、[G1-03 有界 DAG 與配置轉譯](G1-03.md) 以及 [G2-01 持久共同資源權威](G2-01.md) 均已完成限定本機驗收。G1/G2 整體仍 `PARTIAL/BLOCKING`。以下保留 G1-01 的歷史驗收敘述。

- 日期：2026-12-08（Asia/Taipei）
- 狀態：`PASS_IN_LOCAL_SCOPE`；G1 `PARTIAL/BLOCKING`，G2 `NOT_RUN/BLOCKING`
- 所屬：EveMissLab/EveComputeField，獨立 Go 1.23 模組
- 固定研究父提交：838397fbe32cf75a825f1bc9d1a5bfa2cdef5d68
- 父篇：[HDSCF-11](https://github.com/EveMissLab/EveComputeField/blob/838397fbe32cf75a825f1bc9d1a5bfa2cdef5d68/research/HDSCF/HDSCF-11.md)

## 1. 工程目的與安全邊界

本輪將 HDSCF-11 X01～03、X05～06 及 G1 的分片身份負控制變成可執行的本機邊界。以固定純整數質數位圖為第一個已核定契約，從可信 Request 獨立重建完整 Envelope，拒絕少報資源、位移時隙、少報費用及錯誤分片，即使呼叫者已重新計算其 SHA-256。只在 Bind 通過後才啟動受信同一執行檔的直接子程序。每個子程序再次驗證完整封套與指定工作；監督者從 OS 直接取得 PID，核對回覆的當期身份、完整位圖與獨立參考。封存包含完整輸出、每分片內容摘要與當期收據，離線可重驗。

這是一個新獨立模組，不改動既有 `internal/`、`cmd/evefield`、研究原稿或根 go.mod。不是對外開放的網路服務；不接受任意指令、外部程式、雲端資源或付費執行。`run` 的 Request 由本機有權操作人員提供，Envelope 由同一可信契約獨立重建；不是不可信使用者的授權簽發器。若同時更改可信 Request 和 Envelope，便代表另一份本機請求，不是本輪可自行識別的身分偽造。雜湊是內容繫結而非簽章。PID 核對只適用當次直連子程序，不能認證歷史 PID、遠端 worker 或 PID 重用。

## 2. 當期執行封套

固定資料：`prime-bitmap-exact/v1`、`euler-sieve/v1`、`go-local-child/v1`、`local-only/v1`；輸入為 [0,N) 全部整數，位圖 0 表示質數、1 表示非質數（含 0、1）。N 介於 2 與 1,000,000，1～8 個非空分片，1～4 個工作者。邏輯時間為規劃、固定波次、驗證、清理，非硬體時鐘或對外租約。全域 subject 含原始 request、固定 catalog revision、輸入、政策、後端、verifier、每分片 field/epoch/execution/grant/attempt、範圍、phase/slot、完整逐時隙向量、費用與 digest。

所有 claim 按已核定資源 ID 使用唯一 `local-supervisor` owner；worker-slots 與 ipc-slots 為本次工作波次配額，logical-payload-bytes 為輸出邏輯位元組容量，全窗保守記 N，不是整體實際 RSS、功率或機器的全域可租容量。計算、驗證及準備的其他物理用量尚未量測。單次 Execute 的波次限制真實監督中的子程序數；不同程序或不同 Execute 的共同資源交易尚未實作。grant/attempt 是確定性有界身份，不保證跨重啟唯一或持久 fencing。

計費採合成整數單位：規劃 2，執行每片 3，驗證 2，清理 1。每次全成本 C=5+3×shards，在 dispatch 之前與 AllInBudget 比較；不把規劃費藏在 execution cap 之外。不代表實際貨幣、token、能耗、預估費率、資源交易、退款或場層跨世代帳本。牆鐘另以本機 supervisor 20 秒 context 限制子程序，僅受控直接子程序的 Wait，非一般後端物理終止證明；本機 bounded oracle 不可搶占且結果檔寫入不在該 context 強制終止範圍。

## 3. 實際執行鏈

    trusted request + candidate envelope
      -> Build / Bind (independent reconstruction, complete byte comparison)
      -> bounded waves, same trusted executable, direct IPC
      -> worker Bind + exact assigned job
      -> actual child PID / exact reply / full reference slice check
      -> full ordered bitmap + receipt coverage + result digest
      -> CheckResult / exclusive local output creation

JSON 使用固定 Go struct 欄位順序與 `encoding/json` 的 compact bytes；拒絕未知或重複欄位、額外尾端、非正規表示及超過 wire 限制。這是本協議唯一的 canonical encoding，未聲稱 RFC 8785 或跨語言互操作。Wire 與輸出皆有界；不執行輸入內容。失敗的 wave 等待所有已啟動直接子程序退出/Wait 後回報錯誤，不寫入成功結果，不派送後續波次。本輪不實作 ADOPT、跨世代重試、資源權威的持久性或隔離回收服務。`writeNew` 使用排他建立與 File.Sync，不能由此推論目錄 fsync、崩潰原子封存或 exactly-once；離線 CheckResult 只核對內容與邏輯覆蓋，不認證 PID 或歷史資源權利。

## 4. 重播

從本目錄執行，不需網路或第三方 Go 模組：

```sh
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -count=1 -v ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go vet ./...
GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off go test -race -count=1 ./...
go build -o /tmp/hdscf-g1-01 .
/tmp/hdscf-g1-01 demo /tmp/hdscf-new-demo
/tmp/hdscf-g1-01 verify examples/request.json examples/envelope.json /tmp/hdscf-new-demo/result.json
# Or run the supplied exact canonical request and envelope:
/tmp/hdscf-g1-01 run examples/request.json examples/envelope.json /tmp/hdscf-new-result.json
```

目錄與輸出檔必須不存在，避免覆寫。Windows 可使用 `.exe` 及對應本機路徑；本輪只在 Linux 實測。CLI `worker` 是內部子程序入口，不授予系統任何新權力。

## 5. 驗證與工程結論

本輪 Go 1.23.2 Linux/amd64 實際完成普通測試、go vet、race detector。每輪 Go 測試輸出 80 個 PASS 記錄（含 parent/subtest 重疊）、1 個 helper 入口在父程序預期 SKIP、0 個 FAIL。獨立有限分片枚舉 1555 組，與逐整數試除及 Euler 線性篩一致；33 組重新計算雜湊的封套篡改在派送前拒絕，另測錯雜湊。實際八個子程序的監督並行上界為四，完整一百千位圖 count=9592、sum=454396537、SHA-256 `32f9f807dbaf0a49441275b2f91e1e92d852e663b4b35219be0cc30a2f81e2db`。合成 all-in budget 29 通過，28 拒絕。實際子程序在第二片完成計算後、回覆前以 17 退出，未封存結果且後續波次未派送。收據與結果篡改（含重雜湊）、非 canonical JSON 及無效域另有測試。保留 offline PID 無法認證的負控制，不冒稱已閉合。

GitHub 內 `evidence/summary.json` 保存本次摘要及來源校驗；完整離線 ZIP 另含逐筆 Go JSONL、vet log、完整 demo 結果與 SHA-256。未完成原倉庫全域測試（本輪只測獨立模組）、真實跨語言 lowering、數學通用 DAG、完整權威身份、真實費率、共識、外部資料中心、GPU、完整 G1 或 G2。前篇的跨域及市場證據限制仍成立。沒有新增效能測量，不與 HDSCF-10/11 基準合併。

## 6. 工程路線（候選）

| 階段 | 責任 | 本輪狀態 |
| --- | --- | --- |
| G1-01 | 固定契約封套、強制准入、直接子程序與完整結果 | PASS_IN_LOCAL_SCOPE |
| G1-02 | 持久成果身份、明示 ADOPT、重構與錯世代隔離 | PASS_IN_LOCAL_SCOPE（見 G1-02.md） |
| G1-03 | 有界純整數 DAG → 本機配置 → 逐埠與共同向量 → 執行封套 | PASS_IN_LOCAL_SCOPE（見 G1-03.md） |
| G2-01 | 共用本機資源權威、原子占額、持久 journal 與直接子程序回收 | PASS_IN_LOCAL_SCOPE（見 G2-01.md） |
| G2-02 | v2 持久執行身份、合作式核心鎖 fencing、崩潰後回收、外部 checkpoint | PASS_IN_LOCAL_SCOPE（見 [G2-02.md](G2-02.md)） |
| G2-03 | v3 逐 attempt 持久收據、共用權威 ADOPT／重構 | PASS_IN_LOCAL_SCOPE（見 [G2-03.md](G2-03.md)） |
| G2-04 | 受管入口、雙目錄錨點、待提交修復及本機故障 | PASS_IN_LOCAL_SCOPE（見 [G2-04.md](G2-04.md)） |
| G3-01 | 完整本機成本基準與交易開銷消融 | PASS_IN_LOCAL_BENCHMARK_SCOPE（見 [G3-01.md](G3-01.md)） |
| G3-02 | 精確前綴增量驗證、原子 ADOPT 批次及粒度 | PASS_IN_LOCAL_OPTIMIZATION_SCOPE（見 [G3-02.md](G3-02.md)） |
| G3-03 | 高計算量本機矩陣、冷重播與同 grant 常駐 | PASS_IN_LOCAL_EXPERIMENT_SCOPE（見 [G3-03.md](G3-03.md)） |
| G3-04 | 高計算量契約正式接合與最小充分構成決策 | PASS_IN_LOCAL_MATRIX_INTEGRATION_SCOPE（見 [G3-04.md](G3-04.md)） |
| G4-01 | 受限意圖轉譯、P/F/U 最小配置、快照核准 | PASS_IN_LOCAL_INTENT_SCOPE（見 [G4-01.md](G4-01.md)） |
| G4-02 | 候選規劃器介入、提案隔離與有限升級 | PASS_IN_LOCAL_PROPOSAL_SCOPE（見 [G4-02.md](G4-02.md)） |
| G4-03 | 故障後有限再介入與持久規劃配額 | NEXT；不解除 G1/G2 外部部署阻斷 |
| G3–G8 | 完整基準、真實模型、授權雙主機、GPU、能力與長期驗收 | 依原研究門檻 |

所有外部資源調用仍由 G1/G2 阻斷；本輪不改原 Runtime、不採購、不開服務。
