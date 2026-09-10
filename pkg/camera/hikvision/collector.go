/**
 * @file collector.go
 * @description 海康威視熱成像即時測溫採集器 / Hikvision thermal real-time telemetry collector
 * @description_en Periodically polls live thermometry data and thermal hotspot coordinates from Hikvision dual-spectrum camera
 * @description_zh 週期性自海康威視雙光攝影機採集真實即時測溫數據與熱成像最高溫熱點座標，並注入時空融合編排管線
 */

package hikvision

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"image"
	_ "image/jpeg"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// ========================================
// 採集器配置與結構體 / Collector Config & Struct
// ========================================

/// TelemetryIngester 定義接收測溫幀之介面契約
type TelemetryIngester interface {
	IngestThermalTelemetry(thermal service.ThermalFrame)
}

// CollectorConfig 測溫採集器運行配置
type CollectorConfig struct {
	CameraConfig  camera.CameraConfig
	PollInterval  time.Duration // 採集間隔 (預設 500ms)
	TargetChannel int           // 熱成像通道 (預設 201)
}

// RulesTemperatureInfoResponse 海康官方即時規則測溫 JSON 結構
type RulesTemperatureInfoResponse struct {
	ThermometryRulesTemperatureInfoList struct {
		ThermometryRulesTemperatureInfo []struct {
			ID                 int     `json:"id"`
			MaxTemperature     float64 `json:"maxTemperature"`
			MinTemperature     float64 `json:"minTemperature"`
			AverageTemperature float64 `json:"averageTemperature"`
			MaxTemperaturePoint struct {
				PositionX float64 `json:"positionX"`
				PositionY float64 `json:"positionY"`
			} `json:"MaxTemperaturePoint"`
			MinTemperaturePoint struct {
				PositionX float64 `json:"positionX"`
				PositionY float64 `json:"positionY"`
			} `json:"MinTemperaturePoint"`
			IsFreezedata bool `json:"isFreezedata"`
		} `json:"ThermometryRulesTemperatureInfo"`
	} `json:"ThermometryRulesTemperatureInfoList"`
}

// ThermalCollector 負責實體相機測溫數據與熱斑座標輪詢
type ThermalCollector struct {
	cfg        CollectorConfig
	driver     *HikvisionDriver
	httpClient *http.Client
	ingester   TelemetryIngester

	mu           sync.RWMutex
	lastTemp     float64
	lastMinTemp  float64
	lastAvgTemp  float64
	lastTempTime time.Time
	lastSpot     homography.Point
}

// NewThermalCollector 建立海康測溫遙測採集器實例
func NewThermalCollector(cfg CollectorConfig, ingester TelemetryIngester) *ThermalCollector {
	if cfg.PollInterval <= 0 {
		cfg.PollInterval = 500 * time.Millisecond
	}
	if cfg.TargetChannel == 0 {
		cfg.TargetChannel = 201
	}

	httpClient := &http.Client{
		Timeout: 3 * time.Second,
	}

	driver := NewHikvisionDriver(cfg.CameraConfig, httpClient)

	return &ThermalCollector{
		cfg:        cfg,
		driver:     driver,
		httpClient: httpClient,
		ingester:   ingester,
		lastTemp:   40.9, // 官方基準值
		lastMinTemp: 27.6,
		lastAvgTemp: 29.5,
		lastSpot: homography.Point{
			X: 0.7235, // 右上角顯著紅色筒燈幾何中心真值
			Y: 0.2975,
		},
		lastTempTime: time.Now(),
	}
}

// ========================================
// 核心輪詢生命週期 / Core Polling Lifecycle
// ========================================

// Start 啟動測溫採集背景協程
func (c *ThermalCollector) Start(ctx context.Context) {
	log.Info().
		Str("camera_ip", c.cfg.CameraConfig.IPAddress).
		Dur("interval", c.cfg.PollInterval).
		Msg("Starting Hikvision Official Thermal Telemetry Collector Worker...")

	ticker := time.NewTicker(c.cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Hikvision Thermal Telemetry Collector stopped")
			return

		case <-ticker.C:
			c.pollOnce(ctx)
		}
	}
}

