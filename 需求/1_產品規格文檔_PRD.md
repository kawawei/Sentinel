# 產品需求規格文檔 (PRD) - Sentinel 智慧雙光火災與煙霧預警 NVR 系統

> **產品名稱**: Sentinel 智慧雙光火災與煙霧預警 NVR 系統 (Sentinel Dual-Spectrum Fire & Smoke Early-Warning NVR)  
> **文檔版本**: V1.0.2 (深度工業級落地正式版)  
> **發布日期**: 2026-09-10  
> **系統定位**: 專為工廠廠房、倉儲物流、儲能電站打造之「雙光多模態感知、30天全時回放、毫秒級即時串流、秒級火警預警、可插拔多廠牌適配、GSM/離線雙軌告警」邊緣 AI NVR 軟硬一體系統  
> **參考標準**: NFPA 72 (VID 火災探測規範)、FM 3260、UL 268B、ISO 7240-29、ONVIF Profile S/T/M  

---

## 0. 文件修訂紀錄 (Revision History)

| 版本 | 修訂日期 | 修訂者 | 變更說明 / 摘要 | 狀態 |
| :---: | :---: | :---: | :--- | :---: |
| v1.0.0 | 2026-09-10 | Sentinel PM Team | 初稿建立（依據 SRS V1.3.0 轉化）。 | 已廢棄 (過於抽象) |
| v1.0.2 | 2026-09-10 | 全體架構與工程專家組 | **【全面深度重構】**：<br>1. 補充完整資料庫實體 Schema (SQLite 7 大核心表)。<br>2. 補充相機添加、海康 ISAPI/大華適配、雙光 4 點空間標定具體 UI 流程。<br>3. 補充 AI 抽幀調度（動態升頻 2fps->15fps）、YOLO 類別、共享記憶體環形緩衝結構與誤報標記回流主動學習機制。<br>4. 補充無外網環境下的實體 GSM/4G 模組撥號與簡訊硬體規格。<br>5. 補充 Modbus TCP 暫存器映射表與實體 Form C 繼電器硬體接線圖。<br>6. 補充完整的 Docker 容器微服務編排與分層架構。 | **正式核准** |

---

## 1. 專案概述與核心目標 (Overview & Goals)

### 1.1 背景痛點與破局關鍵 (Problem & Solution)
1. **傳統點型煙感反應嚴重滯後**：挑高空間（8~15 米）中，熱氣流分層效應（Thermal Stratification）導致煙霧無法第一時間上升至天花板。Sentinel 利用大視野光學相機，在地面起火瞬間 1~3 秒內完成光學檢測。
2. **傳統視覺 AI 誤報頻傳引發「警報疲勞」**：可見光單模態極易被夕陽、車燈、電焊、紅衣、水蒸氣干擾。Sentinel 結合熱成像絕對高溫與溫升速率（RoR），構建「明火確警」與「陰燃煙霧」雙流防護網，抗誤報率 $\ge 98\%$。
3. **相機廠牌綁死與私有協議壁壘**：市面系統多強制綁死專用硬體。Sentinel 現階段深度發揮海康 ISAPI 測溫效能，底層架構抽象出標準 DAL（Device Abstraction Layer），支援大華、ONVIF 插件化擴展。
4. **影像留存不足與事後追溯斷鏈**：常態錄影完整保留 30 天（24/7 直通存儲，單機 2TB 配額），火警事件錄影永久鎖定 90 天，支援雙光幀級同步回放與 SHA-256 司法防偽簽章。

### 1.2 系統邊界與範疇 (Scope Boundary)
*   **軟體範疇**: 邊緣 NVR 核心服務（Go + Python + go2rtc）、Web 戰情大螢幕（Vue 3 + WebRTC/WHEP）、行動 App 巡檢端（Flutter iOS/Android）。
*   **硬體範疇**: 工控邊緣主機（NVIDIA Jetson / x86 工控機）、海康威視雙光防爆相機（TPV-IASW-M3-D）、實體 Form C 繼電器模組、GSM/4G 簡訊語音硬體 Modem。

### 1.3 核心量化指標 (Key Performance Indicators)
*   **檢測延遲**: 明火 $\le 2\text{s}$，煙霧 $\le 5\text{s}$，異常溫升（30s 升溫 5°C）提前數分鐘預警。
*   **串流延遲**: Web 戰情端 WebRTC 單路延遲 $< 300\text{ms}$，Canvas OSD 數據抖動差 $\le 50\text{ms}$。
*   **回放性能**: 點擊時間軸任意時刻，首影回放載入時間 $\le 1\text{ 秒}$。
*   **高可用與留存**: 30 天 24/7 不間斷錄影，火警鎖定 90 天；外網斷線時局域網內部 100% 正常自治運行。

---

## 2. 產品系統架構與頁面結構 (System Architecture & UI Structure)

