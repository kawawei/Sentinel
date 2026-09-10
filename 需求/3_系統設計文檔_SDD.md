# 系統設計文檔 (SDD) - Sentinel 智慧雙光火災與煙霧預警 NVR 系統

> **產品名稱**: Sentinel 智慧雙光火災與煙霧預警 NVR 系統 (Sentinel Dual-Spectrum Fire & Smoke Early-Warning NVR)  
> **文檔版本**: V1.0.2 (深度工業級落地架構正式版 - PostgreSQL 16 / React 18 / Flutter / Go 全端分離架構)  
> **發布日期**: 2026-09-10  
> **文檔定位**: 前後端工程師、行動端工程師、AI 演算法、工控與 SRE/DevOps 運維人員之**系統實作、代碼編寫與部署依據 (System Architecture Blueprint)**  
> **依據標準**: NFPA 72 (National Fire Alarm Code)、UL 864、FM 3260、RFC 8825 (WebRTC WHEP)、Modbus Application Protocol V1.1b3、Clean Architecture & DDD 規範  

---

## 0. 文件修訂紀錄 (Revision History)

| 版本 | 修訂日期 | 修訂者 | 變更說明 / 摘要 | 審核狀態 |
| :---: | :---: | :---: | :--- | :---: |
| v1.0.0 | 2026-09-10 | Sentinel Architecture Team | 初始架構大綱建立。 | 已修訂 |
| v1.0.1 | 2026-09-10 | 全體專家組 | 擴充 Go 核心架構、Python SHM 協議與 SQLite 遷移。 | 已修訂 |
| v1.0.2 | 2026-09-10 | 全體全端與基礎設施專家組 | **【全面技術棧升級與前後端分離工程落地】**：<br>1. **後端全棧架構確立**：說明 Go 語言同時承載核心引擎（串流、Modbus、NFPA 狀態機、IPC 共享記憶體）與業務端 RESTful/WebSocket API 的架構優勢與分層。<br>2. **資料庫全面切換為 PostgreSQL 16**：撰寫完整 `001_init_postgresql_schema.up.sql`（7 大實體表、UUID、JSONB GIN 索引、觸發器、軟刪除）。<br>3. **前端技術棧明確落實**：Web 端採用 **React 18 + Vite + TypeScript + Zustand**；行動端採用 **Flutter 3.x (iOS/Android/平板)**。<br>4. **前後端分離完整目錄樹與依賴清單**：列出 `go.mod`、React `package.json`、Flutter `pubspec.yaml`、Python `requirements.txt` 與完整目錄結構。<br>5. **生產級基礎設施完備**：<br>   - 健康檢查體系（`/healthz` 存活探針、`/readyz` 就緒探針，含 DB 池、go2rtc、AI 心跳、磁碟水位）。<br>   - 結構化日誌（Go `zerolog` + Python `structlog`、`X-Request-ID` 鏈路追蹤、PII 脫敏過濾器、Logrotate）。<br>   - 多階段構建（Go `Dockerfile.core` 非 root 安全鏡像、React `Dockerfile.web` Nginx 代理）。<br>   - 本地開發熱重載（Go `air` 配置 `.air.toml`、React `Vite HMR` 容器輪詢、Flutter Hot Reload）。 | **待審核** |

---

## 1. 系統整體架構與後端技術棧定位

### 1.1 後端全棧 Go 語言架構定位與優勢分析

在智慧火災預警 NVR 系統中，後端必須同時具備**高吞吐視訊解包轉發能力**、**毫秒級工業傳感訊號/Modbus I/O 響應**，以及**複雜業務端權限與資料管理能力**。系統架構設計如下：
*   **核心底層引擎 (Core Engine)**：採用 **Go 語言**（協程並行 RTSP Ingestion、Pion WebRTC / go2rtc 轉發對接、POSIX `/dev/shm` 零拷貝共享記憶體交互、NFPA 72 五階狀態機、Modbus TCP 工控驅動、Form C 繼電器物理鎖存）。
*   **業務端服務 (Business API)**：**亦全面採用 Go 語言**！依循 Clean Architecture 嚴格分層（Domain Entity -> Usecase -> Delivery HTTP/WS），使用 `Gin` 框架 + `pgx/v5` 高性能連線池，負責使用者認證 (JWT/RBAC)、相機管理、測溫 ROI 規則配置、錄影回放檢索、警報確認與歷史審計。
*   **AI 視覺推論服務 (AI Worker)**：獨立 **Python 微服務**，透過 POSIX 共享記憶體與 Go 核心進行零拷貝通訊。

#### 為何業務端與核心層皆採用 Go 語言？
1. **單一二進位與低資源邊緣部署 (Single Binary Deployment)**：
   - 邊緣 IPC 工控機環境資源寶貴。Go 編譯後為靜態二進位檔（< 25MB），無任何外部運行時依賴，常駐記憶體僅數十 MB，大幅優於 Java/Node.js/Python，極適合 7×24 小時不間斷運行的安防主機。
2. **零跨行程 RPC 延遲 (In-Process Zero Latency)**：
   - 火災發生時，底層測溫引擎（溫度超過臨界值）可在同一行程內，以 Go Channel 直接驅動 Modbus TCP 發出硬體警報 Relay，並以毫秒級速度喚起 WebSocket 向網頁與 App 廣播告警，同時非同步寫入 PostgreSQL 16，無任何跨行程 RPC 耗損。
3. **高吞吐協程併發 (Goroutine) 與記憶體池化 (`sync.Pool`)**：
   - 輕量級協程可為每路 RTSP 拉流、熱成像測溫矩陣解析、WebRTC PeerConnection、Modbus 輪詢各自配置協程。搭配 `sync.Pool` 實現 Frame Buffer 重複利用，大幅壓制 GC Stop-The-World 延遲，維持溫度偵測到告警響應 $<50\text{ms}$。

---

### 1.2 系統整體拓撲圖 (前後端分離微服務架構)

```
                       ┌────────────────────────────────────────────────────────┐
                       │                  客戶端多端展示層 (Clients)             │
                       │   ┌─────────────────────┐    ┌─────────────────────┐   │
                       │   │ Web 戰情控制台      │    │ 跨平台行動 App 端   │   │
                       │   │ (React 18 + Vite)   │    │ (Flutter 3.x)       │   │
                       └──────────────┬──────────────────────────┬──────────────┘
                                      │ HTTPS / WSS / WHEP       │ APNs / FCM / WSS
                                      ▼                          ▼
┌────────────────────────────────────────────────────────────────────────────────────────┐
│                   Sentinel 邊緣主機微服務編排 (Docker Network: sentinel-net)            │
│                                                                                        │
│   ┌────────────────────────────────────────────────────────────────────────────────┐   │
│   │ 1. 媒體與串流錄影子系統 (sentinel-nvr-media / go2rtc)                           │   │
│   │    • go2rtc (RTSP 接入、WHEP 轉發、MSE / WebRTC 伺服器)                          │   │
│   │    • FFmpeg Supervisor (10 分鐘無損切片、30s 記憶體 Pre-roll 環形緩衝)          │   │
│   │    • 實體掛載: /var/recordings (/data/sentinel/recordings)                     │   │
│   └───────────────┬────────────────────────────────────────────────┬───────────────┘   │
│                   │ RTSP Sub-stream (YUV420p)                      │ WHEP SDP / API    │
│                   ▼                                                │                   │
│   ┌────────────────────────────────┐                               │                   │
│   │ POSIX 共享記憶體 (/dev/shm)     │                               │                   │
│   │ sentinel_frame_ring (105 MB)   │                               │                   │
│   │ 雙光插槽環形隊列 (Zero-Copy)    │                               │                   │
│   └───────────────┬────────────────┘                               │                   │
│                   │ 零拷貝指標讀取                                  ▼                   │
│   ┌───────────────┴────────────────┐       gRPC / REST     ┌───────────────────────┐   │
│   │ 2. AI 視覺推論 Worker           │ ◄───────────────────► │ 3. 後端核心與業務 API │   │
│   │    (sentinel-nvr-ai-worker)    │    (警報事件推送)     │    (sentinel-nvr-core)│   │
│   │    • YOLOv11 TensorRT 引擎     │                       │    • Clean Arch (Go)  │   │
│   │    • ByteTrack 擴散追蹤器      │                       │    • Gin RESTful / WS │   │
│   │    • 雙光時空融合決策引擎      │                       │    • NFPA 72 狀態機   │   │
│   │    • Watchdog 健康守護進程     │                       │    • Modbus / Relay   │   │
│   └────────────────────────────────┘                       └───────────┬───────────┘   │
│                                                                        │ pgx/v5 Pool   │
│                                                                        ▼               │
│                                                            ┌───────────────────────┐   │
│                                                            │ 4. 關聯資料庫服務     │   │
│                                                            │    (sentinel-nvr-db)  │   │
│                                                            │    • PostgreSQL 16    │   │
│                                                            │    • JSONB / GIN 索引 │   │
│                                                            │    • 實體掛載: pgdata │   │
│                                                            └───────────────────────┘   │
└────────────────────────────────────────────────────────────────────────┼───────────────┘
                                                                         │
                   ┌─────────────────────────────────────────────────────┴──────────┐
                   ▼                                                                ▼
    ┌───────────────────────────────┐                             ┌─────────────────────────────────┐
    │ 外部現場設備 (Site Devices)   │                             │ 外部工控與應變 (External IO)    │
    │ • 雙光熱成像相機 (海康 101/201)│                             │ • 消防受信總機 (Form C 乾接點)   │
    │ • ISAPI 測溫長連線            │                             │ • 現場排煙閥 / PLC (Modbus TCP)  │
    │ • RTSP 視訊流 (Port 554)      │                             │ • 4G/GSM 語音撥號與緊急簡訊      │
    └───────────────────────────────┘                             └─────────────────────────────────┘
```

