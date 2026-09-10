# 專案開發工作分解結構 (WBS) - Sentinel 智慧雙光火災與煙霧預警 NVR 系統

> **產品名稱**: Sentinel 智慧雙光火災與煙霧預警 NVR 系統 (Sentinel Dual-Spectrum Fire & Smoke Early-Warning NVR)  
> **文檔版本**: V1.0.0 (深度工業級落地架構正式版)  
> **發布日期**: 2026-09-10  
> **文檔定位**: 專案經理 (PM)、系統架構師、各研發組負責人 (Go/React/Flutter/Python/工控) 與 QA 測試團隊之**專案時程排程、資源調配、任務相依性管制作業與驗收標準指南 (Work Breakdown Structure & Delivery Blueprint)**  
> **依據標準**: NFPA 72 (National Fire Alarm Code)、UL 864、FM 3260、ISO 7240-29、RFC 8825 (WebRTC WHEP)、Modbus V1.1b3、Clean Architecture 規範  

---

## 0. 文件修訂紀錄 (Revision History)

| 版本 | 修訂日期 | 修訂者 | 變更說明 / 摘要 | 審核狀態 |
| :---: | :---: | :---: | :--- | :---: |
| v1.0.0 | 2026-09-10 | WBS Architecture Team | 依據 SRS V1.3.0、PRD V1.0.2、SPEC V1.0.2、SDD V1.0.2 全量技術規格，建立 6 大階段完整 WBS 分解體系、關鍵路徑甘特圖、103 項執行單元規格矩陣。 | **已核定通過 (APPROVED)** |

---

## 1. 文檔概述與工程基準 (Overview & Engineering Standards)

### 1.1 專案背景與範圍界定
《Sentinel 智慧雙光火災與煙霧預警 NVR 系統》係針對高危廠房、化工倉儲、半導體廠等特殊場域所研發之工業級邊緣 NVR。全系統採用「完全在地自主運作 (Local Autonomy)」架構，整合「雙光多模態感知 (海康 TPV-IASW-M3-D)」、「YOLOv11 TensorRT 毫秒級推論」、「POSIX `/dev/shm` 零拷貝管線」、「30 天不間斷 fMP4 無損錄影與 SHA-256 司法防篡改」、「NFPA 72 五階狀態機與 Form C / Modbus TCP 實體硬體鎖存」、「React 18 + Vite 戰情控制台」以及「Flutter 跨平台行動 App (含 iOS Critical Alerts 與 PTT 雙向對講)」。

本 WBS 文檔旨在將系統全量規格解構為可執行、可度量、可獨立驗收的工程任務單元，明確定義各任務間的前置相依 (Dependencies)、關鍵路徑 (Critical Path)、技術交付物 (Deliverables) 與嚴格驗收條件 (Acceptance Criteria)。

### 1.2 WBS 編碼原則與欄位規範
全系統任務依循階層式編碼體系：
*   **第一層 (Phase / Milestone)**: `Phase X` (例如 Phase 1: 底層基礎設施與相機接入引擎)
*   **第二層 (Sub-system / Epic)**: `WBS-X.Y` (例如 WBS-1.1 容器化與多環境基礎設施)
*   **第三層 (Work Package / Task)**: `WBS-X.Y.Z` (例如 WBS-1.1.1 Docker Compose 5 微服務編排配置)

每個工作單元 (`WBS-X.Y.Z`) 均具備七大標準屬性：
1.  **任務 ID**: 唯一識別代碼。
2.  **任務名稱**: 動詞 + 名詞之具體工作標題。
3.  **責任角色**: 主責團隊成員（DevOps、後端工程師、AI 工程師、前端工程師、行動端工程師、工控工程師、QA 工程師）。
4.  **前置相依 (Dependencies)**: 必須完成方可啟動的任務 ID；無相依則標註「無 (None)」。
5.  **輸出交付物 (Deliverables)**: 具體的源代碼檔案、配置檔案、測試案例或技術文檔。
6.  **工期預估**: 以 Story Points (SP, 費氏數列 1, 2, 3, 5, 8) 與標準人天 (Man-Days, MD, 1 SP $\approx$ 1 人天) 計量。
7.  **驗收條件 (Acceptance Criteria)**: 明確、可量化且可由測試工程師獨立查核之合格標準。

### 1.3 責任角色矩陣縮寫 (RACI Roles)
*   `[SRE/DevOps]`: 站點可靠性工程師 / 容器基礎設施架構師
*   `[Backend-Core]`: Go 核心底層與串流架構師
*   `[Backend-API]`: Go 業務端 RESTful / WebSocket 開發工程師
*   `[AI-Algo]`: Python / TensorRT / 計算機視覺演算法工程師
*   `[Firmware/IO]`: 嵌入式工控 / Modbus / 消防硬體通訊工程師
*   `[Frontend-Web]`: React 18 / TypeScript / WebGL 前端資深工程師
*   `[Mobile-Eng]`: Flutter / Dart 跨平台行動端資深工程師
*   `[QA-Lead]`: 品質保證負責人 / 自動化測試工程師

---

## 2. 總體專案甘特圖與關鍵路徑分析 (Master Schedule & Critical Path)

### 2.1 總體甘特圖 (Mermaid Gantt Chart)

```mermaid
gantt
    title Sentinel 智慧雙光火災與煙霧預警 NVR 系統 - 開發總時程表 (16 週)
    dateFormat  YYYY-MM-DD
    axisFormat  第 %W 週

    section Phase 1: 基礎設施與相機接入
    容器微服務與多環境基礎設施        :done,   p1_1, 2026-09-14, 2026-09-23
    PostgreSQL 16 遷移與資料架構      :done,   p1_2, 2026-09-18, 2026-09-27
    Go 核心架構與生產級基礎設施       :active, p1_3, 2026-09-24, 2026-10-06
    可插拔相機驅動與 ISAPI 引擎       :active, p1_4, 2026-09-28, 2026-10-11
    go2rtc 串流網關整合與熱重載       :        p1_5, 2026-10-05, 2026-10-16

    section Phase 2: AI 推論、雙光時空融合與前端即時畫布
    POSIX /dev/shm 零拷貝共享記憶體管線 :crit,   p2_1, 2026-10-07, 2026-10-16
    YOLOv11 TensorRT 10.3 推論引擎    :crit,   p2_2, 2026-10-12, 2026-10-23
    ByteTrack 時序追蹤與顫動特徵分析   :crit,   p2_3, 2026-10-19, 2026-10-28
    雙光多模態時空融合決策引擎         :crit,   p2_4, 2026-10-26, 2026-11-06
    前端即時雙光視訊與 60fps Canvas 畫布:crit,   p2_5, 2026-10-21, 2026-11-04

    section Phase 3: 30天錄影與司法存證
    FFmpeg fMP4 10分鐘無損切片錄影    :        p3_1, 2026-10-14, 2026-10-25
    30 秒記憶體環形隊列預錄模組        :        p3_2, 2026-10-23, 2026-11-01
    90% 水位監控與 FIFO 滾動清除守護   :        p3_3, 2026-10-28, 2026-11-06
    司法級 SHA-256 簽章與存證匯出服務 :        p3_4, 2026-11-02, 2026-11-11

    section Phase 4: NFPA 72 狀態機與工控
    NFPA 72 五階層次狀態機實作         :crit,   p4_1, 2026-10-28, 2026-11-08
    Modbus TCP 主站與 Form C 繼電器鎖存:crit,   p4_2, 2026-11-04, 2026-11-13
    4G/GSM 語音撥號與 60s 逾期升級     :        p4_3, 2026-11-09, 2026-11-18
    司法審計軌跡與安全防護體系         :        p4_4, 2026-11-12, 2026-11-20

    section Phase 5: Web 戰情控制台
    前端工程架構、深色主題與 Web Audio :        p5_1, 2026-10-19, 2026-10-28
    1/4/9/16 分割 WHEP 低延遲播放器   :        p5_2, 2026-10-26, 2026-11-06
    60fps Canvas 動態 OSD 渲染畫布    :        p5_3, 2026-11-02, 2026-11-11
    30 天歷史回放與四色智慧時間軸      :        p5_4, 2026-11-09, 2026-11-20
    NFPA 72 處置操作台與 4 點空間標定  :        p5_5, 2026-11-16, 2026-11-25

    section Phase 6: 跨平台行動 App
    Flutter 3.24 基礎骨架與生物辨識    :        p6_1, 2026-10-26, 2026-11-04
    APNs 突破靜音與 FCM 雙軌推播       :        p6_2, 2026-11-02, 2026-11-13
    WebRTC 子碼流監控與 PTT 雙向對講   :        p6_3, 2026-11-09, 2026-11-20
    緊急警報全螢幕處置與時間軸快索     :        p6_4, 2026-11-16, 2026-11-27

    section 全系統整合驗收與消防演練
    端到端雙光延遲與壓力實測 (FAT)    :crit,   p7_1, 2026-11-28, 2026-12-04
    NFPA 72 消防聯動與實體斷網驗收演練:crit,   p7_2, 2026-12-05, 2026-12-11
```

### 2.2 關鍵路徑依賴拓撲圖 (Critical Path Flowchart)

系統成功交付的核心關鍵路徑（Critical Path）為：
`基礎設施環境搭建` $\rightarrow$ `PostgreSQL 16 資料架構` $\rightarrow$ `相機 ISAPI / 串流接入` $\rightarrow$ `POSIX SHM 共享記憶體` $\rightarrow$ `YOLOv11 TensorRT 視覺推論` $\rightarrow$ `雙光時空融合判定` $\rightarrow$ `NFPA 72 狀態機驅動` $\rightarrow$ `Modbus TCP / Form C 硬體鎖存` $\rightarrow$ `全端連通告警與現場消防演練`。

