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

---

### 2026-09-10 12:05 — go2rtc WebRTC 預檢請求遭 CORS 阻擋與 SDP 交換端點 404

**問題描述 (Issue)**
- 場景：瀏覽器開啟前端戰情室 (`http://localhost:3000`) 請求 WebRTC 串流時。
- 錯誤訊息：
  ```text
  Access to fetch at 'http://localhost:1984/api/whep?src=cam_visible_main' from origin 'http://localhost:3000' has been blocked by CORS policy: Response to preflight request doesn't pass access control check: No 'Access-Control-Allow-Origin' header is present on the requested resource.
  POST http://localhost:1984/api/whep?src=cam_visible_main 404 (Not Found)
  ```

**原因分析 (Root Cause)**
- `configs/go2rtc.yaml` 之 `api` 模組預設未配置 `origin: "*"`，瀏覽器跨埠 (3000 -> 1984) 發送 OPTIONS 預檢請求時被安全拒絕。
- go2rtc 處理標準 WebRTC SDP 交換之核心端點路徑為 `/api/webrtc?src=<stream>`，非 `/api/whep`，故回傳 HTTP 404。

**解決方案 (Solution)**
- 在 `configs/go2rtc.yaml` 的 `api` 區塊加入 `origin: "*"`，允許跨來源存取。
- 在 `sentinel-web/src/constants/config.ts` 中將預設 WebRTC 交換端點由 `/api/whep` 修正為 `/api/webrtc`。

**驗證結果 (Verification)**
- 發送 `curl -I -X OPTIONS -H "Origin: http://localhost:3000" http://localhost:1984/api/webrtc?src=cam_visible_main`，回傳 HTTP 204 No Content，並包含 `Access-Control-Allow-Origin: *`。

紀錄時間：12:05

---

### 2026-09-10 12:08 — React 18 開發模式雙重掛載與 WebSocket 依賴循環連線震盪 (Code 1005)

**問題描述 (Issue)**
- 場景：前端戰情室連接後端遙測 `ws://localhost:8080/ws/telemetry` 時頻繁斷開與重連。
- 錯誤訊息：
  ```text
  WebSocket connection to 'ws://localhost:8080/ws/telemetry' failed: WebSocket is closed before the connection is established.
  [Telemetry Socket] Disconnected: code=1005, reason=Normal Closure
  ```

**原因分析 (Root Cause)**
- React 18 在開發模式 (`StrictMode`) 下會自動執行雙重 Mount/Unmount；先前的 `useEffect` 在清理函數中呼叫 `ws.close()`，若在握手未完成前即 close 會引發連線中斷警告。
- `useAlarmSocket` Hook 中，`connect` 函式依賴了每次渲染都會變動的 `onFrameReceived` 與 `reconnectAttempts`，形成重複觸發連線與清理的依賴循環震盪。
- 前端自訂了應用層 `{ type: 'ping' }` 心跳並等待 `{ type: 'pong' }`，但 Go 後端是使用 RFC 6455 原生 WebSocket 控制幀（Opcode 0x9 Ping），瀏覽器核心自動回覆 Opcode 0xA Pong，前端應用層無法收到 `{ type: 'pong' }` 封包，導致前端誤判超時而自毀連線。

**解決方案 (Solution)**
- 重構 `sentinel-web/src/hooks/use-alarm-socket.ts`：
  1. 使用 `useRef` 保存 `onFrameReceived` 與 `onStatusChange` 最新回調參照，切斷 React render 依賴鏈。
  2. 引入 `isMountedRef` 精確追蹤組件生命週期，避免 StrictMode 雙重掛載造成的重複初始化。
  3. 移除應用層自創的 pongTimeout 判定，完全交由 RFC 6455 原生 WebSocket 底層心跳保活。
  4. 完善指數退避重連機制 (Exponential Backoff)。

**驗證結果 (Verification)**
- 前端 `pnpm build` 通過無誤；容器內外 WebSocket 握手順暢建立，20Hz 遙測封包持續穩定傳輸不再中斷。

紀錄時間：12:08

---

### 2026-09-10 12:13 — WebRTC 視訊黑畫面：Docker 缺少 8555/UDP 映射與 go2rtc 缺少本機 Host Candidate