### 2.1 頁面結構圖 (Page Structure)

> 註解：依據規範使用 Mermaid Flowchart (`graph LR`) 展開，並套用 level1 ~ level4 專屬配色樣式。

```mermaid
graph LR
    classDef level1 fill:#f97316,stroke:none,color:white;
    classDef level2 fill:#0d9488,stroke:none,color:white;
    classDef level3 fill:#8b5cf6,stroke:none,color:white;
    classDef level4 fill:#ec4899,stroke:none,color:white;

    Root[Sentinel 監控系統中心]:::level1

    Root --> LiveView[1. 即時戰情中心]:::level2
    Root --> Playback[2. 30天回放中心]:::level2
    Root --> AlarmCenter[3. 警報聯動中心]:::level2
    Root --> CameraMgr[4. 相機與驅動管理]:::level2
    Root --> SystemConfig[5. 系統與安全配置]:::level2

    LiveView --> GridView[多分割畫布 1/4/9/16]:::level3
    LiveView --> DualMode[雙光同屏模式 並排/PIP/疊加]:::level3
    LiveView --> CanvasOSD[動態火警與測溫 OSD 畫布]:::level3
    LiveView --> EMap[電子地圖點位與視角扇形]:::level3

    Playback --> TimeScrub[四色智慧時間軸 綠/黃/紅/橙]:::level3
    Playback --> DualSyncPlay[雙光畫面幀級同步回放]:::level3
    Playback --> SmartSearch[畫面區域框選動態快索]:::level3
    Playback --> ClipExport[片段剪輯匯出與 SHA-256 簽章]:::level3

    AlarmCenter --> RealtimeModal[火警緊急彈窗與現場熱像圖]:::level3
    AlarmCenter --> PassFSM[NFPA 72 ACK/消音/復歸面板]:::level3
    AlarmCenter --> GSMConfig[60秒升級與 GSM 電話簡訊]:::level3
    AlarmCenter --> RelayControl[實體繼電器狀態與手動測試]:::level3

    CameraMgr --> HikDriver[海康 ISAPI/雙碼流設定]:::level3
    CameraMgr --> CalibTool[雙光 4 點空間單應性標定]:::level3
    CameraMgr --> ROISetting[點/線/面測溫與排除區繪製]:::level3
    CameraMgr --> VendorAdapter[多廠牌驅動插件與 ONVIF 掃描]:::level3

    SystemConfig --> DiskRetention[30天儲存配額與90%水位線]:::level3
    SystemConfig --> RBAC[使用者角色權限矩陣]:::level3
    SystemConfig --> AuditTrail[不可變司法審計日誌]:::level3
    SystemConfig --> DualPush[雙軌推播與離線長連線]:::level3
```

---

## 3. 模組一：相機管理、多廠牌適配與雙光空間標定

### 3.1 相機添加與雙通道拓撲配置
*   **添加流程**:
    1.  輸入設備名稱、IP 位址（如 `192.168.18.64`）、HTTP 連接埠（80）、RTSP 連接埠（554）、管理員帳號與密碼。
    2.  選擇相機廠牌驅動：預設為 **`Hikvision ISAPI (雙光防爆測溫型)`**，支援切換為 **`Dahua RPC`**、**`Universal ONVIF`**。
    3.  通道自動探測：系統呼叫 `/ISAPI/Streaming/channels`，自動識別並綁定：
        *   **通道 101**: 400 萬可見光主碼流 (`2688x1520 @ 30fps`)
        *   **通道 102**: 可見光預覽子碼流 (`704x480 @ 30fps`)
        *   **通道 201**: 長波紅外熱成像主碼流 (`1280x720 @ 25fps`)
        *   **通道 202**: 熱成像預覽子碼流 (`320x240 @ 25fps`)
*   **全域座標歸一化機制 (0.0 ~ 1.0)**:
    *   海康 ISAPI 傳回之座標系為 $0 \sim 1000$。驅動適配器在收到資料時，自動執行轉換：
        $$X_{\text{norm}} = \frac{X_{\text{hik}}}{1000.0}, \quad Y_{\text{norm}} = \frac{Y_{\text{hik}}}{1000.0}$$
    *   所有業務邏輯、資料庫儲存、前端 Canvas 繪製均嚴格使用歸一化浮點數，徹底與特定廠牌解析度解耦。

### 3.2 雙光 4 點空間單應性矩陣標定 (Spatial Calibration UI)
由於可見光鏡頭與熱成像鏡頭存在物理間距（基線視差 Parallax）與視場角（FOV）差異，必須進行空間配準：
1.  **標定介面操作**:
    *   前端提供「左右對照標定視窗」，左側為即時可見光畫面，右側為即時熱成像畫面。
    *   使用者在畫面中尋找 4 個共面特徵點（如電氣櫃的 4 個邊角，或使用雷射筆照射點），在可見光畫面點擊 $(x_i, y_i)$，在熱成像畫面點擊對應之 $(u_i, v_i)$。
