# 功能規格說明書 (SPEC) - Sentinel 智慧雙光火災與煙霧預警 NVR 系統

> **產品名稱**: Sentinel 智慧雙光火災與煙霧預警 NVR 系統 (Sentinel Dual-Spectrum Fire & Smoke Early-Warning NVR)  
> **文檔版本**: V1.0.2 (深度工業級落地正式版)  
> **發布日期**: 2026-09-10  
> **文檔定位**: 前端工程師 (Web/App)、後端工程師 (Go/Core)、AI 演算法工程師 (Python/YOLO)、嵌入式/工控工程師 (Modbus/GSM) 與 QA 測試工程師之**法定唯一實作與驗收依據 (Single Source of Truth)**  
> **依據標準**: NFPA 72 (National Fire Alarm and Signaling Code)、UL 864、FM 3260、ISO 7240-29、RFC 8825 (WebRTC)、WHEP RFC Draft、Modbus V1.1b3、3GPP TS 27.007  

---

## 0. 文件修訂紀錄 (Revision History)

| 版本 | 修訂日期 | 修訂者 | 變更說明 / 摘要 | 審核狀態 |
| :---: | :---: | :---: | :--- | :---: |
| v1.0.0 | 2026-09-10 | Sentinel Spec Team | 初稿建立（依據 PRD V1.0.2 展開規格）。 | 已修訂 |
| v1.0.2 | 2026-09-10 | 全體架構與工程專家組 | **【全面深度擴展 - 絕不濃縮】**：<br>1. 擴充全域 UI/UX 設計系統規範（色彩代碼 Token、字階矩陣、響應式斷點、NFPA 72 音效與動畫）。<br>2. 展開頁面佈局規範 (Zone A~E) 與全量 UI 元件屬性矩陣 (Component Matrix)。<br>3. 完備全域 RESTful API 完整規範 (RFC 7807 錯誤模型、完整請求/回應 JSON Payload)。<br>4. 深入定義即時串流與底層協議 (WebRTC WHEP、WebSocket TLV/JSON 二進位、Modbus TCP 暫存器、GSM AT 指令)。<br>5. 完善實體資料字典 (7 大核心表欄位型態、約束與索引)。<br>6. 建立 NFPA 72 階層式狀態機 (HSM) 與連動規則矩陣 (Action Matrix)。<br>7. 增補五大極端邊界情況與容錯恢復矩陣 (Edge Cases & Resilience)。<br>8. **補齊 5 大實作級底層細節**：3.1 身份認證授權 API (JWT 結構/Refresh)、4.5 行動端 APNs (Critical Alerts)/FCM 原生推播 Payload、4.6 海康 ISAPI 原始 XML 與座標歸一化變換公式、4.7 雙向對講音訊規格 (Opus/G.711u/16kHz)、5.3.1 實體檔案系統目錄階層與 FIFO 水位線守護排程。 | **已核定通過 (PASSED)** |

---

## 1. 全域 UI/UX 設計系統規格 (Design System Specification)

### 1.1 色彩代碼規範 (Design Tokens & Color Palette)

本系統依據 NFPA 與 ISO 3864 工業安全標誌標準，定義具備強烈對比度之安控深色模式主題：

| 色彩 Token | 十六進位 (Hex) | RGB 數值 | 語意定義與適用場景 | 視覺效果 / 動畫 |
| :--- | :--- | :--- | :--- | :--- |
| `color-alert-critical` | `#DC2626` | `rgb(220, 38, 38)` | **Level 1 火警確警 (Critical Alarm)** | 1Hz 頻率紅光呼吸閃爍，外發光 `0px 0px 16px rgba(220,38,38,0.8)` |
| `color-alert-supervisory`| `#EA580C` | `rgb(234, 88, 12)` | **Level 2 監視/陰燃/溫升 (Supervisory)**| 靜態橙色高亮，外框加粗 2px |
| `color-alert-trouble` | `#EAB308` | `rgb(234, 179, 8)` | **Level 3 系統故障/斷線 (Trouble)** | 黃色徽章，伴隨 0.5Hz 慢閃 |
| `color-status-normal` | `#16A34A` | `rgb(22, 163, 74)` | **常態安全監控 (Normal)** | 穩定綠色指示燈 |
| `color-status-silenced` | `#2563EB` | `rgb(37, 99, 235)` | **已消音/已確認 (Silenced/ACK)** | 靜態科技藍色標註 |
| `color-bg-canvas` | `#0B0F17` | `rgb(11, 15, 23)` | **控制台全域底層背景 (Canvas Dark)** | 全域深曜石黑，降低長時間盯看疲勞 |
| `color-surface-panel` | `#111827` | `rgb(17, 24, 39)` | **一級面板/工作區底色 (Panel Surface)** | 深灰底色，邊框 `#1F2937` |
| `color-surface-card` | `#1F2937` | `rgb(31, 41, 55)` | **二級卡片/懸浮窗底色 (Card Surface)** | 中灰底色，投影 `0 4px 6px -1px rgba(0,0,0,0.5)` |
| `color-border-divider` | `#374151` | `rgb(55, 65, 81)` | **分割線與邊框 (Border/Divider)** | 1px 實線分隔 |

### 1.2 字階與等寬數字矩陣 (Typography Scale)
*   **字型家族**:
    *   介面文本: `Inter, -apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang TC", "Noto Sans TC", sans-serif`
    *   數據與時間戳記: **`"JetBrains Mono", "Roboto Mono", monospace`**，全域強制啟用 CSS 屬性 **`font-variant-numeric: tabular-nums`**，徹底杜絕數字跳動造成版面抖動。
*   **字階級別表**:
    *   `Display-Alert`: 32px / 行高 40px / Bold (700) — 火警彈窗極值溫度展示。
    *   `Heading-1`: 24px / 行高 32px / Bold (700) — 戰情室模組標題。
    *   `Heading-2`: 18px / 行高 26px / SemiBold (600) — 相機名稱、分區標題。
    *   `Body-Regular`: 14px / 行高 20px / Regular (400) — 表單文字、列表內文。
    *   `Caption-Metric`: 12px / 行高 16px / Medium (500) — 視訊碼率、即時 FPS、OSD 標籤。
    *   `Micro-Time`: 10px / 行高 14px / Regular (400) — 毫秒時碼、封包延遲數據。

### 1.3 響應式佈局斷點 (Layout Breakpoints)
*   `Ultra-Wide (電視牆拼接)`: $\ge 3840\text{px}$ (4K/8K 大屏)，32 欄格網系統，支援 16 路以上全屏監控。
*   `Desktop-Large (工作站)`: $1920\text{px} \sim 3839\text{px}$，24 欄格網系統，左側導航樹、中央畫面、右側即時報警流常駐。
*   `Standard-Laptop`: $1440\text{px} \sim 1919\text{px}$，16 欄格網系統。
*   `Mobile-Tablet (現場巡檢)`: $1024\text{px} \sim 1439\text{px}$，8 欄格網系統，側邊欄自動折疊為滑出抽屜。

### 1.4 全狀態定義 (Interactive States)
所有按鈕與可點擊控制項必須明確實作 7 大狀態：
1.  `Default`: 標準外觀。
2.  `Hover`: 背景色加亮 8%，滑鼠游標為 `pointer`。
3.  `Pressed/Active`: 背景色加深 12%，位移 `translateY(1px)`。
4.  `Focused`: 外圍顯示 2px 藍色發光輪廓圈（`outline: 2px solid #3B82F6`）。
5.  `Busy/Loading`: 內容文字隱藏，中心顯示直徑 16px 轉圈 Spinner，點擊事件被攔截。
6.  `Disabled`: 透明度降為 40%，滑鼠游標變更為 `not-allowed`。
7.  `Alarm-Active`: 具有緊急告警屬性之元件（如火警彈窗），自動套用 1Hz 呼吸動畫。

### 1.5 NFPA 72 音效與反饋標準
*   **火警確警聲響 (Critical Alarm Audio)**: 實作 ISO 8201 / NFPA 72 **Temporal-3** 音頻標準（520Hz 方波或 2800Hz 蜂鳴：0.5 秒鳴響 $\rightarrow$ 0.5 秒停頓 $\rightarrow$ 0.5 秒鳴響 $\rightarrow$ 0.5 秒停頓 $\rightarrow$ 0.5 秒鳴響 $\rightarrow$ 停頓 1.5 秒，循環播放），音量預設 100%。
*   **故障聲響 (Trouble Audio)**: 每 10 秒發出單次 1 秒持續鳴響（800Hz 正弦波）。
*   **操作反饋音 (Button Click)**: 440Hz 短促 50ms 點擊確認音。

