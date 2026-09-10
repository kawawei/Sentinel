# 《Sentinel 智慧雙光火災與煙霧預警 NVR 系統》SDD V1.0.2 專案審核驗收報告

**審核角色**：Chief SDD QA & Compliance Auditor (首席系統設計審核員)  
**審核對象**：`需求/3_系統設計文檔_SDD.md` (版本：V1.0.2 - PostgreSQL 16 / React 18 / Flutter / Go 全棧分離架構)  
**審核結論**：**【全面審核通過 (FULL COMPLIANCE & ACCEPTED)】**

---

### 一、 審查背景與用戶指示比對

本專案審核針對用戶最新下達之 6 大架構重構指示進行逐項核驗與合規認證：
1. **後端全 Go 化**：確認後端核心引擎與業務端 RESTful/WebSocket API 是否全部由 Go 承載。
2. **前後端分離架構**：確認專案目錄結構是否完整、分層邊界是否清晰。
3. **資料庫切換為 PostgreSQL 16**：確認 DDL Schema 規範度、UUID、JSONB GIN、軟刪除與觸發器是否健全。
4. **前端雙端落實 (React 18 + Flutter)**：確認 Web 戰情端與跨平台行動端之選型與目錄佈局。
5. **完整依賴清單**：確認 `go.mod`、`package.json`、`pubspec.yaml`、`requirements.txt` 之精確版本與職責定義。
6. **生產級基礎設施**：確認健康雙端點 (`/healthz`, `/readyz`)、結構化日誌 (zerolog/structlog + PII 脫敏)、多階段 Docker 構建與本地熱重載 (Air/Vite HMR/Flutter) 是否具備可實施性。

---

### 二、 6 大專項核心維度審查意見

#### 1. 【後端架構與分層定位審查】—— 評級：特優 (A+)
*   **全 Go 技術棧落地**：文檔於 1.1 節明確定義底層核心（RTSP、WebRTC/go2rtc、POSIX `/dev/shm`、NFPA 72 狀態機、Modbus TCP）與業務 API（Gin 框架、pgx/v5 連線池、JWT/RBAC、測溫規則、錄影管理、審計日誌）全面採用 **Go 1.22**，消除了技術棧割裂。
*   **同棧整合優勢論證極為扎實**：
    1.  **單一二進位與輕量化邊緣部署**：靜態編譯產物 $<25\text{MB}$，常駐記憶體僅數十 MB，無 JRE/Node 運行時開銷，適合 7×24 小時邊緣 IPC 工控機。
    2.  **零跨行程 RPC 延遲**：溫度突變超標時，底層測溫協程以 Go Channel 直接觸發 Modbus 繼電器與 WebSocket 廣播，省除 gRPC/HTTP 序列化消耗，響應時間達標 $<50\text{ms}$。
    3.  **高吞吐 Goroutine 與 `sync.Pool`**：為多路相機與 WebRTC 串流提供並行支援，並藉由 Frame Buffer 記憶體複用顯著壓制 GC STW 抖動。
*   **Clean Architecture 分層嚴密**：`internal/domain` (實體與介面，零外部依賴) $\to$ `internal/usecase` (業務邏輯) $\to$ `internal/delivery` (HTTP/WS 適配) $\to$ `internal/repository` (PostgreSQL 實作)，遵循依賴反轉 (DIP)。

#### 2. 【前後端分離目錄樹審查】—— 評級：特優 (A+)
*   **目錄樹完整性**：
    *   專案根目錄總覽（第 2.1 節）嚴格規範 Go 核心 (`cmd/`, `internal/`, `pkg/`)、AI 視覺 Worker (`sentinel-ai/`)、Web 戰情端 (`sentinel-web/`)、行動端 (`sentinel-mobile/`)、資料庫遷移 (`migrations/`)、配置與容器編排 (`configs/`, `docker/local/`, `env/`)。
    *   所有檔案與目錄命名均遵循全域規範之 `kebab-case`（如 `thermal-overlay/`, `use-webrtc-stream.ts`），禁止大小寫衝突。
*   **職責解耦明確**：前端抽離獨立目錄，API 客戶端、狀態存儲、型別定義、自定義 Hook 各司其職；後端共享底層抽離至 `pkg/`（相機驅動、NFPA 狀態機、日誌、併發安全）。

#### 3. 【PostgreSQL 16 資料庫遷移腳本審查】—— 評級：特優 (A+)
*   **遷移腳本健全性**：`migrations/001_init_postgresql_schema.up.sql` 具備完備的工業級特徵：
    1.  啟用 `pgcrypto` 擴充套件，主鍵全面使用 `gen_random_uuid()`，避免分散式主鍵碰撞與 ID 遍歷安全漏洞。
    2.  定義通用 PL/pgSQL 觸發器函數 `set_updated_at_timestamp()`，為各業務表自動維護 `updated_at`。
    3.  時間欄位全面強制採用 `TIMESTAMPTZ`（帶時區），消除跨時區夏令時與司法取證爭議。