---

## 2. 前後端分離完整目錄結構設計

### 2.1 專案根目錄總覽
```
Sentinel/
├── cmd/                                    # Go 服務入口
│   ├── server/main.go                      # 核心業務與引擎啟動入口
│   └── migrate/main.go                     # 資料庫遷移執行入口
├── internal/                               # Go 後端內部代碼 (Clean Architecture)
├── pkg/                                    # Go 共享基礎組件 (相機適配器、匯流排、Modbus)
├── sentinel-ai/                            # Python AI Worker 微服務
├── sentinel-web/                           # React 18 Web 戰情端
├── sentinel-mobile/                        # Flutter 3.x 跨平台行動 App
├── migrations/                             # PostgreSQL 16 遷移腳本 (.sql)
├── configs/                                # 配置檔案 (go2rtc.yaml, config.yaml)
├── docker/                                 # Dockerfile 與 Compose 配置
│   ├── local/
│   │   ├── compose.yaml                    # 本地開發微服務編排
│   │   ├── Dockerfile.core                 # Go 多階段構建
│   │   ├── Dockerfile.web                  # React 多階段構建 (Nginx)
│   │   ├── Dockerfile.ai                   # Python AI 構建
│   │   └── nginx.conf                      # 前端 Nginx 反向代理配置
├── env/                                    # 環境變數範本
│   ├── local/.env.example
│   └── server/.env.example
├── devlog/                                 # 開發歷程日誌與問題追蹤
│   ├── 2026-09-10-devlog.md
│   └── issue.md
├── docs/                                   # 審核驗收報告
├── .air.toml                               # Go 本地熱重載配置
├── go.mod                                  # Go 依賴描述
└── go.sum
```

---

### 2.2 Go 後端目錄結構 (`cmd/`, `internal/`, `pkg/`)
```
sentinel-core (root)/
├── cmd/
│   ├── server/main.go                      # 依賴注入 (DI)、Gin 路由啟動、信號監聽
│   └── migrate/main.go                     # golang-migrate 資料庫遷移執行器
├── internal/
│   ├── domain/                             # 領域實體與規則 (零外部依賴)
│   │   ├── entity/                         # user, camera, thermal_rule, recording, alarm_event
│   │   ├── repository/                     # 依賴反轉介面 (UserRepository, CameraRepository...)
│   │   └── service/                        # 領域服務 (AlarmEvaluator, NFPAPolicy)
│   ├── usecase/                            # 應用案例業務邏輯
│   │   ├── auth/                           # Login, RefreshToken
│   │   ├── camera/                         # RegisterCamera, CalibrateCamera, ProbeCamera
│   │   ├── alarm/                          # HandleAlarmEvent, AckAlarm, SilenceAlarm, ResetAlarm
│   │   └── recording/                      # SeekRecording, SmartSearch, ExportClip
│   ├── delivery/                           # 輸入適配層
│   │   ├── http/                           # Gin RESTful 控制器 (RFC 7807 錯誤格式)
│   │   │   ├── router.go
│   │   │   ├── handler_auth.go
│   │   │   ├── handler_camera.go
│   │   │   ├── handler_alarm.go
│   │   │   ├── handler_recording.go
│   │   │   └── middleware/                 # JWT 認證、RBAC 權限、Request-ID、Recovery
│   │   └── ws/                             # WebSocket 雙向即時推播
│   │       ├── hub.go                      # 連線管理池
│   │       └── client.go                   # 溫度/座標/告警 WebSocket 客戶端
│   ├── health/                             # 健康檢查探針模組
│   │   └── checker.go                      # /healthz (存活) 與 /readyz (就緒)
│   └── repository/                         # 基礎設施資料存取 (PostgreSQL 16)
│       └── postgres/                       # pgx/v5 連線池、事務、JSONB GIN 查詢實作
└── pkg/                                    # 共享底層組件
    ├── camera/                             # CameraDevice 抽象介面、海康 ISAPI、大華、ONVIF
    ├── broker/                             # 基於 Channel 與 Observer 模式之 Ring-Buffer 匯流排
    ├── storage/                            # 30 秒 Pre-roll 環隊列、FFmpeg 切片、SHA-256
    ├── nfpa/                               # NFPA 72 五階狀態機、Modbus TCP 乾接點鎖存
    ├── logger/                             # zerolog 結構化日誌、X-Request-ID、PII 脫敏過濾
    └── concurrency/                        # SafeGo 崩潰保護、Slab Pool 記憶體對象複用
```

---

### 2.3 React 18 Web 戰情端目錄結構 (`sentinel-web/src/`)
```
sentinel-web/
├── src/
│   ├── api/                                # RESTful HTTP 模組 (Axios)
│   │   ├── client.ts                       # Axios 封裝 (JWT 自動注入、401 攔截刷新)
│   │   ├── auth-api.ts                     # 登入、Token 刷新
│   │   ├── camera-api.ts                   # 相機 CRUD、4 點空間標定
│   │   ├── alarm-api.ts                    # 警報事件查詢、ACK、消音、復歸
│   │   └── recording-api.ts                # 錄影時間軸檢索、SHA-256 剪輯匯出
│   ├── components/                         # 可重用 UI 元件
│   │   ├── button/                         # ActionButton, EmergencyButton
│   │   ├── modal/                          # FireAlarmModal, ManualResetModal
│   │   ├── ptz-controller/                 # 8 向輪盤、變焦滑桿
│   │   ├── thermal-overlay/                # Canvas 60fps 最高溫十字游標與 ROI 標記
│   │   ├── timeline/                       # QuadColorTimeline (四色智慧錄影時間軸)
│   │   ├── toast/                          # 即時告警 Toast
│   │   └── video-player/                   # WebRTC WHEP 低延遲播放器
│   ├── hooks/                              # 自定義 React Hooks
│   │   ├── use-auth.ts                     # 登入與角色權限守衛
│   │   ├── use-webrtc-stream.ts            # WHEP SDP Offer/Answer 交換生命週期
│   │   ├── use-alarm-socket.ts             # WebSocket 告警即時監聽
│   │   └── use-audio-talk.ts               # Web Audio 16kHz PCM 採樣與 PTT 對講
│   ├── pages/                              # 業務完整頁面視圖
│   │   ├── live-view/                      # 1/4/9/16 分割即時戰情中心
│   │   ├── playback/                       # 30 天錄影回放與區域快索
│   │   ├── alarm-center/                   # NFPA 72 警報操作台與處置歷史
│   │   ├── camera-management/              # 相機清單與雙光 4 點標定視圖
│   │   └── login/                          # 登入頁面
│   ├── stores/                             # Zustand 全域狀態管理
│   │   ├── auth-store.ts                   # 使用者資訊、權限 Token
│   │   ├── alarm-store.ts                  # 未確認警報佇列、消音狀態
│   │   ├── camera-store.ts                 # 相機列表、分割畫布模式
│   │   └── telemetry-store.ts              # 即時溫度數據與座標
│   ├── types/                              # 嚴格 TypeScript 型別定義 (禁止 any)
│   │   ├── camera.ts
│   │   ├── alarm.ts
│   │   ├── recording.ts
│   │   └── user.ts
│   ├── utils/                              # 工具函數 (單應性矩陣運算、時間格式化)
│   ├── App.tsx
│   ├── main.tsx
│   └── vite-env.d.ts
├── package.json
├── tsconfig.json
├── tailwind.config.js
└── vite.config.ts                          # Vite HMR 容器輪詢配置
```

---