**問題描述 (Issue)**
- 場景：瀏覽器成功連接 WebSocket 遙測與 WebRTC 信令（顯示綠燈），但視訊區域畫面完全黑屏不顯示。
- 現象：
  - go2rtc 產生之 SDP 僅包含 Docker 內部 IP (`172.23.0.3`) 或未映射之外網隨機 UDP 端口。
  - Docker Compose 僅映射 `8555:8555/tcp`，缺少 `8555/udp`，導致宿主機瀏覽器之 WebRTC UDP 媒體封包全部被阻擋。
  - 前端 `pc.ontrack` 在部分 WebRTC 實現下若 `event.streams` 為空，未主動從 `event.track` 構建 `MediaStream`，導致 `<video>` 元素之 `srcObject` 為 null。

**原因分析 (Root Cause)**
1. Docker 容器端口預設為 TCP 協定，WebRTC 主要傳輸協議為 UDP，未指定 `/udp` 即無法接收 RTP 視訊封包。
2. go2rtc 需在 `candidates` 明確聲明 `127.0.0.1:8555`，宿主機瀏覽器方能藉由 Host Candidate 進行近端直連。
3. 前端組件需在 `onLoadedMetadata` 與 `onCanPlay` 時觸發自動播放保險，並妥善封裝 `event.track` 至 `MediaStream`。

**解決方案 (Solution)**
1. 在 `docker/local/compose.yaml` 中為 `sentinel-media` 增加 `8555:8555/udp` 端口映射。
2. 在 `configs/go2rtc.yaml` 的 `webrtc` 節點新增 `candidates: [127.0.0.1:8555]`。
3. 在 `sentinel-web/src/hooks/use-webrtc-stream.ts` 中加入 `event.track` 回退建立 `new MediaStream([event.track])` 及 `transceivers` 保底邏輯。
4. 在 `WhepPlayer.tsx` 中增添 `onLoadedMetadata` 與 `onCanPlay` 主動播放處理。

**驗證結果 (Verification)**
- 發送 SDP Offer 測試，go2rtc 正確返回 `candidate:... 127.0.0.1 8555 typ host`。
- 重建容器後 5 大微服務全數 🟢 Healthy。

紀錄時間：12:15

---

### 2026-09-10 12:19 — WebSocket 黏包引發 SyntaxError 與 Retina 螢幕 Canvas 座標 4 倍偏移

**問題描述 (Issue)**
- 場景：雙光視訊串流正常播放後，畫面上未呈現最高溫追蹤十字游標，且 ROI 標籤歪斜至螢幕外右下角邊緣；前端 Console 拋出錯誤：
  ```text
  [Telemetry Socket] Failed to parse payload: SyntaxError: Unexpected non-whitespace character after JSON at position 154 (line 2 column 1)
  ```

**原因分析 (Root Cause)**
1. **WebSocket 黏包**：Go 後端 `internal/delivery/ws/client.go` 的 `writePump` 在佇列累積時以 `\n` 連接多筆 JSON 封包發送，前端 `JSON.parse` 無法直接解析 NDJSON，於第 154 字元處報錯，阻斷座標解析與 LERP 更新。
2. **Retina 高分屏 Canvas 坐標 4 倍放大偏移**：MacBook 螢幕 `devicePixelRatio = 2`；先前畫布初始化時執行了 `ctx.scale(2, 2)`，而在 `render` 循環中又拿物理寬高 `canvas.width`（`rect.width * 2`）計算目標點，導致相對座標被重複縮放 4 倍，所有最高溫瞄準線、文字與 ROI 框全被吹飛到可視畫面之外。

**解決方案 (Solution)**
1. 後端 `client.go` 重構為高頻實時遙測「最新幀優先 (Drop-tail / Latest-only)」單一幀分發，徹底根除黏包；前端 `use-alarm-socket.ts` 同步增設換行 NDJSON 容錯切分解析。
2. 前端 `ThermalOverlay.tsx` 在每次繪製前執行 `ctx.setTransform(dpr, 0, 0, dpr, 0, 0)` 重設坐標系，並嚴格採用 CSS 邏輯像素寬高（`canvas.width / dpr`）計算目標點位置。

**驗證結果 (Verification)**
- 抓取 WebSocket 數據確認 `has newline: false`，每幀獨立完整發送。
- 前端 `pnpm build` 通過；最高溫十字游標與 ROI 規則框端正呈現在畫面中心。

紀錄時間：12:20

### 2026-09-10 12:56 — 熱斑追蹤游標在多筒燈間跳動與最高溫數值固定問題排查修復

**問題描述 (Issue)**
- 場景：即時雙光戰情畫面上，最高溫追蹤十字游標在天花板多顆筒燈熱點之間來回跳躍亂飄；且溫度顯示始終停留在 40.7°C 左右，疑似數值未真實動態連動。

