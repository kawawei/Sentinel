# 問題排查與修復紀錄 (Issue & Troubleshooting Log)

本文件用於記錄專案開發過程中遇到的 Bug、Error 及異常行為，並詳細記載原因分析與解決方案。

---

## 記錄格式模板 (Template)

```markdown
YYYY-MM-DD HH:MM — [問題標題]

問題描述
- 場景：...
- 錯誤訊息：...

原因分析
- ...

解決方案
- ...

驗證結果
- ...

紀錄時間：HH:MM
```

---

## 問題紀錄列表 (Issues List)

### 2026-09-10 10:59 — ARM64 架構下 mmap 槽位原子操作未對齊觸發 SIGBUS Bus Error

**問題描述 (Issue)**
- 場景：執行 `pkg/shm` 之單元測試 `TestOpenOrCreateRingBuffer`。
- 錯誤代碼與訊息：
  ```text
  unexpected fault address 0x14d86803e
  fatal error: fault
  [signal SIGBUS: bus error code=0x1 addr=0x14d86803e pc=0x104e2feb0]
  github.com/sentinel/sentinel-core/pkg/shm.(*RingBuffer).GetSlotState(...)
  ```

**原因分析 (Root Cause)**
- `TotalShmSize = 105MB (110,100,480 bytes)`，除以 32 個槽位時，計算出之未對齊單槽大小 `slotSize = (110100480 - 64) / 32 = 3440638 bytes`。
- `3440638` 不是 4 或 8 的倍數 (`3440638 % 4 == 2`)。當存取第 2 個槽位 (Index 1) 之 State 狀態欄位時，位址為 `64 + 3440638 + 8 = 3440710`，非 4-byte/8-byte 自然對齊。
- 在 ARM64 (Apple Silicon) 硬體架構下，對未自然對齊之記憶體位址執行 `atomic.LoadUint32` / `atomic.StoreUint32` 會直接觸發 CPU 等級的資料對齊錯誤中斷 (`SIGBUS`)。

**解決方案 (Solution)**
- 在計算 `slotSize` 時，強制實施嚴格的 64-byte 記憶體對齊：
  ```go
  rawSlotSize := (totalSize - GlobalHeaderSize) / int(slots)
  slotSize := uint32(rawSlotSize - (rawSlotSize % 64)) // 嚴格 64-byte 記憶體對齊
  maxPayload := slotSize - SlotHeaderSize
  ```
- 確保所有 Slot 之起始位址與 Header 偏移均為 64 的整數倍，徹底杜絕非對齊記憶體存取。

**驗證結果 (Verification)**
- 執行 `CGO_ENABLED=0 go test -v ./pkg/shm/...`，5 項單元測試全部 PASS。

---

### 2026-09-10 10:58 — macOS Go 1.22 預設 CGO 鏈接引發 missing LC_UUID 異常

**問題描述 (Issue)**
- 場景：在 macOS 執行 `go test ./...` 時，部分測試二進位檔無法執行。
- 錯誤代碼：`dyld: missing LC_UUID load command in ... signal: abort trap`。

**原因分析 (Root Cause)**
- macOS 最新鏈接器與部分 Go 版本之 CGO 外部鏈接器相容性導致生成的測試二進位缺少 `LC_UUID` Load Command。
- 專案本身為純 Go 實作，無需 CGO 動態鏈接。

**解決方案 (Solution)**
- 構建與測試指令統一指定 `CGO_ENABLED=0`，啟用純 Go 靜態編譯與鏈接。

**驗證結果 (Verification)**
- `CGO_ENABLED=0 go test ./...` 執行無任何動態鏈接異常，全專案測試穩定通過。