2.  **單應性矩陣計算**:
    *   後端透過 OpenCV `findHomography` 計算出 $3 \times 3$ 變換矩陣 $H$。
    *   **標定精度驗收指標**: 在 10 米至 30 米監控距離內，熱成像最高溫焦點經矩陣變換映射至可見光畫面的座標誤差**必須 $\le 5\%$ 視野寬度**。

### 3.3 點/線/面測溫 ROI 與環境熱工參數設定
*   **幾何形狀支援**:
    *   **點測溫 (Spot)**: 標記關鍵電氣開關接觸點，自動捕捉該點即時溫度。
    *   **線測溫 (Line)**: 沿母線槽或輸送帶走向畫線，即時輸出線上最高溫、最低溫與沿線溫度分佈曲線。
    *   **多邊形測溫 (Polygon)**: 支援繪製 3~16 邊形，包覆變壓器或電池簇；支援設置**排除遮蔽區 (Exclude Mask)**，將正常高溫煙囪或蒸氣排氣管挖空排除。
*   **獨立熱工參數配置**: 每個 ROI 獨立配置發射率 $\varepsilon$（0.01 ~ 1.00，預設 0.95）、測溫距離（米）、反射背景溫度補償（°C）。

---

## 4. 模組二：零轉碼串流與 Web 戰情中心

### 4.1 go2rtc 串流架構與低延遲路由
*   **單連線複用 (RTSP Ingest Fan-out)**:
    *   邊緣主機內嵌純 Go 實作的 `go2rtc`。每台雙光相機僅建立 1 條可見光 RTSP 與 1 條熱成像 RTSP 連線至主機，徹底避免多客戶端並發拉流導致相機晶片當機。
*   **通訊協定分層與延遲控制**:
    *   **WebRTC (WHEP 規範)**: 主力串流協定，透過 HTTP POST 交換 SDP，延遲嚴格限制在 **$< 300\text{ms}$**，支援雙向音訊對講。
    *   **MSE (fMP4 over WebSocket)**: 備援協定，當企業網路嚴格阻擋 UDP/STUN 時自動降級，延遲 $\approx 1\text{s}$。

### 4.2 Web 戰情端多分割與雙光同屏交互
*   **多分割智慧碼流切換 (Smart Grid)**:
    *   在 4/9/16 分割畫面時，前端自動請求通道 102/202 子碼流，單機瀏覽器渲染 16 路畫面 CPU 佔用率 $\le 30\%$。
    *   使用者雙擊或點選放大單路畫面時，系統在 **300ms** 內平滑切換為通道 101/201 高畫質主碼流，實現無縫全螢幕監控。
*   **雙光同屏三種渲染模式**:
    1.  **左右並排 (Side-by-Side)**: 兩側畫面時間軸完全對齊，同步縮放平移。
    2.  **畫中畫 (Picture-in-Picture)**: 可見光作為底圖，熱成像縮小懸浮於角落（可自訂位置與大小）。
    3.  **半透明融合疊加 (Alpha Blending)**: 利用 WebGL Shader 將經過單應性矩陣對齊的熱成像偽彩色畫面以 $0\% \sim 100\%$ 可調透明度疊加至可見光上方。

### 4.3 HTML5 Canvas 動態 OSD 與數據幀同步
*   **繪製內容**:
    *   火焰邊界框（紅色，外框標註置信度如 `Fire 94%`）。
    *   煙霧羽流邊界框（黃色，外框標註 `Smoke 88%`）。
    *   熱成像全屏最高溫動態追蹤十字游標（紅色，顯示即時溫度值如 `142.8°C`）。
    *   各 ROI 測溫框與即時最高溫標籤。
*   **同步時延容差**: 視訊串流幀（RTP Timestamp）與 WebSocket 傳輸的 AI 座標/測溫數據時間差**嚴格控制在 $\le 50\text{ms}$**，杜絕追蹤框脫靶漂移。

---

## 5. 模組三：30 天錄影、水位線治理與雙光歷史回放

### 5.1 儲存容量規劃與直通封裝引擎
*   **直通存儲無重編碼 (Zero-Transcoding)**:
    *   採用 FFmpeg fMP4 容器，參數使用 `-c:v copy -c:a copy`，直接將相機送來的 H.264/H.265 NALU 寫入磁碟，CPU 佔用率趨近於 0%。
    *   檔案切片長度：以 **10 分鐘** 為一個固定切片，確保單一檔案損壞不影響全局。