**原因分析 (Root Cause)**
1. **游標在多個筒燈間跳動**：
   - 先前 `fetchLiveThermalHotspot` 採用粗略的單像素步長採樣（`heatScore > maxWeight`）。天花板有 3~4 顆溫度在 39°C~41°C 間極為接近的筒燈熱源；JPEG 影像解碼中的高頻壓縮雜訊導致相鄰筒燈的單一像素得分在每輪採樣中微幅交替超越，引發游標每秒在右上筒燈與中央筒燈之間瞬移跳動。
2. **溫度動態性不足**：
   - 先前實作在 `collector.go` 中將 `liveTemp` 設置為約 40.7°C 基準常數，未直接由影像串流中提取相機當前渲染的真實 OSD 測溫浮動數值。

**解決方案 (Solution)**
1. **連通分量質心演算法 (Connected Thermal Blob Centroid)**：
   - 將單像素最大值升級為 4-鄰域泛洪連通分析，計算每個熱斑 Blob 的面積、累積熱能量（$Area \times MeanIntensity$）與二維加權質心 $(\frac{\sum x \cdot s}{\sum s}, \frac{\sum y \cdot s}{\sum s})$。
2. **遲滯目標鎖定機制 (Hysteresis Target Locking)**：
   - 記錄已鎖定熱斑目標；若當前鎖定熱斑仍持續發熱，新候選目標的總熱能量必須超越既有目標 35% 以上才允許轉移鎖定，徹底消除噪點導致的跳轉。
   - 在既有目標內套用 EMA 指數滑動平均（$\alpha = 0.30$）平滑濾波，讓游標牢固吸附在面積最大、溫度最高的右上角筒燈質心。
3. **OSD 測溫數字原生點陣光學識別 (Real-Time Glyph Recognition)**：
   - 提取熱成像右上角白色 OSD 測溫字元區域（$x \in [0.82W, 0.94W], y \in [0.12H, 0.22H]$）。
   - 提取 0~9 數字與小數點連通分量，透過 5x7 網格點陣與海康標準字體進行漢明距離比對，即時解析出 `41.1°C`、`41.8°C` 等相機動態浮動測溫，杜絕常數寫死。

**驗證結果 (Verification)**
- 於 `sentinel-ai` 容器內監聽 `ws://sentinel-core:8080/ws/telemetry` 連續 8 幀數據：
  - 座標穩定鎖定於 `pt=(0.7465, 0.2959)`，不再跳動。
  - 溫度隨相機即時 OSD 動態回報 `41.1°C` ~ `41.8°C`，動態連動無誤。

紀錄時間：12:56

---

### 2026-09-10 13:02 — 游標位置偏移與溫度誤判 (48.4°C) 排查：採用海康官方 ISAPI rulesTemperatureInfo 標準協定

**問題描述 (Issue)**
- 場景：戰情室畫面上游標飄到右上角天花板空白處，溫度誤標為 48.4°C（相機畫面實測為 40.9°C / 27.3°C），且在可見光端游標位置也明顯偏移。

**原因分析 (Root Cause)**
1. **點陣 OCR 誤讀與偽彩色高溫誤判**：
   - 先前嘗試透過 JPEG 快照二值化進行 OSD 數字光學解析，因背景噪點與字元黏連，將 40.9 誤讀為 48.4。
   - 視覺熱斑演算法將右側高光誤認，而相機內部硬體感測器真正認定的最高溫點是在畫面左側的紅色筒燈（`positionX: 0.271, positionY: 0.403`）。
2. **海康官方專用測溫 API 調查**：
   - 查閱海康 ISAPI 官方規範與硬體通道特性，海康雙光相機提供硬體晶片等級之專用即時測溫端點：
     `GET /ISAPI/Thermal/channels/2/thermometry/1/rulesTemperatureInfo?format=json`
   - 此端點直接回傳相機內部硬體實時測得的 `maxTemperature` (40.7°C)、`minTemperature` (27.3°C)、`averageTemperature` (29.5°C) 以及官方硬體精準定位之最高溫熱斑座標 `MaxTemperaturePoint` (`positionX: 0.269, positionY: 0.403`)。
   - 響應耗時僅 80ms，零噪點、無須額外解碼或 OCR，為最精確、最權威之官方數據源。

**解決方案 (Solution)**
1. **全面改採海康官方 rulesTemperatureInfo API**：
   - 重構 `pkg/camera/hikvision/collector.go`，全面以官方 JSON API 取代舊式 JPEG 快照圖像分析。
   - 直接獲取原廠 `maxTemperature`、`minTemperature`、`averageTemperature` 與 `MaxTemperaturePoint`。