### 2.4 Flutter 跨平台行動端目錄結構 (`sentinel-mobile/lib/`)
```
sentinel-mobile/
├── lib/
│   ├── app.dart                            # MaterialApp 與深色安防主題
│   ├── main.dart                           # 入口點 (FCM 推播與本機通知初始化)
│   ├── core/                               # 核心底層
│   │   ├── constants/                      # API Endpoints, App Colors
│   │   ├── network/                        # Dio 封裝、WebSocket Client
│   │   ├── router/                         # 路由導航
│   │   └── theme/                          # 深曜石黑工業主題
│   ├── features/                           # 功能模組 (Feature-Driven)
│   │   ├── auth/                           # 登入與 Token 存儲
│   │   ├── live_monitoring/                # 實時 WebRTC 監控、PTZ 搖桿
│   │   ├── alarms/                         # 緊急告警全螢幕彈窗、ACK、手動復歸
│   │   ├── recordings/                     # 移動端錄影回放時間軸
│   │   └── settings/                       # 推播偏好、伺服器位址設定
│   ├── models/                             # 實體模型 (Freezed / JSON)
│   │   ├── alarm_event.dart
│   │   ├── camera_device.dart
│   │   └── user_profile.dart
│   └── services/                           # 核心服務
│       ├── fcm_notification_service.dart   # FCM 推播喚醒與 Critical Alert
│       ├── webrtc_connection_manager.dart  # flutter_webrtc 連線池
│       └── local_alarm_player.dart         # NFPA 72 Temporal-3 音效播放
└── pubspec.yaml                            # Flutter 依賴定義
```

---

## 3. PostgreSQL 16 完整 DDL 遷移腳本 (`migrations/001_init_postgresql_schema.up.sql`)

本腳本啟用 `pgcrypto` (`gen_random_uuid()`)，全面採用 `TIMESTAMPTZ`、JSONB 欄位與 GIN 索引，配備自動維護 `updated_at` 的 PL/pgSQL 觸發器函數：

```sql
-- ==============================================================================
-- @file 001_init_postgresql_schema.up.sql
-- @description Sentinel NVR 核心資料庫初始化 DDL / PostgreSQL 16 Schema
-- ==============================================================================

-- 1. 啟用加密擴充套件
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 2. 通用 updated_at 觸發器函數
CREATE OR REPLACE FUNCTION set_updated_at_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 3. 使用者與角色權限表 (users)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(64) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'OPERATOR',
    full_name VARCHAR(128) NOT NULL DEFAULT '',
    phone_number VARCHAR(32),
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_users_role CHECK (role IN ('ADMIN', 'SAFETY_ENG', 'OPERATOR', 'AUDITOR'))
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username_active ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_active ON users (email) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 4. 雙光相機設備表 (cameras)
CREATE TABLE IF NOT EXISTS cameras (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(128) NOT NULL,
    vendor VARCHAR(64) NOT NULL DEFAULT 'hikvision',
    ip_address INET NOT NULL,
    http_port INT NOT NULL DEFAULT 80,
    rtsp_port INT NOT NULL DEFAULT 554,
    username VARCHAR(64) NOT NULL,
    password_enc VARCHAR(255) NOT NULL,
    visible_channel VARCHAR(32) NOT NULL DEFAULT '101',
    thermal_channel VARCHAR(32) NOT NULL DEFAULT '201',
    homography_matrix JSONB,
    modbus_relay_channel INT,
    status VARCHAR(32) NOT NULL DEFAULT 'offline',
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_cameras_vendor CHECK (vendor IN ('hikvision', 'dahua', 'onvif')),
    CONSTRAINT chk_cameras_status CHECK (status IN ('online', 'offline', 'error'))
);

CREATE INDEX idx_cameras_status ON cameras (status) WHERE deleted_at IS NULL;
CREATE INDEX idx_cameras_config_gin ON cameras USING gin (config);

CREATE TRIGGER trg_cameras_updated_at
BEFORE UPDATE ON cameras
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 5. 測溫規則表 (thermal_rules)
CREATE TABLE IF NOT EXISTS thermal_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    rule_name VARCHAR(128) NOT NULL,
    roi_type VARCHAR(32) NOT NULL,
    normalized_points JSONB NOT NULL DEFAULT '[]'::jsonb,
    warning_temp NUMERIC(5, 2) NOT NULL DEFAULT 70.00,
    alarm_temp NUMERIC(5, 2) NOT NULL DEFAULT 90.00,
    ror_threshold NUMERIC(5, 2) NOT NULL DEFAULT 5.00,
    emissivity NUMERIC(3, 2) NOT NULL DEFAULT 0.95,
    distance NUMERIC(5, 2) NOT NULL DEFAULT 10.00,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_thermal_rules_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT chk_thermal_rules_type CHECK (roi_type IN ('SPOT', 'LINE', 'POLYGON')),
    CONSTRAINT chk_thermal_rules_temp CHECK (alarm_temp >= warning_temp)
);

CREATE INDEX idx_thermal_rules_camera_id ON thermal_rules (camera_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_thermal_rules_points_gin ON thermal_rules USING gin (normalized_points);

CREATE TRIGGER trg_thermal_rules_updated_at
BEFORE UPDATE ON thermal_rules
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 6. 30 天錄影切片表 (recordings)
CREATE TABLE IF NOT EXISTS recordings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    channel_type VARCHAR(32) NOT NULL,
    recording_type VARCHAR(32) NOT NULL DEFAULT 'continuous',
    file_path TEXT NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    duration_sec NUMERIC(6, 2) NOT NULL DEFAULT 600.00,
    file_size_bytes BIGINT NOT NULL,
    has_alarm BOOLEAN NOT NULL DEFAULT FALSE,
    sha256_hash VARCHAR(64),
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_recordings_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT chk_recordings_channel CHECK (channel_type IN ('VISIBLE', 'THERMAL')),
    CONSTRAINT chk_recordings_timeline CHECK (end_time >= start_time)
);

CREATE INDEX idx_recordings_cam_time ON recordings (camera_id, start_time, end_time) WHERE deleted_at IS NULL;
CREATE INDEX idx_recordings_has_alarm ON recordings (has_alarm, created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_recordings_metadata_gin ON recordings USING gin (metadata);

CREATE TRIGGER trg_recordings_updated_at
BEFORE UPDATE ON recordings
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 7. 警報事件表 (alarm_events)
CREATE TABLE IF NOT EXISTS alarm_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    rule_id UUID,
    alarm_type VARCHAR(32) NOT NULL,
    severity VARCHAR(32) NOT NULL,
    max_temp NUMERIC(5, 2),
    confidence NUMERIC(4, 3),
    bbox_json JSONB,
    snapshot_path TEXT NOT NULL,
    clip_path TEXT,
    status VARCHAR(32) NOT NULL DEFAULT 'TRIGGERED',
    ack_user_id UUID,
    ack_time TIMESTAMPTZ,
    reset_time TIMESTAMPTZ,
    raw_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_alarm_events_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT fk_alarm_events_rule FOREIGN KEY (rule_id) REFERENCES thermal_rules (id) ON DELETE SET NULL,
    CONSTRAINT fk_alarm_events_ack_user FOREIGN KEY (ack_user_id) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT chk_alarm_events_type CHECK (alarm_type IN ('FLAME', 'SMOKE', 'OVER_TEMP', 'ROR')),
    CONSTRAINT chk_alarm_events_severity CHECK (severity IN ('LEVEL1_ALARM', 'LEVEL2_PREALARM')),
    CONSTRAINT chk_alarm_events_status CHECK (status IN ('TRIGGERED', 'ACK', 'SILENCED', 'RESET'))
);

CREATE INDEX idx_alarm_events_cam_time ON alarm_events (camera_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_alarm_events_status ON alarm_events (status, severity) WHERE deleted_at IS NULL;
CREATE INDEX idx_alarm_events_bbox_gin ON alarm_events USING gin (bbox_json);

CREATE TRIGGER trg_alarm_events_updated_at
BEFORE UPDATE ON alarm_events
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 8. 緊急通知聯絡人表 (notification_contacts)
CREATE TABLE IF NOT EXISTS notification_contacts (
    id SERIAL PRIMARY KEY,
    contact_name VARCHAR(128) NOT NULL,
    priority_order INT NOT NULL DEFAULT 1,
    phone_number VARCHAR(32) NOT NULL,
    call_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    sms_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    escalation_delay_sec INT NOT NULL DEFAULT 60,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX idx_contacts_active ON notification_contacts (is_active) WHERE deleted_at IS NULL;

CREATE TRIGGER trg_contacts_updated_at
BEFORE UPDATE ON notification_contacts
FOR EACH ROW EXECUTE FUNCTION set_updated_at_timestamp();

-- 9. 司法審計日誌表 (audit_logs)
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID,
    user_name VARCHAR(128) NOT NULL,
    ip_address INET,
    action VARCHAR(64) NOT NULL,
    details JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_audit_logs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX idx_audit_time ON audit_logs (created_at DESC);
CREATE INDEX idx_audit_details_gin ON audit_logs USING gin (details);
```

---

### 3.2 核心實體資料表結構字典 (Data Table Dictionary Tables)

以下為 PostgreSQL 16 中 7 大核心資料表之詳細欄位定義、資料型態、約束條件與欄位業務說明：