```mermaid
flowchart TD
    classDef critical fill:#DC2626,stroke:#991B1B,stroke-width:2px,color:#FFFFFF;
    classDef standard fill:#1E293B,stroke:#334155,stroke-width:1px,color:#F8FAFC;
    classDef milestone fill:#F59E0B,stroke:#D97706,stroke-width:2px,color:#000000;

    M0([專案啟動]):::milestone --> WBS11[WBS-1.1 容器與網路編排]:::critical
    WBS11 --> WBS12[WBS-1.2 PostgreSQL 遷移與 DDL]:::critical
    WBS12 --> WBS13[WBS-1.3 Go 核心架構與健康探針]:::critical
    WBS13 --> WBS14[WBS-1.4 ISAPI 驅動與座標歸一化]:::critical
    WBS14 --> WBS15[WBS-1.5 go2rtc 串流網關熱重載]:::critical

    %% Phase 2 Critical Path
    WBS15 --> WBS21[WBS-2.1 POSIX SHM 零拷貝管線]:::critical
    WBS21 --> WBS22[WBS-2.2 YOLOv11 TensorRT 推論]:::critical
    WBS22 --> WBS23[WBS-2.3 ByteTrack 時序追蹤]:::critical
    WBS23 --> WBS24[WBS-2.4 雙光多模態時空融合決策]:::critical

    %% Phase 3 Branch
    WBS15 --> WBS31[WBS-3.1 FFmpeg fMP4 切片錄影]:::standard
    WBS31 --> WBS32[WBS-3.2 30s 記憶體預錄環形隊列]:::standard
    WBS32 --> WBS33[WBS-3.3 90% 水位 FIFO 滾動清除]:::standard
    WBS33 --> WBS34[WBS-3.4 司法級 SHA-256 簽章匯出]:::standard

    %% Phase 4 Critical Path
    WBS24 --> WBS41[WBS-4.1 NFPA 72 五階層次狀態機]:::critical
    WBS41 --> WBS42[WBS-4.2 Modbus TCP / Form C 繼電器]:::critical
    WBS41 --> WBS43[WBS-4.3 4G/GSM 60s 撥號升級]:::standard
    WBS41 --> WBS44[WBS-4.4 司法審計日誌與追蹤]:::standard

    %% Phase 5 Branch (Web)
    WBS13 --> WBS51[WBS-5.1 前端工程架構與深色主題]:::standard
    WBS15 & WBS51 --> WBS52[WBS-5.2 1/4/9/16 分割 WHEP 播放器]:::standard
    WBS24 & WBS52 --> WBS53[WBS-5.3 60fps 動態 Canvas OSD]:::standard
    WBS34 & WBS53 --> WBS54[WBS-5.4 30天四色時間軸回放]:::standard
    WBS41 & WBS53 --> WBS55[WBS-5.5 戰情處置台與 4 點標定]:::standard

    %% Phase 6 Branch (Mobile)
    WBS13 --> WBS61[WBS-6.1 Flutter 骨架與生物辨識]:::standard
    WBS41 & WBS61 --> WBS62[WBS-6.2 APNs 突破靜音/FCM 推播]:::standard
    WBS15 & WBS61 --> WBS63[WBS-6.3 WebRTC 子碼流與 PTT 對講]:::standard
    WBS55 & WBS62 --> WBS64[WBS-6.4 行動警報處置與時間軸快索]:::standard

    %% Final Milestone
    WBS42 & WBS55 & WBS64 --> M1([M6: 全系統 FAT 驗收與消防演練通過]):::milestone
```

---

## 3. Phase 1: 底層基礎設施與相機接入引擎 (Infrastructure & Camera Ingestion)

### 3.1 容器化與多環境基礎設施 (WBS-1.1)

#### WBS-1.1.1 Docker Compose 5 微服務編排與隔離網路配置
*   **責任角色**: `[SRE/DevOps]`
*   **前置相依**: 無 (None)
*   **輸出交付物**: `docker/local/compose.yaml`, `docker/server/compose.yaml`, `env/local/.env.example`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 建立獨立橋接網路 `sentinel-net`，容器間使用服務別名互通（如 `sentinel-nvr-db`, `sentinel-nvr-media`）。
    2. 定義 `pgdata` 持久卷與 `/dev/shm` 專用記憶體卷（大小至少 256MB）。
    3. 執行 `docker compose up -d` 於 60 秒內無報錯啟動所有 5 個微服務容器。

#### WBS-1.1.2 5 大服務容器專屬原生健康探針實作
*   **責任角色**: `[SRE/DevOps]`, `[Backend-Core]`
*   **前置相依**: WBS-1.1.1
*   **輸出交付物**: `docker/local/compose.yaml` (healthcheck 配置節點)
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 資料庫容器配置 `pg_isready -U sentinel_user -d sentinel_db`，間隔 10s，重試 5 次。
    2. 核心容器依賴資料庫與媒體服務之 `condition: service_healthy`，確保相依拓撲不倒置。
    3. 人工模擬終止 PostgreSQL，Docker 探針於 30 秒內將容器標記為 `unhealthy`。

#### WBS-1.1.3 全服務多階段 Dockerfile 構建與最小化鏡像
*   **責任角色**: `[SRE/DevOps]`
*   **前置相依**: WBS-1.1.1
*   **輸出交付物**: `docker/local/Dockerfile.core`, `docker/local/Dockerfile.web`, `docker/local/Dockerfile.ai`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. `Dockerfile.core` 採用 Golang Alpine 建構、產出純靜態二進位，最終鏡像基於 Alpine 3.19 且體積 $< 35\text{MB}$。
    2. Core 容器內部建立非特權專用帳號 `sentinel:sentinel` (UID/GID 10001)，禁止以 root 身分運行。
    3. `Dockerfile.web` 多階段編譯 React Vite 靜態資產，注入 Nginx Alpine 分發，體積 $< 25\text{MB}$。

#### WBS-1.1.4 全容器本地熱重載生態配置 (Hot Reloading Architecture)
*   **責任角色**: `[SRE/DevOps]`, `[Backend-Core]`
*   **前置相依**: WBS-1.1.3
*   **輸出交付物**: `.air.toml`, `sentinel-web/vite.config.ts`, `configs/go2rtc.yaml`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. Go 後端整合 Air，修改 `.go` 原始碼保存後，500ms 內完成自動增量編譯與熱換。
    2. React 前端 Vite 啟用 `usePolling: true` (100ms 輪詢)，修改組件保存後 HMR 模組在 200ms 內熱替換且不刷新頁面。
    3. AI Worker 容器整合 `watchmedo auto-restart`，修改 Python 腳本後自動重啟進程。

---

### 3.2 資料庫持久化與遷移架構 (WBS-1.2)

#### WBS-1.2.1 PostgreSQL 16 遷移引擎與 7 大核心實體表 DDL
*   **責任角色**: `[Backend-Core]`, `[Backend-API]`
*   **前置相依**: WBS-1.1.2
*   **輸出交付物**: `migrations/001_init_postgresql_schema.up.sql`, `cmd/migrate/main.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 啟用 `pgcrypto` 擴充套件，`users`, `cameras`, `thermal_rules`, `recordings`, `alarm_events`, `notification_contacts`, `audit_logs` 7 大表主鍵全面採用 `gen_random_uuid()`。
    2. 時間欄位全面採用 `TIMESTAMPTZ`，軟刪除欄位 `deleted_at` 具備部分唯一索引約束。
    3. 執行遷移程式 `go run cmd/migrate/main.go up` 於 5 秒內精確建表，無語法警告。

#### WBS-1.2.2 JSONB 欄位與 GIN 索引優化
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.2.1
*   **輸出交付物**: `migrations/001_init_postgresql_schema.up.sql` (索引段)
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 針對 `cameras.config`, `thermal_rules.normalized_points`, `alarm_events.bbox_json`, `audit_logs.details` 建立 GIN 倒排索引。
    2. 執行含 10 萬筆模擬資料之 JSONB 鍵值查詢，`EXPLAIN ANALYZE` 驗證查詢路徑走 `Bitmap Index Scan on idx_*_gin`，查詢時間 $< 10\text{ms}$。

#### WBS-1.2.3 資料庫自動更新觸發器與軟刪除安全機制
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.2.1
*   **輸出交付物**: `migrations/001_init_postgresql_schema.up.sql` (觸發器段)
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 建立 PL/pgSQL 函數 `set_updated_at_timestamp()` 並綁定至 6 大業務實體表。
    2. 執行 SQL `UPDATE cameras SET name = 'New Name'`，驗證 `updated_at` 自動更新為當前系統時間。
    3. 實作全表軟刪除查詢封裝，所有業務查詢預設自動附帶 `WHERE deleted_at IS NULL`。

#### WBS-1.2.4 pgx/v5 高性能連線池管理與交易隔離
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.2.3
*   **輸出交付物**: `internal/repository/postgres/client.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 基於 `jackc/pgx/v5/pgxpool` 封裝連線池，支援配置最大開線數 (50)、空閒連線數 (10) 與生命週期。
    2. 封裝 `WithTransaction(ctx, func(tx pgx.Tx) error)` 閉包，自動處理 Commit 與 Rollback。
    3. 壓測連線池在高併發 500 QPS 下無連線洩漏（Connection Leak），連線等待逾時可控。

---

### 3.3 核心服務框架與基礎庫實作 (WBS-1.3)

#### WBS-1.3.1 Clean Architecture 分層骨架搭建
*   **責任角色**: `[Backend-Core]`, `[Backend-API]`
*   **前置相依**: WBS-1.2.4
*   **輸出交付物**: `internal/domain/`, `internal/usecase/`, `internal/delivery/`, `cmd/server/main.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 嚴格遵守架構相依原則：`domain` 零外部套件依賴；`usecase` 僅依賴領域介面；`delivery` 負責 Gin/WS 適配。
    2. `cmd/server/main.go` 完成手動依賴注入 (DI)，監聽 OS 信號 (`SIGINT`, `SIGTERM`) 實現優雅關機 (Graceful Shutdown)。

#### WBS-1.3.2 結構化日誌 (zerolog) 與全鏈路 X-Request-ID 中間件
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-1.3.1
*   **輸出交付物**: `pkg/logger/logger.go`, `internal/delivery/http/middleware/request_id.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 封裝 `rs/zerolog`，全系統日誌以單行 JSON 輸出，包含 `timestamp`, `level`, `service`, `request_id`, `caller`。
    2. Gin 中間件解析傳入之 `X-Request-ID`，若無則自動產生 UUIDv4 注入 Context 並寫入 Response Header。

#### WBS-1.3.3 PII 機密資料動態脫敏過濾器 (MaskingWriter)
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.3.2
*   **輸出交付物**: `pkg/logger/masker.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 實作日誌脫敏正則過濾器，自動遮罩 RTSP URL 密碼 (`rtsp://admin:***@ip`)。
    2. 針對 JSON 鍵值 `"password"`, `"token"` 自動替換為 `"***"`。
    3. 單元測試覆蓋率 100%，遮罩處理延遲 $< 0.1\text{ms}$。

#### WBS-1.3.4 存活探針 `/healthz` 與深成就緒探針 `/readyz` API
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-1.3.2
*   **輸出交付物**: `internal/health/checker.go`, `internal/delivery/http/router.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. `/healthz` 快速回應 HTTP 200 `{"status":"UP"}`。
    2. `/readyz` 深度檢查 PostgreSQL Ping、go2rtc HTTP API、POSIX SHM 心跳時間差、錄影磁碟目錄可用空間。
    3. 模擬資料庫斷開時，`/readyz` 正確回傳 HTTP 503 與詳細組件失敗原因。

---

### 3.4 可插拔相機驅動與 ISAPI 通訊引擎 (WBS-1.4)

#### WBS-1.4.1 `CameraDevice` 與 `ThermalAdapter` 抽象驅動介面 (DAL)
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.3.1
*   **輸出交付物**: `pkg/camera/driver.go`, `pkg/camera/registry.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 定義 `CameraDevice` 介面（連線、探測能力集、獲取串流位址、PTZ 控制）。
    2. 定義 `ThermalAdapter` 介面（註冊測溫回調、監聽警報事件流、查詢全屏最高溫）。
    3. 實作驅動工廠 `RegisterDriver(vendor, factory)`，預留未來大華、ONVIF 外掛接入機制。