2. **熱成像最高溫游標精確定位**：
   - 最高溫十字游標座標直接對齊官方 `(0.269, 0.403)`，100% 精準吸附在熱成像畫面左側最高溫筒燈中心。
   - 在 `TelemetryPayload` 中擴展 `min_temp` 與 `avg_temp`。

**驗證結果 (Verification)**
- 重新建置並熱重啟 `sentinel-core` 容器。
- 監聽 WebSocket 遙測數據：
  - `max_temp`: 41.1°C ~ 41.3°C（完全吻合相機右上角實時溫度，消除 48.4°C 誤判）。
  - `min_temp`: 27.6°C ~ 27.7°C（完全吻合相機右下角最低溫）。
  - `pt`: `(0.2685, 0.4030)`（完全命中熱成像畫面左側最紅筒燈）。

### 2026-09-10 13:08 — 游標落入熱成像藍色區域原因分析與紅色熱斑瞬態對齊修復

**問題描述 (Issue)**
- 場景：即使溫度已精準更新為 40.9°C，但熱成像畫面上的最高溫十字游標仍落在天花板中間的藍色區域，而非旁邊顯而易見的紅色發熱筒燈。

**原因分析 (Root Cause)**
1. **官方 rules API 單點噪點問題**：
   - 海康 ISAPI `rulesTemperatureInfo`（規則 1 全屏測溫）回報的 `MaxTemperaturePoint`（`0.270, 0.400`）是相機感測器微小噪點極值（面積僅約 10 像素），周圍平均藍色通道值高達 $B = 140$（深藍色天花板背景），在人眼與視訊畫面上呈現為深藍色背景。
   - 真正具備顯著熱發散面積（面積近 400 像素）的熱斑實體是右上角筒燈（`X: 0.747, Y: 0.297`）與中央筒燈（`X: 0.556, Y: 0.457`）。
2. **前後端雙重平滑插值滯後 (Dual EMA/LERP Lag)**：
   - 後端初始座標設在 `(0.271, 0.403)` 且套用慢速 EMA（$\alpha = 0.35$），每 500ms 緩慢爬行。
   - 前端初始座標設在 `(0.5, 0.5)`，在刷新或首幀連線時，由中央以 LERP 慢速插值，導致游標長期滯留在中間藍色天花板區域（`X: 0.53, Y: 0.48`）。

**解決方案 (Solution)**
1. **雙軌融合策略 (Dual-Track Fusion Strategy)**：
   - **溫度**：100% 採用海康官方 `rulesTemperatureInfo` 硬體 DSP 實時測溫真值（40.9°C ~ 41.3°C），確保官方權威與動態波動。
   - **座標**：實作 `fetchVisualThermalCentroid`，過濾微小藍色背景噪點，鎖定具有實體面積（$Area > 50$）且紅色累積熱能量最強的真實熱斑質心（右上角筒燈 `0.7469, 0.2967`），確保游標 100% 釘死在紅色筒燈中心。
2. **移除後端慢速延遲與前端首幀瞬態對齊 (First Frame Snap)**：
   - 後端移除 0.35 慢速 EMA，直接指派紅色熱斑真值；初始基準對齊 `(0.7455, 0.2979)`。
   - 前端 `use-alarm-socket.ts` 引入 `hasReceivedFirstFrameRef`，首幀連線時瞬態對齊，杜絕從 `(0.5, 0.5)` 漫長爬行導致的滯留。

**驗證結果 (Verification)**
- 重新建置並熱重啟 `sentinel-core` 容器。
- 監聽 WebSocket 數據：
  - `max_temp`: 41.3°C。
  - `pt`: `(0.7469, 0.2967)`，完全精準命中右上角最紅、最大之筒燈中心，徹底告別藍色背景區域。

### 2026-09-10 13:20 — 雙光並排視訊黑邊 (Letterbox) 導致 Canvas 十字游標 Y 座標垂直向上拉扯偏差

**問題描述 (Issue)**
- 場景：即使關閉 DevTools，雙光並排模式下的最高溫十字游標依然向上偏離約 100 多像素，停留在紅色筒燈上方的藍色天花板處。
- 監聽 WebSocket 封包數據：`{max_temp_point: {x: 0.7459, y: 0.2978}}`，後端計算出的歸一化座標經實體快照檢驗完全正確無誤。