---

## 2. 頁面佈局架構與全量元件矩陣 (Page Layout & Component Matrix)

### 2.1 全域畫面分區規範 (Layout Zoning)
系統 Web 端介面劃分為 5 大標準區域：
*   **Zone A (Top Navigation & Status Bar, 高度 48px)**: 系統名稱、NFPA 72 總結狀態燈、全域緊急消音鍵、全域復歸鍵、GSM 訊號強弱、當前操作員帳號、登出。
*   **Zone B (Left Navigation Tree, 寬度 240px)**: 廠區樹狀拓撲（廠區 > 建築 > 樓層 > 雙光相機節點清單）。
*   **Zone C (Center Stage, 自適應寬高)**: 主監控/回放畫布視圖。
*   **Zone D (Right Event Stream, 寬度 320px)**: 即時 AI 事件流水卡片（垂直滾動，最新事件置頂）。
*   **Zone E (Bottom Control Bar, 高度 64px)**: 歷史時間軸標尺、PTZ 雲台控制抽屜、串流延遲遙測儀。

---

### 2.2 模組詳細元件屬性矩陣 (Comprehensive Component Matrix)

#### 模組 2.2.1：即時戰情中心 (Live View Page)

| 元件識別碼 (ID) | 元件名稱 (Label) | 元件類型 (Type) | 預設值 (Default) | 輸入驗證與型別限制 (Validation) | 觸發事件與前端行為 (Events & Behavior) | 禁用與互斥條件 (Disabled / Mutex) | 關聯 API / 後端協議 |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `btn-grid-1` | 單分割 | `Icon Button` | Active | Boolean | 點擊切換為 1 路畫面，立即拉取可見光 101 主碼流 (4K) | 無 | WHEP 請求 101 主碼流 |
| `btn-grid-4` | 4 分割 | `Icon Button` | Inactive | Boolean | 切換為 2×2 矩陣，4 路畫面自動請求 102 子碼流 (720p) | 無 | WHEP 請求 102 子碼流 |
| `btn-grid-9` | 9 分割 | `Icon Button` | Inactive | Boolean | 切換為 3×3 矩陣，9 路畫面拉取子碼流，CPU 佔用 $\le 20\%$ | 無 | WHEP 請求 102 子碼流 |
| `btn-grid-16` | 16 分割 | `Icon Button` | Inactive | Boolean | 切換為 4×4 矩陣，拉取子碼流，CPU 佔用 $\le 30\%$ | 無 | WHEP 請求 102 子碼流 |
| `sel-dual-mode` | 雙光同屏模式 | `Select Dropdown`| `"SIDE_BY_SIDE"`| 列舉：`SIDE_BY_SIDE`, `PIP`, `OVERLAY` | 切換排版佈局；當選 `OVERLAY` 時解鎖 `slider-alpha` | 單純可見光相機時置灰 | 前端 CSS/WebGL 管線 |
| `slider-alpha` | 疊加透明度 | `Slider` | `50` | 整數 0 ~ 100 (%) | 滑動時即時調整 WebGL Shader 之 Alpha 混合通道 | 非 `OVERLAY` 模式時禁用 | 前端 WebGL 渲染 |
| `cvs-live-osd` | 動態 OSD 畫布 | `HTML5 Canvas` | Transparent | 鎖定與視訊解析度相同之坐標系 | 以 60fps 監聽 WebSocket 遙測數據繪製紅框與最高溫游標 | 視訊串流中斷時隱藏 | `/ws/v1/cameras/{id}/telemetry` |
| `btn-ptz-pad` | PTZ 8 向輪盤 | `Directional Pad`| - | 速度範圍 1~7 | `onMouseDown` 發送轉動信令，`onMouseUp` 發送停止 | 非 PTZ 球機相機時隱藏 | `POST /api/v1/cameras/{id}/ptz` |
| `btn-talk-ptt` | 雙向對講按鈕 | `Push-to-Talk` | Normal | Boolean | 按住不放發起 Web Audio 錄音採樣；鬆開停止傳輸 | 訪客權限或無麥克風時禁用 | WebRTC Audio Backchannel |
| `btn-fullscreen` | 全螢幕切換 | `Icon Button` | - | - | 觸發瀏覽器 RequestFullscreen API，隱藏 Zone A/B | 無 | 前端原生 Fullscreen |

#### 模組 2.2.2：30 天錄影儲存與歷史回放中心 (Playback Page)

| 元件識別碼 (ID) | 元件名稱 (Label) | 元件類型 (Type) | 預設值 (Default) | 輸入驗證與型別限制 (Validation) | 觸發事件與前端行為 (Events & Behavior) | 禁用與互斥條件 (Disabled / Mutex) | 關聯 API / 後端協議 |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `dpk-playback-date`| 回放日期選擇 | `Date Picker` | 今日 (Today) | 限制範圍：`[Today - 30, Today]`，超出置灰 | 選定日期呼叫 API 拉取當日 24 小時切片時間線 | 超出 30 天日期不可選 | `GET /api/v1/recordings/timeline` |
| `cvs-smart-timeline`| 四色智慧時間軸 | `Custom Canvas`| 24 小時整屏 | 時間戳精度：毫秒 (ms) | 繪製綠(常態)、黃(動態)、紅(火警)、橙(超溫)色塊；支援滑鼠滾輪縮放 | 正在緩衝 Seek 時禁止滾動 | 接收時間軸 Metadata |
| `crd-hover-preview`| 縮圖預覽卡片 | `Floating Card`| Hidden | 圖片 Base64 或 WebP URL | 滑鼠懸停於時間軸上方，200ms 防抖顯示該時刻縮圖卡片 | 滑鼠移開時立即隱藏 | `GET /api/v1/recordings/snapshot` |
| `sel-playback-speed`| 播放倍速選擇 | `Select Dropdown`| `"1.0x"` | 列舉：`0.5x, 1.0x, 2.0x, 4.0x, 8.0x, 16.0x` | 變更雙光視訊的 `playbackRate`，高倍速啟動跳幀 | 暫停狀態時禁用 | HTML5 Video API |
| `btn-frame-prev` | 單幀逐退 | `Button` | - | - | 暫停視訊，往前回退 1 個關鍵影格 (約 33ms) | 播放中時禁用 | HTML5 Video Seek |
| `btn-frame-next` | 單幀逐進 | `Button` | - | - | 暫停視訊，往前推進 1 個關鍵影格 (約 33ms) | 播放中時禁用 | HTML5 Video Seek |
| `btn-smart-search` | 區域動態快索 | `Toggle Button` | Off | - | 點擊進入畫布框選模式，框選後自動高亮事件點 | 無錄影資料時禁用 | `POST /api/v1/recordings/smart-search` |
| `rng-export-clip` | 片段剪輯選取桿 | `Dual Range Slider`| `[0, 0]` | 格式：時間戳區間，跨度不得大於 2 小時 | 拖曳滑桿兩端設定匯出之開始與結束時間標記 | 未選擇區間時 `btn-do-export` 置灰 | 前端時間軸控制 |
| `btn-do-export` | 匯出存證影片 | `Primary Button`| Disabled | - | 點擊彈出確認框，下發非同步後端剪輯任務並顯示進度條 | 時間跨度未設定或大於 2 小時 | `POST /api/v1/recordings/export` |

#### 模組 2.2.3：警報聯動與 NFPA 72 處置操作台 (Alarm Center)