#### 1. 使用者與角色權限表 (`users`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `UUID` | **PRIMARY KEY** | `gen_random_uuid()` | B-Tree (PK) | 使用者唯一識別碼 (UUIDv4) |
| `username` | `VARCHAR(64)` | NOT NULL | - | **UNIQUE** (Partial) | 登入帳號 (僅在 `deleted_at IS NULL` 唯一) |
| `email` | `VARCHAR(255)` | NOT NULL | - | **UNIQUE** (Partial) | 使用者電子郵件 (登入/通報用) |
| `password_hash` | `VARCHAR(255)` | NOT NULL | - | - | Argon2id / BCrypt 加鹽雜湊密碼 |
| `role` | `VARCHAR(32)` | CHECK IN ('ADMIN', ...) | `'OPERATOR'` | - | 角色權限 (`ADMIN`, `SAFETY_ENG`, `OPERATOR`, `AUDITOR`) |
| `full_name` | `VARCHAR(128)` | NOT NULL | `''` | - | 使用者真實姓名 |
| `phone_number` | `VARCHAR(32)` | NULL | - | - | 簡訊與語音電話通報手機號碼 |
| `is_active` | `BOOLEAN` | NOT NULL | `TRUE` | - | 帳號是否啟用 (停用時禁止登入) |
| `last_login_at`| `TIMESTAMPTZ` | NULL | - | - | 最後登入時間戳記 |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 帳號建立時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 帳號最後更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除時間戳記 (非 NULL 代表已刪除) |

#### 2. 雙光相機設備表 (`cameras`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `UUID` | **PRIMARY KEY** | `gen_random_uuid()` | B-Tree (PK) | 相機唯一識別碼 (UUIDv4) |
| `name` | `VARCHAR(128)` | NOT NULL | - | - | 相機自訂名稱 (如「化學品倉 A 區」) |
| `vendor` | `VARCHAR(64)` | CHECK IN ('hikvision',...) | `'hikvision'` | - | 廠牌驅動 (`hikvision`, `dahua`, `onvif`) |
| `ip_address` | `INET` | NOT NULL | - | - | 相機 IPv4/IPv6 位址 (PostgreSQL 原生 INET) |
| `http_port` | `INT` | NOT NULL | `80` | - | ISAPI / CGI HTTP 端口 |
| `rtsp_port` | `INT` | NOT NULL | `554` | - | RTSP 視訊串流端口 |
| `username` | `VARCHAR(64)` | NOT NULL | - | - | 攝影機存取帳號 |
| `password_enc` | `VARCHAR(255)` | NOT NULL | - | - | AES-256-GCM 加密後的相機密碼 |
| `visible_channel`| `VARCHAR(32)`| NOT NULL | `'101'` | - | 可見光主碼流通道編號 |
| `thermal_channel`| `VARCHAR(32)`| NOT NULL | `'201'` | - | 熱成像測溫主碼流通道編號 |
| `homography_matrix`| `JSONB` | NULL | - | - | 雙光 4 點單應性變換矩陣 ($3\times3$) |
| `modbus_relay_channel`| `INT` | NULL | - | - | 綁定之實體 Modbus 繼電器 DO 輸出通道 |
| `status` | `VARCHAR(32)` | CHECK IN ('online',...) | `'offline'` | B-Tree (Partial)| 即時連線狀態 (`online`, `offline`, `error`) |
| `config` | `JSONB` | NOT NULL | `'{}'::jsonb` | **GIN** | 動態擴展設定 (OSD、解析度、偵測靈敏度) |
| `is_active` | `BOOLEAN` | NOT NULL | `TRUE` | - | 設備是否啟用連線監控 |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 建立時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 最後更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除時間戳記 |

#### 3. 測溫規則表 (`thermal_rules`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `UUID` | **PRIMARY KEY** | `gen_random_uuid()` | B-Tree (PK) | 測溫規則唯一識別碼 (UUIDv4) |
| `camera_id` | `UUID` | **FOREIGN KEY** (cameras) | - | B-Tree (Partial)| 所屬攝影機 ID (ON DELETE CASCADE) |
| `rule_name` | `VARCHAR(128)` | NOT NULL | - | - | 規則名稱 (如「高壓變壓器測溫區」) |
| `roi_type` | `VARCHAR(32)` | CHECK IN ('SPOT',...) | - | - | ROI 區域類型 (`SPOT`, `LINE`, `POLYGON`) |
| `normalized_points`| `JSONB` | NOT NULL | `'[]'::jsonb` | **GIN** | 歸一化座標點陣列 `[{"x":0.1,"y":0.2},...]` |
| `warning_temp` | `NUMERIC(5,2)` | NOT NULL | `70.00` | - | 預警溫度閾值 (°C)，觸發二級預警 |
| `alarm_temp` | `NUMERIC(5,2)` | NOT NULL, CHECK (>=warn)| `90.00` | - | 確警溫度閾值 (°C)，觸發一級火警 |
| `ror_threshold`| `NUMERIC(5,2)` | NOT NULL | `5.00` | - | 溫升速率 (Rate-of-Rise) 閾值 (°C/min) |
| `emissivity` | `NUMERIC(3,2)` | NOT NULL | `0.95` | - | 目標表面發射率 (0.01 ~ 1.00) |
| `distance` | `NUMERIC(5,2)` | NOT NULL | `10.00` | - | 鏡頭與目標物直線距離 (公尺) |
| `is_enabled` | `BOOLEAN` | NOT NULL | `TRUE` | - | 該測溫規則是否啟用計算 |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 建立時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 最後更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除時間戳記 |

#### 4. 30 天錄影切片表 (`recordings`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `UUID` | **PRIMARY KEY** | `gen_random_uuid()` | B-Tree (PK) | 錄影檔案唯一識別碼 (UUIDv4) |
| `camera_id` | `UUID` | **FOREIGN KEY** (cameras) | - | B-Tree (複合) | 所屬攝影機 ID (ON DELETE CASCADE) |
| `channel_type` | `VARCHAR(32)` | CHECK IN ('VISIBLE',...)| - | - | 影像通道類型 (`VISIBLE`, `THERMAL`) |
| `recording_type`| `VARCHAR(32)`| NOT NULL | `'continuous'` | - | 錄影類型 (`continuous`, `event_pre_roll`) |
| `file_path` | `TEXT` | NOT NULL | - | - | 磁碟實際儲存相對路徑 (如 `2026/09/10/...`) |
| `start_time` | `TIMESTAMPTZ` | NOT NULL | - | B-Tree (複合) | 切片開始時間戳記 |
| `end_time` | `TIMESTAMPTZ` | NOT NULL, CHECK (>=start)| - | B-Tree (複合) | 切片結束時間戳記 |
| `duration_sec` | `NUMERIC(6,2)` | NOT NULL | `600.00` | - | 切片長度 (秒，預設 10 分鐘切片) |
| `file_size_bytes`| `BIGINT` | NOT NULL | - | - | 檔案大小 (Bytes) |
| `has_alarm` | `BOOLEAN` | NOT NULL | `FALSE` | B-Tree (Partial)| 期間內是否包含火警/煙霧事件 (保護鎖定) |
| `sha256_hash` | `VARCHAR(64)` | NULL | - | - | 檔案 SHA-256 數位簽章雜湊 (防偽防篡改) |
| `metadata` | `JSONB` | NOT NULL | `'{}'::jsonb` | **GIN** | 視訊編碼資訊 (Codec, fps, bitrate, resolution) |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 建立時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除/滾動刪除標記 |

#### 5. 警報事件表 (`alarm_events`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `UUID` | **PRIMARY KEY** | `gen_random_uuid()` | B-Tree (PK) | 警報事件唯一識別碼 (UUIDv4) |
| `camera_id` | `UUID` | **FOREIGN KEY** (cameras) | - | B-Tree (複合) | 發生警報的攝影機 ID |
| `rule_id` | `UUID` | **FOREIGN KEY** (rules) | - | - | 觸發的測溫規則 ID (可為 NULL) |
| `alarm_type` | `VARCHAR(32)` | CHECK IN ('FLAME', ...) | - | - | 警報類型 (`FLAME`, `SMOKE`, `OVER_TEMP`, `ROR`)|
| `severity` | `VARCHAR(32)` | CHECK IN ('LEVEL1', ...)| - | B-Tree (複合) | 等級 (`LEVEL1_ALARM`確警, `LEVEL2_PREALARM`預警)|
| `max_temp` | `NUMERIC(5,2)` | NULL | - | - | 警報觸發當下偵測到的現場最高溫度 (°C) |
| `confidence` | `NUMERIC(4,3)` | NULL | - | - | AI 演算法推論信賴度評分 (0.000 ~ 1.000) |
| `bbox_json` | `JSONB` | NULL | - | **GIN** | 視覺目標框歸一化座標 `[ymin, xmin, ymax, xmax]` |
| `snapshot_path`| `TEXT` | NOT NULL | - | - | 確警當下抓拍之高畫質截圖磁碟路徑 |
| `clip_path` | `TEXT` | NULL | - | - | 前 30 秒預錄與後 30 秒剪輯短片路徑 |
| `status` | `VARCHAR(32)` | CHECK IN ('TRIGGERED',..)| `'TRIGGERED'` | B-Tree (複合) | NFPA 狀態 (`TRIGGERED`, `ACK`, `SILENCED`, `RESET`)|
| `ack_user_id` | `UUID` | **FOREIGN KEY** (users) | - | - | 執行確認 (ACK) 處置之管理人員 ID |
| `ack_time` | `TIMESTAMPTZ` | NULL | - | - | 執行確認 (ACK) 時間戳記 |
| `reset_time` | `TIMESTAMPTZ` | NULL | - | - | 執行復歸 (RESET) 時間戳記 |
| `raw_payload` | `JSONB` | NOT NULL | `'{}'::jsonb` | - | 原始觸發遙測數據 (ISAPI XML 解析結果) |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| B-Tree (複合) | 警報觸發時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 狀態更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除標記 |