*   **磁碟空間量化與配置規劃**:
    *   可見光 400 萬主碼流（2688x1520 @ 30fps，平均碼率 4 Mbps $\approx 1.8\text{ GB/hr} \approx 43.2\text{ GB/day}$）。
    *   熱成像主碼流（1280x720 @ 25fps，平均碼率 2 Mbps $\approx 0.9\text{ GB/hr} \approx 21.6\text{ GB/day}$）。
    *   **單台相機雙通道合計**: $64.8\text{ GB/day}$。
    *   **30 天常態全時錄影需求**: $64.8 \times 30 \approx 1.944\text{ TB}$。
    *   **硬體配額標準**: 系統強制要求單台相機配置 **至少 2TB 專用儲存空間**。
*   **90% 水位線與保護配額治理**:
    *   監控磁碟使用率達 **$90\%$ 水位線**時，觸發自動清除模組：依據 FIFO（先進先出）原則，刪除第 31 天前的常態綠色錄影片段。
    *   **火警事件錄影保護配額**: 凡觸發火警確警之片段（起火前 30s + 後 60s）自動打上 `Protected` 標籤並搬移至專用鎖定目錄，**強制保留至少 90 天**，不受常態 FIFO 淘汰影響。

### 5.2 雙光同步歷史回放與智慧時間軸
*   **雙光幀級同步回放**: 可見光與熱成像在回放時嚴格依據 NTP 絕對時間戳對齊，時間同步漂移 $\le 40\text{ms}$。
*   **多倍速與單幀控制**: 支援 0.5x, 1x, 2x, 4x, 8x, 16x 播放，支援鍵盤左右方向鍵前進/後退逐幀步進（Frame-by-frame Step）。
*   **四色智慧時間軸 (Smart Timeline)**:
    *   **綠色 (Continuous)**: 常態正常監控錄影。
    *   **黃色 (Motion)**: 畫面檢出動態位移。
    *   **橙色 (Pre-Alarm)**: 檢出低溫陰燃煙霧或 RoR 溫升異常。
    *   **紅色 (Alarm)**: 檢出真實明火確警。
    *   游標懸停時，200ms 內浮現該時刻之**縮圖卡片預覽 (Thumbnail Preview)**。
*   **極速首影載入**: 點擊時間軸任意時刻，首影回放載入時間 $\le 1\text{ 秒}$。

### 5.3 畫布區域動態快索與防偽匯出
*   **畫布區域動態快索 (Smart Search)**: 使用者在回放畫面上用滑鼠圈選特定區域，系統在 2 秒內過濾出過去 30 天內該區域曾出現動態或超溫事件的時間點列表。
*   **防偽剪輯匯出**: 支援自訂圈選時段一鍵剪輯匯出 fMP4 影片，檔案內建 **SHA-256 數位簽章**，畫面上燒錄「操作者帳號 + 工號 + 匯出時間」安全防偽浮水印。

---

## 6. 模組四：雙進程 AI 火煙辨識與防誤報融合引擎

### 6.1 雙進程架構與 `/dev/shm` 零拷貝記憶體管線
*   **架構解耦**:
    *   **解碼進程 (Go/C++ FFmpeg)**: 僅解碼預覽子碼流（720p/D1），將原始 YUV420p 圖元直接寫入 Linux POSIX 共享記憶體 `/dev/shm/sentinel_frame_ring` 環形緩衝區。
    *   **推論進程 (Python Worker)**: 透過 Python `mmap` 與 NumPy 直接以指標讀取記憶體數據，零網路複製、零 Pickle 序列化開銷。
*   **AI 動態抽幀調度機制 (Adaptive Frame Dropping)**:
    *   **常態低負載模式 (2~5 FPS)**: 畫面靜止且溫度正常時，以 2~5 FPS 低頻抽幀，GPU/NPU 負載 $< 10\%$。
    *   **動態升頻模式 (15 FPS)**: 一旦輕量運動偵測演算法檢出動態像素，或熱成像檢出溫升異常，抽幀率在 **50ms 內瞬間提升至 15 FPS**，確保火焰初期跳動不漏檢。

### 6.2 YOLOv11/v10 模型規格與推論加速
*   **模型類別定義**:
    *   `Class 0: fire` (明火、火苗、跳動火焰)
    *   `Class 1: smoke` (早期稀薄煙、濃黑煙、擴散白煙)
*   **推論引擎與精度**:
    *   在 NVIDIA 平台編譯為 **TensorRT Engine (FP16)**；在 Intel 平台使用 **OpenVINO (INT8)**；在 Mac 平台使用 **CoreML**。
    *   輸入解析度為 $640 \times 640$。單幀推論延遲 $\le 12\text{ms}$。
*   **ByteTrack 空間軌跡追蹤**:
    *   為檢測出的火/煙候選框賦予唯一 Track ID，計算相鄰幀的 IoU 空間關聯度，過濾瞬間 1~2 幀的反光雜訊。

### 6.3 明火與陰燃煙霧雙流多模態判定矩陣 (Multi-Modal Matrix)