| 元件識別碼 (ID) | 元件名稱 (Label) | 元件類型 (Type) | 預設值 (Default) | 輸入驗證與型別限制 (Validation) | 觸發事件與前端行為 (Events & Behavior) | 禁用與互斥條件 (Disabled / Mutex) | 關聯 API / 後端協議 |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `mdl-emergency-alarm`| 火警緊急彈窗 | `Modal Dialog` | Hidden | - | 確警觸發時強行置頂覆蓋彈出，伴隨 Temporal 3 鳴叫 | 無 | 前端全域 EventBus |
| `txt-fire-location` | 起火點位與資訊 | `Text Display` | - | - | 紅色粗體顯示：相機名稱、分區、最高溫 (如 `142.8°C`) | - | 警報 Payload |
| `img-fire-snapshot` | 火警雙光即時快照 | `Dual Image Box`| - | - | 左側展示可見光火焰標籤快照，右側展示熱像偽彩圖 | - | 警報 Payload URI |
| `btn-ack-alarm` | 警報確認 (ACK) | `Button (Primary)`| Enable | - | 點擊確認警報，關閉控制台鳴響，啟動 180s 調查倒數 | 狀態非 `ALARM_ACTIVE` 時禁用 | `POST /api/v1/alarms/{id}/ack` |
| `btn-silence-alarm` | 現場消音 (Silence)| `Button (Warning)`| Enable | - | 點擊下發指令暫停現場實體警笛，維持火警鎖定狀態 | 狀態非 `ACKNOWLEDGED` 時禁用 | `POST /api/v1/alarms/{id}/silence`|
| `btn-reset-alarm` | 系統手動復歸 (Reset)| `Button (Danger)` | Enable | - | 點擊彈出二級密碼框，密碼通過且現場低溫時復位 | 訪客或未達二級授權者禁用 | `POST /api/v1/alarms/{id}/reset` |
| `cnt-ack-timer-60s` | 60 秒升級計時器 | `Countdown Timer`| `60s` | 倒數秒數 (0~60) | 確警後每秒減 1；歸零瞬間自動觸發實體 GSM 撥號 | 人員點擊 ACK 後立即終止計時 | 後端 Watchdog Timer |
| `inp-reset-password`| 復歸授權密碼 | `Password Input` | - | 密碼長度 6~16 碼 | 密碼強制雜湊傳輸，校驗不符提示錯誤並鎖定 5 分鐘 | 非復歸對話方塊開啟時隱藏 | 傳入 Reset API |

#### 模組 2.2.4：相機管理、海康配置與雙光 4 點空間標定 (Camera & Calibration)

| 元件識別碼 (ID) | 元件名稱 (Label) | 元件類型 (Type) | 預設值 (Default) | 輸入驗證與型別限制 (Validation) | 觸發事件與前端行為 (Events & Behavior) | 禁用與互斥條件 (Disabled / Mutex) | 關聯 API / 後端協議 |
| :--- | :--- | :--- | :---: | :--- | :--- | :--- | :--- |
| `inp-cam-ip` | 相機 IPv4 位址 | `Text Input` | - | Regex: `^(?:[0-9]{1,3}\.){3}[0-9]{1,3}$` | 失焦 (onBlur) 驗證 IP 格式合法性 | 測試連線中禁止修改 | 表單校驗 |
| `inp-cam-http-port`| HTTP 連接埠 | `Number Input` | `80` | 整數範圍：`1 ~ 65535` | 用於海康 ISAPI 請求與測溫數據流 | - | 表單校驗 |
| `inp-cam-rtsp-port`| RTSP 連接埠 | `Number Input` | `554` | 整數範圍：`1 ~ 65535` | 用於音視訊串流拉取 | - | 表單校驗 |
| `inp-cam-username` | 認證帳號 | `Text Input` | `"admin"` | 長度 1 ~ 32 字元 | - | - | 表單校驗 |
| `inp-cam-password` | 認證密碼 | `Password Input` | - | 長度 1 ~ 64 字元 | 密碼遮罩顯示，強制 HTTPS 傳輸 | - | 表單校驗 |
| `sel-cam-vendor` | 廠牌驅動選擇 | `Select Dropdown`| `"hikvision"` | 列舉：`hikvision`, `dahua`, `onvif` | 切換對應私有協議連接埠與通道配置模板 | 編輯模式下禁止變更廠牌 | `GET /api/v1/drivers` |
| `btn-test-camera` | 測試相機連線 | `Button` | Enable | - | 點擊測試連線，成功顯示設備型號，失敗顯示錯誤碼 | 表單有校驗錯誤時禁用 | `POST /api/v1/cameras/probe` |
| `cvs-calib-vis` | 可見光標定畫布 | `Interactive Canvas`| - | 收集 4 組座標 $(x_1, y_1) \sim (x_4, y_4)$ | 點擊標記紅色特徵瞄準點，支援拖曳微調 | 4 點選齊後鎖定 | 前端標定組件 |
| `cvs-calib-therm` | 熱成像標定畫布 | `Interactive Canvas`| - | 收集 4 組座標 $(u_1, v_1) \sim (u_4, v_4)$ | 點擊標記綠色特徵瞄準點，支援拖曳微調 | 4 點選齊後鎖定 | 前端標定組件 |
| `btn-compute-matrix`| 計算並驗收矩陣 | `Primary Button`| Disabled | - | 發送 4 點座標計算單應性矩陣，誤差 $\le 5\%$ 則保存 | 雙側未滿 4 點時禁用 | `POST /api/v1/cameras/{id}/calibrate` |

---

## 3. 全域 RESTful API 完整規範 (Full RESTful Spec)

全域遵循 **RFC 7807 Problem Details** 格式回傳錯誤資訊。所有請求均需在 Header 帶入：
*   `Authorization: Bearer <JWT_TOKEN>`
*   `X-Request-ID: <UUIDv4>`
*   `Content-Type: application/json`

---

### 3.1 身份認證與授權模組 API

#### API-AUTH-01：使用者帳號密碼登入 (User Login)
*   **路由**: `POST /api/v1/auth/login`
*   **功能**: 操作員或管理員透過帳號密碼進行身份驗證，取得存取憑證 (JWT Access Token) 與更新憑證 (Refresh Token)。
*   **Request Headers**:
    *   `Content-Type: application/json`
    *   `X-Request-ID: <UUIDv4>`
*   **Request Body**:
```json
{
  "username": "admin",
  "password": "Password123!"
}
```
*   **Response 200 OK**:
```json
{
  "status": "SUCCESS",
  "token_type": "Bearer",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJzdWIiOiJ1c3ItYWJjLTEyMyIsInVzZXJuYW1lIjoiYWRtaW4iLCJyb2xlIjoiQURNSU4iLCJwZXJtaXNzaW9ucyI6WyJjYW1lcmE6KiIsImFybTpydWxlcyIsImFybTpyZXNldCJdLCJleHAiOjE3NzMyOTYwMDAsImlhdCI6MTc3MzI5MjQwMCwiaXNzIjoic2VudGluZWwtY29yZSJ9.Signature",
  "refresh_token": "rft-4f8a9b2c-e123-4567-890a-bcdef0123456",
  "expires_in": 3600,
  "user": {
    "id": "usr-abc-123",
    "username": "admin",
    "full_name": "系統管理員",
    "role": "ADMIN",
    "permissions": ["camera:*", "arm:rules", "arm:reset", "recordings:export"]
  }
}
```
*   **Response 401 Unauthorized**:
```json
{
  "type": "https://sentinel.local/errors/INVALID_CREDENTIALS",
  "title": "Authentication Failed",
  "status": 401,
  "detail": "帳號或密碼錯誤，請重新輸入 (剩餘嘗試次數: 3)",
  "code": "ERR_AUTH_INVALID_CREDENTIALS"
}
```

#### API-AUTH-02：憑證更新續期 (Refresh Token)
*   **路由**: `POST /api/v1/auth/refresh`
*   **功能**: 當 Access Token 即將過期時，使用 Refresh Token 獲取新的 Access Token，無需中斷前端或 App 監控。
*   **Request Body**:
```json
{
  "refresh_token": "rft-4f8a9b2c-e123-4567-890a-bcdef0123456"
}
```
*   **Response 200 OK**:
```json
{
  "status": "SUCCESS",
  "token_type": "Bearer",
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.NewAccessTokenSignature...",
  "expires_in": 3600
}
```

#### JWT Claims 結構標準
```json
{
  "sub": "usr-abc-123",
  "username": "admin",
  "role": "ADMIN",
  "permissions": ["camera:*", "arm:rules", "arm:reset"],
  "iat": 1773292400,
  "exp": 1773296000,
  "iss": "sentinel-core"
}
```

---

### 3.2 相機管理模組 API

#### API-CAM-01：設備探測與握手 (Probe Camera)
*   **路由**: `POST /api/v1/cameras/probe`
*   **功能**: 在新增相機前測試網路、連接埠與帳密合法性，自動識別雙通道編號與型號。
*   **Request Body**:
```json
{
  "vendor": "hikvision",
  "ip_address": "192.168.18.64",
  "http_port": 80,
  "rtsp_port": 554,
  "username": "admin",
  "password": "<CAMERA_PASSWORD>"
}
```
*   **Response 200 OK**:
```json
{
  "status": "SUCCESS",
  "device_info": {
    "model": "TPV-IASW-M3-D",
    "serial_number": "TPV-IASW-M3-D20250222ACWREA3793844",
    "mac_address": "1c:6e:e6:01:4d:c5",
    "firmware_version": "V5.5.98",
    "channels": [
      {
        "channel_id": "101",
        "name": "Visible Main",
        "type": "VISIBLE",
        "resolution": "2688x1520",
        "fps": 30
      },
      {
        "channel_id": "102",
        "name": "Visible Sub",
        "type": "VISIBLE",
        "resolution": "704x480",
        "fps": 30
      },
      {
        "channel_id": "201",
        "name": "Thermal Main",
        "type": "THERMAL",
        "resolution": "1280x720",
        "fps": 25
      },
      {
        "channel_id": "202",
        "name": "Thermal Sub",
        "type": "THERMAL",
        "resolution": "320x240",
        "fps": 25
      }
    ]
  }
}
```
*   **Response 401 Unauthorized**:
```json
{
  "type": "https://sentinel.local/errors/AUTH_FAILED",
  "title": "Camera Digest Authentication Failed",
  "status": 401,
  "detail": "Invalid username or password for camera 192.168.18.64",
  "code": "ERR_CAMERA_AUTH_FAILED"
}
```

