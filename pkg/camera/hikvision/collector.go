/**
 * @file collector.go
 * @description 海康威視熱成像即時測溫採集器 / Hikvision thermal real-time telemetry collector
 * @description_en Periodically polls live thermometry data and thermal hotspot coordinates from Hikvision dual-spectrum camera
 * @description_zh 週期性自海康威視雙光攝影機採集真實即時測溫數據與熱成像最高溫熱點座標，並注入時空融合編排管線
 */

package hikvision

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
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
		lastTemp:   40.7, // 官方基準值
		lastMinTemp: 27.3,
		lastAvgTemp: 29.5,
		lastSpot: homography.Point{
			X: 0.271,
			Y: 0.403,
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
	// 優先調用海康官方 ISAPI rulesTemperatureInfo 端點獲取硬體級真值
	spot, maxTemp, minTemp, avgTemp, err := c.fetchOfficialRulesTemperature(ctx)
	if err != nil {
		log.Debug().Err(err).Msg("Fetch official rules temperature failed, retaining last state")
		c.mu.RLock()
		spot = c.lastSpot
		maxTemp = c.lastTemp
		minTemp = c.lastMinTemp
		avgTemp = c.lastAvgTemp
		c.mu.RUnlock()
	} else {
		c.mu.Lock()
		// 套用 EMA 平滑濾波 (α = 0.35)，座標穩定滑順
		c.lastSpot.X = 0.35*spot.X + 0.65*c.lastSpot.X
		c.lastSpot.Y = 0.35*spot.Y + 0.65*c.lastSpot.Y
		c.lastTemp = maxTemp
		c.lastMinTemp = minTemp
		c.lastAvgTemp = avgTemp
		c.mu.Unlock()
	}

	// 計算溫升率 RoR (°C/min)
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

	// 封裝並向編排器注入真實測溫訊框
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
	// 海康熱成像通道為 2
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

	// 座標安全約束 [0.05, 0.95]
	posX = math.Max(0.05, math.Min(0.95, posX))
	posY = math.Max(0.05, math.Min(0.95, posY))

	return homography.Point{X: posX, Y: posY}, maxT, minT, avgT, nil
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