#### 6. 緊急通知聯絡人表 (`notification_contacts`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `SERIAL` | **PRIMARY KEY** | 自動遞增整數 | B-Tree (PK) | 聯絡人 ID |
| `contact_name` | `VARCHAR(128)` | NOT NULL | - | - | 聯絡人姓名 (如「廠務主管 王大明」) |
| `priority_order`| `INT` | NOT NULL | `1` | - | 通報優先順序 (1 最優先，依序撥號) |
| `phone_number` | `VARCHAR(32)` | NOT NULL | - | - | 撥打電話與發送簡訊之門號 |
| `call_enabled` | `BOOLEAN` | NOT NULL | `TRUE` | - | 是否啟用自動語音電話撥號通報 |
| `sms_enabled` | `BOOLEAN` | NOT NULL | `TRUE` | - | 是否啟用火警 SMS 簡訊通報 |
| `escalation_delay_sec`| `INT` | NOT NULL | `60` | - | 未確認 (ACK) 時自動升級撥打下一位之延遲秒數 |
| `is_active` | `BOOLEAN` | NOT NULL | `TRUE` | B-Tree (Partial)| 聯絡人是否啟用 |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 建立時間戳記 (含時區) |
| `updated_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| - | 更新時間戳記 (觸發器維護) |
| `deleted_at` | `TIMESTAMPTZ` | NULL | - | - | 軟刪除時間戳記 |

#### 7. 司法審計日誌表 (`audit_logs`)
| 欄位名稱 (Column) | 資料型態 (Type) | 鍵/約束 (Key/Constraint) | 預設值 (Default) | 索引類型 (Index) | 業務說明 (Description) |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `id` | `BIGSERIAL` | **PRIMARY KEY** | 自動遞增大整數 | B-Tree (PK) | 審計日誌流水號 (不可篡改連續遞增) |
| `user_id` | `UUID` | **FOREIGN KEY** (users) | - | - | 執行操作之使用者 ID (可為 NULL 代表系統) |
| `user_name` | `VARCHAR(128)` | NOT NULL | - | - | 執行人員名稱 (防範帳號刪除後無法溯源) |
| `ip_address` | `INET` | NULL | - | - | 請求來源 IP 位址 (IPv4 / IPv6) |
| `action` | `VARCHAR(64)` | NOT NULL | - | - | 操作行為代碼 (`ALARM_ACK`, `CONFIG_UPDATE` 等)|
| `details` | `JSONB` | NOT NULL | `'{}'::jsonb` | **GIN** | 操作前後參數變更明細 (Diff JSON) |
| `created_at` | `TIMESTAMPTZ` | NOT NULL | `CURRENT_TIMESTAMP`| B-Tree (DESC) | 事件發生精確時間戳記 (含時區) |

## 4. 全棧技術體系與依賴規格 (Full-Stack Technology Ecosystem & Dependencies)

### 4.1 全棧技術選型與架構決策矩陣 (Technology Stack & Architectural Decisions)

本系統作為工業級火災與煙霧早期預警 NVR，技術棧選型以「**低延遲、高併發、高可靠、跨平台、消防合規**」為首要原則，涵蓋**程式語言、Web/App 前端、核心框架、通訊協定、音視訊串流、儲存引擎、AI 推論加速、工控通訊及部署維運**等全方位技術體系：

| 架構層級 (Tier) | 核心組件 / 技術名稱 | 版本規格 (Version) | 核心職責與定位 (Responsibilities) | 選型考量與架構優勢 (Architectural Rationale) |
| :--- | :--- | :--- | :--- | :--- |
| **底層操作系統** | Linux / Alpine / Ubuntu | Ubuntu 22.04 LTS / Alpine 3.19 | 邊緣運算宿主機、Docker 容器底層 | POSIX 共享記憶體原生效能、低資源消耗、工業長期支援 (LTS) |
| **後端核心語言** | **Go (Golang)** | **1.22.6** | 核心串流處理、IPC、工控協議、業務 API | 單一靜態二進位 (<25MB)、Goroutine 輕量併發、GC 延遲 <1ms、零跨進程 RPC 耗損 |
| **Web 伺服框架** | **Gin Web Framework** | **v1.10.0** | RESTful API 路由、JWT 驗證中間件、CORS | 採用 Radix Tree 路由匹配，記憶體分配極少，高吞吐低延遲 |
| **持久化資料庫** | **PostgreSQL** | **16.4-alpine** | 7 大核心實體持久化、時序錄影檢索、審計日誌 | 原生支援 JSONB + GIN 索引、`pgcrypto` UUIDv4、TIMESTAMPTZ 帶時區司法防竄改 |
| **資料庫連線驅動**| **pgx/v5** | **v5.6.0** | PostgreSQL 驅動與高併發連線池管理 | 繞過 `database/sql` 抽象，支援原生二進位傳輸協議與非同步批量查詢，效能優於 lib/pq 3 倍 |
| **多媒體串流網關**| **go2rtc** | **v1.9.4** | RTSP 拉流轉發、WebRTC (WHEP)、MSE 伺服器 | 現代化開源串流引擎，延遲 $<300\text{ms}$，直接支援雙光相機多通道分發，記憶體極低 |
| **音視訊封裝工具**| **FFmpeg** | **6.1+** | 10 分鐘無損切片 (`-c copy`)、前 30s 預錄拼裝 | 工業標準音視訊處理，零解碼封裝 fMP4，CPU 佔用率 $<2\%$ |
| **即時雙向通訊** | **WebSocket (Gorilla)** | **v1.5.3** | 60fps 遙測數據 (溫度、BBox)、火警即時推播 | 全雙工低延遲通訊，維持多端即時狀態同步 |
| **低延遲串流協議**| **WebRTC (WHEP)** | **RFC 8825 / Pion v4** | 瀏覽器與行動端即時影像直通播放 | 實測延遲 $<300\text{ms}$，支援 NAT 穿透與自適應抖動緩衝 (Jitter Buffer) |
| **AI 視覺演算法** | **YOLOv11 / YOLOv10** | **Ultralytics 8.4.0+** | 明火 (Flame) 與煙霧 (Smoke) 視覺即時物件辨識 | SOTA 邊緣偵測精度，針對火焰不規則形狀與煙霧半透明特徵優化；**強制零 Mock 規範 (Zero-Mock Policy)**，全面加載原生權重推論 |
| **Python 環境管理** | **uv** | **0.4+** | 現代高效 Python 套件與虛擬環境 (`.venv`) 管理 | Rust 構建之極速套件解析器，保證環境 100% 隔離可重現，禁止系統全域 pip 安裝 |
| **AI 推論加速引擎**| **NVIDIA TensorRT / ONNX** | **TensorRT 10.3.0** | FP16 / INT8 量化推論加速 | 單幀推論時間嚴格壓制在 $\le 15\text{ms}$，釋放邊緣主機算力 |
| **多目標時序追蹤**| **ByteTrack** | **v0.3.2** | 火焰/煙霧候選目標軌跡維護與閃爍頻率分析 | 結合低置信度檢測框關聯，有效過濾反光與瞬間噪點 |
| **跨行程通訊 (IPC)**| **POSIX Shared Memory** | **`/dev/shm` (posix_ipc)** | Go 核心與 Python AI 之間的影像幀零拷貝傳遞 | 避免 TCP Socket 序列化，百萬像素影像傳輸延遲 $<2\text{ms}$ |
| **工控工業協議** | **Modbus TCP** | **goburrow/modbus v1.6.1** | 讀寫 PLC / 乾接點繼電器 (Form C) DO 輸出 | 國際工控標準協議，斷網時直接硬體聯動警報蜂鳴器與排煙閥門 |
| **前端 Web 框架** | **React 18** | **18.3.1** | 戰情儀表板、多分割畫面、熱成像 OSD、標定 UI | Concurrent 併發渲染模式、組件化、豐富工業圖表與視覺庫生態 |
| **前端套件管理** | **pnpm** | **9.x+** | Web 端依賴包管理（嚴格禁止 npm/yarn） | 基於內容尋址硬連結 (Content-addressable storage)，防範幽靈依賴，秒級安裝 |
| **前端構建工具** | **Vite** | **5.4.1** | 前端開發伺服器、HMR 熱重載、生產打包 | 基於 esbuild 與 Rollup，毫秒級冷啟動與熱模組替換 |
| **前端語言與型別**| **TypeScript** | **5.5.4** | 靜態類型檢查、API Payload 型別契約保障 | 杜絕 JavaScript 隱式型別轉換與執行期未定義錯誤 |
| **前端狀態管理** | **Zustand** | **4.5.5** | 管理多相機即時狀態、警報列表、使用者 Session | 極輕量 (<1KB)、非侵入式 Hook API，無 Redux 繁瑣 Boilerplate |
| **前端樣式庫** | **TailwindCSS** | **3.4.10** | 消防戰情深色介面 (Dark UI)、響應式佈局 | Utility-first CSS，零樣式命名衝突，打包產物極小 |
| **行動跨平台框架**| **Flutter** | **3.24.x (Dart 3.5)** | iOS、Android、工業平板三端一致的原生體驗 | 單一 Dart 代碼庫編譯 ARM64 原生機器碼，60fps 流暢渲染，硬體存取能力強 |
| **行動狀態管理** | **Riverpod** | **2.5.1** | 管理行動端即時警報、相機通道、本地快取 | 編譯期類型安全、依賴注入機制健全、無 Flutter Context 限制 |
| **雲端緊急推播** | **FCM + Apple APNs** | **Firebase Messaging 15.0**| iOS Critical Alerts (突破靜音)、Android 高優先推播 | 消防級告警必備，手機鎖屏或 App 關閉狀態下 $<3\text{s}$ 喚醒警報 |
| **結構化日誌** | **zerolog + structlog** | **zerolog v1.33 / structlog 24** | 全系統單行 JSON 日誌輸出、PII 脫敏、追蹤 | 零記憶體分配 (Zero-Allocation)，全鏈路 `X-Request-ID` 貫通 |
| **容器化與編排** | **Docker + Compose** | **Docker 26+ / Compose v2** | 5 大微服務隔離、本地一鍵開箱即用運維 | 統一開發與邊緣部署環境，資源上限隔離與自動重啟保護 |

---

### 4.2 依賴套件庫清單 (Dependencies Manifests)

#### 4.2.1 Go 後端 (`go.mod`)
```go
module sentinel-nvr