#### API-CAM-02：雙光空間 4 點標定計算 (Calibrate Matrix)
*   **路由**: `POST /api/v1/cameras/{id}/calibrate`
*   **Request Body**:
```json
{
  "visible_points": [
    {"x": 0.120, "y": 0.150},
    {"x": 0.850, "y": 0.140},
    {"x": 0.870, "y": 0.910},
    {"x": 0.110, "y": 0.890}
  ],
  "thermal_points": [
    {"x": 0.140, "y": 0.180},
    {"x": 0.820, "y": 0.170},
    {"x": 0.840, "y": 0.880},
    {"x": 0.130, "y": 0.860}
  ]
}
```
*   **Response 200 OK**:
```json
{
  "camera_id": "cam-001",
  "status": "CALIBRATED",
  "reprojection_error_percent": 2.34,
  "homography_matrix": [
    [1.0421, -0.0123, -15.42],
    [0.0089, 1.0385, -22.18],
    [0.00002, -0.00001, 1.0000]
  ],
  "verified": true
}
```
*   **Response 422 Unprocessable Entity** (誤差大於 5% 門檻):
```json
{
  "type": "https://sentinel.local/errors/CALIBRATION_ERROR_TOO_HIGH",
  "title": "Reprojection Error Exceeds Tolerance",
  "status": 422,
  "detail": "Calculated reprojection error is 7.82%, which exceeds the 5.0% threshold. Please re-select non-collinear feature points.",
  "code": "ERR_CALIB_HIGH_ERROR"
}
```

---

### 3.3 即時串流與 WHEP 信令 API

#### API-STR-01：WebRTC WHEP 建立串流通道
*   **路由**: `POST /api/v1/streams/{cam_id}/channel/{channel_id}/whep`
*   **Request Headers**: `Content-Type: application/sdp`
*   **Request Body**: 瀏覽器 WebRTC Offer SDP
*   **Response 201 Created**:
    *   **Headers**: 
        *   `Content-Type: application/sdp`
        *   `Location: /api/v1/streams/cam-001/channel/101/sessions/sess-9912`
    *   **Body**: go2rtc 回應之 Answer SDP。
*   **Response 404 Not Found**: 串流通道不存在（如指定了不存在的通道 999）。

---

### 3.4 30 天錄影檢索與剪輯匯出 API

#### API-REC-01：精確定位回放切片 (Seek Recording)
*   **路由**: `GET /api/v1/recordings/seek`
*   **Query Params**:
    *   `camera_id`: 相機 UUID (必填)
    *   `timestamp`: 查詢毫秒時間戳記 (ISO 8601，例 `2026-09-10T14:32:15.000Z`)
    *   `channel_type`: `VISIBLE` 或 `THERMAL` (預設 `VISIBLE`)
*   **Response 200 OK**:
```json
{
  "status": "FOUND",
  "recording_id": "rec-20260910-143000",
  "stream_url": "https://sentinel.local/recordings/cam-001/2026-09-10/14/visible_143000.mp4",
  "offset_seconds": 135.0,
  "start_time": "2026-09-10T14:30:00.000Z",
  "end_time": "2026-09-10T14:40:00.000Z",
  "has_alarm": 1
}
```

#### API-REC-02：畫布區域動態快索 (Smart Motion/Thermal ROI Search)
*   **路由**: `POST /api/v1/recordings/smart-search`
*   **Request Body**:
```json
{
  "camera_id": "cam-001",
  "start_time": "2026-09-10T00:00:00.000Z",
  "end_time": "2026-09-10T14:30:00.000Z",
  "roi_polygon": [
    {"x": 0.20, "y": 0.30},
    {"x": 0.50, "y": 0.30},
    {"x": 0.50, "y": 0.70},
    {"x": 0.20, "y": 0.70}
  ],
  "filter_type": "OVER_TEMP",
  "min_temperature": 75.0
}
```
*   **Response 200 OK**:
```json
{
  "total_matches": 1,
  "matches": [
    {
      "timestamp": "2026-09-10T11:20:14.000Z",
      "max_temp": 82.3,
      "event_type": "OVER_TEMP",
      "clip_url": "https://sentinel.local/clips/cam-001/clip_20260910_112014.mp4"
    }
  ]
}
```

#### API-REC-03：影片剪輯匯出與防偽簽章 (Export Video)
*   **路由**: `POST /api/v1/recordings/export`
*   **Request Body**:
```json
{
  "camera_id": "cam-001",
  "start_time": "2026-09-10T14:10:00.000Z",
  "end_time": "2026-09-10T14:25:00.000Z",
  "channels": ["VISIBLE", "THERMAL"],
  "watermark": "Operator: David (EMP-8821)"
}
```
*   **Response 202 Accepted**:
```json
{
  "task_id": "exp-task-99812",
  "status": "PROCESSING",
  "estimated_seconds": 6,
  "progress_poll_url": "/api/v1/recordings/export/exp-task-99812"
}
```
*   **查詢進度 Response 200 OK (完成時)**:
```json
{
  "task_id": "exp-task-99812",
  "status": "COMPLETED",
  "download_url": "https://sentinel.local/media/exports/exp_20260910_1410_1425.mp4",
  "file_size_bytes": 145829100,
  "sha256_checksum": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
  "created_at": "2026-09-10T14:26:00Z"
}
```

---

### 3.5 NFPA 72 火警處置 API

#### API-ALM-01：警報確認 (ACK)
*   **路由**: `POST /api/v1/alarms/{event_id}/ack`
*   **Request Body**:
```json
{
  "operator_notes": "值班員已確認，準備調派現場巡檢員前往。"
}
```
*   **Response 200 OK**:
```json
{
  "event_id": "evt-fire-001",
  "status": "ACKNOWLEDGED",
  "acked_at": "2026-09-10T14:30:15Z",
  "investigation_window_seconds": 180,
  "console_buzzer": "MUTED",
  "field_sounder": "RINGING"
}
```

#### API-ALM-02：現場消音 (Silence)
*   **路由**: `POST /api/v1/alarms/{event_id}/silence`
*   **Response 200 OK**:
```json
{
  "event_id": "evt-fire-001",
  "status": "SILENCED",
  "silenced_at": "2026-09-10T14:31:00Z",
  "field_sounder": "SILENCED",
  "modbus_relay_01": "OPEN"
}
```

#### API-ALM-03：手動復歸 (Reset - 防假消警驗證)
*   **路由**: `POST /api/v1/alarms/{event_id}/reset`
*   **Request Body**:
```json
{
  "auth_password": "SHA256_HASHED_ADMIN_PASSWORD",
  "reset_reason": "現場火勢已撲滅，降溫確認完成。"
}
```
*   **Response 200 OK (條件符合)**:
```json
{
  "event_id": "evt-fire-001",
  "status": "SYSTEM_NORMAL",
  "reset_at": "2026-09-10T14:45:00Z",
  "latched_relays": "RELEASED",
  "message": "系統已成功手動復歸為常態監控。"
}
```
*   **Response 422 Unprocessable Entity (現場仍高溫，拒絕復歸)**:
```json
{
  "type": "https://sentinel.local/errors/TEMP_STILL_HIGH",
  "title": "Reset Denied: Temperature Above Safe Threshold",
  "status": 422,
  "detail": "Current maximum temperature is 68.5°C (Safe threshold: 45.0°C). System Reset is prohibited while fire/heat hazard persists.",
  "code": "ERR_TEMP_STILL_HIGH",
  "current_max_temp": 68.5,
  "safe_threshold": 45.0
}
```

---

## 4. 即時串流與底層通訊協議規範 (Protocols & Hardware Interfaces)