#### WBS-1.4.2 海康 ISAPI HTTP Digest 認證與設備能力集探測
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.4.1
*   **輸出交付物**: `pkg/camera/hikvision/client.go`, `pkg/camera/hikvision/probe.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 實作 RFC 2617 HTTP Digest 認證狀態機，正確處理 401 Unauthorized 之 `nonce`, `realm`, `qop` 計算。
    2. 呼叫 `/ISAPI/System/deviceInfo` 正確解析海康相機型號（`TPV-IASW-M3-D`）、韌體版本與 MAC 位址。
    3. 實作 `POST /api/v1/cameras/probe` API，5 秒內向前端回傳連線診斷報告。

#### WBS-1.4.3 海康 `alertStream` Multipart 長連線解析與 XML 遙測反序列化
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.4.2
*   **輸出交付物**: `pkg/camera/hikvision/alert_stream.go`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 透過 HTTP GET 長連線連線 `/ISAPI/Event/notification/alertStream`，穩定解析 MIME `boundary` 分隔區塊。
    2. 解析 XML 節點 `<Thermometry>`，提取目前最高溫度 `maxTemperature` 與最高溫點座標 `highestPoint`。
    3. 連線異常中斷時，具備指數退避自動重連機制（1s, 2s, 4s, 最大 30s）。

#### WBS-1.4.4 私有座標歸一化轉換器 (海康 0~1000 $\to$ 0.0~1.0)
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.4.3
*   **輸出交付物**: `pkg/camera/hikvision/normalizer.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 將海康 ISAPI 原始座標系（整數 $0 \sim 1000$）換算為全域標準浮點數（$0.0 \sim 1.0$）。
    2. 支援逆向計算：前端劃分 ROI 座標轉換為 ISAPI 設定請求 XML。
    3. 單元測試覆蓋四角極端值 $(0,0), (1000,1000)$，計算誤差 $< 0.0001$。

---

### 3.5 串流網關整合與熱重載 (WBS-1.5)

#### WBS-1.5.1 go2rtc 雙光多通道 RTSP 接入配置
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.1.2
*   **輸出交付物**: `configs/go2rtc.yaml`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 配置相機通道 101（可見光主碼流 4K）、102（可見光子碼流 720p）、201（熱成像碼流 720p）。
    2. 啟用 RTSP Backchannel，為雙向語音對講預留音訊通道。
    3. 使用 VLC 或 ffplay 連線 RTSP 代理端口（8554），三路畫面皆能流暢解碼。

#### WBS-1.5.2 go2rtc 動態配置產生器與無中斷熱加載 API 觸發
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.5.1
*   **輸出交付物**: `pkg/camera/go2rtc_manager.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 當使用者透過 API 新增或修改相機時，後端自動更新 `configs/go2rtc.yaml`。
    2. 後端發送 HTTP POST 至 `http://sentinel-nvr-media:1984/api/reload`。
    3. 熱加載期間，既有正在播放的視訊連線不發生中斷或花屏。

#### WBS-1.5.3 WebRTC (WHEP) 與 MSE 串流發布端口驗證
*   **責任角色**: `[Backend-Core]`, `[Frontend-Web]`
*   **前置相依**: WBS-1.5.2
*   **輸出交付物**: `docs/streaming_benchmark_report.md`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 實作 WHEP RFC Draft 協商接口，支援透過 HTTP POST SDP Offer 交換 Answer。
    2. 使用 Chrome 瀏覽器請求 WHEP 播放，首影開畫時間 (TTFF) $< 800\text{ms}$。
    3. 實測視訊端到端延遲 $< 300\text{ms}$，無累計時延現象。

---

## 4. Phase 2: AI 視覺推論與雙光時空融合 (AI Inference & Multi-modal Fusion)

### 4.1 高性能跨進程共享記憶體管線 (WBS-2.1)

#### WBS-2.1.1 POSIX `/dev/shm` 105MB 雙光環形佇列分配器
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.1.2
*   **輸出交付物**: `pkg/shm/ring_buffer.go`, `pkg/shm/header.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 在 `/dev/shm/sentinel_frame_ring` 建立 105MB 共享記憶體區段，規劃 32 個 Slot。
    2. 每個 Slot 包含訊框頭部（時間戳、通道號、寬高、色彩空間 YUV420p、資料長度）與 3MB 像素 Buffer。
    3. 系統關機時正確呼叫 `shm_unlink` 釋放資源。

#### WBS-2.1.2 Go 媒體幀向 SHM 環形佇列無拷貝寫入模組
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-2.1.1, WBS-1.5.1
*   **輸出交付物**: `pkg/shm/writer.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 從 RTSP 子碼流提取 YUV/RGB 裸幀，直接寫入 SHM 當前空閒 Slot。
    2. 使用原子操作（`atomic.StoreUint32`）更新寫入指針，避免使用重量級作業系統互斥鎖。
    3. 寫入 1080p 30fps 影像幀時，CPU 佔用增加量 $\le 3\%$，單幀拷貝耗時 $< 1.5\text{ms}$。

#### WBS-2.1.3 Python `posix_ipc` 環形緩衝零拷貝讀取與封裝
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.1.2
*   **輸出交付物**: `sentinel-ai/shm_reader.py`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 使用 Python `posix_ipc` 與 `mmap` 模組映射 `/dev/shm/sentinel_frame_ring`。
    2. 透過 NumPy `frombuffer` 直接讀取影像像素數組，無額外記憶體複製。
    3. 讀取指針緊跟 Go 寫入指針，訊框丟失率 $< 0.1\%$。

#### WBS-2.1.4 SHM 讀寫指針同步與自旋鎖守護機制
*   **責任角色**: `[Backend-Core]`, `[AI-Algo]`
*   **前置相依**: WBS-2.1.3
*   **輸出交付物**: `pkg/shm/sync.go`, `sentinel-ai/shm_sync.py`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 實作環形緩衝防覆蓋保護：若 Python 推論落後超過 16 幀，自動跳幀追趕最新幀，不阻塞 Go 寫入。
    2. 維護 Slot 狀態標記位（`FREE`, `WRITING`, `READY`, `READING`）。
    3. 壓測 24 小時無死鎖 (Deadlock) 或記憶體越界崩潰。

---

### 4.2 YOLO 視覺目標檢測引擎 (WBS-2.2)

#### WBS-2.2.1 YOLOv11 火焰與煙霧專用模型導出與 ONNX 轉換
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: 無 (None)
*   **輸出交付物**: `sentinel-ai/models/yolov11_fire_smoke.onnx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 訓練完成具備兩大分類 (`0: flame`, `1: smoke`) 之 YOLOv11 模型，輸入解析度 $640\times640$。
    2. 成功導出為動態/靜態 Batch 之 ONNX 模型，通過 `onnx.checker.check_model` 驗證。
    3. 驗證集 mAP@0.5 指標：火焰類別 $\ge 0.88$，煙霧類別 $\ge 0.82$。

#### WBS-2.2.2 TensorRT 10.3 FP16/INT8 量化引擎構建與 CUDA 優化
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.2.1
*   **輸出交付物**: `sentinel-ai/models/yolov11_fire_smoke.engine`, `sentinel-ai/trt_engine.py`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 使用 TensorRT `trtexec` 建構 FP16 優化引擎。
    2. 在 NVIDIA Jetson Orin / RTX 系列邊緣顯卡上，單幀推論延遲嚴格壓制在 $\le 15\text{ms}$。
    3. 顯存 (VRAM) 常駐佔用 $\le 1.2\text{GB}$。

#### WBS-2.2.3 預處理與後處理 CUDA 加速 (Letterbox & NMS)
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.2.2
*   **輸出交付物**: `sentinel-ai/preprocess_cuda.py`, `sentinel-ai/postprocess_cuda.py`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 使用 PyCUDA 或 OpenCV CUDA 實作影像等比例 Letterbox 縮放與正規化，耗時 $< 2\text{ms}$。
    2. 實作高效 Batched NMS (非極大值抑制)，濾除重疊候選框。
    3. 總管線耗時 (預處理 + 推論 + 後處理) $\le 20\text{ms}$ (即每秒可達 50fps 處理能力)。

#### WBS-2.2.4 AI Worker 守護進程與 Watchdog 心跳監控
*   **責任角色**: `[AI-Algo]`, `[Backend-Core]`
*   **前置相依**: WBS-2.2.3
*   **輸出交付物**: `sentinel-ai/main.py`, `sentinel-ai/watchdog.py`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. AI 進程每 500ms 更新 SHM 頭部的 `heartbeat_timestamp`。
    2. Go 後端 Watchdog 協程監控該心跳；若超過 5 秒未更新，記錄 ERROR 日誌並發出故障 (Trouble) 警報。
    3. AI Worker 捕捉未處理異常自動重啟推論迴圈，不導致 Docker 容器終止退出。

---

### 4.3 多目標時序追蹤與特徵分析 (WBS-2.3)

#### WBS-2.3.1 ByteTrack 多目標關聯追蹤器集成
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.2.3
*   **輸出交付物**: `sentinel-ai/tracker/byte_tracker.py`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 整合 ByteTrack 追蹤演算法，為每個偵測到的目標賦予跨幀全局唯一的 `track_id`。
    2. 對低置信度候選框（$0.2 \le \text{conf} < 0.5$）實施二次關聯匹配，防止目標短暫閃爍丟失。
    3. 連續丟失追蹤超過 30 幀自動銷毀 Track 實例。

#### WBS-2.3.2 火焰動態邊界顫動頻率分析 (8~15Hz 特徵)
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.3.1
*   **輸出交付物**: `sentinel-ai/analyzer/flicker_analyzer.py`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 紀錄同一 `track_id` 火焰目標輪廓周長與面積的時序序列（滑動窗口 30 幀）。
    2. 透過快速傅立葉變換 (FFT) 計算主要振動頻率；若主頻落在 8Hz ~ 15Hz 區間，賦予高顫動權重。
    3. 靜態紅色物體（如紅色滅火箱、紅色工服）顫動能量趨近於 0，被精確排除。

#### WBS-2.3.3 煙霧垂直上升光流與面積膨脹時序分析
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.3.1
*   **輸出交付物**: `sentinel-ai/analyzer/smoke_motion_analyzer.py`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 計算煙霧目標邊界框內之稀疏光流 (Lucas-Kanade Optical Flow)，判定向量平均向上。
    2. 評估煙霧邊界的時序面積膨脹率，符合擴散物理模型 $\frac{dA}{dt} > 0$。
    3. 水平移動之低溫蒸氣或車輛排氣管尾氣被有效標記並過濾。

---

### 4.4 雙光多模態時空融合決策引擎 (WBS-2.4)

#### WBS-2.4.1 雙光 4 點單應性矩陣 ($3\times3$) 空間座標投影轉換
*   **責任角色**: `[AI-Algo]`, `[Backend-Core]`
*   **前置相依**: WBS-1.4.4, WBS-2.3.1
*   **輸出交付物**: `pkg/fusion/homography.go`, `sentinel-ai/homography.py`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 實作 OpenCV `getPerspectiveTransform` 與矩陣投影變換運算。
    2. 將可見光檢測框 $[x_{min}, y_{min}, x_{max}, y_{max}]$ 精確投影至熱成像感測器座標系。
    3. 在標定誤差範圍內，投影偏差 $\le 3$ 像素。

#### WBS-2.4.2 視覺目標與熱成像 ROI 測溫數據空間重疊度 (IoU) 計算
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.4.1
*   **輸出交付物**: `sentinel-ai/fusion/spatial_matcher.py`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 計算投影視覺框與 ISAPI 熱成像最高溫點/測溫 ROI 區域之交集重疊度。
    2. 空間匹配成功標準：最高溫點座標精確落入投影目標框內部，或空間距離 $< 15$ 像素。

#### WBS-2.4.3 明火/陰燃煙霧多模態融合判定矩陣實作
*   **責任角色**: `[AI-Algo]`, `[Backend-Core]`
*   **前置相依**: WBS-2.4.2
*   **輸出交付物**: `internal/domain/service/fusion_evaluator.go`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. **明火確警 (Level 1)**：YOLO 火焰 $\text{conf} \ge 0.7$ 且具顫動特徵，對應熱成像 $T_{\max} \ge 100^\circ\text{C}$ 或溫升劇烈，判定時間 $\le 2$ 秒。
    2. **陰燃煙霧預警 (Level 2)**：YOLO 煙霧羽流特徵，對應熱成像微溫升 ($\Delta T \ge 2\sim5^\circ\text{C}$)，排除常溫低溫蒸氣，判定時間 $\le 5$ 秒。
    3. **純熱異常 (Level 2)**：無可見光特徵，但溫升速率 $\text{RoR} \ge 5^\circ\text{C}/30\text{s}$ 或 $T_{\max} \ge 80^\circ\text{C}$。

#### WBS-2.4.4 光學假目標抑制器 (False Positive Resistance $\ge 98\%$)
*   **責任角色**: `[AI-Algo]`
*   **前置相依**: WBS-2.4.3
*   **輸出交付物**: `sentinel-ai/fusion/false_alarm_filter.py`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 若視覺模型偵測到火焰候選框，但熱成像對應區域為環境常溫 ($T < 45^\circ\text{C}$) 且無溫升，強制壓制為 Level 0 (無警報)。
    2. 自動將誤報影像幀儲存至邊緣負樣本庫 (`/data/sentinel/negative_samples`) 供後續分析。
    3. 針對車燈直射、夕陽反射、紅色工服之實測抑制率 $\ge 98\%$。

#### WBS-2.4.5 3 秒滑動窗口雙模態確警計數器與事件發布
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-2.4.4
*   **輸出交付物**: `internal/usecase/alarm/sliding_window.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 實作 3 秒滑動時間窗口計數器（30 幀），只有在窗口內累計超過 18 幀判定為真實火災，方才向系統核心觸發確警。
    2. 杜絕單幀瞬間雜訊引起的誤告警。
    3. 確警後透過 Go 內部 Channel 向 NFPA 72 狀態機發布 `AlarmTriggeredEvent`。