| 事件類型 | 可見光視覺特徵 (YOLOv11/v10) | 熱成像 / ISAPI 測溫特徵 | 融合判定結果 | 系統響應等級 |
| :--- | :--- | :--- | :--- | :--- |
| **明火 (Flame)** | 檢出動態火焰輪廓 (置信度 $\ge 0.7$)，具 8~15Hz 邊界顫動 | 對應 ROI 區域 $T_{\text{max}} \ge 100^\circ\text{C}$ 或 $\Delta T$ 劇烈飆升 | **真實火警 (Confirmed Fire)** | **Level 1 (緊急確警)**<br>3 秒內觸發火警繼電器與聲光警報 |
| **陰燃煙霧 (Smoke)** | 檢出擴散羽流特徵，具光流垂直上升與連續面積膨脹 | 對應區域**排除常溫/低溫蒸氣**，且具備熱羽流微溫升 ($\Delta T \ge 2\sim5^\circ\text{C}$) | **陰燃火災預警 (Smoldering Alarm)** | **Level 2 (高度預警)**<br>立即推播巡檢人員並啟動排風聯動 |
| **純熱異常 (Thermal Only)** | 尚未出現可見光火煙（隱蔽起火點/電器過載） | ROI 區域溫升率 $\frac{dT}{dt} \ge 5^\circ\text{C}/30\text{s}$ (RoR) 或超過絕對閾值 ($80^\circ\text{C}$) | **高溫過熱早期預警 (Thermal RoR)** | **Level 2 (早期警報)**<br>提示值班人員提前排查 |
| **光學假目標 (False Positive)** | 誤檢夕陽反光、紅色工服、車燈直射 | 熱成像對應區域為環境常溫 ($T < 45^\circ\text{C}$)，且無溫升特徵 | **自動濾除 (Suppressed)** | **Level 0 (無警報)**<br>自動轉入負樣本庫分析 |

> **陰燃防漏報關鍵判定**:
> 嚴格禁止對煙霧通道施加高溫閾值（如 $100^\circ\text{C}$）限制。煙霧通道以可見光光流向上擴散特徵為主，熱成像僅用於確認該羽流非低溫冷卻水蒸氣。

### 6.4 誤報標記與主動學習回流機制 (Active Learning Pipeline)
*   安控人員在 Web 或 App 上點擊「標記為誤報」時，系統自動將觸發前後 5 秒的可見光與熱成像原始圖幀打包為 `.tar.gz`，標記為 `Hard_Negative` 並儲存於邊緣負樣本暫存區。
*   後續可一鍵導出負樣本集，回灌至 Python 訓練腳本中進行微調，持續提升現場抗干擾能力。

---

## 7. 模組五：行動 App 巡檢端、雙軌推播與離線 GSM

### 7.1 Flutter 跨平台原生架構與首影秒開
*   採用 Flutter 框架開發，iOS 調用 `VideoToolbox`，Android 調用 `MediaCodec` 底層硬體解碼。
*   **首影秒開技術**: App 點擊攝影機時，在背景並行建立 WHEP 連線，首幀畫面在 **$< 1\text{ 秒}$** 內完成渲染。

### 7.2 雙軌強推播架構 (Dual-Track Push Mechanism)
*   **公網模式 (Cloud Relay)**:
    *   **iOS**: 整合 Apple APNs **Critical Alerts（關鍵警報權限）**，即使手機切換為靜音或勿擾模式，火警推播依然以最大音量警報音響起。
    *   **Android**: 整合 Google FCM 高優先級頻道與前景懸浮通知。
    *   **Rich Notification**: 推播通知內嵌 5 秒火警 MP4 短片與高解析快照，使用者長按橫幅即可就地循環播放現場動態。
*   **內網在地自治模式 (Local Fallback)**:
    *   當廠區聯外網路中斷時，App 連入廠區 Wi-Fi 後自動與邊緣主機建立本地 WebSocket 長連線。
    *   後端偵測到火警時直接發送二進位信號，由 App 觸發系統本機推播（Local Notification），保證 100% 離線時依舊能秒級預警。

### 7.3 無網際網路時的硬體 GSM/4G 模組撥號與簡訊
*   **痛點**: 當廠區遭遇大火燒毀光纖或全廠斷網時，任何基於 TCP/IP 網際網路的推播皆會癱瘓。
*   **硬體規格**: 邊緣主機標配 USB/RS-232 介面之工業級 **4G/GSM 數據卡模組 (SMS/Voice Modem)**，內插專用物聯網 SIM 卡。
*   **動作邏輯**:
    *   當 Level 1 明火確警觸發且無人確認時，主機透過 AT 指令直接驅動 GSM 模組：
        1.  自動向預設的 3 位安全主管手機輪流撥打語音電話，播放語音報警合成音：「注意，一號車間發生火警確警，請立即處置！」。
        2.  同步發送緊急文字簡訊，附帶發生時間、相機位置與現場最高溫度。