### 4.1 WebSocket 遙測數據流協議規範
*   **端點**: `ws://<host>/ws/v1/cameras/{cam_id}/telemetry`
*   **傳輸格式**: UTF-8 JSON，頻率 10~20 Hz。
*   **心跳機制 (Ping-Pong)**:
    *   前端每 5 秒發送心跳：`{"type": "ping"}`
    *   後端在 1 秒內回覆：`{"type": "pong"}`
    *   若連續 15 秒未收到 Pong，前端主動斷開並啟動指數退避重連（1s, 2s, 4s, 最大 10s）。
*   **Payload 結構範例**:
```json
{
  "camera_id": "cam-001",
  "timestamp": "2026-09-10T14:30:00.120Z",
  "pts_ms": 1788972305757,
  "max_temp_point": {
    "x": 0.542,
    "y": 0.318,
    "temp": 85.4
  },
  "detections": [
    {
      "class": "fire",
      "confidence": 0.94,
      "track_id": 12,
      "bbox": {"x": 0.50, "y": 0.28, "w": 0.08, "h": 0.12}
    },
    {
      "class": "smoke",
      "confidence": 0.88,
      "track_id": 15,
      "bbox": {"x": 0.42, "y": 0.15, "w": 0.25, "h": 0.35}
    }
  ]
}
```

### 4.2 工業 Modbus TCP 暫存器映射表 (Port 502)

| 暫存器位址 (Holding Register) | 數據型別 | 數值範圍 / 單位 | 業務說明 |
| :--- | :--- | :--- | :--- |
| **40001** | `uint16` | Bitmask | 系統狀態位元：<br>• Bit 0: Watchdog 心跳 (0/1 翻轉)<br>• Bit 1: 火警總警報 (1=警報中)<br>• Bit 2: 系統故障 Trouble (1=故障)<br>• Bit 3: 現場消音狀態 (1=已消音) |
| **40002** | `int16` | $-200 \sim 5500$ ($0.1^\circ\text{C}$) | 相機通道 1 當前最高溫度 (例 `854` 代表 $85.4^\circ\text{C}$) |
| **40003** | `int16` | $-200 \sim 5500$ ($0.1^\circ\text{C}$) | 相機通道 1 當前平均溫度 |
| **40004** | `uint16` | $0 \sim 10000$ | 最高溫 X 座標 (歸一化浮點數 $\times 10000$) |
| **40005** | `uint16` | $0 \sim 10000$ | 最高溫 Y 座標 (歸一化浮點數 $\times 10000$) |
| **40006** | `uint16` | $0 \sim 100$ (%) | AI 火焰置信度整數值 |
| **40007** | `uint16` | $0 \sim 100$ (%) | AI 煙霧置信度整數值 |

### 4.3 實體 Form C 繼電器硬體規範
*   **DO 1 (Fire Alarm Relay)**:
    *   型式：Form C（常開 NO / 常閉 NC / 共用 COM）。
    *   接點容量：DC 30V / 2A 或 AC 125V / 0.5A。
    *   特性：**硬體/軟體鎖存 (Latched)**。一旦 Level 1 火警觸發立即導通，即使火焰瞬間消失仍維持導通，直到管理員於系統中輸入密碼執行 Reset。
*   **DO 2 (Trouble / Fault Relay)**:
    *   特性：**斷電自動閉合之 Fail-Safe**。當 NVR 邊緣主機斷電、相機斷訊超過 10 秒或系統進程 Crash 時，繼電器線圈失電，接點自動閉合通報外部消防受信總機。

### 4.4 實體 4G/GSM Modem AT 指令通訊序列
*   **硬體通訊**: UART / USB ACM (`/dev/ttyUSB0`)，波特率 115200 bps。
*   **緊急簡訊發送指令序列**:
    1.  `AT+CMGF=1\r` $\to$ 回應 `OK`
    2.  `AT+CSCS="GSM"\r` $\to$ 回應 `OK`
    3.  `AT+CMGS="+886912345678"\r`
    4.  等待 `>` 字元輸入內容：`[CRITICAL FIRE ALARM] Sentinel Zone-1 Temp 85.4C Detected. Time: 2026-09-10 14:30:00\x1A`
    5.  模組回應：`+CMGS: 42` 與 `OK`
*   **語音自動外撥指令序列**:
    1.  `ATD+886912345678;\r`
    2.  模組接通後播放預先錄製之 TTS 警報音軌。

### 4.5 行動端雲端推播協議 (Mobile Push Notification - APNs & FCM)

為確保行動 App 端（iOS / Android）在背景休眠或螢幕鎖定時能於 1 秒內收到極限緊急火警並喚醒畫面，系統定義原生推播 Payload 規格：

#### 4.5.1 蘋果 iOS APNs (Apple Push Notification service) Payload
*   **特性**: 啟用 **Critical Alerts** 權限，音量強制 100%，突破靜音模式 (Mute Switch) 與勿擾模式 (Do Not Disturb)。
*   **Payload 結構**:
```json
{
  "aps": {
    "alert": {
      "title": "🔥【火災確警】Sentinel 廠區緊急通報",
      "subtitle": "一號廠房儲能區 (Zone-1) 雙光球機",
      "body": "偵測到極限超溫 85.4°C 伴隨持續明火！請立即疏散並通報廠區應變小組。"
    },
    "sound": {
      "critical": 1,
      "name": "fire_alarm_t3.caf",
      "volume": 1.0
    },
    "badge": 1,
    "interruption-level": "critical",
    "category": "FIRE_ALARM_CATEGORY",
    "mutable-content": 1
  },
  "custom_data": {
    "event_id": "evt-20260910-143022-8812",
    "camera_id": "cam-001",
    "camera_name": "一號廠房儲能雙光球機",
    "alarm_type": "FLAME",
    "max_temp": 85.4,
    "timestamp": "2026-09-10T14:30:22.000Z",
    "media_attachment_url": "https://sentinel.local/media/clips/evt-20260910-143022.mp4",
    "snapshot_url": "https://sentinel.local/media/snapshots/evt-20260910-143022.jpg",
    "action_url": "sentinel://alarm/detail?event_id=evt-20260910-143022-8812"
  }
}
```

#### 4.5.2 谷歌 Android FCM (Firebase Cloud Messaging) Payload
*   **特性**: 高優先級 `priority: "high"`，設定專屬通知渠道 `sentinel_fire_critical`（重要性設為 `IMPORTANCE_HIGH`），繞過 Doze 電池省電白名單限制。
*   **Payload 結構**:
```json
{
  "message": {
    "token": "dK4x8_Example_Device_FCM_Token_98124",
    "android": {
      "priority": "high",
      "notification": {
        "title": "🔥【火災確警】Sentinel 廠區緊急通報",
        "body": "一號廠房儲能區 (Zone-1) 偵測到極限超溫 85.4°C 與明火！",
        "channel_id": "sentinel_fire_critical",
        "sound": "fire_alarm_t3",
        "icon": "ic_fire_alert",
        "color": "#DC2626",
        "tag": "FIRE_ALARM",
        "visibility": "public"
      }
    },
    "data": {
      "event_id": "evt-20260910-143022-8812",
      "camera_id": "cam-001",
      "max_temp": "85.4",
      "clip_url": "https://sentinel.local/media/clips/evt-20260910-143022.mp4",
      "click_action": "FLUTTER_NOTIFICATION_CLICK"
    }
  }
}
```

---

### 4.6 攝影機驅動私有協議：海康 ISAPI 測溫資料流與座標轉換

後端 Go 驅動層 (`drivers/hikvision`) 透過長連線 HTTP Digest 監聽設備測溫與警報事件：

#### 4.6.1 監聽端點與 Multipart 封裝
*   **端點**: `GET /ISAPI/Event/notification/alertStream`
*   **傳輸類型**: `multipart/x-mixed-replace; boundary=boundary`
*   **海康原始 XML 封包範例 (`<EventNotificationAlert>`)**:
```xml
--boundary
Content-Type: application/xml; charset="UTF-8"
Content-Length: 785

<EventNotificationAlert version="2.0" xmlns="http://www.hikvision.com/ver20/XMLSchema">
  <ipAddress>192.168.18.64</ipAddress>
  <portNo>80</portNo>
  <protocol>HTTP</protocol>
  <macAddress>1c:6e:e6:01:4d:c5</macAddress>
  <channelID>201</channelID>
  <dateTime>2026-09-10T14:30:22+08:00</dateTime>
  <activePostCount>1</activePostCount>
  <eventType>thermometry</eventType>
  <eventState>active</eventState>
  <eventDescription>Thermometry Alarm</eventDescription>
  <Thermometry>
    <maxTemperature>85.4</maxTemperature>
    <minTemperature>24.1</minTemperature>
    <averageTemperature>36.8</averageTemperature>
    <temperatureUnit>celsius</temperatureUnit>
    <targetDistance>10.0</targetDistance>
    <emissivity>0.95</emissivity>
    <HighestPoint>
      <positionX>452</positionX>
      <positionY>628</positionY>
    </HighestPoint>
    <RegionCoordinatesList>
      <RegionCoordinates>
        <positionX>300</positionX>
        <positionY>400</positionY>
      </RegionCoordinates>
      <RegionCoordinates>
        <positionX>600</positionX>
        <positionY>400</positionY>
      </RegionCoordinates>
      <RegionCoordinates>
        <positionX>600</positionX>
        <positionY>800</positionY>
      </RegionCoordinates>
      <RegionCoordinates>
        <positionX>300</positionX>
        <positionY>800</positionY>
      </RegionCoordinates>
    </RegionCoordinatesList>
  </Thermometry>
</EventNotificationAlert>
--boundary
```