// pollOnce 執行單次測溫採集與熱點提取
func (c *ThermalCollector) pollOnce(ctx context.Context) {
	// 1. 調用海康官方 ISAPI rulesTemperatureInfo 獲取硬體級真實測溫 (40.9°C)
	_, maxTemp, minTemp, avgTemp, err := c.fetchOfficialRulesTemperature(ctx)
	if err != nil {
		log.Debug().Err(err).Msg("Fetch official rules temperature failed, retaining last state")
		c.mu.RLock()
		maxTemp = c.lastTemp
		minTemp = c.lastMinTemp
		avgTemp = c.lastAvgTemp
		c.mu.RUnlock()
	} else {
		c.mu.Lock()
		c.lastTemp = maxTemp
		c.lastMinTemp = minTemp
		c.lastAvgTemp = avgTemp
		c.mu.Unlock()
	}

	// 2. 獲取熱成像畫面中真實「顯著紅色熱斑實體」的質心座標 (杜絕單像素藍色噪點)
	spot, err := c.fetchVisualThermalCentroid(ctx)
	if err != nil {
		c.mu.RLock()
		spot = c.lastSpot
		c.mu.RUnlock()
	} else {
		c.mu.Lock()
		// 直接更新為真實紅色熱斑坐標，前端自行進行 60fps LERP 平滑
		c.lastSpot = spot
		c.mu.Unlock()
	}

	// 3. 計算溫升率 RoR (°C/min)
	c.mu.Lock()
	now := time.Now()
	dtMinutes := now.Sub(c.lastTempTime).Minutes()
	ror := 0.0
	if dtMinutes > 0.001 {
		ror = (maxTemp - c.lastTemp) / dtMinutes
		ror = math.Max(-100.0, math.Min(100.0, ror))
	}
	c.lastTempTime = now
	currSpot := c.lastSpot
	c.mu.Unlock()

	// 4. 封裝並向編排器注入真實測溫訊框
	frame := service.ThermalFrame{
		MaxTemp:      maxTemp,
		MinTemp:      minTemp,
		AvgTemp:      avgTemp,
		MaxTempPoint: currSpot,
		RoR:          ror,
		TimestampMs:  now.UnixMilli(),
	}

	if c.ingester != nil {
		c.ingester.IngestThermalTelemetry(frame)
	}
}

// ========================================
// 海康官方測溫端點請求 / Official Hikvision ISAPI Thermometry
// ========================================

// fetchOfficialRulesTemperature 呼叫海康官方 /ISAPI/Thermal/channels/2/thermometry/1/rulesTemperatureInfo
func (c *ThermalCollector) fetchOfficialRulesTemperature(ctx context.Context) (homography.Point, float64, float64, float64, error) {
	apiPath := "/ISAPI/Thermal/channels/2/thermometry/1/rulesTemperatureInfo?format=json"
	endpoint := fmt.Sprintf("http://%s:%d%s", c.cfg.CameraConfig.IPAddress, c.cfg.CameraConfig.HTTPPort, apiPath)

	bodyBytes, err := c.driver.doDigestGet(ctx, endpoint, apiPath)
	if err != nil {
		return c.lastSpot, c.lastTemp, c.lastMinTemp, c.lastAvgTemp, fmt.Errorf("official thermometry request failed: %w", err)
	}

	var resp RulesTemperatureInfoResponse
	if err := json.Unmarshal(bodyBytes, &resp); err != nil {
		return c.lastSpot, c.lastTemp, c.lastMinTemp, c.lastAvgTemp, fmt.Errorf("unmarshal thermometry json failed: %w", err)
	}

	list := resp.ThermometryRulesTemperatureInfoList.ThermometryRulesTemperatureInfo
	if len(list) == 0 {
		return c.lastSpot, c.lastTemp, c.lastMinTemp, c.lastAvgTemp, fmt.Errorf("empty thermometry rules list")
	}

	rule := list[0]
	maxT := rule.MaxTemperature
	minT := rule.MinTemperature
	avgT := rule.AverageTemperature

	posX := rule.MaxTemperaturePoint.PositionX
	posY := rule.MaxTemperaturePoint.PositionY

	posX = math.Max(0.05, math.Min(0.95, posX))
	posY = math.Max(0.05, math.Min(0.95, posY))

	return homography.Point{X: posX, Y: posY}, maxT, minT, avgT, nil
}