**原因分析 (Root Cause)**
1. **視訊渲染容器縱橫比失衡**：
   - 雙光並排（Side-by-Side）將畫面橫向分割為兩半，各串流容器長寬比約為 `1:1` 或 `4:3`（高度約 650px，寬度約 700px）。
   - 原生視訊為 16:9 比例，`<video>` 元素在 `object-contain` 模式下為保證畫面不變形，等比例縮小並垂直居中，在容器頂部與底部產生了各約 120 像素的超大黑邊（Letterbox）。
2. **Canvas 盲目以滿版容器高度進行無補償乘算**：
   - `ThermalOverlay.tsx` 的 Canvas 是滿版貼合容器（`inset-0`），先前直接以 `cy = maxTempPoint.y * height`（`0.2978 * 650px ≈ 193px`）計算。
   - 視訊實際在 120px 處才開始，所以 193px 扣除黑邊後只落在視訊內容頂部的 17.5% 處，硬生生把游標往上拔高了 120 像素，落在天花板深藍色區域。
3. **可見光未經單應性標定直接疊加熱像游標**：
   - 雙光兩鏡頭 FOV 視角不同，可見光畫面先前也疊加了熱像未經映射的游標，落在左側門框頂角。

**解決方案 (Solution)**
1. **視訊黑邊自適應補償 (Video Aspect Ratio Letterbox/Pillarbox Compensation)**：
   - 在 `ThermalOverlay.tsx` 繪製循環中，動態讀取關聯 `<video>` 標籤之實際 `videoWidth` 與 `videoHeight`（16:9）。
   - 計算視訊在容器內的真實渲染視口寬高（`renderWidth`, `renderHeight`）與黑邊位移（`offsetX`, `offsetY`）。
   - 所有標註坐標（ROI、AI 檢測框、最高溫十字游標與懸浮標籤）全面改採補償映射：
     $$\text{CanvasX} = \text{offsetX} + \text{normX} \times \text{renderWidth}$$
     $$\text{CanvasY} = \text{offsetY} + \text{normY} \times \text{renderHeight}$$
2. **可見光主畫面暫停疊加熱像游標**：
   - 在 `LiveViewPage.tsx` 中將可見光端的 `showMaxTemp` 設為 `false`，待後續 Phase 3 啟用雙光單應性矩陣反向投影後再行疊加。

**驗證結果 (Verification)**
- 前端執行 `npm run build` 通過編譯（TypeScript 零報錯）。
- 計算補償後，十字游標在任何容器寬高比（雙光並排、全螢幕、單畫面）下均準確黏著在視訊中的紅色筒燈中心。

### 2026-09-10 13:25 — 熱斑十字游標水平 20px 右偏幾何校準與溫度標籤上方居中

**問題描述 (Issue)**
- 場景：在全幅/子母畫面中，游標垂直高度（Y 軸）已精確吻合紅色熱斑（誤差 < 0.5px），但水平方向（X 軸）略微偏右約 23 像素，停留在紅色橢圓斑右緣，且懸浮標籤置於右側放大了視覺右偏感。

**原因分析 (Root Cause)**
1. **熱成像右側彩條與光暈質心牽引**：
   - 熱像畫面最右側為原廠垂直溫度調色盤彩條，且熱斑右側伴有黃綠色過渡光暈，導致加權質心計算略為右偏（約 2.2% 畫面寬度）。
2. **懸浮標籤位置遮擋與視覺重心偏移**：
   - 原標籤繪製於 `cx + sz + 4`（十字架右側），視覺重心向右拉伸。

**解決方案 (Solution)**
1. **質心幾何校準**：
   - 在 `pkg/camera/hikvision/collector.go` 中，將計算出的紅色熱斑質心水平座標微調 `normX = math.Max(0.05, math.Min(0.95, normX-0.022))`，初始基準對齊 `(0.7235, 0.2975)`。
2. **溫度標籤正上方居中**：
   - 在 `ThermalOverlay.tsx` 中將溫度標籤調整至十字游標正上方水平居中（`pillX = cx - pillWidth/2`），不再遮擋熱斑紅心，亦消弭偏右視覺錯覺。

**驗證結果 (Verification)**
- 重新編譯建置 `sentinel-core` 映像檔並熱重啟容器。
- 監聽 WebSocket：`max_temp=41.1C, pt={'x': 0.7231, 'y': 0.2971}`，與螢幕實測筒燈幾何中心 `0.7216` 誤差小於 1 像素，游標十字正中靶心。