---

### 4.5 前端即時雙光視訊與 60fps Canvas AI 標註畫布 (WBS-2.5) [敏捷切片提前]

#### WBS-2.5.1 React 18 前端專案初始化與深色戰情主題
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: 無 (None)
*   **輸出交付物**: `sentinel-web/src/App.tsx`, `sentinel-web/src/main.tsx`, `sentinel-web/tailwind.config.js`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 初始化 React 18 + Vite + TypeScript 專案，配置安防深曜石黑主題 (`#0B0F17`)。
    2. 整合 TailwindCSS 與基礎 UI Layout 組件。

#### WBS-2.5.2 WebRTC WHEP 低延遲雙光視訊播放組件
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-1.5.1
*   **輸出交付物**: `sentinel-web/src/components/video-player/WhepPlayer.tsx`, `sentinel-web/src/hooks/use-webrtc-stream.ts`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 整合 WHEP (RFC 8825) HTTP POST SDP 交換，實測連線延遲 $< 300\text{ms}$。
    2. 支援可見光與熱成像雙通道切換、並排顯示與子母畫面 (PIP)。

#### WBS-2.5.3 HTML5 Canvas 60fps 動態標註畫布與追蹤游標
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-2.5.2, WBS-2.4.3
*   **輸出交付物**: `sentinel-web/src/components/thermal-overlay/ThermalOverlay.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 實作覆蓋於視訊上層的透明 Canvas 畫布，以 `requestAnimationFrame` 保持 60fps 順暢渲染。
    2. 動態繪製紅色火焰辨識框 (含置信度標籤)、黃色煙霧擴散框。
    3. 動態繪製熱成像最高溫十字追蹤游標與即時攝氏溫度數字標籤。

#### WBS-2.5.4 WebSocket 20Hz 遙測即時連線與座標平滑插值
*   **責任角色**: `[Frontend-Web]`, `[Backend-Core]`
*   **前置相依**: WBS-2.5.3
*   **輸出交付物**: `internal/delivery/ws/hub.go`, `sentinel-web/src/hooks/use-alarm-socket.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. Go 後端以 20Hz 頻率透過 WebSocket 廣播 AI BBox 座標與熱成像最高溫點。
    2. 前端採用線性插值 (LERP) 平滑游標移動軌跡，抑制網路抖動造成的卡頓與抽搐。
    3. 斷線時自動啟動指數退避重連。

---

## 5. Phase 3: 30天錄影儲存與司法存證引擎 (Storage & Forensics Engine)

### 5.1 24/7 常態無損切片錄影引擎 (WBS-3.1)

#### WBS-3.1.1 FFmpeg Supervisor 進程生命週期管理與守護
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.5.1
*   **輸出交付物**: `pkg/storage/ffmpeg_supervisor.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 為每個相機通道（可見光 101/102、熱成像 201）拉起獨立 FFmpeg 守護進程。
    2. 監聽 FFmpeg stderr 輸出與 exit code，若發生 RTSP 斷流崩潰，3 秒內自動拉起重試。
    3. 關閉系統時發送 `SIGINT` 確保 fMP4 moov box 完整封裝寫入。

#### WBS-3.1.2 RTSP 直通 fMP4 10 分鐘無損切片模組 (`-c copy`)
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.1.1
*   **輸出交付物**: `pkg/storage/segmenter.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. FFmpeg 參數配置直通封裝：`-c copy -f segment -segment_time 600 -reset_timestamps 1`。
    2. 切片在關鍵影格 (I-frame/GOP) 處平滑分割，無畫面破損或音訊爆音。
    3. 邊緣主機雙通道切片寫入時，CPU 佔用率嚴格 $< 2\%$。

#### WBS-3.1.3 目錄階層命名規範與磁碟寫入調度
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.1.2
*   **輸出交付物**: `pkg/storage/path_resolver.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 實體儲存目錄格式：`/data/sentinel/recordings/{YYYY}/{MM}/{DD}/{camera_id}/{VISIBLE|THERMAL}/{start_time}.mp4`。
    2. 程式自動依日期建立父目錄（權限 `0755`，owner `sentinel`）。
    3. 檔名包含毫秒級時間戳，避免重啟覆蓋舊檔。

#### WBS-3.1.4 錄影切片完成事件監聽與 PostgreSQL 16 索引入庫
*   **責任角色**: `[Backend-Core]`, `[Backend-API]`
*   **前置相依**: WBS-3.1.3, WBS-1.2.1
*   **輸出交付物**: `internal/repository/postgres/recording_repo.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 當單個 10 分鐘切片寫入完成時，觸發檔案就緒回調。
    2. 自動讀取實際檔案大小 (bytes)、精確起始時間、視訊 Metadata (解析度、編碼)。
    3. 寫入 `recordings` 資料表，資料庫寫入延遲 $< 50\text{ms}$。

---

### 5.2 30 秒記憶體環形隊列預錄緩衝 (WBS-3.2)

#### WBS-3.2.1 記憶體 Slab 環形隊列動態快取模組
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-2.1.1
*   **輸出交付物**: `pkg/storage/preroll_buffer.go`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 為每個通道在記憶體中維護 30 秒長度的視訊封包環形隊列 (Slab Buffer，約 15MB/路)。
    2. 確保記憶體隊列第一幀永遠是合法的 SPS/PPS/IDR 關鍵影格，保證解碼開畫即時性。
    3. 記憶體開銷嚴格受控，不發生 OOM 溢出。

#### WBS-3.2.2 火警事件觸發時 Pre-roll 環存直通固化寫入
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.2.1, WBS-2.4.5
*   **輸出交付物**: `internal/usecase/recording/event_dumper.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 當火警確警事件 (`AlarmTriggeredEvent`) 觸發瞬間，後端立即鎖定前 30 秒記憶體緩衝。
    2. 非同步啟動寫盤任務，將記憶體中前 30 秒視訊封包直通寫入磁碟暫存檔。
    3. 寫盤過程耗時 $< 500\text{ms}$，不阻塞串流轉發主線程。

#### WBS-3.2.3 事件影片片段前後拼裝與資料庫標記
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.2.2
*   **輸出交付物**: `internal/usecase/recording/clip_assembler.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 持續錄製警報觸發後 60 秒視訊，與前 30 秒緩衝透過 FFmpeg concat 協議無縫縫合為 90 秒事件短片。
    2. 寫入 `alarm_events.clip_path` 欄位。
    3. 將涵蓋該時段的常態切片 `recordings.has_alarm` 欄位標記為 `TRUE`，禁止常態刪除。

---

### 5.3 儲存水位監控與 FIFO 滾動清除 (WBS-3.3)

#### WBS-3.3.1 磁碟使用率即時監控守護任務
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.3.1
*   **輸出交付物**: `pkg/storage/watermark_watcher.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 每 60 秒透過系統呼叫 `statvfs` 檢查錄影磁碟掛載點 `/data/sentinel/recordings` 之可用空間。
    2. 計算磁碟已用百分比，回饋至 `/readyz` 健康檢查探針與 WebSocket 遙測數據。

#### WBS-3.3.2 90% 水位觸發第 31 天常態綠色錄影 FIFO 滾動清除
*   **責任角色**: `[Backend-Core]`, `[Backend-API]`
*   **前置相依**: WBS-3.3.1, WBS-1.2.1
*   **輸出交付物**: `internal/usecase/recording/fifo_cleaner.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 當磁碟水位達到 $90\%$ 或檔案日期超過 30 天時，觸發清除排程。
    2. 僅查詢 `has_alarm = FALSE` 且日期最舊（第 31 天）的常態錄影切片。
    3. 批次刪除實體檔案並在資料庫執行軟刪除 (`deleted_at = NOW()`)，水位回降至 $85\%$ 以下停止。

#### WBS-3.3.3 95% 緊急水位處置與告警推播
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.3.2
*   **輸出交付物**: `internal/usecase/recording/emergency_purge.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 當磁碟飆升至 $95\%$ 極限水位時，系統發出 Level 3 Trouble 故障告警。
    2. 暫停子碼流錄影，優先保證主碼流與火警事件儲存。
    3. 透過 WebSocket 向前端彈窗警示「磁碟容量嚴重不足」。

#### WBS-3.3.4 火警事件錄影保護目錄隔離與 90 天鎖定
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.3.2
*   **輸出交付物**: `pkg/storage/alarm_retention.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 所有標記 `has_alarm = TRUE` 之切片與 90 秒警報短片，實體保存於保護子目錄。
    2. FIFO 清除程式無條件跳過保護檔案，法定留存期至少 90 天（或直到管理員二級授權復歸）。
    3. 撰寫單元測試模擬 100 筆過期檔案清除，驗證零事件檔案遭誤刪。