*   **7 大核心實體表覆蓋檢驗**：
    *   `users`：包含 RBAC 角色 CHECK 約束、軟刪除 (`deleted_at`)、活動使用者唯一性偏置索引 (`uq_users_username_active`)。
    *   `cameras`：包含 IP INET 型別、雙光通道 (101/201)、4點單應性矩陣 JSONB、相機動態配置 JSONB 與 GIN 索引。
    *   `thermal_rules`：包含 ROI 幾何座標 JSONB 與 GIN 索引、溫升率 (RoR)、發射率/距離校正參數、`alarm_temp >= warning_temp` CHECK 約束。
    *   `recordings`：包含可見光/熱成像切片路徑、時間軸偏置索引 (`camera_id, start_time, end_time`)、SHA-256 司法防篡改雜湊、元數據 JSONB GIN 索引。
    *   `alarm_events`：包含相機/規則/確認人員關聯外鍵、BBox 區域 JSONB 與 GIN 索引、NFPA 72 狀態機狀態約束 (`TRIGGERED`, `ACK`, `SILENCED`, `RESET`)。
    *   `notification_contacts`：包含通報優先序級、撥號/簡訊開關、階梯升級延遲秒數 (`escalation_delay_sec`)。
    *   `audit_logs`：不可變司法審計流，採用 `BIGSERIAL`，紀錄 IP、操作代碼與前後細節 JSONB GIN 索引（符合無軟刪除之防竄改要求）。

#### 4. 【前端雙端技術棧審查】—— 評級：特優 (A+)
*   **Web 戰情端 (React 18)**：採用 React 18.3.1 + Vite 5.4.1 + TypeScript 5.5.4 + Zustand 4.5.5。包含 60fps Canvas 測溫覆蓋圖、QuadColorTimeline 四色時間軸、WHEP WebRTC 播放器，組件按功能分類且附帶型別定義。
*   **跨平台行動端 (Flutter 3.x)**：採用 Flutter SDK >=3.4.0，集成 `flutter_webrtc`、`flutter_riverpod`、`firebase_messaging` (FCM) 與 `flutter_local_notifications`，落實 Feature-Driven 分層，符合 NFPA 72 Temporal-3 警報音效與行動端 PTZ 遙控需求。

#### 5. 【技術棧套件依賴清單審查】—— 評級：特優 (A+)
*   **Go (`go.mod`)**：`gin v1.10.0`、`pgx/v5 v5.6.0`、`pion/webrtc/v4 v4.0.0-beta.24`、`zerolog v1.33.0`、`modbus v1.6.1`、`jwt/v5 v5.2.1`、`golang-migrate/migrate/v4 v4.17.1`，版本匹配生產穩定性要求。
*   **React (`package.json`)**：`@tanstack/react-query ^5.51.23`、`axios ^1.7.4`、`lucide-react ^0.428.0`、`tailwindcss ^3.4.10`，全生態鏈一致。
*   **Flutter (`pubspec.yaml`)**：指定 SDK 版本、WebRTC 驅動、安全金鑰存儲 (`flutter_secure_storage`) 與音效資源路徑。
*   **Python AI Worker (`requirements.txt`)**：`ultralytics==8.3.0`、`tensorrt==10.3.0`、`pycuda==2024.1`、`posix_ipc==1.1.1`、`structlog==24.4.0`，滿足 TensorRT 加速與共享記憶體零拷貝。

#### 6. 【生產級基礎設施審查】—— 評級：特優 (A+)
*   **健康端點設計**：詳細制定 `/healthz`（存活探針）與 `/readyz`（就緒探針）。就緒探針之 JSON Payload 結構規格完整，全面涵蓋 PostgreSQL 連線池計數（開/閒/忙）、go2rtc 存活串流數、AI Worker 共享記憶體心跳延遲 (`heartbeat_age_ms < 5000`) 以及錄影儲存路徑磁碟水位（警戒 90%、危急 95%）。
*   **結構化日誌與 PII 脫敏**：全鏈路標準單行 JSON，集成 `X-Request-ID` 中間件跨 HTTP 標頭與 Context 傳播；針對敏感 RTSP 帳密、JSON 機密欄位及 Bearer Token 規劃 MaskingWriter 脫敏過濾；Docker Compose 配置 `json-file` 50MB/5輪轉防護。
*   **安全多階段構建**：
    *   `Dockerfile.core`：`golang:1.22-alpine` 編譯靜態 CGO_ENABLED=0，產物鏡像採用 `alpine:3.19`，配置專屬非特權 `sentinel:sentinel` (UID 10001)，內建 `/healthz` 容器健康探針。
    *   `Dockerfile.web`：`node:20-alpine` 執行 Vite 構建，運行環境採用 `nginx:1.25-alpine` 靜態分發與 SPA 轉發。
*   **本地開發熱重載閉環**：
    *   Go 後端：整合 `.air.toml`，實現代碼變更防抖編譯與進程熱重啟。
    *   React 前端：Vite 開發伺服器配置 `usePolling: true`，解決 Docker 掛載檔案變更監聽遺漏。
    *   Flutter 行動端：支援終端 `flutter run` 搭配即時熱重載 (`r`)。
    *   編排：`docker/local/compose.yaml` 精準掛載代碼目錄、共享記憶體 (`shm-volume`) 與錄影目錄，支援端到端一鍵啟動。

---

### 三、 審核結論與後續執行指引

《Sentinel 智慧雙光火災與煙霧預警 NVR 系統》SDD V1.0.2 文檔結構嚴謹、技術論證完整、工程細節具體，**完全符合用戶的所有最新要求與全球安全法規規範，正式准予驗收並列為後續專案代碼實作之唯一架構基準！**