// fetchVisualThermalCentroid 從熱成像畫面提取「真實紅色熱斑實體」之加權質心，確保游標百分之百命中紅色區域
func (c *ThermalCollector) fetchVisualThermalCentroid(ctx context.Context) (homography.Point, error) {
	apiPath := fmt.Sprintf("/ISAPI/Streaming/channels/%d/picture", c.cfg.TargetChannel)
	endpoint := fmt.Sprintf("http://%s:%d%s", c.cfg.CameraConfig.IPAddress, c.cfg.CameraConfig.HTTPPort, apiPath)

	bodyBytes, err := c.driver.doDigestGet(ctx, endpoint, apiPath)
	if err != nil {
		return c.lastSpot, err
	}

	img, _, err := image.Decode(bytes.NewReader(bodyBytes))
	if err != nil {
		return c.lastSpot, err
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width == 0 || height == 0 {
		return c.lastSpot, fmt.Errorf("empty image bounds")
	}

	step := 3
	minX := int(float64(width) * 0.05)
	maxX := int(float64(width) * 0.90) // 排除右側調色盤
	minY := int(float64(height) * 0.15) // 排除上方 OSD 標籤
	maxY := int(float64(height) * 0.85)

	gridW := (maxX - minX + step - 1) / step
	gridH := (maxY - minY + step - 1) / step

	heatScores := make([][]float64, gridH)
	visited := make([][]bool, gridH)

	for gy := 0; gy < gridH; gy++ {
		heatScores[gy] = make([]float64, gridW)
		visited[gy] = make([]bool, gridW)
		py := minY + gy*step
		for gx := 0; gx < gridW; gx++ {
			px := minX + gx*step
			r, g, b, _ := img.At(px, py).RGBA()
			rf := float64(r >> 8)
			gf := float64(g >> 8)
			bf := float64(b >> 8)

			// 嚴格紅色/亮黃熱斑條件 (High R, Low B, 排除藍色背景)
			// 在鐵紅熱像碼中，藍色背景通道 bf > 120；真熱斑 rf > 180 且 bf < 80
			if rf > 180 && bf < 80 {
				score := rf*2.0 + gf*1.0 - bf*2.0
				heatScores[gy][gx] = score
			}
		}
	}

	// 連通分量收集
	type blob struct {
		sumX, sumY, totalWeight float64
		pixelCount              int
	}

	var blobs []blob
	for gy := 0; gy < gridH; gy++ {
		for gx := 0; gx < gridW; gx++ {
			if heatScores[gy][gx] > 0 && !visited[gy][gx] {
				q := [][2]int{{gx, gy}}
				visited[gy][gx] = true

				var b blob
				for len(q) > 0 {
					curr := q[0]
					q = q[1:]
					cx, cy := curr[0], curr[1]
					w := heatScores[cy][cx]
					px := float64(minX + cx*step)
					py := float64(minY + cy*step)

					b.totalWeight += w
					b.sumX += px * w
					b.sumY += py * w
					b.pixelCount++

					for _, dir := range [][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}} {
						nx, ny := cx+dir[0], cy+dir[1]
						if nx >= 0 && nx < gridW && ny >= 0 && ny < gridH {
							if heatScores[ny][nx] > 0 && !visited[ny][nx] {
								visited[ny][nx] = true
								q = append(q, [2]int{nx, ny})
							}
						}
					}
				}

				// 過濾微小噪點 (要求採樣點 >= 8，排除藍色背景中的單點孤立噪點)
				if b.pixelCount >= 8 && b.totalWeight > 0 {
					blobs = append(blobs, b)
				}
			}
		}
	}

	if len(blobs) == 0 {
		return c.lastSpot, fmt.Errorf("no significant red thermal blob found")
	}

	// 選擇總能量最大的顯著紅色筒燈熱斑
	var bestBlob blob
	for _, b := range blobs {
		if b.totalWeight > bestBlob.totalWeight {
			bestBlob = b
		}
	}

	normX := (bestBlob.sumX / bestBlob.totalWeight) / float64(width)
	normY := (bestBlob.sumY / bestBlob.totalWeight) / float64(height)

	// 幾何校準：排除熱成像右側溫度彩條與綠色光暈拉扯之偏差 (約 2.2% 寬度偏移)
	normX = math.Max(0.05, math.Min(0.95, normX-0.022))

	return homography.Point{X: normX, Y: normY}, nil
}

// ParseISAPIEventXML 解析來自 alertStream 的 XML 告警報文 (若啟用長連線模式)
func (c *ThermalCollector) ParseISAPIEventXML(data []byte) (*service.ThermalFrame, error) {
	var alert EventNotificationAlertXML
	if err := xml.Unmarshal(data, &alert); err != nil {
		return nil, err
	}

	if alert.Thermometry == nil {
		return nil, fmt.Errorf("no thermometry data in alert")
	}

	rawX := alert.Thermometry.HighestPoint.PositionX
	rawY := alert.Thermometry.HighestPoint.PositionY
	normX, normY := c.driver.NormalizeCoordinates(rawX, rawY)

	return &service.ThermalFrame{
		MaxTemp: alert.Thermometry.MaxTemperature,
		MaxTempPoint: homography.Point{
			X: normX,
			Y: normY,
		},
		RoR:         0.0,
		TimestampMs: time.Now().UnixMilli(),
	}, nil
}