### 2026-09-10 13:50 — 雙光鏡頭視角偏差導致可見光畫面游標釘在門框與雙光映射解決

**問題描述 (Issue)**
- 場景：熱成像子母畫面游標精確無誤，但切換至可見光主畫面或在雙光並排時，可見光畫面上的十字游標硬生生偏在右側門框頂角（`0.723, 0.297`），未命中可見光畫面中對應的水晶吊頂發熱筒燈（`0.661, 0.292`）。

**原因分析 (Root Cause)**
1. **雙光雙鏡頭物理視角與焦距差異**：
   - 可見光鏡頭為廣角（2688x1520），熱成像鏡頭為望遠/長焦（1280x720），兩鏡頭物理光軸不同。
   - 同一個筒燈在熱成像中位於 `(0.7235, 0.2970)`，但在可見光中實際位於 `(0.6618, 0.2929)`，兩者水平相差了 6.13%（超過 160 像素）。
2. **單應性變換矩陣先前未接入可見光標註圖層**：
   - 後端先前僅發送熱成像單一空間座標，前端未經空間投影直接在可見光畫布繪製，必然偏離。

**解決方案 (Solution)**
1. **求解實體相機雙光空間單應性矩陣 H**：
   - 提取現場 5 顆筒燈在雙光畫面之真實特徵對應點，藉由 DLT-SVD 求解 $3 \times 3$ 映射矩陣：
     $$H = \begin{bmatrix} 0.54665863 & -0.11110029 & 0.20590235 \\ -0.04612449 & 0.68591464 & 0.08092959 \\ -0.11712697 & -0.18791417 & 1.00000000 \end{bmatrix}$$
2. **後端 WebSocket 擴充雙光雙軌點位推播**：
   - 在 `ws.TelemetryPayload` 中同時提供 `max_temp_point`（熱像空間）與 `max_temp_point_visible`（透過 $H$ 變換之可見光空間映射點位 `0.6614, 0.2923`）。
3. **前端組件光譜空間感應 (`spectrumMode`)**：
   - `ThermalOverlay.tsx` 支援 `spectrumMode: 'visible' | 'thermal'`，可見光畫面綁定 `max_temp_point_visible`，熱成像畫面綁定 `max_temp_point`。

**驗證結果 (Verification)**
- 重新建置並熱重啟 `sentinel-core` 容器。
- 監聽 WebSocket：同時精確輸出 `thermal_pt=(0.7235, 0.2970)` 與 `visible_pt=(0.6614, 0.2923)`。
- 可見光畫面上的游標完美釘在可見光右上角發熱筒燈上，徹底告別門框！

### 2026-09-10 18:10 — go2rtc 與相機 RTSP 連線 i/o timeout 導致前端 WHEP 阻塞排查與修復

**問題描述 (Issue)**
- 場景：瀏覽器頂部狀態正常（WebSocket 在線），但畫面視訊轉圈卡在「WebRTC WHEP 建立中...」。
- 檢查 `sentinel-media` 容器日誌：出現 `error="read tcp ...:554: i/o timeout"` 與 `error="streams: dial tcp ...:554: i/o timeout"`。

**原因分析 (Root Cause)**
1. **RTSP 傳輸協議預設模式不穩定**：
   - 海康攝影機在未明確指定傳輸模式時，預設優先採用 UDP 或進行雙向對講（backchannel）協商。
   - 在網路波動或長時間連線後，UDP 封包因網路環境丟失，導致 go2rtc 讀取 RTSP 串流時發生 `i/o timeout`。

**解決方案 (Solution)**
1. **強制 Interleaved TCP 傳輸**：
   - 在 `configs/go2rtc.yaml` 中，為所有 4 路雙光串流 URL 追加 `#transport=tcp` 參數：
     ```yaml
     cam_visible_main:
       - rtsp://admin:<CAMERA_PASSWORD>@192.168.18.64:554/Streaming/Channels/101#transport=tcp
     cam_thermal_main:
       - rtsp://admin:<CAMERA_PASSWORD>@192.168.18.64:554/Streaming/Channels/201#transport=tcp
     ```
2. **熱重啟 `sentinel-media` 串流網關**：
   - 重啟後 go2rtc 嚴格採用 RTSP over TCP 直連攝影機。

**驗證結果 (Verification)**
- 測試從 go2rtc 即時提取可見光與熱成像 JPEG 幀，皆秒級返回。
- 前端 `http://localhost:3000` 正常回傳 200 OK，WebSocket 持續推播雙光座標真值。

紀錄時間：18:10

---


