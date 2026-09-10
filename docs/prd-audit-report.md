# 【首席審核員】《Sentinel 智慧火災與煙霧預警 NVR 系統》PRD V1.0.2 深度極限審核報告

- **審核文件**: `需求/1_產品規格文檔_PRD.md` (版本: V1.0.2 工業級落地正式版)
- **審核人員**: 首席品質與合規監督審核員 (Chief QA & Compliance Auditor)
- **審核日期**: 2026-09-10
- **審核判定**: **【全面合格，正式批准 (APPROVED)】**

## 7 大核心工程維度極限核驗結論
1. **資料庫實體 Schema**: 5 大核心表（cameras, thermal_rules, recordings, alarm_events, audit_logs）具備完整欄位型態、外鍵級聯與效能複合索引，採用 SQLite WAL 模式防鎖死。
2. **相機適配與雙光標定**: 包含海康可見光/熱成像雙通道探測、全域座標歸一化 (0.0~1.0)、雙光 4 點單應性矩陣標定 UI 操作步驟，驗收誤差門檻 $\le 5\%$ 視野寬度。
3. **AI 演算法與工程管線**: `/dev/shm` 零拷貝記憶體映射、常態 2~5 FPS / 異常 15 FPS 動態升頻調度、YOLOv11/v10 + ByteTrack、明火確警與陰燃煙霧雙流判定矩陣，以及誤報標記回流主動學習閉環。
4. **30 天留存與回放**: 2TB 硬碟空間嚴謹數學精算、fMP4 直通零重編碼、90% 水位線 FIFO 滾動清除、火警切片 90 天保護鎖定、四色時間軸、雙光同步回放偏移 $\le 40\text{ms}$、首影回放 $\le 1\text{s}$、SHA-256 簽章防偽。
5. **雙軌推播與無網硬體 GSM**: 公網 APNs Critical Alerts 帶 5 秒短片 + 內網離線本地長連線推播，更標配實體 USB 4G/GSM 數據卡模組，在全廠斷外網時自動撥打語音合成報警電話與緊急簡訊。
6. **消防合規與工控硬體**: NFPA 72 PAS 狀態機（ACK/消音/二級密碼手動復歸）、60 秒無人確認自動升級、Modbus TCP 40001~40007 暫存器映射表、實體 Form C 繼電器（火警 Latched 鎖存 / 故障 Fail-Safe 斷電閉合）。
7. **DevOps 容器規範**: `sentinel-gateway`, `sentinel-detector`, `sentinel-core`, `sentinel-web` 符合全域命名規範，支援 `ipc: host` 零拷貝硬體加速。