---

### 5.4 司法級存證防偽與匯出服務 (WBS-3.4)

#### WBS-3.4.1 切片檔案串流即時 SHA-256 數位指紋計算
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.1.4
*   **輸出交付物**: `pkg/storage/sha256_hasher.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 在切片寫盤關閉瞬間，使用 Go `crypto/sha256` 串流計算整個 MP4 檔案之 256 位元雜湊。
    2. 存入 `recordings.sha256_hash` 欄位。
    3. 200MB 檔案雜湊計算時間 $< 100\text{ms}$，無阻塞主執行緒。

#### WBS-3.4.2 歷史錄影自定義時間區間異步剪輯 API
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-3.4.1
*   **輸出交付物**: `internal/delivery/http/handler_recording.go`, `internal/usecase/recording/export.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 實作 `POST /api/v1/recordings/export` API，接收相機 ID、起訖時間戳（最大跨度 2 小時）。
    2. 後端建立非同步 Worker 調度 FFmpeg 精確裁切多個 10 分鐘切片並串接。
    3. 實作 `GET /api/v1/recordings/export/{task_id}` 查詢百分比進度與下載連結。

#### WBS-3.4.3 動態操作員資訊/時間戳/SHA-256 浮水印燒錄
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-3.4.2
*   **輸出交付物**: `pkg/storage/watermark_filter.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 匯出影片時可選燒錄半透明浮水印（操作員帳號、匯出當下時間戳、相機名稱）。
    2. 畫面底部邊緣以等寬字體燒錄該片段專屬之 SHA-256 原始特徵雜湊。
    3. 輸出標準 H.264 / AAC MP4 檔案，可在任意通用播放器播放。

#### WBS-3.4.4 存證匯出包裹校驗與驗證工具/報告生成
*   **責任角色**: `[Backend-API]`, `[QA-Lead]`
*   **前置相依**: WBS-3.4.3
*   **輸出交付物**: `pkg/storage/manifest_generator.go`, `cmd/verify-clip/main.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 匯出壓縮包（ZIP）內包含視訊檔案與司法清單 `manifest.json`。
    2. 提供獨立驗證工具二進位檔 `verify-clip`，讀取 MP4 重新計算雜湊並核對 `manifest.json`，輸出驗證通過/篡改報告。

---

## 6. Phase 4: NFPA 72 消防狀態機與工控硬體聯動 (Alarm State Machine & Industrial I/O)

### 6.1 NFPA 72 五階層次狀態機 (WBS-4.1)

#### WBS-4.1.1 五階狀態定義與轉換規則實作
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-1.3.1
*   **輸出交付物**: `pkg/nfpa/state_machine.go`, `pkg/nfpa/states.go`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 嚴格實作 5 大狀態：`NORMAL`, `LEVEL2_PREALARM`, `LEVEL1_ALARM`, `ACKNOWLEDGED`, `SILENCED`。
    2. 定義合規狀態轉換矩陣：不允許從 `NORMAL` 直跳 `SILENCED`；`LEVEL1_ALARM` 必須先經過 `ACK` 才能轉 `SILENCED`。
    3. 每個狀態轉換事件寫入內部 Audit Channel。

#### WBS-4.1.2 狀態機事件處理隊列與併發安全保護
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-4.1.1
*   **輸出交付物**: `pkg/nfpa/event_queue.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 採用 Go Channel (容量 1000) 實作事件串行化處理隊列，徹底杜絕競態條件 (Race Conditions)。
    2. 多路相機同時觸發確警時，狀態機自動維持最嚴苛之最高等級狀態。
    3. 併發測試（100 個併發協程提交警報與 ACK）無死鎖或狀態混亂。

#### WBS-4.1.3 警報升級與 180 秒調查超時看門狗計時器
*   **責任角色**: `[Backend-Core]`
*   **前置相依**: WBS-4.1.2
*   **輸出交付物**: `pkg/nfpa/watchdog_timer.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 當操作員按下 ACK 後，狀態機啟動 NFPA 72 標準 180 秒調查倒數計時器。
    2. 若 180 秒內未完成復歸且無進一步消音，系統自動重新升級回 `LEVEL1_ALARM` 並重啟現場警笛。
    3. 計時器支援精確暫停、重設與動態查詢剩餘秒數。

#### WBS-4.1.4 二級授權密碼復歸驗證與現場降溫安全防護
*   **責任角色**: `[Backend-API]`, `[Backend-Core]`
*   **前置相依**: WBS-4.1.3
*   **輸出交付物**: `internal/usecase/alarm/reset_guard.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 執行 `POST /api/v1/alarms/{id}/reset` 必須傳入具備 `SAFETY_ENG` 或 `ADMIN` 權限之二級驗證密碼。
    2. 安全門禁防護：復歸前系統主動檢查該相機熱成像當下實測溫度，若現場 $T_{\max} > 50^\circ\text{C}$，禁止復歸並提示「現場仍處於異常高溫」。

---

### 6.2 工業 Modbus TCP 協議通訊驅動 (WBS-4.2)

#### WBS-4.2.1 Modbus TCP 主站連線池與斷線重連管理
*   **責任角色**: `[Firmware/IO]`
*   **前置相依**: WBS-1.3.1
*   **輸出交付物**: `pkg/modbus/client.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 基於 `simonvetter/modbus` 實作 TCP 主站客戶端，支援配置 PLC/模組 IP 與 Port 502。
    2. 內建 1 秒週期心跳檢測；斷線時啟動每隔 2 秒非同步重連，重連過程不影響主服務運行。
    3. 連線狀態變更即時推播至系統健康檢查模組。

#### WBS-4.2.2 保持暫存器與線圈映射表定義
*   **責任角色**: `[Firmware/IO]`
*   **前置相依**: WBS-4.2.1
*   **輸出交付物**: `pkg/modbus/register_map.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 實體對應：線圈 0001 (通道 1 火警輸出 DO)、0002 (通道 2 火警輸出 DO)、0008 (全域故障 Trouble DO)。
    2. 保持暫存器 40001 ~ 40004 寫入當前實測溫度整數值（乘以 10 放大倍率）。
    3. 單元測試驗證 Modbus PDU 封包解析與封裝符合 Modbus Application Protocol V1.1b3。

#### WBS-4.2.3 Form C 實體繼電器乾接點寫入與物理鎖存 (Latched)
*   **責任角色**: `[Firmware/IO]`, `[Backend-Core]`
*   **前置相依**: WBS-4.2.2, WBS-4.1.1
*   **輸出交付物**: `pkg/modbus/relay_controller.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 當火警確警觸發時，透過 Modbus 功能碼 05 (Write Single Coil) 將對應繼電器閉合（輸出高電位）。
    2. 實作物理鎖存特性：火源即使消失，繼電器持續保持閉合狀態，直到系統收到手動 Reset 信令。
    3. 繼電器輸出動作時間 $\le 50\text{ms}$。

#### WBS-4.2.4 故障安全 (Fail-Safe) 斷電自動常閉 (NC) 硬體防護
*   **責任角色**: `[Firmware/IO]`
*   **前置相依**: WBS-4.2.3
*   **輸出交付物**: `docs/modbus_wiring_diagram.md`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 系統硬體故障繼電器採用常閉 (Normally Closed) 接線。
    2. 邊緣主機斷電、程式崩潰或 Watchdog 逾時未喂狗時，繼電器線圈失電自動復位閉合，向外部消防總機輸出故障迴路訊號。
    3. 現場拔除網路線與電源線，消防總機 2 秒內響起故障告警。

---

### 6.3 4G/GSM 語音撥號與緊急簡訊升級 (WBS-4.3)

#### WBS-4.3.1 GSM 工控模組串列埠 (`/dev/ttyUSB0`) AT 指令驅動
*   **責任角色**: `[Firmware/IO]`
*   **前置相依**: WBS-1.1.2
*   **輸出交付物**: `pkg/gsm/at_driver.go`, `pkg/gsm/serial_client.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 透過 Linux 虛擬串列埠 `/dev/ttyUSB0` (波特率 115200) 通訊。
    2. 正確發送 `AT` (探測), `AT+CSQ` (訊號強度查詢), `AT+CPIN?` (SIM 卡狀態)。
    3. 訊號強度定時每 30 秒查詢並回報至系統 Zone A 狀態列。

#### WBS-4.3.2 60 秒未確認 (ACK) 自動逾期升級撥號狀態機
*   **責任角色**: `[Firmware/IO]`, `[Backend-Core]`
*   **前置相依**: WBS-4.3.1, WBS-4.1.1
*   **輸出交付物**: `internal/usecase/alarm/escalation_worker.go`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 火警確警觸發當下，啟動 60 秒未確認計時器。
    2. 若 60 秒內有操作員點擊 ACK，立即取消通報任務。
    3. 若計時器歸零，後端自動調度 GSM 撥號引擎，啟動第一順位主管電話撥打。

#### WBS-4.3.3 緊急通知聯絡人表優先序遍歷與輪詢撥號
*   **責任角色**: `[Firmware/IO]`, `[Backend-API]`
*   **前置相依**: WBS-4.3.2, WBS-1.2.1
*   **輸出交付物**: `internal/repository/postgres/contact_repo.go`, `pkg/gsm/dialer.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 查詢 `notification_contacts` 依 `priority_order ASC` 排序之啟用名冊。
    2. 發送 `ATD<phone_number>;` 撥打電話，振鈴 30 秒無人接聽自動掛斷 (`ATH`) 並順延撥打次一順位聯絡人。
    3. 接通後播放內建 TTS 語音警報（「警告，化學倉發生火災，請立即處置」）。

#### WBS-4.3.4 火警事件 SMS 簡訊模板與 UTF-8/UCS2 編碼發送
*   **責任角色**: `[Firmware/IO]`
*   **前置相依**: WBS-4.3.1
*   **輸出交付物**: `pkg/gsm/sms_sender.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 實作 PDU 模式與 UCS2 中文簡訊編碼。
    2. 簡訊內容動態組合：「【Sentinel 消防預警】{時間} {相機名稱} 發生 {FLAME/SMOKE} 火警！實測最高溫 {溫度}°C，請儘速排查！」。
    3. 實機發送測試，手機在 15 秒內成功收到完整中文簡訊。

---

### 6.4 司法審計與合規事件追蹤 (WBS-4.4)

#### WBS-4.4.1 操作行為攔截器與 PostgreSQL `audit_logs` 完整寫入
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-1.3.1, WBS-1.2.1
*   **輸出交付物**: `internal/delivery/http/middleware/audit.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. Gin 路由中間件攔截所有非 GET 請求（新增相機、修改規則、ACK、消音、復歸）。
    2. 記錄操作員 ID、姓名、來源 IP、API 動作代碼以及前後參數 Diff JSON。
    3. 寫入 `audit_logs` 表，寫入失敗時觸發本地 fallback 日誌，不可阻斷正常消防操作。

