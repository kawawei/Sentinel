/**
 * @file collector_test.go
 * @description 海康威視測溫採集器單元測試 / Unit tests for Hikvision ThermalCollector
 * @description_en Verifies ThermalCollector XML parsing, fallback baseline, and polling lifecycle
 * @description_zh 驗證海康測溫採集器之 XML 報文解析、基線回退保護與背景輪詢生命週期
 */

package hikvision

import (
	"context"
	"testing"
	"time"

	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/pkg/camera"
	"github.com/sentinel/sentinel-core/pkg/camera/homography"
)

// mockIngester 模擬遙測接收器
type mockIngester struct {
	lastFrame service.ThermalFrame
	count     int
}

func (m *mockIngester) IngestThermalTelemetry(thermal service.ThermalFrame) {
	m.lastFrame = thermal
	m.count++
}

func TestThermalCollector_ParseISAPIEventXML(t *testing.T) {
	collector := NewThermalCollector(CollectorConfig{
		CameraConfig: camera.CameraConfig{
			IPAddress: "127.0.0.1",
			HTTPPort:  80,
		},
	}, nil)

	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<EventNotificationAlert version="2.0" xmlns="http://www.std-cgi.com/ver20/XMLSchema">
    <channelID>2</channelID>
    <dateTime>2026-09-10T12:30:00+08:00</dateTime>
    <Thermometry>
        <maxTemperature>41.5</maxTemperature>
        <HighestPoint>
            <positionX>744</positionX>
            <positionY>298</positionY>
        </HighestPoint>
    </Thermometry>
</EventNotificationAlert>`)

	frame, err := collector.ParseISAPIEventXML(xmlData)
	if err != nil {
		t.Fatalf("ParseISAPIEventXML failed: %v", err)
	}

	if frame.MaxTemp != 41.5 {
		t.Errorf("Expected MaxTemp 41.5, got %v", frame.MaxTemp)
	}

	expectedPoint := homography.Point{X: 0.744, Y: 0.298}
	if frame.MaxTempPoint.X != expectedPoint.X || frame.MaxTempPoint.Y != expectedPoint.Y {
		t.Errorf("Expected point %v, got %v", expectedPoint, frame.MaxTempPoint)
	}
}

func TestThermalCollector_Lifecycle(t *testing.T) {
	ingester := &mockIngester{}
	collector := NewThermalCollector(CollectorConfig{
		CameraConfig: camera.CameraConfig{
			IPAddress: "127.0.0.1",
			HTTPPort:  80,
		},
		PollInterval: 50 * time.Millisecond,
	}, ingester)

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	// 啟動採集器並等待數個輪詢週期
	go collector.Start(ctx)
	time.Sleep(150 * time.Millisecond)

	if ingester.count == 0 {
		t.Errorf("Expected at least 1 telemetry frame ingested, got %d", ingester.count)
	}

	// 驗證基線回退保護
	if ingester.lastFrame.MaxTempPoint.X <= 0 {
		t.Errorf("Expected positive hot spot coordinate, got %v", ingester.lastFrame.MaxTempPoint)
	}
}

func TestThermalCollector_OfficialAPIContract(t *testing.T) {
	collector := NewThermalCollector(CollectorConfig{
		CameraConfig: camera.CameraConfig{
			IPAddress: "127.0.0.1",
			HTTPPort:  80,
		},
	}, nil)

	if collector.lastTemp <= 0 {
		t.Errorf("Expected positive baseline temperature, got %v", collector.lastTemp)
	}
	if collector.lastMinTemp <= 0 {
		t.Errorf("Expected positive min temperature, got %v", collector.lastMinTemp)
	}
}