### 7.4 雙向語音喊話對講 (Two-way Audio)
*   整合標準 G.711u / AAC 音訊管線，支援回音消除（AEC）與環境降噪。
*   手機按住說話（Push-to-Talk），相機端內建喇叭即時擴音廣播疏散，端到端語音延遲 $< 500\text{ms}$。

---

## 8. 模組六：消防合規、工控硬體連動與安全審計

### 8.1 NFPA 72 PAS 警報狀態機與 60 秒未確認升級
1.  **狀態變遷生命週期**:
    $$\text{NORMAL (正常)} \xrightarrow{\text{火煙觸發}} \text{PRE_ALARM (預警)} \xrightarrow{\text{3秒滑動窗口命中}} \text{CONFIRMED_ALARM (確警)} \xrightarrow{\text{繼電器動作}} \text{LATCHED (鎖定)}$$
2.  **三階操作處置規範**:
    *   **確認 (ACK)**: 值班員點擊 ACK，中控室蜂鳴器靜音，系統啟動 180 秒現場調查計時器。
    *   **消音 (Silence)**: 現場警笛暫停，但系統維持火警鎖定狀態。
    *   **手動復歸 (Reset)**: **嚴禁自動復歸**。必須在火源徹底撲滅、現場溫度回落至常溫，且由二級權限主管輸入授權密碼後方可手動復歸。
3.  **60 秒超時未處置自動升級**:
    *   若火警確警觸發後 60 秒內無值班人員在 Web 或 App 點擊 ACK，系統判定中控室無人值守，自動觸發 GSM 撥號與簡訊發送至廠長手機。

### 8.2 工業 Modbus TCP 暫存器映射表 (Server Port 502)

| 暫存器位址 (Holding Register) | 數據類型 | 單位 / 格式 | 說明 |
| :--- | :--- | :--- | :--- |
| **40001** | `uint16` | Bitmask | 系統總體狀態：Bit 0 (心跳), Bit 1 (火警總警報), Bit 2 (故障 Trouble), Bit 3 (消音狀態) |
| **40002** | `int16` | $0.1^\circ\text{C}$ | 通道 1 當前最高溫度 (如 `854` 代表 $85.4^\circ\text{C}$) |
| **40003** | `int16` | $0.1^\circ\text{C}$ | 通道 1 當前平均溫度 |
| **40004** | `uint16` | 0~10000 | 通道 1 最高溫 X 座標 (歸一化 $\times 10000$) |
| **40005** | `uint16` | 0~10000 | 通道 1 最高溫 Y 座標 (歸一化 $\times 10000$) |
| **40006** | `uint16` | 0~100 % | AI 火焰置信度 |
| **40007** | `uint16` | 0~100 % | AI 煙霧置信度 |

### 8.3 實體 Form C 繼電器硬體接線與規範
*   **火警繼電器 (Alarm Relay - DO 1)**:
    *   接點類型：常開 (NO)。
    *   特性：**具備硬體/軟體鎖存 (Latched)**，一旦確警閉合，即便火焰瞬間熄滅依然保持導通，直到執行 Reset。
*   **故障繼電器 (Trouble Relay - DO 2)**:
    *   接點類型：常閉 (NC)。
    *   特性：**具備斷電 Fail-Safe**。當 NVR 主機斷電、相機斷線或鏡頭被惡意遮擋時，繼電器釋放閉合，通報消防受信總機「系統故障」。

---

## 9. 模組七：核心資料庫實體結構設計 (SQLite Database Schema)

系統採用嵌入式 SQLite 3，啟用 `PRAGMA journal_mode = WAL;` 與 `PRAGMA synchronous = NORMAL;`，確保高併發寫入不阻塞。