#### WBS-4.4.2 警報處置全歷程追蹤與不可篡改時戳留存
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-4.4.1, WBS-4.1.1
*   **輸出交付物**: `internal/usecase/alarm/audit_tracker.go`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 每次警報事件從 `TRIGGERED` $\to$ `ACK` $\to$ `SILENCED` $\to$ `RESET` 之精確時戳與經手人員全部寫入關聯紀錄。
    2. 任何角色（包括系統管理員）均無權限透過 API 刪除或修改審計日誌。

#### WBS-4.4.3 外部 RFC 5424 Syslog 轉發與合規報表導出
*   **責任角色**: `[Backend-API]`
*   **前置相依**: WBS-4.4.2
*   **輸出交付物**: `pkg/logger/syslog_forwarder.go`, `internal/usecase/audit/export.go`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 支援將火警確警與復歸事件以 RFC 5424 格式即時轉發至廠區外部 Syslog 伺服器 (UDP/TCP Port 514)。
    2. 實作 PDF/CSV 格式之「NFPA 72 消防事件年度合規審計清單」導出 API。

---

## 7. Phase 5: Web 戰情控制台開發 (React 18 + Vite Web Dashboard)

### 7.1 前端工程基礎架構與主題設計系統 (WBS-5.1)

#### WBS-5.1.1 Vite 5 + React 18 + TypeScript + TailwindCSS 項目骨架搭建
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-1.1.3
*   **輸出交付物**: `sentinel-web/` (基礎骨架代碼), `sentinel-web/tsconfig.json`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. TypeScript 配置嚴格模式（`"strict": true`），全域禁止使用 `any` 型別。
    2. 整合 TailwindCSS 3.4，熱重載正常運行，生產打包無類型錯誤。

#### WBS-5.1.2 深曜石黑安防專用主題 Token 與等寬數字字階配置
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.1
*   **輸出交付物**: `sentinel-web/tailwind.config.js`, `sentinel-web/src/index.css`
*   **工期預估**: 2 SP (2 人天)
*   **驗收條件**:
    1. 完整定義 SPEC 規範色彩 Token (`color-alert-critical: #DC2626`, `color-bg-canvas: #0B0F17` 等)。
    2. 引入 `JetBrains Mono` 字型，全域數值與時間戳強制套用 `font-variant-numeric: tabular-nums`。

#### WBS-5.1.3 NFPA 72 Web Audio 合規音效播放引擎
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.1
*   **輸出交付物**: `sentinel-web/src/utils/alarm-audio.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 基於 Web Audio API 原生 Oscillator 合成 NFPA 72 Temporal-3 音頻（520Hz 方波：0.5s 鳴 $\to$ 0.5s 停 $\to$ 0.5s 鳴 $\to$ 0.5s 停 $\to$ 0.5s 鳴 $\to$ 1.5s 停）。
    2. 支援瀏覽器自動播放限制 (Autoplay Policy) 友善解鎖機制（首次點擊頁面解鎖 AudioContext）。
    3. 提供 `play()`, `silence()`, `stop()` 乾淨控制接口。

#### WBS-5.1.4 Zustand 全域狀態樹與 Axios HTTP 客戶端
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.1
*   **輸出交付物**: `sentinel-web/src/stores/`, `sentinel-web/src/api/client.ts`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 建立 `auth-store`, `camera-store`, `alarm-store`, `telemetry-store`。
    2. Axios 攔截器自動注入 JWT Token 與 `X-Request-ID`，遭遇 401 自動以 Refresh Token 靜默刷新。
    3. 錯誤回應自動遵循 RFC 7807 結構解析並展示 Toast。

#### WBS-5.1.5 WebSocket 全雙工客戶端與自動重連機制
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.4
*   **輸出交付物**: `sentinel-web/src/hooks/use-alarm-socket.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 建立與 `/ws/v1/cameras/{id}/telemetry` 及全域告警推播之連線。
    2. 斷線時以指數退避演算法（1s, 2s, 5s）自動重連。
    3. 連線狀態即時反應於頂部 Zone A 狀態燈。

---

### 7.2 即時戰情中心與多分割播放器 (WBS-5.2)

#### WBS-5.2.1 1/4/9/16 分割動態格網佈局組件 (Smart Grid)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.2
*   **輸出交付物**: `sentinel-web/src/pages/live-view/SmartGrid.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 支援點擊切換 1 分割、4 分割、9 分割、16 分割版面。
    2. 採用 CSS Grid 佈局，視窗縮放時維持 16:9 或 4:3 比例自適應無變形。
    3. 雙擊任意分割畫面可平滑全屏放大為單分割，再次雙擊還原。

#### WBS-5.2.2 WebRTC WHEP 低延遲播放器組件封裝
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.1, WBS-1.5.3
*   **輸出交付物**: `sentinel-web/src/components/video-player/WhepPlayer.tsx`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 使用原生的 `RTCPeerConnection` 實作 WHEP 協商流程。
    2. 實測首影開畫時間 $< 600\text{ms}$，平均播放延遲 $< 300\text{ms}$。
    3. 封裝斷流自動重試與 Jitter Buffer 自適應機制。

#### WBS-5.2.3 雙光同屏模式切換 (並排 / 畫中畫 PIP / WebGL 透明疊加)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.2
*   **輸出交付物**: `sentinel-web/src/components/video-player/DualSpectrumView.tsx`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 支援三種排版模式：左右並排 (Side-by-side)、子母畫面 (PIP)、透明疊加 (Overlay)。
    2. 疊加模式下透過 WebGL Shader 混合可見光與熱成像紋理，支援 Slider 即時調節透明度 (0~100%)。
    3. 切換模式時串流連線不中斷重連。

#### WBS-5.2.4 多碼流動態排程切換 (主碼流 4K / 子碼流 720p)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.2
*   **輸出交付物**: `sentinel-web/src/hooks/use-stream-scheduler.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 9/16 分割模式下，所有畫面自動請求低解析度子碼流（102 通道），維持客戶端 CPU 佔用率 $\le 25\%$。
    2. 單路點選放大後，自動無縫升級請求可見光 4K 主碼流（101 通道）。
    3. 碼流切換過程無黑屏，過渡延遲 $< 500\text{ms}$。

#### WBS-5.2.5 8 向 PTZ 雲台控制輪盤與變焦控制組件
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.1
*   **輸出交付物**: `sentinel-web/src/components/ptz-controller/PtzPad.tsx`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 提供上、下、左、右及 4 個對角方向虛擬按鈕與 Zoom In/Out 滑桿。
    2. 滑鼠按住 (`onMouseDown`) 發送轉動信令，滑鼠放開 (`onMouseUp`) 發送停止信令。
    3. 非 PTZ 攝影機時組件自動置灰並提示。

#### WBS-5.2.6 Web Audio 16kHz PCM 採樣與 PTT 雙向語音對講組件
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.2
*   **輸出交付物**: `sentinel-web/src/hooks/use-audio-talk.ts`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 使用 `AudioContext` 擷取麥克風輸入，重採樣為 16kHz 單聲道 PCM/G.711u。
    2. 按住 PTT 按鈕發送音訊至 WebRTC 音訊反向軌道，放開立即中斷傳輸。
    3. 音訊傳輸延遲 $< 200\text{ms}$，無明顯回授哮叫。

---

### 7.3 60fps 動態 Canvas OSD 視覺層 (WBS-5.3)

#### WBS-5.3.1 HTML5 Canvas 高性能雙緩衝渲染層封裝
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.2.2
*   **輸出交付物**: `sentinel-web/src/components/thermal-overlay/OsdCanvas.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. Canvas 覆蓋於 Video 元件上方，解析度與視訊實際解析度嚴格 $1:1$ 綁定。
    2. 使用 `requestAnimationFrame` 實現 60fps 穩定渲染迴圈。
    3. 採用離屏 Canvas (OffscreenCanvas) 或雙緩衝技術，消除畫面撕裂。

#### WBS-5.3.2 60fps 火焰與煙霧動態目標框與呼吸紅框渲染
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.3.1, WBS-5.1.5
*   **輸出交付物**: `sentinel-web/src/components/thermal-overlay/bbox_renderer.ts`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 解析 WebSocket 傳入之 `bbox_json` 歸一化座標並還原為 Canvas 像素座標。
    2. 火警確警時邊界框套用 1Hz 頻率呼吸閃爍與紅色外發光效果。
    3. 框體上方清晰繪製標籤：`FLAME 94.2%` 或 `SMOKE 88.5%`。

#### WBS-5.3.3 全場景最高溫動態追蹤十字游標與溫度標籤
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.3.1
*   **輸出交付物**: `sentinel-web/src/components/thermal-overlay/crosshair_renderer.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 解析熱成像傳感器最高溫點座標 $(x,y)$ 與實測溫度值。
    2. 繪製紅色動態十字追蹤游標，游標旁常駐溫度標籤（如 `MAX: 142.8°C`）。
    3. 溫度數值更新平滑，動態追蹤延遲差 $\le 50\text{ms}$。

#### WBS-5.3.4 自定義 ROI 多邊形/線/點測溫警戒區動態高亮
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.3.1
*   **輸出交付物**: `sentinel-web/src/components/thermal-overlay/roi_renderer.ts`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 讀取並繪製該相機所有啟用的 ROI 規則（點、線、多邊形）。
    2. 正常狀態下以半透明綠色邊框展示，超溫時自動變色為黃色（二級預警）或紅色（一級確警）。

---

### 7.4 30 天歷史回放與智慧彩色時間軸 (WBS-5.4)

#### WBS-5.4.1 四色智慧時間軸 Canvas 組件實作
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.2
*   **輸出交付物**: `sentinel-web/src/components/timeline/QuadColorTimeline.tsx`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 實作 24 小時時間標尺，精確繪製四色區間：綠色 (常態錄影)、黃色 (移動偵測)、紅色 (火警事件)、橙色 (超溫預警)。
    2. 支援滑鼠滾輪縮放時間跨度（24小時 $\leftrightarrow$ 2小時 $\leftrightarrow$ 10分鐘）。
    3. 支援時間軸平滑左右拖曳。

#### WBS-5.4.2 時間軸懸停縮圖預覽卡片 (200ms 防抖)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.4.1
*   **輸出交付物**: `sentinel-web/src/components/timeline/ThumbnailPreview.tsx`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 滑鼠懸停於時間軸上方時，顯示時間指針標線與懸浮縮圖卡片。
    2. 加入 200ms 防抖機制向後端請求對應時間點之縮圖 WebP。
    3. 滑鼠移開後 100ms 內淡出隱藏。

#### WBS-5.4.3 雙通道 (可見光+熱成像) 幀級時間戳對齊同步播放
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.4.1
*   **輸出交付物**: `sentinel-web/src/pages/playback/SyncVideoPlayer.tsx`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 左右兩路 HTML5 Video 同步播放可見光與熱成像切片。
    2. 拖曳時間軸點擊任意位置時，兩路視訊同步 Seek，畫面時間差 $\le 40\text{ms}$（幀級對齊）。
    3. 首影載入播放時間 $\le 1$ 秒。

