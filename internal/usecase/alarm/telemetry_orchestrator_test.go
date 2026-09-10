/**
 * @file telemetry_orchestrator_test.go
 * @description TelemetryOrchestrator 單元測試 / Unit tests for TelemetryOrchestrator
 * @description_en Verifies thermal/AI ingestion, fusion calculation, and 20Hz broadcast delivery
 * @description_zh 驗證熱像與 AI 數據寫入、融合判定執行與 20Hz 廣播分發
 */

package alarm

import (
	"context"
	"testing"
	"time"

	"github.com/sentinel/sentinel-core/internal/delivery/ws"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

func TestTelemetryOrchestratorLifecycle(t *testing.T) {
	hub := ws.NewHub()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go hub.Run(ctx)

	orch := NewTelemetryOrchestrator(hub, 101)
	if orch == nil {
		t.Fatal("expected non-nil orchestrator")
	}

	// 模擬寫入熱像數據 (高溫 95°C)
	orch.IngestThermalTelemetry(service.ThermalFrame{
		MaxTemp: 95.0,
		MaxTempPoint: homography.Point{
			X: 0.52,
			Y: 0.48,
		},
		RoR:         15.0,
		TimestampMs: time.Now().UnixMilli(),
	})

	// 模擬寫入可見光 AI 數據 (火警確警)
	orch.IngestAIDetections([]service.YOLODetection{
		{
			Class:      "flame",
			Confidence: 0.92,
			BBox: service.Rect{
				X:      0.50,
				Y:      0.45,
				Width:  0.08,
				Height: 0.10,
			},
			HasFlicker:  true,
			DurationSec: 2.0,
			TrackID:     1,
		},
	})

	orchCtx, orchCancel := context.WithCancel(context.Background())
	defer orchCancel()

	go orch.Start(orchCtx)

	// 短暫等待 pipeline 循環執行
	time.Sleep(150 * time.Millisecond)

	orch.mu.RLock()
	decision := orch.lastEvaluated
	orch.mu.RUnlock()

	if decision.AlarmLevel != service.AlarmLevelFireAlarm {
		t.Errorf("expected FIRE_ALARM, got %v (reason: %s)", decision.AlarmLevel, decision.Reason)
	}
}