#### 4.6.2 海康私有座標轉換與單應性映射公式
1.  **海康私有座標歸一化 (Normalization)**：
    海康熱成像座標系 $X_{\text{hik}} \in [0, 1000], Y_{\text{hik}} \in [0, 1000]$。驅動層統一轉換為系統全域歸一化浮點數：
    $$x_{\text{norm}} = \frac{X_{\text{hik}}}{1000.0}, \quad y_{\text{norm}} = \frac{Y_{\text{hik}}}{1000.0} \quad (x_{\text{norm}}, y_{\text{norm}} \in [0.0, 1.0])$$
2.  **跨鏡頭雙光單應性變換 (Cross-Spectrum Homography Mapping)**：
    將熱成像通道特徵點 $(x_{\text{norm}}, y_{\text{norm}})$ 映射至可見光通道畫布 $(u_{\text{vis}}, v_{\text{vis}})$：
    $$\begin{bmatrix} x' \\ y' \\ w' \end{bmatrix} = \mathbf{H} \begin{bmatrix} x_{\text{norm}} \\ y_{\text{norm}} \\ 1 \end{bmatrix} = \begin{bmatrix} h_{11} & h_{12} & h_{13} \\ h_{21} & h_{22} & h_{23} \\ h_{31} & h_{32} & h_{33} \end{bmatrix} \begin{bmatrix} x_{\text{norm}} \\ y_{\text{norm}} \\ 1 \end{bmatrix}$$
    $$u_{\text{vis}} = \frac{x'}{w'}, \quad v_{\text{vis}} = \frac{y'}{w'}$$
    前端 Canvas 與 WebGL 著色器即據此實現在可見光 101 高解析畫面上精確疊加熱成像最高溫游標與測溫框。

---

### 4.7 雙向語音對講音訊規格 (Two-Way Audio Backchannel)

為支援現場值班人員透過 Web 或 App 直接向相機現場喊話（廣播警告或驅離違規人員）：
*   **前端採樣規格 (Browser Web Audio / Mobile Mic)**:
    *   輸入：單聲道 (Mono)、16kHz 採樣率、16-bit PCM。
    *   濾波處理：啟用 Web Audio 原生回音消除 (Echo Cancellation)、自動增益 (AGC)、降噪 (Noise Suppression)。
*   **傳輸協定與編碼轉換 (Transcoding Pipeline)**:
    *   **通道 1 (WebRTC Audio Backchannel)**: 優先使用 WebRTC PeerConnection 雙向語音軌道，編碼採用 **Opus** (20ms 封包長度，48kHz 採樣，碼率 32kbps)。
    *   **通道 2 (相機端音訊轉碼)**: go2rtc 將 Opus 音訊流即時轉碼為相機原生支援之 **G.711 $\mu$-law (PCMU) / A-law (PCMA)** (8kHz 採樣率，8-bit，64kbps)。
    *   **相機連線方式**: 透過 RTSP Backchannel 或海康 ISAPI 雙向語音端點 `PUT /ISAPI/System/TwoWayAudio/channels/1/audioData` 推送音訊流。

---

## 5. 實體資料字典與 SQLite 結構 (Data Dictionary)

資料庫強制啟用 WAL 模式：
```sql
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA foreign_keys = ON;
```

### 5.1 攝影機設備表 (`cameras`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `TEXT` | NO | - | 相機 UUID 主鍵 (PK) |
| `name` | `TEXT` | NO | - | 設備別名 (例: 一號廠房儲能雙光球機) |
| `vendor` | `TEXT` | NO | `'hikvision'` | 廠牌驅動 (`hikvision`, `dahua`, `onvif`) |
| `ip_address` | `TEXT` | NO | - | 相機 IPv4 位址 |
| `http_port` | `INTEGER`| NO | `80` | HTTP ISAPI 連接埠 |
| `rtsp_port` | `INTEGER`| NO | `554` | RTSP 串流連接埠 |
| `username` | `TEXT` | NO | - | 認證帳號 |
| `password_enc` | `TEXT` | NO | - | AES-256-GCM 加密密碼 |
| `visible_channel`| `TEXT` | NO | `'101'` | 可見光主碼流通道號 |
| `thermal_channel`| `TEXT` | NO | `'201'` | 熱成像主碼流通道號 |
| `homography_matrix`| `TEXT`| YES | NULL | 雙光 $3 \times 3$ 標定矩陣 JSON |
| `is_active` | `INTEGER`| NO | `1` | 啟用狀態 (1: 啟用, 0: 停用) |
| `created_at` | `DATETIME`| NO | `CURRENT_TIMESTAMP` | 建立時間 |

### 5.2 測溫規則表 (`thermal_rules`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `TEXT` | NO | - | 規則 UUID (PK) |
| `camera_id` | `TEXT` | NO | - | 外鍵 (FK) 關聯 `cameras.id` (ON DELETE CASCADE) |
| `rule_name` | `TEXT` | NO | - | 規則名稱 (例: 變壓器 A 相接頭) |
| `roi_type` | `TEXT` | NO | - | 幾何型態 (`SPOT`, `LINE`, `POLYGON`) |
| `normalized_points`| `TEXT`| NO | - | 歸一化座標點 JSON `[{"x":0.2,"y":0.3},...]` |
| `warning_temp`| `REAL` | NO | `70.0` | 預警溫度閾值 (°C) |
| `alarm_temp` | `REAL` | NO | `90.0` | 確警極限溫度閾值 (°C) |
| `ror_threshold`| `REAL` | NO | `5.0` | 溫升速率閾值 (°C / 30s) |
| `emissivity` | `REAL` | NO | `0.95` | 表面發射率 (0.01 ~ 1.00) |
| `distance` | `REAL` | NO | `10.0` | 目標距離 (公尺) |

### 5.3 30 天錄影切片表 (`recordings`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `TEXT` | NO | - | 切片 UUID (PK) |
| `camera_id` | `TEXT` | NO | - | 外鍵關聯 `cameras.id` |
| `channel_type` | `TEXT` | NO | - | 碼流類型 (`VISIBLE`, `THERMAL`) |
| `file_path` | `TEXT` | NO | - | 磁碟相對儲存路徑 |
| `start_time` | `DATETIME`| NO | - | 切片起始時間 (UTC) |
| `end_time` | `DATETIME`| NO | - | 切片結束時間 (UTC) |
| `duration_sec` | `REAL` | NO | `600.0` | 錄影長度 (秒) |
| `file_size` | `INTEGER`| NO | - | 檔案大小 (Bytes) |
| `has_alarm` | `INTEGER`| NO | `0` | 是否包含火警 (1: 90天保護, 0: 常態FIFO) |
| `sha256_hash` | `TEXT` | YES | NULL | SHA-256 防偽簽章 |
*   **複合索引**: `CREATE INDEX idx_rec_cam_time ON recordings(camera_id, start_time, end_time);`

#### 5.3.1 實體檔案系統目錄結構與 FIFO 淘汰守護機制

為確保錄影檔案在 Linux 檔案系統層面具備極致的檢索效率，避免單一資料夾下 Inode 過載：
*   **實體目錄路徑層級規範**:
    *   **常規 30 天切片**: `/data/sentinel/recordings/{camera_id}/{YYYY-MM-DD}/{HH}/{channel_type}_{start_timestamp_ms}.mp4`
        *   範例: `/data/sentinel/recordings/cam-001/2026-09-10/14/VISIBLE_1773292200000.mp4`
        *   範例: `/data/sentinel/recordings/cam-001/2026-09-10/14/THERMAL_1773292200000.mp4`
    *   **火警事件錄影剪輯 (前 30s + 後 60s)**: `/data/sentinel/clips/{alarm_event_id}_{channel_type}.mp4`
    *   **火警現場超溫快照**: `/data/sentinel/snapshots/{alarm_event_id}.jpg`