go 1.22.6

require (
	github.com/gin-contrib/cors v1.7.2
	github.com/gin-gonic/gin v1.10.0
	github.com/golang-jwt/jwt/v5 v5.2.1
	github.com/golang-migrate/migrate/v4 v4.17.1
	github.com/google/uuid v1.6.0
	github.com/gorilla/websocket v1.5.3
	github.com/jackc/pgx/v5 v5.6.0
	github.com/pion/webrtc/v4 v4.0.0-beta.24
	github.com/rs/zerolog v1.33.0
	github.com/simonvetter/modbus v1.6.1
	github.com/spf13/viper v1.19.0
	golang.org/x/crypto v0.26.0
)
```

#### 4.2.2 React Web 前端 (`package.json`)
```json
{
  "name": "sentinel-nvr-web",
  "private": true,
  "version": "1.0.2",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "tsc && vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "@tanstack/react-query": "^5.51.23",
    "axios": "^1.7.4",
    "clsx": "^2.1.1",
    "date-fns": "^3.6.0",
    "lucide-react": "^0.428.0",
    "react": "^18.3.1",
    "react-dom": "^18.3.1",
    "react-router-dom": "^6.26.0",
    "tailwind-merge": "^2.5.2",
    "zustand": "^4.5.5"
  },
  "devDependencies": {
    "@types/node": "^20.14.14",
    "@types/react": "^18.3.3",
    "@types/react-dom": "^18.3.0",
    "@vitejs/plugin-react": "^4.3.1",
    "autoprefixer": "^10.4.20",
    "postcss": "^8.4.41",
    "tailwindcss": "^3.4.10",
    "typescript": "^5.5.4",
    "vite": "^5.4.1"
  }
}
```

> **前端套件管理規範 (Package Management Protocol)**：
> - 團隊全面強制採用 **`pnpm`** 進行套件管理（鎖定 `pnpm-lock.yaml`），嚴格禁止使用 `npm install` 或 `yarn`，以杜絕幽靈依賴與跨平台路徑差異。
> - 建構指令一律採用 `pnpm build`（結合 `tsc -b && vite build` 進行雙重類型與打包檢驗）。

#### 4.2.3 Flutter 跨平台行動端 (`pubspec.yaml`)
```yaml
name: sentinel_nvr_mobile
description: "Sentinel Smart Fire Early Warning NVR Mobile Client."
publish_to: 'none'
version: 1.0.2+1

environment:
  sdk: '>=3.4.0 <4.0.0'

dependencies:
  flutter:
    sdk: flutter
  cupertino_icons: ^1.0.8

  # WebRTC & 串流
  flutter_webrtc: ^0.11.7

  # 狀態管理與網絡
  flutter_riverpod: ^2.5.1
  dio: ^5.6.0
  web_socket_channel: ^3.0.1

  # 推播與安防告警
  firebase_core: ^3.3.0
  firebase_messaging: ^15.0.4
  flutter_local_notifications: ^17.2.2

  # 本地存儲與工具
  flutter_secure_storage: ^9.2.2
  shared_preferences: ^2.3.2
  intl: ^0.19.0
  lucide_icons: ^0.257.0

dev_dependencies:
  flutter_test:
    sdk: flutter
  flutter_lints: ^4.0.0

flutter:
  uses-material-design: true
  assets:
    - assets/sounds/fire_alarm_t3.wav
```

#### 4.2.4 Python AI 推論 Worker (`sentinel-ai`)

> **Python 環境與套件管理規範 (Environment & Packaging Protocol)**：
> 1. **極速環境管理 (`uv`)**：Python 服務一律由 **`uv`** 進行獨立虛擬環境維護 (`sentinel-ai/.venv`)，安裝指令為 `uv pip install -r requirements.txt`，嚴禁使用系統全域 pip。
> 2. **零 Mock 規範 (Zero-Mock Real Inference)**：全面封殺任何假數據或隨機數推論代碼，推論引擎 `infer_engine.py` 嚴格加載原生權重檔案（如 `models/yolo11n.pt` 或 TensorRT `.engine`），回傳真實像素輪廓與邊界框。
> 3. **煙霧與火焰模型訓練管線 (Model Training Pipeline)**：
>    - **標註格式**：遵循標準 YOLO 歸一化格式 `class_id x_center y_center width height`（0: flame, 1: smoke）。
>    - **遷移微調 (Transfer Learning)**：基於 `yolo11n.pt` 官方預訓練權重，以微調 (Fine-tune) 方式訓練自訂煙霧資料集，使用指令：`uv run yolo detect train data=smoke_dataset.yaml model=yolo11n.pt epochs=100 imgsz=640 batch=16`。
>    - **主動學習閉環 (Active Learning Loop)**：前端回放或快照時標註之誤報/漏報樣本自動收集至雲端/邊緣標註庫，定期執行增量回訓更新權重。

##### `requirements.txt` 清單：
```text
ultralytics>=8.3.0
tensorrt>=10.3.0
numpy>=1.26.4
opencv-python-headless>=4.10.0.84
posix_ipc>=1.1.1
websockets>=13.0
requests>=2.32.0
pydantic>=2.8.2
structlog>=24.4.0
psutil>=6.0.0
pytest>=8.3.0
```

---

## 5. 生產級基礎設施架構設計

### 5.1 健康檢查體系 (Health & Readiness Endpoints)

區分「進程存活 (Liveness)」與「服務就緒 (Readiness)」：
*   **/healthz (Liveness)**：僅檢查核心主迴圈是否存活，失敗則容器編排平台強制重啟。
*   **/readyz (Readiness)**：深度檢查關鍵相依（PostgreSQL 連線池、go2rtc 串流、AI 共享記憶體心跳、錄影磁碟水位）。異常回傳 HTTP `503 Service Unavailable`。

#### `/readyz` 回應結構範例
```json
{
  "status": "UP",
  "service": "sentinel-core",
  "timestamp": "2026-09-10T02:05:00.150Z",
  "latency_ms": 12.4,
  "components": {
    "postgres": {
      "status": "HEALTHY",
      "latency_ms": 2.1,
      "connection_pool": {
        "max_open_connections": 50,
        "open_connections": 12,
        "in_use": 3,
        "idle": 9
      }
    },
    "go2rtc": {
      "status": "HEALTHY",
      "endpoint": "http://sentinel-nvr-media:1984/api/streams",
      "latency_ms": 3.2,
      "active_streams": 4
    },
    "ai_worker": {
      "status": "HEALTHY",
      "ipc_mechanism": "POSIX_SHARED_MEMORY",
      "heartbeat_age_ms": 280,
      "heartbeat_threshold_ms": 5000
    },
    "storage": {
      "status": "HEALTHY",
      "mount_path": "/data/sentinel/recordings",
      "usage_percent": 68.4,
      "watermark_thresholds": {
        "warning_percent": 90.0,
        "critical_percent": 95.0
      }
    }
  }
}
```

#### 5.1.1 容器層級健康端點檢查矩陣 (Docker Container Healthcheck Matrix)

系統在 Docker 容器層級對所有微服務設定了原生 `healthcheck` 探針，確保編排器可即時偵測崩潰並自動重啟，同時支援 `depends_on: condition: service_healthy` 依賴保護：

| 服務名稱 (Service) | 容器名稱 (Container Name) | 檢查方式 (Test Command) | 間隔 (Interval) | 逾時 (Timeout) | 啟動緩衝 (Start Period) | 重試上限 (Retries) | 失敗處理動作 |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **資料庫 (Database)** | `sentinel-nvr-db` | `pg_isready -U sentinel_user -d sentinel_db` | 10s | 5s | 0s | 5 次 | 阻擋依賴容器啟動 |
| **串流網關 (Media)** | `sentinel-nvr-media` | `wget -q --spider http://localhost:1984/api/streams` | 10s | 3s | 5s | 3 次 | 阻擋 Core 存取串流 |
| **核心後端 (Core API)** | `sentinel-nvr-core` | `wget -q --spider http://localhost:8080/healthz` | 15s | 3s | 10s | 3 次 | 觸發 Docker 自動重啟 |
| **戰情前端 (Web UI)** | `sentinel-nvr-web` | `wget -q --spider http://localhost:3000/` | 15s | 3s | 15s | 3 次 | 重啟 Vite/Nginx 伺服器 |
| **視覺推論 (AI Worker)**| `sentinel-nvr-ai-worker` | `python -c "SHM mtime < 5s check"` | 10s | 3s | 10s | 3 次 | 重建 SHM 並重啟 Worker |

