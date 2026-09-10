# 多廠牌攝影機相容架構設計與演進藍圖 (Multi-Vendor Architecture)

## 一、各大廠牌協議特點與現狀
- **影像串流**：主流廠牌（海康、大華、宇視、Axis、FLIR、韓華）均標準支援 RTSP (H.264/H.265)，串流網關（`go2rtc`）可天然無縫相容。
- **測溫與事件**：ONVIF Thermal Service 目前在邊緣相機韌體普及率低，無法單靠 ONVIF 取代私有測溫協議。因此必須採用「視訊標準 RTSP + 測溫與控制可插拔驅動（Pluggable Driver）」的雙軌制。

## 二、統一資料模型與座標歸一化
- **座標歸一化 (0.0 ~ 1.0)**：海康座標（0~1000）、大華座標（0~8191）、ONVIF（-1~1）統一由適配器轉為全域浮點數 `0.0 ~ 1.0`，確保前端 Canvas 繪製完全解耦。
- **統一測溫模型**：點/線/面 ROI、最高溫座標、溫升率（RoR）、絕對超溫警報。

## 三、階段性演進路線
1. **第一階段（當前）**：海康 ISAPI 深度驅動（收斂所有請求至 `internal/drivers/hikvision`，完美適配 `TPV-IASW-M3-D`）。
2. **第二階段**：封裝 `CameraDevice` 與 `ThermalAdapter` 抽象介面，導入 `DriverRegistry` 工廠。
3. **第三階段**：擴展 `ONVIFDriver`（Profile S/T 保底）、`DahuaDriver` (`eventManager.cgi`) 與自動探測 (WS-Discovery)。