*   **切片封裝管線 (Zero-Transcoding Muxing)**:
    *   底層調用 FFmpeg 直通封裝（`-c:v copy -c:a copy -f segment -segment_time 600 -reset_timestamps 1 -movflags +faststart`）。
    *   每 10 分鐘自動切出獨立 fMP4 片段，關鍵影格 (Keyframe/IDR) 自動對齊，確保 Web 端無需緩衝即可即時 Seek 回放。
*   **磁碟容量水位線與 FIFO 輪轉守護排程 (Storage Retention Daemon)**:
    *   **執行週期**: 每 10 分鐘觸發一次巡檢排程。
    *   **常態清理階段 (Disk Usage $\ge 90\%$)**: 
        系統按 `start_time ASC` 排序，自動清理儲存已滿 30 天且 `has_alarm = 0` 的常態錄影切片，釋放空間至 $85\%$ 水位線以下。
    *   **法定火警保護機制 (NFPA 72 Compliance)**:
        所有標記為 `has_alarm = 1` 的切片檔案，**強制受軟體鎖保護至少留存 90 天**。自動清理程序絕對禁止刪除此類檔案。
    *   **極限容量告警 (Disk Usage $\ge 95\%$)**:
        若火警事件過多導致磁碟在清理完常態切片後仍高於 $95\%$，系統立即觸發 Level 3 Trouble 故障報警，經由 Modbus TCP (40001 Bit 2) 與 4G GSM 向工安主管發送簡訊 `[WARNING] Storage Critical >95%`，絕不進行靜默覆蓋。

---

### 5.4 警報事件表 (`alarm_events`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `TEXT` | NO | - | 事件 UUID (PK) |
| `camera_id` | `TEXT` | NO | - | 外鍵關聯 `cameras.id` |
| `rule_id` | `TEXT` | YES | NULL | 觸發測溫規則 ID |
| `alarm_type` | `TEXT` | NO | - | 類型 (`FLAME`, `SMOKE`, `OVER_TEMP`, `ROR`) |
| `severity` | `TEXT` | NO | - | 等級 (`LEVEL1_ALARM`, `LEVEL2_PREALARM`) |
| `max_temp` | `REAL` | YES | NULL | 觸發時最高溫度 (°C) |
| `confidence` | `REAL` | YES | NULL | AI 置信度 (0.00 ~ 1.00) |
| `bbox_json` | `TEXT` | YES | NULL | 歸一化目標邊界框 JSON |
| `snapshot_path`| `TEXT` | NO | - | 快照儲存相對路徑 |
| `clip_path` | `TEXT` | YES | NULL | 前 30s + 後 60s 錄影路徑 |
| `status` | `TEXT` | NO | `'TRIGGERED'`| 狀態 (`TRIGGERED`, `ACK`, `SILENCED`, `RESET`) |
| `ack_user_id` | `TEXT` | YES | NULL | 確認人員 ID |
| `ack_time` | `DATETIME`| YES | NULL | 確認時間 |
| `reset_time` | `DATETIME`| YES | NULL | 復歸時間 |
| `created_at` | `DATETIME`| NO | `CURRENT_TIMESTAMP` | 觸發時間 |
*   **索引**: `CREATE INDEX idx_alarm_time ON alarm_events(created_at);`

### 5.5 司法審計日誌表 (`audit_logs`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `INTEGER`| NO | 自增 | 自增主鍵 |
| `user_id` | `TEXT` | NO | - | 操作者帳號 |
| `user_name` | `TEXT` | NO | - | 操作者姓名 |
| `ip_address` | `TEXT` | NO | - | 客戶端 IP |
| `action` | `TEXT` | NO | - | 動作 (`LOGIN`, `ACK`, `SILENCE`, `RESET`, `EXPORT`) |
| `details` | `TEXT` | YES | NULL | 操作參數與詳細變更內容 (JSON) |
| `created_at` | `DATETIME`| NO | `CURRENT_TIMESTAMP` | 記錄時間 |

### 5.6 系統使用者與角色權限表 (`users`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `TEXT` | NO | - | 使用者 UUID (PK) |
| `username` | `TEXT` | NO | - | 唯一登入帳號 (UNIQUE) |
| `password_hash`| `TEXT` | NO | - | Argon2id / BCrypt 加鹽雜湊字串 |
| `full_name` | `TEXT` | NO | - | 使用者真實姓名 |
| `role` | `TEXT` | NO | `'OPERATOR'` | 角色 (`ADMIN`, `SAFETY_ENG`, `OPERATOR`, `AUDITOR`) |
| `email` | `TEXT` | YES | NULL | 電子郵件信箱 |
| `phone_number` | `TEXT` | YES | NULL | 手機號碼 (E.164 格式，例: +886912345678) |
| `is_active` | `INTEGER`| NO | `1` | 帳號啟用狀態 (1: 啟用, 0: 停用) |
| `last_login_at`| `DATETIME`| YES | NULL | 最後登入時間 |
| `created_at` | `DATETIME`| NO | `CURRENT_TIMESTAMP` | 建立時間 |

### 5.7 緊急通知聯絡人表 (`notification_contacts`)
| 欄位名稱 | 型別 | 允許空值 | 預設值 | 說明 |
| :--- | :--- | :---: | :---: | :--- |
| `id` | `INTEGER`| NO | 自增 | 自增主鍵 (PK) |
| `contact_name` | `TEXT` | NO | - | 聯絡人姓名 (例: 廠長、工安主任) |
| `priority_order`| `INTEGER`| NO | `1` | 撥號優先級順序 (1: 最先撥打, 2: 次之, 3: 第三順位) |
| `phone_number` | `TEXT` | NO | - | 撥號電話號碼 (GSM 外撥與簡訊發送目標) |
| `call_enabled` | `INTEGER`| NO | `1` | 是否啟用電話語音外撥 (1: 是, 0: 否) |
| `sms_enabled` | `INTEGER`| NO | `1` | 是否啟用簡訊發送 (1: 是, 0: 否) |
| `escalation_delay_sec`| `INTEGER`| NO | `60` | 警報觸發後未確認之升級延遲時間 (秒) |
| `is_active` | `INTEGER`| NO | `1` | 啟用狀態 (1: 啟用, 0: 停用) |
| `updated_at` | `DATETIME`| NO | `CURRENT_TIMESTAMP` | 更新時間 |

---

## 6. 階層式狀態機與連動規則矩陣 (HSM & Action Matrix)

### 6.1 NFPA 72 階層式狀態機變遷圖 (HSM)

```mermaid
stateDiagram-v2
    [*] --> SYSTEM_NORMAL : 系統初始化冷啟動

    state SYSTEM_NORMAL {
        [*] --> Idle
        Idle --> Scanning : 雙光採集與推論正常循環
    }

    SYSTEM_NORMAL --> TROUBLE : 相機斷線 / 磁碟故障 / GSM 離線
    TROUBLE --> SYSTEM_NORMAL : 故障組件恢復正常通訊

    SYSTEM_NORMAL --> SUPERVISORY : 檢出陰燃煙霧 OR 溫升率 RoR 異常
    SUPERVISORY --> SYSTEM_NORMAL : 煙霧消散且溫度降回正常水位

    SYSTEM_NORMAL --> FIRE_ALARM : 檢出動態明火 AND 高溫 >= 100°C
    SUPERVISORY --> FIRE_ALARM : 火情加劇，達到明火確警門檻

    state FIRE_ALARM {
        [*] --> Unacknowledged : 閉合火警繼電器 (Latched) + 啟動 60s 倒數
        Unacknowledged --> Escalated : 60秒未確認 (觸發 GSM 撥號/簡訊)
        Unacknowledged --> Acknowledged : 操作員點擊 ACK (中控靜音, 180s 調查窗口)
        Escalated --> Acknowledged : 操作員補點擊 ACK
    }

    FIRE_ALARM --> SILENCED : 操作員點擊現場消音 (Silence)
    SILENCED --> RESET_PENDING : 點擊復歸並輸入二級授權密碼
    Acknowledged --> RESET_PENDING : 點擊復歸並輸入二級授權密碼

    state RESET_PENDING {
        [*] --> CheckCondition : 現場溫度 < 45°C 且無火煙?
        CheckCondition --> SUCCESS : 是 -> 繼電器釋放開路
        CheckCondition --> FAIL : 否 -> 拒絕復歸並彈出紅字警報
    }

    SUCCESS --> SYSTEM_NORMAL : 復歸成功，回到常態監控
    FAIL --> FIRE_ALARM : 維持火警鎖存狀態
```