---

### 5.2 結構化日誌體系 (Structured Logging)

*   **日誌規範**：單行 JSON 格式，必須包含 `timestamp`、`level`、`service`、`request_id`、`caller`、`message`。
*   **X-Request-ID 鏈路追蹤**：Gin 中間件自動提取或產生 UUIDv4 標頭，注入 Context 並傳播至 HTTP Response。
*   **PII 敏感資料脫敏過濾 (MaskingWriter)**：
    - RTSP 密碼：`rtsp://admin:pass@ip` $\to$ `rtsp://admin:***@ip`
    - JSON 機密欄位：`"password": "..."` $\to$ `"password": "***"`
    - Authorization Bearer Token: `Bearer eyJ...` $\to$ `Bearer ***`
*   **日誌輪轉限制**：Docker JSON-file 驅動限制單一容器 `max-size: "50m"`, `max-file: "5"`，防範邊緣磁碟耗盡。

---

### 5.3 多階段構建 (Multi-stage Dockerfiles)

#### 1. Go 後端多階段構建 (`docker/local/Dockerfile.core`)
```dockerfile
# 階段一：靜態編譯
FROM golang:1.22-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w -X 'main.Version=v1.0.2' -extldflags '-static'" \
    -o /bin/sentinel-core ./cmd/server/main.go

# 階段二：無特權安全微型運行環境 (產物 < 25MB)
FROM alpine:3.19 AS runner
RUN apk add --no-cache ca-certificates tzdata curl && \
    addgroup -g 10001 -S sentinel && \
    adduser -u 10001 -S sentinel -G sentinel -h /home/sentinel -s /sbin/nologin
WORKDIR /app
RUN mkdir -p /app/logs /app/data /data/sentinel/recordings && \
    chown -R sentinel:sentinel /app /data/sentinel/recordings
COPY --from=builder --chown=sentinel:sentinel /bin/sentinel-core /app/sentinel-core
ENV TZ=Asia/Taipei
USER sentinel:sentinel
EXPOSE 8080
HEALTHCHECK --interval=15s --timeout=3s --start-period=5s --retries=3 \
  CMD curl -f http://localhost:8080/healthz || exit 1
ENTRYPOINT ["/app/sentinel-core"]
```

#### 2. React Web 多階段構建 (`docker/local/Dockerfile.web`)
```dockerfile
# 階段一：Vite 打包構建
FROM node:20-alpine AS builder
WORKDIR /app
COPY sentinel-web/package.json sentinel-web/package-lock.json ./
RUN npm ci
COPY sentinel-web/ .
RUN npm run build

# 階段二：Nginx 靜態分發與 SPA 代理
FROM nginx:1.25-alpine AS runner
RUN rm -rf /usr/share/nginx/html/*
COPY docker/local/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html
RUN chown -R nginx:nginx /usr/share/nginx/html
EXPOSE 80
HEALTHCHECK --interval=20s --timeout=3s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://localhost/ || exit 1
CMD ["nginx", "-g", "daemon off;"]
```

---

### 5.4 本地開發熱重載 (Hot Reloading Architecture for All Services)

為實現邊緣工控與全棧開發的「零重啟、秒級反饋」體驗，系統為架構中的**所有 5 大微服務容器**制定了專屬的熱重載 (Hot Reloading / Live Reload) 機制與配置映射：

#### 5.4.1 所有容器熱重載機制矩陣

| 服務/容器名稱 | 執行環境/技術棧 | 熱重載驅動機制 | 監聽觸發範圍 | 延遲/防抖 | 是否中斷連線 / 狀態保持 |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **後端核心業務**<br>`sentinel-nvr-core` | Go 1.22 + Alpine | **Air (`.air.toml`)** | `cmd/`, `internal/`, `pkg/`, `configs/` (`.go`, `.yaml`) | 500ms 防抖 | 二進位背景編譯熱換，WebSocket 重連 $<1\text{s}$ |
| **前端戰情 Web**<br>`sentinel-nvr-web` | React 18 + Vite | **Vite HMR (Polling)** | `sentinel-web/src/` (`.tsx`, `.ts`, `.css`) | 100ms 輪詢 | **完全零刷新**，DOM 與 WebRTC 串流連線狀態保持 |
| **視覺推論 Worker**<br>`sentinel-nvr-ai-worker`| Python 3.11 | **Watchdog (`watchmedo`)** | `sentinel-ai/` (`.py`, `.pt`, `.engine`) | 300ms 防抖 | 進程重啟，共享記憶體 `/dev/shm` 環緩衝不丟失 |
| **媒體串流網關**<br>`sentinel-nvr-media` | go2rtc (Go 二進位) | **API Config Reload** | `configs/go2rtc.yaml` | 即時 API 呼叫 | 無中斷熱加載相機 RTSP 串流源，不影響已連線播放器 |
| **關聯資料庫**<br>`sentinel-nvr-db` | PostgreSQL 16 | **`pg_ctl reload`** | `postgresql.conf`, `pg_hba.conf` | 即時 | 零重啟，連線池與交易不中斷 |

#### 5.4.2 各容器熱重載實體配置規格

1. **Go 後端核心 (`sentinel-nvr-core`) — Air 配置 (`configs/.air.toml`)**：
   ```toml
   # configs/.air.toml
   root = "."
   tmp_dir = "tmp"

   [build]
     cmd = "go build -o ./tmp/main ./cmd/sentinel-core/main.go"
     bin = "./tmp/main"
     full_bin = "./tmp/main"
     include_ext = ["go", "yaml", "toml"]
     exclude_dir = ["tmp", "vendor", "sentinel-web", "sentinel-mobile", "sentinel-ai", "data"]
     delay = 500 # ms
     stop_on_error = true
     send_interrupt = true
     kill_delay = 500 # ms
   ```

2. **React 前端 (`sentinel-nvr-web`) — Vite 容器輪詢 HMR (`vite.config.ts`)**：
   ```typescript
   // sentinel-web/vite.config.ts
   import { defineConfig } from 'vite';
   import react from '@vitejs/plugin-react';

   export default defineConfig({
     plugins: [react()],
     server: {
       host: '0.0.0.0',
       port: 3000,
       watch: {
         usePolling: true, // 核心：穿透 Docker Volume 檔案系統 Inotify 限制
         interval: 100,    // 輪詢間隔 (ms)
       },
       hmr: {
         overlay: true,    // 編譯錯誤直接浮層顯示於 Web 畫面
       },
     },
   });
   ```

3. **Python AI Worker (`sentinel-nvr-ai-worker`) — 進程熱守護**：
   ```bash
   # compose.yaml command 採用 watchmedo 自動監控 py 檔案異動並重啟 worker
   watchmedo auto-restart --directory=/app --patterns="*.py;*.yaml" --recursive -- python -u main.py
   ```

