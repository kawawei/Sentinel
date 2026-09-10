/**
 * @file telemetry_orchestrator.go
 * @description 雙光多模態遙測協同編排服務 / Dual-Spectrum Multi-Modal Telemetry Orchestrator
 * @description_en Coordinates thermal radiometry, AI detections, spatiotemporal fusion evaluation, and 20Hz WebSocket telemetry broadcasting
 * @description_zh 整合熱成像測溫、AI 物件辨識、雙光時空融合決策矩陣，並驅動 20Hz WebSocket 實時廣播
 */

package alarm

import (
	"context"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/sentinel/sentinel-core/internal/delivery/ws"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// ========================================
// 遙測協同編排器結構體 / Telemetry Orchestrator Struct
// ========================================

// TelemetryOrchestrator 負責串聯相機測溫、AI 推論與前端 WebSocket 廣播
type TelemetryOrchestrator struct {
	mu            sync.RWMutex
	evaluator     *service.FusionEvaluator
	wsHub         *ws.Hub
	channelID     uint32
	latestThermal service.ThermalFrame
	latestYOLO    []service.YOLODetection
	hMatrix       homography.Matrix3x3
	lastEvaluated service.FusionDecision
}

// NewTelemetryOrchestrator 建立遙測協同編排器實例
func NewTelemetryOrchestrator(wsHub *ws.Hub, channelID uint32) *TelemetryOrchestrator {
	return &TelemetryOrchestrator{
		evaluator: service.NewFusionEvaluator(),
		wsHub:     wsHub,
		channelID: channelID,
		latestThermal: service.ThermalFrame{
			MaxTemp: 28.5,
			MaxTempPoint: homography.Point{
				X: 0.50,
				Y: 0.50,
			},
			RoR:         0.0,
			TimestampMs: time.Now().UnixMilli(),
		},
		// 預設雙光單應性映射矩陣 (實體雙光攝影機 192.168.18.64 雙光特徵標定參數: 熱像 -> 可見光)
		hMatrix: homography.Matrix3x3{
			{0.54665863, -0.11110029, 0.20590235},
			{-0.04612449, 0.68591464, 0.08092959},
			{-0.11712697, -0.18791417, 1.00000000},
		},
		lastEvaluated: service.FusionDecision{
			AlarmLevel:      service.AlarmLevelNormal,
			IsFalsePositive: false,
			Confidence:      1.0,
			Reason:          "常態基線監控中",
			EvaluatedAt:     time.Now(),
		},
	}
}

// SetHomographyMatrix 設定相機雙光單應性變換矩陣
func (o *TelemetryOrchestrator) SetHomographyMatrix(h homography.Matrix3x3) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.hMatrix = h
}

// IngestThermalTelemetry 接收熱成像最新測溫數據
func (o *TelemetryOrchestrator) IngestThermalTelemetry(thermal service.ThermalFrame) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.latestThermal = thermal
}

// IngestAIDetections 接收來自 Python AI 引擎的原生推論結果
func (o *TelemetryOrchestrator) IngestAIDetections(detections []service.YOLODetection) {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.latestYOLO = detections
}

// Start 啟動 20Hz 融合計算與廣播循環
func (o *TelemetryOrchestrator) Start(ctx context.Context) {
	log.Info().Uint32("channel_id", o.channelID).Msg("Starting 20Hz Telemetry Orchestrator pipeline...")
	ticker := time.NewTicker(50 * time.Millisecond) // 20Hz = 50ms
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Telemetry Orchestrator pipeline stopped")
			return

		case t := <-ticker.C:
			o.mu.RLock()
			currentThermal := o.latestThermal
			currentDets := o.latestYOLO
			hMat := o.hMatrix
			o.mu.RUnlock()

			// 執行雙光多模態時空融合評定 (永遠自主執行，確保消防合規)
			decision := o.evaluator.Evaluate(currentDets, currentThermal, hMat)

			o.mu.Lock()
			o.lastEvaluated = decision
			o.mu.Unlock()

			// 若無 WebSocket 客戶端連線，跳過後續 JSON 序列化與廣播以節省網路/記憶體
			if o.wsHub == nil || o.wsHub.GetClientCount() == 0 {
				continue
			}

			// 構建廣播 Detection 負載
			detPayloads := make([]ws.DetectionPayload, 0, len(currentDets))
			for _, d := range currentDets {
				detPayloads = append(detPayloads, ws.DetectionPayload{
					Class:      d.Class,
					Confidence: d.Confidence,
					BBox:       [4]float64{d.BBox.X, d.BBox.Y, d.BBox.Width, d.BBox.Height},
				})
			}

			// 空間映射：透過單應性矩陣將熱成像測溫點變換至可見光畫面平面
			visPt := homography.TransformPoint(hMat, currentThermal.MaxTempPoint)

			// 廣播給所有連線的前端
			payload := &ws.TelemetryPayload{
				Type:      "telemetry",
				Timestamp: t.UnixMilli(),
				ChannelID: o.channelID,
				MaxTemp:   currentThermal.MaxTemp,
				MinTemp:   currentThermal.MinTemp,
				AvgTemp:   currentThermal.AvgTemp,
				MaxTempPoint: ws.Point{
					X: currentThermal.MaxTempPoint.X,
					Y: currentThermal.MaxTempPoint.Y,
				},
				MaxTempPointVisible: ws.Point{
					X: visPt.X,
					Y: visPt.Y,
				},
				Detections: detPayloads,
				AlarmLevel: string(decision.AlarmLevel),
			}

			_ = o.wsHub.Broadcast(payload)
		}
	}
}