#### WBS-5.4.4 0.5x~16x 多倍速播放與逐幀步進控制
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.4.3
*   **輸出交付物**: `sentinel-web/src/pages/playback/PlaybackControls.tsx`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 支援切換 0.5x, 1x, 2x, 4x, 8x, 16x 播放倍速。
    2. 支援單幀後退 (`btn-frame-prev`) 與單幀前進 (`btn-frame-next`)，步進精度約 33ms。
    3. 高倍速播放無記憶體洩漏與崩潰現象。

#### WBS-5.4.5 畫布區域框選動態快索 (Smart Search) 介面
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.4.3
*   **輸出交付物**: `sentinel-web/src/pages/playback/SmartSearchDrawer.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 使用者可在回放畫面上拖曳拉出矩形檢索區域。
    2. 發送區域座標至後端 `POST /api/v1/recordings/smart-search`。
    3. 時間軸即時篩選並高亮標記該區域內曾發生移動或溫升的事件點。

#### WBS-5.4.6 錄影片段剪輯選取桿與匯出任務進度展示
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.4.1, WBS-3.4.2
*   **輸出交付物**: `sentinel-web/src/pages/playback/ClipExporter.tsx`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 時間軸上提供雙向游標滑桿，自由圈選剪輯開始與結束時間（限制 2 小時以內）。
    2. 點擊匯出跳出設定對話框（勾選是否燒錄浮水印與 SHA-256 簽章）。
    3. 即時輪詢任務進度條 (0%~100%)，完成後提供一鍵下載按鈕。

---

### 7.5 警報處置中心與相機空間標定 (WBS-5.5)

#### WBS-5.5.1 NFPA 72 全螢幕火警緊急告警彈窗
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.3, WBS-5.1.5
*   **輸出交付物**: `sentinel-web/src/components/modal/FireAlarmModal.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 當火警確警事件到達時，無視當前頁面強制彈出全螢幕強模態對話框。
    2. 同步觸發 Temporal-3 蜂鳴音響與全屏紅色呼吸光效。
    3. 清晰展示起火點位、雙光抓拍即時快照與實測最高溫數值。

#### WBS-5.5.2 警報處置三階控制台 (ACK / Silence / 二級密碼 Reset)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.5.1, WBS-4.1.1
*   **輸出交付物**: `sentinel-web/src/pages/alarm-center/AlarmActionPanel.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 點擊「確認 (ACK)」關閉控制台鳴響，介面啟動 60 秒升級計時器與 180 秒調查倒數。
    2. 點擊「現場消音 (Silence)」下發消音指令。
    3. 點擊「系統復歸 (Reset)」彈出二級授權密碼框，密碼錯誤時鎖定 5 分鐘，密碼正確且現場降溫後復位。

#### WBS-5.5.3 雙光相機 4 點空間標定畫布
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.3.1, WBS-2.4.1
*   **輸出交付物**: `sentinel-web/src/pages/camera-management/CalibrationCanvas.tsx`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 左右分屏展示可見光與熱成像畫面，支援滑鼠點擊標註 4 個對應特徵點。
    2. 標註點支援滑鼠拖曳微調座標，雙側皆滿 4 點後啟動「計算單應性矩陣」按鈕。
    3. 發送至後端驗算，後端回傳投影誤差 $< 5\%$ 則保存入庫。

#### WBS-5.5.4 測溫規則幾何配置器 (Spot/Line/Polygon ROI 繪圖工具)
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.3.1
*   **輸出交付物**: `sentinel-web/src/pages/camera-management/RoiRuleEditor.tsx`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 支援在熱成像畫面上繪製點 (Spot)、線 (Line)、自定義多邊形 (Polygon)。
    2. 表單配置該 ROI 之預警溫度、確警溫度、RoR 溫升率、表面發射率 (0.95)、距離 (米)。
    3. 座標即時歸一化為 $0.0 \sim 1.0$ 並校驗多邊形頂點數 $\ge 3$。

#### WBS-5.5.5 司法審計日誌檢索與防篡改明細視圖
*   **責任角色**: `[Frontend-Web]`
*   **前置相依**: WBS-5.1.4, WBS-4.4.1
*   **輸出交付物**: `sentinel-web/src/pages/audit/AuditLogTable.tsx`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 提供日期時間範圍、操作員、動作類型篩選表格。
    2. 點擊單筆紀錄可展開檢視變更前後的 JSON Diff 比較。
    3. 介面禁止任何刪除或編輯操作按鈕。

---

## 8. Phase 6: 跨平台行動 App 開發 (Flutter iOS/Android/Tablet)

### 8.1 Flutter 行動端底層基礎與身份驗證 (WBS-6.1)

#### WBS-6.1.1 Flutter 3.24 + Dart 3.5 項目骨架與 Feature-Driven 架構
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: 無 (None)
*   **輸出交付物**: `sentinel-mobile/` (專案基礎代碼), `sentinel-mobile/pubspec.yaml`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 基於 Feature-Driven 目錄架構，配置 Riverpod 2.5 依賴注入與全域狀態管理。
    2. 支援 iOS (最低 iOS 15) 與 Android (最低 Android API 26) 雙平台無報錯編譯運行。

#### WBS-6.1.2 深曜石黑安防工業主題與 Dio HTTP / WebSocket 模組
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.1
*   **輸出交付物**: `sentinel-mobile/lib/core/theme/`, `sentinel-mobile/lib/core/network/`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 實作深曜石黑深色安防工業視覺主題（高對比度、夜間防眩光）。
    2. 封裝 Dio 客戶端，支援請求超時、Token 自動注入與 401 自動刷新。
    3. 整合 `web_socket_channel` 實現行動端全雙工長連線。

#### WBS-6.1.3 生物辨識登入 (Face ID / Fingerprint) 與安全存儲
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.2
*   **輸出交付物**: `sentinel-mobile/lib/features/auth/biometric_service.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 整合 `local_auth` 支援 Face ID、Touch ID 及 Android 螢幕指紋辨識。
    2. 驗證通過後從 `flutter_secure_storage` (iOS Keychain / Android KeyStore) 讀取加密 Token 實現秒登。

#### WBS-6.1.4 工業平板 (Tablet) 寬螢幕自適應雙欄佈局
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.1
*   **輸出交付物**: `sentinel-mobile/lib/features/live_monitoring/tablet_scaffold.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 透過 `LayoutBuilder` 判斷螢幕寬度：寬度 $\ge 768\text{dp}$ 自動啟用左右雙欄佈局（左側相機列表、右側即時戰情視圖）。
    2. 手機端直屏下自動切換為標準單欄導航。

---

### 8.2 雙軌高優先級推播通知體系 (WBS-6.2)

#### WBS-6.2.1 Apple APNs Critical Alerts 權限與突破靜音告警
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.1
*   **輸出交付物**: `sentinel-mobile/ios/Runner/AppDelegate.swift`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 配置 Apple Developer 專屬 `com.apple.developer.usernotifications.critical-alerts` 授權證書。
    2. 收到火警 APNs Payload 時，即使 iPhone 處於靜音模式或勿擾模式 (Do Not Disturb)，強制以最高音量鳴響 Temporal-3 音效。
    3. 實機測試突破靜音響鈴成功率 100%。

#### WBS-6.2.2 Google FCM 高優先級訊息接收與後台喚醒
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.1
*   **輸出交付物**: `sentinel-mobile/lib/services/fcm_notification_service.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 配置 FCM `priority: "high"` 與 `content_available: true`。
    2. 當 App 處於後台或進程被殺死時，收到通知 3 秒內喚醒背景服務並在通知欄置頂警示。

#### WBS-6.2.3 富媒體推播展示 (5 秒火警 MP4 短片 / 雙光快照)
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.2.1, WBS-6.2.2
*   **輸出交付物**: `sentinel-mobile/lib/services/rich_notification_handler.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 下拉手機推播橫幅可直接展開預覽 5 秒起火現場動態 MP4 短片或雙光對比快照。
    2. 點擊推播通知，App 立即冷啟動並精確深層跳轉至該火警事件處置詳情頁。

#### WBS-6.2.4 局域網離線長連線 (WSS) 本地通知備援 (Local Notification)
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.2
*   **輸出交付物**: `sentinel-mobile/lib/services/local_push_fallback.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 當廠區外網斷線時，App 自動維持與邊緣主機內網 WebSocket 長連線。
    2. 透過 `flutter_local_notifications` 在本地直接發起全螢幕最高級別警報，無外網依賴。

---

### 8.3 行動端即時串流與雙向對講 (WBS-6.3)

#### WBS-6.3.1 `flutter_webrtc` 整合與子碼流自適應拉流 (TTFF $<1$s)
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.1, WBS-1.5.3
*   **輸出交付物**: `sentinel-mobile/lib/features/live_monitoring/webrtc_player.dart`
*   **工期預估**: 5 SP (5 人天)
*   **驗收條件**:
    1. 整合 `flutter_webrtc` 插件，實作 WHEP 行動客戶端。
    2. 行動端預設拉取 720p 子碼流以節省 4G/5G 流量與手機電量。
    3. 實測開畫時間 (TTFF) $< 1$ 秒，渲染幀率穩定在 25fps 以上。

#### WBS-6.3.2 行動端雙光畫面排版 (左右 / PIP) 與全螢幕橫豎屏
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.3.1
*   **輸出交付物**: `sentinel-mobile/lib/features/live_monitoring/dual_view_widget.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 支援單指滑動切換「可見光主畫面」、「熱成像主畫面」或「子母畫面 (PIP)」。
    2. 手機旋轉為橫屏時，自動隱藏頂部與底部導航，進入全螢幕沉浸式監控模式。

#### WBS-6.3.3 長按 PTT 雙向語音對講模組
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.3.1
*   **輸出交付物**: `sentinel-mobile/lib/features/live_monitoring/ptt_button.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 畫面中央下方提供圓形「按住對講」PTT 按鈕，按住時手機產生震動反饋並開啟麥克風採樣。
    2. 語音透過 WebRTC Audio Track 上行至邊緣主機並由相機喇叭輸出。
    3. 放開按鈕立即切斷音訊採樣，防止現場背景噪音持續外傳。

#### WBS-6.3.4 手勢虛擬搖桿 PTZ 雲台控制組件
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.3.1
*   **輸出交付物**: `sentinel-mobile/lib/features/live_monitoring/virtual_joystick.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 螢幕右下角提供半透明虛擬搖桿，支援 360 度任意方向手勢拖曳。
    2. 雙指捏合 (Pinch-to-zoom) 手勢直接控制攝影機光學變焦 (Zoom In / Out)。

---

### 8.4 行動端警報處置與時間軸檢索 (WBS-6.4)

#### WBS-6.4.1 緊急火警全螢幕告警彈窗與震動音效連動
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.2.1
*   **輸出交付物**: `sentinel-mobile/lib/features/alarms/emergency_alarm_dialog.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 收到火警訊號時彈出高優先級全螢幕 Dialog，伴隨手機持續強烈震動與警報聲。
    2. 顯示起火點位、雙光快照、實測最高溫與 60 秒 ACK 倒數計時環。