4. **串流網關 (`sentinel-nvr-media`) — 動態熱重載**：
   - 掛載 `configs/go2rtc.yaml`，當後端新增相機或變更串流時，透過 HTTP POST 觸發熱更新，**無需重啟容器**：
     ```bash
     curl -X POST http://sentinel-nvr-media:1984/api/reload
     ```

5. **行動端 (Flutter) 本地熱重載 (Hot Reload / Hot Restart)**：
   - 透過終端連線除錯，鍵盤指令：
     - `r` 鍵：**Stateful Hot Reload**（$<500\text{ms}$，保留頁面狀態與 WebRTC 播放器連線）。
     - `R` 鍵：**Hot Restart**（重新整理 Widget 樹與全域 Riverpod Provider）。

---

## 6. Docker Compose 本地微服務編排 (`docker/local/compose.yaml`)

```yaml
version: "3.8"

networks:
  sentinel-net:
    driver: bridge
    name: sentinel-internal-net

volumes:
  pgdata:
  shm-volume:
    driver: local

services:
  # 1. 關聯資料庫 (PostgreSQL 16)
  sentinel-nvr-db:
    image: postgres:16-alpine
    container_name: sentinel-nvr-db
    restart: unless-stopped
    environment:
      POSTGRES_DB: ${POSTGRES_DB:-sentinel_db}
      POSTGRES_USER: ${POSTGRES_USER:-sentinel_user}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:-sentinel_secure_pass}
    ports:
      - "${POSTGRES_PORT:-5432}:5432"
    volumes:
      - pgdata:/var/lib/postgresql/data
      - ../../migrations:/docker-entrypoint-initdb.d:ro
    networks:
      - sentinel-net
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U ${POSTGRES_USER:-sentinel_user} -d ${POSTGRES_DB:-sentinel_db}"]
      interval: 10s
      timeout: 5s
      retries: 5
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  # 2. 媒體串流與錄影網關 (go2rtc)
  sentinel-nvr-media:
    image: alexxit/go2rtc:v1.9.4
    container_name: sentinel-nvr-media
    restart: unless-stopped
    ports:
      - "${MEDIA_API_PORT:-1984}:1984"
      - "${MEDIA_RTSP_PORT:-8554}:8554"
      - "${MEDIA_WEBRTC_PORT:-8555}:8555"
    volumes:
      - ../../configs/go2rtc.yaml:/config/go2rtc.yaml:ro
      - ${RECORDINGS_PATH:-/data/sentinel/recordings}:/var/recordings:rw
    networks:
      - sentinel-net
    healthcheck:
      test: ["CMD-SHELL", "wget -q --spider http://localhost:1984/api/streams || exit 1"]
      interval: 10s
      timeout: 3s
      start_period: 5s
      retries: 3
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  # 3. 後端核心業務與工控服務 (Go + Air 熱重載)
  sentinel-nvr-core:
    image: golang:1.22-alpine
    container_name: sentinel-nvr-core
    working_dir: /app
    restart: unless-stopped
    environment:
      ENV: local
      PORT: 8080
      DB_HOST: sentinel-nvr-db
      DB_PORT: 5432
      DB_NAME: ${POSTGRES_DB:-sentinel_db}
      DB_USER: ${POSTGRES_USER:-sentinel_user}
      DB_PASSWORD: ${POSTGRES_PASSWORD:-sentinel_secure_pass}
      GO2RTC_URL: http://sentinel-nvr-media:1984/api/streams
      SHM_PATH: /dev/shm/sentinel_frame_ring
      STORAGE_PATH: /data/sentinel/recordings
      JWT_SECRET: ${JWT_SECRET:-sentinel_industrial_jwt_secret_key_32bytes!!}
    ports:
      - "8080:8080"
    volumes:
      - ../../:/app
      - shm-volume:/dev/shm
      - ${RECORDINGS_PATH:-/data/sentinel/recordings}:/data/sentinel/recordings:rw
    networks:
      - sentinel-net
    depends_on:
      sentinel-nvr-db:
        condition: service_healthy
      sentinel-nvr-media:
        condition: service_healthy
    command: >
      sh -c "go install github.com/air-verse/air@latest &&
             air -c .air.toml"
    healthcheck:
      test: ["CMD-SHELL", "wget -q --spider http://localhost:8080/healthz || exit 1"]
      interval: 15s
      timeout: 3s
      start_period: 10s
      retries: 3
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  # 4. 前端 Web 戰情室 (React 18 + Vite HMR)
  sentinel-nvr-web:
    image: node:20-alpine
    container_name: sentinel-nvr-web
    working_dir: /app
    restart: unless-stopped
    ports:
      - "3000:3000"
    volumes:
      - ../../sentinel-web:/app
      - /app/node_modules
    networks:
      - sentinel-net
    depends_on:
      sentinel-nvr-core:
        condition: service_healthy
    command: >
      sh -c "npm install &&
             npm run dev -- --host 0.0.0.0"
    healthcheck:
      test: ["CMD-SHELL", "wget -q --spider http://localhost:3000/ || exit 1"]
      interval: 15s
      timeout: 3s
      start_period: 15s
      retries: 3
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"

  # 5. AI 推論 Worker (Python YOLOv11 + SHM)
  sentinel-nvr-ai-worker:
    image: python:3.11-slim
    container_name: sentinel-nvr-ai-worker
    working_dir: /app
    restart: unless-stopped
    environment:
      PYTHONUNBUFFERED: "1"
      SHM_PATH: /dev/shm/sentinel_frame_ring
    volumes:
      - ../../sentinel-ai:/app
      - shm-volume:/dev/shm
    networks:
      - sentinel-net
    depends_on:
      sentinel-nvr-core:
        condition: service_healthy
    command: >
      bash -c "pip install -r requirements.txt &&
               watchmedo auto-restart --directory=/app --patterns='*.py;*.yaml' --recursive -- python -u main.py"
    healthcheck:
      test: ["CMD-SHELL", "python -c 'import sys, time, os; t=os.path.getmtime(\"/dev/shm/sentinel_frame_ring\"); sys.exit(0 if (time.time()-t) < 5 else 1)' || exit 1"]
      interval: 10s
      timeout: 3s
      start_period: 10s
      retries: 3
    logging:
      driver: "json-file"
      options:
        max-size: "50m"
        max-file: "5"
```

#### 本地環境變數範本 (`env/local/.env.example`)
```ini
PROJECT_NAME=sentinel-nvr
POSTGRES_DB=sentinel_db
POSTGRES_USER=sentinel_user
POSTGRES_PASSWORD=sentinel_secure_pass
POSTGRES_PORT=5432
APP_PORT=8080
WEB_PORT=3000
MEDIA_API_PORT=1984
MEDIA_RTSP_PORT=8554
MEDIA_WEBRTC_PORT=8555
RECORDINGS_PATH=/data/sentinel/recordings
JWT_SECRET=sentinel_industrial_jwt_secret_key_32bytes!!
```

---

## 7. 驗收總結 (Architecture Verification Summary)

1. **技術棧完全精確統一**：
   - 後端：Go 1.22（核心底層引擎 + 業務端 Clean Architecture API）。
   - 資料庫：PostgreSQL 16（支援軟刪除、JSONB、GIN 索引、自動時間戳觸發器）。
   - 前端 Web：React 18 + Vite + TypeScript + Zustand。
   - 行動端：Flutter 3.x（跨平台 iOS / Android / 平板）。
   - AI 推論：Python YOLOv11 + TensorRT / POSIX SHM 零拷貝。
2. **前後端分離目錄樹與依賴清單 100% 完整**：
   - 包含完整的 `go.mod`、`package.json`、`pubspec.yaml`、`requirements.txt`。
3. **生產級基礎設施 100% 覆蓋**：
   - `/healthz` 與 `/readyz` 雙探針實作代碼與 JSON Payload。
   - 容器層級原生 healthcheck：5 大微服務容器（DB, Media, Core, Web, AI）全面具備健康檢查與依賴保護。
   - 結構化日誌（zerolog / structlog）、`X-Request-ID` 全鏈路追蹤、PII 脫敏。
   - Go / React 多階段 Dockerfile，非 root 最小化鏡像。
   - **所有容器之熱重載 (Hot Reloading)**：
     - Go Core：Air 自動二進位熱重編譯 (`.air.toml`)。
     - React Web：Vite HMR (Polling) 零刷新熱模組替換。
     - Python AI Worker：Watchdog (`watchmedo`) 自動重啟推論進程。
     - go2rtc 媒體串流：動態 Config API Reload 無中斷加載串流。
     - PostgreSQL：`pg_ctl reload` 動態重載配置。
     - Flutter 行動端：Stateful Hot Reload (`r`) 與 Hot Restart (`R`)。
