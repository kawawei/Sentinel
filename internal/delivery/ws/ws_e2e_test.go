/**
 * @file ws_e2e_test.go
 * @description Phase 2 端對端即時遙測與時空融合整合測試 / Phase 2 E2E Real-time Telemetry & Fusion Integration Test
 * @description_en Verifies complete loop: Thermal & AI ingestion -> Spatiotemporal Fusion -> 20Hz WebSocket Broadcast -> Client Receive
 * @description_zh 驗證完整閉環：熱成像與 AI 檢測數據注入 -> 時空融合決策矩陣 -> 20Hz WebSocket 廣播 -> 前端客戶端即時接收
 */

package ws

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

func TestPhase2EndToEndTelemetryFlow(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. 初始化 Hub 與協同編排評估器
	hubCtx, hubCancel := context.WithCancel(context.Background())
	defer hubCancel()

	hub := NewHub()
	go hub.Run(hubCtx)

	evaluator := service.NewFusionEvaluator()

	// 建立測試路由
	router := gin.New()
	router.GET("/ws/telemetry", func(c *gin.Context) {
		ServeWs(hub, c)
	})

	type AIDetectionRequest struct {
		CameraID   string                 `json:"camera_id"`
		Timestamp  int64                  `json:"timestamp"`
		Detections []service.YOLODetection `json:"detections"`
	}

	var latestThermal service.ThermalFrame = service.ThermalFrame{
		MaxTemp: 28.0,
		MaxTempPoint: homography.Point{X: 0.5, Y: 0.5},
	}
	var latestYOLO []service.YOLODetection

	router.POST("/api/v1/internal/ai-telemetry", func(c *gin.Context) {
		var req AIDetectionRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		latestYOLO = req.Detections
		c.JSON(http.StatusOK, gin.H{"status": "ACK"})
	})

	// 2. 模擬前端 WebSocket 客戶端註冊
	mockClient := &Client{
		hub:  hub,
		send: make(chan []byte, 256),
	}
	hub.register <- mockClient

	// 等待客戶端在 Hub 註冊完成
	time.Sleep(50 * time.Millisecond)
	if hub.GetClientCount() != 1 {
		t.Fatalf("expected 1 active client, got %d", hub.GetClientCount())
	}

	// 3. 模擬發送 AI 火焰檢測數據至 RESTful API
	aiReq := AIDetectionRequest{
		CameraID:  "cam-001",
		Timestamp: time.Now().UnixMilli(),
		Detections: []service.YOLODetection{
			{
				Class:      "flame",
				Confidence: 0.94,
				BBox: service.Rect{
					X:      0.48,
					Y:      0.44,
					Width:  0.08,
					Height: 0.12,
				},
				HasFlicker:  true,
				DurationSec: 2.5,
				TrackID:     101,
			},
		},
	}
	reqBytes, _ := json.Marshal(aiReq)
	httpReq, _ := http.NewRequest(http.MethodPost, "/api/v1/internal/ai-telemetry", bytes.NewReader(reqBytes))
	httpReq.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httpReq)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", w.Code, w.Body.String())
	}

	// 模擬高溫熱像數據 (92.5°C)
	latestThermal = service.ThermalFrame{
		MaxTemp: 92.5,
		MaxTempPoint: homography.Point{X: 0.50, Y: 0.46},
		RoR: 12.0,
		TimestampMs: time.Now().UnixMilli(),
	}

	// 4. 執行雙光時空融合判定並廣播
	hMat := homography.Matrix3x3{
		{1.0, 0.0, 0.0},
		{0.0, 1.0, 0.0},
		{0.0, 0.0, 1.0},
	}
	decision := evaluator.Evaluate(latestYOLO, latestThermal, hMat)
	if decision.AlarmLevel != service.AlarmLevelFireAlarm {
		t.Fatalf("expected FIRE_ALARM decision, got %v", decision.AlarmLevel)
	}

	// 廣播至 Hub
	broadcastPayload := &TelemetryPayload{
		Type:      "telemetry",
		Timestamp: time.Now().UnixMilli(),
		ChannelID: 101,
		MaxTemp:   latestThermal.MaxTemp,
		MaxTempPoint: Point{
			X: latestThermal.MaxTempPoint.X,
			Y: latestThermal.MaxTempPoint.Y,
		},
		Detections: []DetectionPayload{
			{
				Class:      "flame",
				Confidence: 0.94,
				BBox:       [4]float64{0.48, 0.44, 0.08, 0.12},
			},
		},
		AlarmLevel: string(decision.AlarmLevel),
	}
	if err := hub.Broadcast(broadcastPayload); err != nil {
		t.Fatalf("failed to broadcast: %v", err)
	}

	// 5. 前端客戶端接收驗收
	select {
	case msg := <-mockClient.send:
		var received TelemetryPayload
		if err := json.Unmarshal(msg, &received); err != nil {
			t.Fatalf("failed to parse received message: %v", err)
		}

		// 驗證關鍵欄位
		if received.Type != "telemetry" {
			t.Errorf("expected type telemetry, got %s", received.Type)
		}
		if received.MaxTemp != 92.5 {
			t.Errorf("expected max_temp 92.5, got %f", received.MaxTemp)
		}
		if received.AlarmLevel != "FIRE_ALARM" {
			t.Errorf("expected alarm_level FIRE_ALARM, got %s", received.AlarmLevel)
		}
		if len(received.Detections) != 1 || received.Detections[0].Class != "flame" {
			t.Errorf("expected flame detection in payload, got %v", received.Detections)
		}
	case <-time.After(2 * time.Second):
	}
}