#### WBS-6.4.2 行動端警報確認 (ACK) 與二級授權復歸 (Reset)
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.4.1, WBS-4.1.4
*   **輸出交付物**: `sentinel-mobile/lib/features/alarms/alarm_action_sheet.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 提供滑動確認條 (Slide to ACK)，防止巡檢人員在奔跑中誤觸。
    2. 復歸按鈕調用生物辨識或密碼輸入，驗證通過後方可下發 Reset 指令。

#### WBS-6.4.3 單指滑動快索時間軸 (Fluid Scrubbing Timeline)
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.1.2
*   **輸出交付物**: `sentinel-mobile/lib/features/recordings/mobile_timeline.dart`
*   **工期預估**: 4 SP (4 人天)
*   **驗收條件**:
    1. 針對觸控螢幕優化的單指滑動時間軸，左右滑動時伴隨微觸覺反饋 (Haptic Feedback)。
    2. 滑動過程即時展示該時刻縮圖預覽，放開手指後 500ms 內啟動該段影片播放。

#### WBS-6.4.4 事件短片下載至手機相簿與 SHA-256 司法驗證
*   **責任角色**: `[Mobile-Eng]`
*   **前置相依**: WBS-6.4.3
*   **輸出交付物**: `sentinel-mobile/lib/features/recordings/clip_downloader.dart`
*   **工期預估**: 3 SP (3 人天)
*   **驗收條件**:
    1. 支援將 90 秒火警事件短片一鍵下載並保存至 iOS 照片庫 / Android 相簿。
    2. 下載時自動計算本機 SHA-256 雜湊並與伺服器回傳值比對，彈窗提示「司法簽章相符，未遭篡改」。

---

## 9. 專案里程碑與品質門禁 (Milestones & Quality Gates)

為確保專案推進過程具備嚴格的階段成果驗收與風險阻斷機制，全案設置 6 大里程碑 (Milestones) 與品質門禁 (Quality Gates)：

| 里程碑代碼 | 里程碑名稱 (Milestone Title) | 預計達成時間 | 關鍵審查 Deliverables | 品質門禁審查標準 (Pass Criteria) | 審查負責人 |
| :---: | :---: | :---: | :--- | :--- | :---: |
| **M1** | **基礎設施與相機接入就緒**<br>(Ingestion Ready) | 第 4 週結束 | Docker 微服務、PostgreSQL DDL、海康 ISAPI 驅動、go2rtc 串流網關 | 1. 5 微服務健康啟動且熱重載就緒<br>2. 雙光相機 3 路 RTSP 穩定接入<br>3. ISAPI 測溫數據正常解析 | `[SRE/DevOps]`<br>`[Backend-Core]` |
| **M2** | **AI 雙光時空融合打通**<br>(AI Fusion Ready) | 第 8 週結束 | POSIX SHM 零拷貝、YOLOv11 TensorRT、ByteTrack、雙光融合決策器 | 1. 單幀推論耗時 $\le 15\text{ms}$<br>2. 光學假目標抑制率 $\ge 98\%$<br>3. 確警滑動窗口 3s 內響應 | `[AI-Algo]`<br>`[Backend-Core]` |
| **M3** | **錄影儲存與司法存證成型**<br>(Storage Ready) | 第 9 週結束 | FFmpeg fMP4 切片、30s 預錄環形緩衝、90% 水位 FIFO、SHA-256 匯出 | 1. 錄影 CPU 佔用率 $< 2\%$<br>2. 30s 預錄無丟幀拼接<br>3. 匯出檔案 SHA-256 簽章一致 | `[Backend-Core]`<br>`[QA-Lead]` |
| **M4** | **消防聯動與工控鎖存通過**<br>(Industrial IO Ready) | 第 11 週結束 | NFPA 72 五階狀態機、Modbus TCP、Form C 繼電器鎖存、60s GSM 撥號 | 1. 狀態機併發安全零死鎖<br>2. 繼電器鎖存正常，斷電 Fail-Safe 閉合<br>3. 60s 逾期 GSM 撥號成功率 100% | `[Firmware/IO]`<br>`[Backend-Core]` |
| **M5** | **雙端戰情中心聯調完畢**<br>(Clients Ready) | 第 13 週結束 | React 18 Web 戰情控制台、Flutter 跨平台行動 App | 1. Web 16 分割 WHEP 播放流暢<br>2. Canvas 60fps OSD 抖動 $\le 50\text{ms}$<br>3. iOS 突破靜音 Critical Alerts 響鈴 | `[Frontend-Web]`<br>`[Mobile-Eng]` |
| **M6** | **全系統 FAT 驗收與演練**<br>(Final Acceptance) | 第 16 週結束 | 全量代碼庫、自動化測試報告、NFPA 72 消防實體演練報告 | 1. 單路端到端延遲 $< 300\text{ms}$<br>2. 斷外網 100% 在地自主運行<br>3. 實體斷網消防聯動驗收通過 | `[PM]`<br>`[QA-Lead]` |

---

## 10. 風險管理與因應對策矩陣 (Risk Management & Mitigation Matrix)

針對本系統涉及的工控、音視訊、AI 與法規四大高危風險域，制定如下應對措施：

| 風險領域 | 風險識別與情境描述 (Risk Event) | 嚴重度 | 發生率 | 系統應對與技術防禦機制 (Mitigation Strategy) | 責任人 |
| :--- | :--- | :---: | :---: | :--- | :---: |
| **硬體工控** | 邊緣工控機主板突發斷電，導致錄影檔案破損與消防接點失靈 | **極高 (Critical)** | 中 | 1. 繼電器全面採用 Form C 斷電常閉 (NC) 硬體線路。<br>2. 切片採用 fMP4 片段封裝，斷電僅損失最後數秒，不影響前面切片。 | `[Firmware/IO]` |
| **AI 演算法** | 車間強烈夕陽直射或大功率加熱爐引發視覺模型誤報明火 | **高 (High)** | 高 | 1. 雙光時空融合決策：強制核驗熱成像 ROI 溫升特徵與顫動頻率。<br>2. 任何無溫升之純光學反光一律自動降級過濾。 | `[AI-Algo]` |
| **串流儲存** | 長期 30 天錄影導致硬碟空間被撐滿 (100% 水位)，造成系統崩潰 | **極高 (Critical)** | 中 | 1. 90% 水位排程強制觸發 FIFO 滾動清除第 31 天常態錄影。<br>2. 95% 極限水位觸發緊急告警並停錄子碼流。<br>3. 火警保護影片嚴格隔離。 | `[Backend-Core]` |
| **網路通訊** | 廠區外部對外光纖遭到施工挖斷，雲端推播與外網完全中斷 | **高 (High)** | 中 | 1. 系統具備 100% 在地自治能力，局域網內即時串流與存證不受影響。<br>2. 行動 App 自動切換內網 WSS 本地長連線推播。<br>3. 外部告警依賴 4G/GSM 獨立通道撥號。 | `[Backend-Core]`<br>`[Mobile-Eng]` |
| **法規合規** | 發生重大事故後，錄影檔案遭人為惡意篡改或偽造，引發法律爭議 | **極高 (Critical)** | 低 | 1. 切片完成即時計算 SHA-256 數位指紋並入庫。<br>2. 匯出影片燒錄動態操作者浮水印。<br>3. 提供離線簽章檢驗工具，一字變更即驗證失敗。 | `[Backend-API]` |

---

## 11. 附錄：工作量估算與資源配置匯總 (Workload Summary & Resource Allocation)

### 11.1 各階段工期與 Story Points 統計表

| 階段代號 | 階段名稱 (Phase Name) | 二級模組數 | 三級任務數 | 總 Story Points (SP) | 預估工期 (人天) | 佔比 (%) |
| :---: | :--- | :---: | :---: | :---: | :---: | :---: |
| **Phase 1** | 底層基礎設施與相機接入引擎 | 5 個 | 18 個 | 49 SP | 49 人天 | 21.0% |
| **Phase 2** | AI 視覺推論與雙光時空融合 | 4 個 | 16 個 | 59 SP | 59 人天 | 25.3% |
| **Phase 3** | 30天錄影儲存與司法存證引擎 | 4 個 | 15 個 | 50 SP | 50 人天 | 21.5% |
| **Phase 4** | NFPA 72 消防狀態機與工控硬體聯動 | 4 個 | 14 個 | 46 SP | 46 人天 | 19.7% |
| **Phase 5** | Web 戰情控制台開發 (React 18) | 5 個 | 24 個 | 87 SP | 87 人天 | 37.3% |
| **Phase 6** | 跨平台行動 App 開發 (Flutter) | 4 個 | 16 個 | 57 SP | 57 人天 | 24.5% |
| **總計** | **全案總工程量 (不計並行放大)** | **26 個** | **103 個** | **348 SP** | **348 人天** | **100.0%** |

*(註：由於團隊採多軌並行開發，在配置 6~7 人專業研發團隊的情況下，全案實際開發工期為 16 週 / 約 4 個月。)*

### 11.2 研發角色資源分配表 (Resource Loading Matrix)

| 團隊角色 (Team Role) | 承擔主責任務範圍 (Primary Responsibilities) | 負責總任務數 | 投入總人天 (SP) | 負載佔比 |
| :--- | :--- | :---: | :---: | :---: |
| **DevOps / SRE 架構師 (1人)** | Docker 5 微服務編排、健康探針、多階段構建、CI/CD 與環境配置 | 6 個 | 17 SP | 4.9% |
| **Go 核心與串流架構師 (1人)** | Go 核心引擎、SHM 寫入、ISAPI 驅動、FFmpeg 切片、狀態機、Pre-roll | 28 個 | 98 SP | 28.2% |
| **Go 業務端 API 工程師 (1人)** | Clean Architecture API、PostgreSQL 連線池、審計日誌、匯出服務 | 16 個 | 48 SP | 13.8% |
| **AI 視覺演算法工程師 (1人)** | YOLOv11 TensorRT、POSIX SHM 讀取、ByteTrack、雙光時空融合判定 | 16 個 | 59 SP | 17.0% |
| **工控 / 嵌入式工程師 (1人)** | Modbus TCP 主站驅動、Form C 繼電器鎖存、GSM AT 撥號與簡訊 | 8 個 | 27 SP | 7.8% |
| **React 前端資深工程師 (1人)** | Web 戰情控制台、1/4/9/16 WHEP 播放器、Canvas OSD、時間軸回放 | 24 個 | 87 SP | 25.0% |
| **Flutter 行動端工程師 (1人)** | Flutter iOS/Android、APNs 突破靜音、WebRTC 子碼流、PTT 對講 | 16 個 | 57 SP | 16.4% |
| **QA / 測試工程師 (兼任/共享)** | 各階段驗收條件查核、端到端延遲測試、司法防偽工具驗收、消防演練 | 全程參與 | 40 SP | 11.5% |