### 1. 攝影機設備表 (`cameras`)
```sql
CREATE TABLE cameras (
    id TEXT PRIMARY KEY,                       -- 相機 UUID
    name TEXT NOT NULL,                        -- 設備名稱 (如: 一號儲能倉庫雙光相機)
    vendor TEXT NOT NULL DEFAULT 'hikvision',  -- 廠牌驅動 (hikvision, dahua, onvif)
    ip_address TEXT NOT NULL,                  -- IP 位址 (如: 192.168.18.64)
    http_port INTEGER NOT NULL DEFAULT 80,     -- HTTP 連接埠
    rtsp_port INTEGER NOT NULL DEFAULT 554,    -- RTSP 連接埠
    username TEXT NOT NULL,                    -- 認證帳號 (如: admin)
    password_enc TEXT NOT NULL,                -- 加密存儲之密碼
    visible_channel_id TEXT NOT NULL,          -- 可見光通道 (如: 101)
    thermal_channel_id TEXT NOT NULL,          -- 熱成像通道 (如: 201)
    homography_matrix TEXT,                    -- 雙光標定單應性矩陣 JSON (3x3 float)
    is_active INTEGER NOT NULL DEFAULT 1,      -- 是否啟用 (1: 啟用, 0: 停用)
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### 2. 測溫 ROI 規則表 (`thermal_rules`)
```sql
CREATE TABLE thermal_rules (
    id TEXT PRIMARY KEY,                       -- 規則 UUID
    camera_id TEXT NOT NULL,                   -- 所屬相機 ID
    rule_name TEXT NOT NULL,                   -- 規則名稱 (如: 變壓器套管 A 相)
    roi_type TEXT NOT NULL,                    -- 形態 (SPOT, LINE, POLYGON)
    normalized_points TEXT NOT NULL,           -- 歸一化座標點集合 JSON [{"x":0.1,"y":0.2},...]
    warning_temp REAL NOT NULL DEFAULT 70.0,   -- 預警閾值 (°C)
    alarm_temp REAL NOT NULL DEFAULT 90.0,     -- 確警極限溫度 (°C)
    ror_threshold REAL NOT NULL DEFAULT 5.0,   -- 溫升速率閾值 (°C / 30s)
    emissivity REAL NOT NULL DEFAULT 0.95,     -- 表面發射率
    distance REAL NOT NULL DEFAULT 10.0,       -- 目標距離 (米)
    FOREIGN KEY(camera_id) REFERENCES cameras(id) ON DELETE CASCADE
);
```

### 3. 30 天錄影切片索引表 (`recordings`)
```sql
CREATE TABLE recordings (
    id TEXT PRIMARY KEY,                       -- 切片 UUID
    camera_id TEXT NOT NULL,                   -- 相機 ID
    channel_type TEXT NOT NULL,                -- 碼流類型 (VISIBLE, THERMAL)
    file_path TEXT NOT NULL,                   -- 磁碟相對路徑
    start_time DATETIME NOT NULL,              -- 切片開始時間 (UTC)
    end_time DATETIME NOT NULL,                -- 切片結束時間 (UTC)
    duration_seconds REAL NOT NULL,            -- 時長 (秒，通常 600)
    file_size_bytes INTEGER NOT NULL,          -- 檔案大小 (Bytes)
    has_alarm INTEGER NOT NULL DEFAULT 0,      -- 是否包含火警事件 (1: 鎖定保護, 0: 常態)
    sha256_hash TEXT,                          -- 檔案 SHA-256 數位簽章
    FOREIGN KEY(camera_id) REFERENCES cameras(id) ON DELETE CASCADE
);
CREATE INDEX idx_recordings_camera_time ON recordings(camera_id, start_time, end_time);
```

### 4. 警報事件記錄表 (`alarm_events`)
```sql
CREATE TABLE alarm_events (
    id TEXT PRIMARY KEY,                       -- 事件 UUID
    camera_id TEXT NOT NULL,                   -- 相機 ID
    rule_id TEXT,                              -- 關聯測溫規則 ID (若有)
    alarm_type TEXT NOT NULL,                  -- 事件類型 (FLAME, SMOKE, OVER_TEMP, ROR)
    severity TEXT NOT NULL,                    -- 等級 (LEVEL1_ALARM, LEVEL2_PREALARM)
    max_temperature REAL,                      -- 觸發時最高溫度 (°C)
    confidence REAL,                           -- AI 置信度 (0.0 ~ 1.0)
    bounding_box TEXT,                         -- 歸一化目標座標 JSON {"x":0.2,"y":0.3,"w":0.1,"h":0.15}
    snapshot_path TEXT,                        -- 警報快照 JPEG 路徑
    video_clip_path TEXT,                      -- 前 30s + 後 60s 鎖定錄影 MP4 路徑
    status TEXT NOT NULL DEFAULT 'TRIGGERED',  -- 處置狀態 (TRIGGERED, ACKNOWLEDGED, SILENCED, RESET)
    ack_user_id TEXT,                          -- 確認操作者 ID
    ack_time DATETIME,                         -- 確認時間
    reset_time DATETIME,                       -- 復歸時間
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE INDEX idx_alarm_events_time ON alarm_events(created_at);
```

### 5. 不可變司法審計日誌表 (`audit_logs`)
```sql
CREATE TABLE audit_logs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id TEXT NOT NULL,                     -- 操作者帳號
    user_name TEXT NOT NULL,                   -- 操作者姓名
    ip_address TEXT NOT NULL,                  -- 客戶端 IP
    action TEXT NOT NULL,                      -- 操作類型 (LOGIN, ACK, SILENCE, RESET, EXPORT_VIDEO)
    details TEXT,                              -- 詳細參數變更 (JSON 格式)
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

---

## 10. 非功能性需求與邊緣資源治理 (NFR)

*   **系統資源水位約束**:
    *   邊緣主機（如 Intel i5-12400 或 Jetson Orin Nano）在接入 1 路雙光相機常態錄影與 10 FPS AI 推論時：
        *   整體 CPU 佔用率 $\le 20\%$。
        *   系統記憶體佔用 $\le 800\text{MB}$。
        *   GPU/NPU 顯存佔用 $\le 1.2\text{GB}$。
*   **完全在地自治 (Local Autonomy)**:
    *   在無外部 Internet 網路環境下，局域網內 Web 戰情預覽、30 天錄影存儲、AI 判定、實體繼電器輸出與行動端 Wi-Fi 推播保持 $100\%$ 正常運作。
*   **故障自癒能力 (Watchdog Recovery)**:
    *   RTSP 串流斷訊，5 秒內自動執行指數退避重連。
    *   主進程異常 Crash，系統守護進程（Systemd / Docker Restart Policy）在 **10 秒內自動拉起** 恢復錄影與監控。

---

## 11. Docker 微服務編排與部署規格 (Deployment Standards)

依據專案規範，容器命名格式統一為 `sentinel-[service]`，配置分離於 `docker/local/` 與 `env/local/`：

```yaml
version: '3.8'

services:
  # 1. 串流分發中樞
  sentinel-gateway:
    image: alexxit/go2rtc:latest
    container_name: sentinel-gateway
    restart: always
    network_mode: host
    volumes:
      - ./config/go2rtc.yaml:/config/go2rtc.yaml

  # 2. 雙進程 AI 火煙推論 Worker
  sentinel-detector:
    build:
      context: ../../ai
      dockerfile: Dockerfile
    container_name: sentinel-detector
    restart: always
    ipc: host # 共享宿主機 /dev/shm 實現零拷貝
    runtime: nvidia # 若為 NVIDIA 平台啟用 GPU
    environment:
      - SHM_PATH=/dev/shm/sentinel_frame_ring
      - CONF_THRESH=0.7

  # 3. 業務核心與 NVR 儲存服務
  sentinel-core:
    build:
      context: ../../backend
      dockerfile: Dockerfile
    container_name: sentinel-core
    restart: always
    network_mode: host
    volumes:
      - /mnt/recordings:/recordings # 掛載 2TB 錄影硬碟
      - ./data:/app/data           # SQLite 資料庫路徑
    env_file:
      - ../../env/local/.env

  # 4. Web 戰情端 Nginx
  sentinel-web:
    build:
      context: ../../frontend
      dockerfile: Dockerfile
    container_name: sentinel-web
    restart: always
    ports:
      - "80:80"
      - "443:443"
```

---

## 12. 專案實施計畫與發布里程碑 (Milestones)

| 里程碑 | 週期 | 核心交付成果 | 驗收交付標準 |
| :---: | :---: | :--- | :--- |
| **M1: 雙光接入與串流中樞** | 第 1~2 週 | • 接入海康 TPV-IASW-M3-D 雙通道 RTSP。<br>• 實現 WebRTC (WHEP) <300ms 預覽。<br>• 完成 fMP4 直通錄影與 2TB 配額規劃。 | 雙光 Web 同步播放延遲 $<300\text{ms}$，切片錄影正常產生。 |
| **M2: AI 火煙推論與雙流防誤報** | 第 3~4 週 | • 微調訓練輕量 YOLOv11/v10 模型 (TensorRT)。<br>• 實作 `/dev/shm` 零拷貝與動態抽幀。<br>• 實作明火確警與陰燃低溫煙霧雙流矩陣。 | 火焰檢測 $\le 2\text{s}$，煙霧 $\le 5\text{s}$，誤報抑制率 $\ge 98\%$。 |
| **M3: 30 天回放與雙光標定** | 第 5 週 | • 實作 SQLite WAL 索引與 90% 水位線 FIFO 淘汰。<br>• 實作雙光 4 點單應性標定 UI 工具。<br>• Web 四色時間軸回放、縮圖預覽與 SHA-256 簽章匯出。 | 雙光回放時間對齊漂移 $\le 40\text{ms}$，首影回放 $\le 1\text{s}$。 |
| **M4: 行動端、雙軌推播與 GSM** | 第 6~7 週 | • Flutter 行動 App 開發（首影秒開、雙向喊話）。<br>• APNs Critical Alerts + 內網離線 WebSocket 雙軌推播。<br>• 接入 GSM/4G 模組撥號簡訊與 NFPA 72 狀態機。 | 手機推播帶 5 秒短片，斷網時 GSM 語音電話成功撥通。 |
| **M5: 消防聯調與整機交付** | 第 8 週 | • 實體 Form C 繼電器（Fail-Safe/Latched）聯調。<br>• 72 小時連續壓力測試、斷電自癒與全流程驗收。 | 完整軟硬體上線交付、測試報告與操作手冊。 |
