# Sentinel：雙光熱成像火災偵測平台

以熱成像＋可見光攝影機為基礎的火災與煙霧偵測平台。Go 後端接收攝影機影像與測溫資料，Python 端用 YOLOv11 辨識火焰與煙霧，再把「AI 偵測結果」與「熱成像溫度」做時空融合判斷，降低誤報，最後透過 WebSocket 即時推送到 Web 戰情畫面。

A dual-spectrum (thermal + visible) fire and smoke detection platform. A Go core ingests camera streams and radiometric data, a Python service runs YOLOv11 inference, and a fusion evaluator combines both before broadcasting alarms over WebSocket.

> 狀態：Phase 1（串流與攝影機驅動）、Phase 2（AI 推論、融合判斷、Web 即時畫面）已完成；行動 App（`sentinel-mobile/`）尚未開始。

## 架構

```mermaid
graph LR
  CAM[熱成像 / 可見光攝影機<br/>RTSP + Hikvision ISAPI] --> MEDIA[sentinel-media<br/>go2rtc 串流網關]
  CAM -->|測溫資料| CORE[sentinel-core<br/>Go + Gin]
  MEDIA --> CORE
  CORE -->|影格<br/>POSIX 共享記憶體環形緩衝區| AI[sentinel-ai<br/>Python + YOLOv11]
  AI -->|偵測結果| CORE
  CORE --> DB[(PostgreSQL 16)]
  CORE -->|WebSocket 20Hz| WEB[sentinel-web<br/>React + Vite]
  MEDIA -->|WebRTC 影像| WEB
```

| 服務 | 技術 | 說明 |
|---|---|---|
| `sentinel-core` | Go、Gin、gorilla/websocket、pgx、zerolog | 攝影機驅動、測溫資料、時空融合判斷、WebSocket 廣播 |
| `sentinel-ai` | Python、ultralytics YOLOv11、OpenCV、NumPy | 火焰／煙霧辨識、火焰閃爍頻率分析 |
| `sentinel-media` | go2rtc | RTSP 串流轉 WebRTC，供瀏覽器播放 |
| `sentinel-web` | React 18、TypeScript、Vite、Tailwind | 即時影像、熱成像疊圖、警報時間軸、PTZ 控制 |
| `sentinel-postgres` | PostgreSQL 16 | 設備、警報、事件紀錄（7 張表） |

## 技術重點

- **Go 與 AI 之間零拷貝傳影格**：`pkg/shm/ring_buffer.go` 實作 105MB、32 個 slot 的 POSIX 共享記憶體環形緩衝區，用 `sync/atomic` 管理 slot 狀態（FREE → WRITING → READY → READING），避免讀寫撕裂；結構 64-byte 對齊，ARM64 上不會觸發 SIGBUS。Python 端用 NumPy 直接讀取，不經過網路序列化。
- **降低誤報**：`sentinel-ai/src/flicker_detector.py` 對火焰輪廓面積做 FFT，火焰有 8～15Hz 的閃爍特徵，燈光、反光等靜態目標沒有，以此過濾 YOLO 的誤判。
- **雙光時空融合**：`internal/domain/service/fusion_evaluator.go` 把可見光畫面的偵測框，透過單應性矩陣（`pkg/camera/homography`）對應到熱成像座標，再結合該區域溫度與溫升率判斷是否觸發警報。
- **多廠牌攝影機**：座標統一正規化為 0.0～1.0，攝影機驅動以介面抽象（目前實作 Hikvision ISAPI），設計見 `docs/multi-vendor-camera-architecture.md`。
- **即時推送**：`internal/delivery/ws` 的 Hub 以 20Hz 廣播遙測資料，含連線管理與 E2E 測試。

## 目錄

```
cmd/server/              Go 進入點（Gin、優雅關閉、/healthz）
internal/delivery/ws/    WebSocket Hub
internal/domain/service/ 時空融合判斷
internal/usecase/alarm/  測溫＋AI＋廣播的協同編排
pkg/camera/              攝影機驅動（hikvision）、單應性轉換
pkg/shm/                 共享記憶體環形緩衝區
sentinel-ai/             Python 推論服務與測試
sentinel-web/            React 前端
migrations/              PostgreSQL schema
docker/local/            Dockerfile 與 compose.yaml
需求/                    SRS、PRD、SPEC、SDD、WBS、業務流程與測試規劃
docs/                    架構設計與各階段驗收報告
```

## 執行

```bash
cp env/local/.env.example env/local/.env
# 在 configs/go2rtc.yaml 填入攝影機的 RTSP 位址與帳密
docker compose -f docker/local/compose.yaml --env-file env/local/.env up --build
```

## 測試

```bash
go test ./...                                  # Go：單元與 WebSocket E2E 測試
cd sentinel-ai && pip install -r requirements.txt && pytest   # Python：推論與閃爍分析
cd sentinel-web && pnpm build                  # 前端型別檢查與建置
```

## 授權

MIT