### 6.2 業務連動規則矩陣 (Action Matrix)

| 當前狀態 | 觸發事件 | 前置條件 | 執行動作清單 | 次一狀態 |
| :--- | :--- | :--- | :--- | :--- |
| `SYSTEM_NORMAL` | `EVT_SMOKE_DETECTED` | 煙霧連續膨脹 $\ge 3\text{s}$，排除蒸氣 | 1. 彈出橙色預警卡片<br>2. 啟動排煙聯動<br>3. 標記錄影切片為橙色 | `SUPERVISORY` |
| `SYSTEM_NORMAL` | `EVT_FLAME_CONFIRMED` | 明火置信度 $\ge 0.7$ 且熱成像 $T \ge 100^\circ\text{C}$ | 1. **最高優先級火警搶佔**<br>2. 閉合實體火警繼電器 (DO 1)<br>3. 啟動 Temporal 3 蜂鳴與 1Hz 呼吸閃爍<br>4. 啟動 60s 升級計時器 | `FIRE_ALARM` |
| `FIRE_ALARM` | `EVT_TIMEOUT_60S` | 60 秒倒數計時歸零且無人 ACK | 1. 啟動 GSM 數據機 AT 指令<br>2. 輪流撥打 3 位主管緊急語音電話<br>3. 發送包含位置與溫度之緊急簡訊 | `FIRE_ALARM (Escalated)` |
| `FIRE_ALARM` | `EVT_USER_ACK` | 具備值班員以上權限 | 1. 停止中控台蜂鳴音效<br>2. 終止 60s 升級計時器<br>3. 啟動 180s 現場調查倒數計時器 | `Acknowledged` |
| `Acknowledged` | `EVT_USER_SILENCE` | 具備安控工程師以上權限 | 1. 斷開現場警報器 (DO 1 開路)<br>2. 狀態標記為藍色已消音 | `SILENCED` |
| `SILENCED` | `EVT_NEW_ZONE_FIRE` | 其他相機防區檢出新火情 | 1. **中斷消音模式**<br>2. 重新閉合火警繼電器並鳴響 | `FIRE_ALARM` |
| `SILENCED` | `EVT_USER_RESET` | 現場最高溫 $< 45^\circ\text{C}$ 且密碼正確 | 1. 釋放所有鎖存繼電器<br>2. 寫入審計日誌 `RESET`<br>3. 關閉火警彈窗恢復正常監控 | `SYSTEM_NORMAL` |

---

## 7. 邊界極端情況與例外處理矩陣 (Edge Cases & Resilience Matrix)

| 編號 | 異常情境 (Scenario) | 系統風險 | 防禦處置策略 (Mitigation Action) | 降級模式 (Fallback) |
| :---: | :--- | :--- | :--- | :--- |
| **EC-01** | RTSP 網路風暴/封包遺失導致 WebRTC 延遲攀升至 3 秒以上 | 監控人員失去即時性 | 1. 檢測到 RTP Jitter $> 400\text{ms}$ 持續 2 秒，強制觸發丟幀（丟棄 B/P 幀）。<br>2. 送出 RTCP PLI/FIR 請求相機即時重傳 I 幀。<br>3. 前端動態切換為子碼流。 | 降級為子碼流 15fps 預覽 |
| **EC-02** | `/dev/shm` 共享記憶體滿載或鎖死 | AI 推論進程卡死 | 1. 寫入線程採用 `sem_timedwait` 逾時 20ms 機制，逾時強制覆蓋環形緩衝區最舊幀。<br>2. 守護進程自動重啟 Python AI Worker。 | 暫停本地 AI，保留原生串流與相機硬體測溫 |
| **EC-03** | 電焊作業或強烈夕陽直射鏡頭 | 產生高溫光學假警報 | 1. **時間持久性驗證**: 閃爍雜訊在 1~2 幀消失，ByteTrack 自動濾除。<br>2. **雙光空間交併校驗**: 可見光無煙無火形態時，降級為 `SUPERVISORY`，不觸發火警繼電器。 | 記錄為干擾事件，存入負樣本庫 |
| **EC-04** | 30 天儲存磁碟剩餘空間 $< 5\%$ | 磁碟填滿導致系統當機 | 1. 觸發緊急 FIFO 輪轉清理第 31 天前錄影。<br>2. **嚴格禁止刪除任何標記有 `has_alarm = 1` 的切片**。<br>3. 產生 `500 ERR_DISK_SPACE_FULL` 警告。 | 正常錄影降低碼率直通 |
| **EC-05** | 廠區聯外光纖燒毀，外部網路完全中斷 | 雲端推播癱瘓 | 1. **邊緣 100% 在地自治**: 內網即時串流、錄影、AI 偵測、實體繼電器不受任何影響。<br>2. 實體 4G/GSM Modem 自動撥號發送簡訊。<br>3. 行動 App 連入廠區 Wi-Fi 走本地 WebSocket 推播。 | 邊緣全功能離線安全閉環 |

---

## 8. 角色權限對照矩陣 (RBAC Matrix)

| 介面操作 / 系統權限 | 系統管理員 (Super Admin) | 安控工程師 (Security Eng) | 值班監控員 (Operator) | 巡檢訪客 (Viewer) |
| :--- | :---: | :---: | :---: | :---: |
| 瀏覽即時戰情多分割與雙光預覽 | ✅ | ✅ | ✅ | ✅ |
| 30 天歷史錄影檢索與回放查看 | ✅ | ✅ | ✅ | ❌ |
| PTZ 雲台控制與雙向語音喊話 | ✅ | ✅ | ✅ | ❌ |
| 警報確認 (ACK) 與現場消音 (Silence) | ✅ | ✅ | ✅ | ❌ |
| **警報手動復歸 (Reset - 二級密碼)** | ✅ | ✅ | ❌ | ❌ |
| **錄影剪輯匯出 (SHA-256 簽章)** | ✅ | ✅ | ❌ | ❌ |
| 雙光空間標定與測溫 ROI 設定 | ✅ | ✅ | ❌ | ❌ |
| 相機新增/編輯/刪除與驅動切換 | ✅ | ❌ | ❌ | ❌ |
| GSM 緊急通訊錄與電話升級配置 | ✅ | ❌ | ❌ | ❌ |
| 審計日誌查閱與匯出 | ✅ | ❌ | ❌ | ❌ |

---

## 9. 工業級錯誤碼與系統反饋對照表 (Error Code & Notification Map)

| HTTP Status | API Error Code | 後端 Message | 前端 User-Facing 提示文字 | 處置動作 (Handling) |
| :---: | :---: | :--- | :--- | :--- |
| **400** | `ERR_INVALID_IP` | Invalid IPv4 address format | 攝影機 IP 位址格式不正確，請重新確認 | Input 框顯示紅字提示 |
| **401** | `ERR_CAMERA_AUTH_FAILED`| Digest authentication failed | 相機帳號或密碼驗證失敗，請確認後重試 | 提示檢查相機密碼 |
| **403** | `ERR_RESET_FORBIDDEN` | Insufficient permissions for reset | 權限不足：僅系統管理員或安控工程師可執行復歸 | 彈出權限警告對話框 |
| **404** | `ERR_STREAM_NOT_FOUND`| Stream channel does not exist | 攝影機串流通道不存在 (請確認通道號碼) | 檢查相機通道設置 |
| **422** | `ERR_TEMP_STILL_HIGH` | Temperature still above safe threshold | 現場最高溫度仍高於安全閾值 (45°C)，嚴禁復歸！ | 拒絕 Reset，紅字彈窗警告 |
| **422** | `ERR_CALIB_HIGH_ERROR`| Reprojection error exceeds 5% | 標定點位誤差超過 5%，請重新選取非共線特徵點 | 重設標定畫布並提示重選 |
| **500** | `ERR_GSM_MODEM_FAIL` | GSM modem AT timeout or no SIM | 實體 GSM 數據卡模組通訊逾時或 SIM 卡異常 | 產生系統故障 (Trouble) 警報 |
| **500** | `ERR_DISK_SPACE_FULL`| Disk storage reached critical 95% | 錄影磁碟已達 95% 極限水位，請立即擴充儲存池 | 觸發緊急淘汰並推播警告 |
| **503** | `ERR_CAMERA_OFFLINE` | RTSP connection timeout | 攝影機連線逾時，系統看門狗正嘗試自動重連中... | 畫面顯示灰色離線佔位符號 |
