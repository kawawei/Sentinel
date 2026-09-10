/**
 * @file ws_test.go
 * @description WebSocket 遙測廣播 Hub 單元測試 / WebSocket Telemetry Hub Unit Tests
 * @description_en Comprehensive unit tests covering WebSocket hub registration, 20Hz broadcast pipeline, and telemetry payload contract
 * @description_zh 涵蓋 WebSocket 連線池註冊註銷、20Hz 遙測廣播管道與 JSON 資料協議契約驗證
 */

package ws

import (
	"context"
	"encoding/json"
	"testing"
	"time"
)

func TestHubRegistrationAndBroadcast(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := NewHub()
	go hub.Run(ctx)

	// 初始連線數應為 0
	if count := hub.GetClientCount(); count != 0 {
		t.Fatalf("expected initial client count 0, got %d", count)
	}

	// 建立 Mock 客戶端並註冊至 Hub
	mockClient := &Client{
		hub:  hub,
		send: make(chan []byte, 256),
	}
	hub.register <- mockClient

	// 等待註冊同步完成
	time.Sleep(50 * time.Millisecond)
	if count := hub.GetClientCount(); count != 1 {
		t.Fatalf("expected client count 1, got %d", count)
	}

	// 構建規範中之 20Hz 遙測 Payload
	testPayload := &TelemetryPayload{
		Type:      "telemetry",
		Timestamp: 1773292400000,
		ChannelID: 101,
		MaxTemp:   92.5,
		MaxTempPoint: Point{
			X: 0.52,
			Y: 0.48,
		},
		Detections: []DetectionPayload{
			{
				Class:      "flame",
				Confidence: 0.91,
				BBox:       [4]float64{0.48, 0.44, 0.08, 0.12},
			},
		},
		AlarmLevel: "FIRE_ALARM",
	}

	// 執行廣播
	if err := hub.Broadcast(testPayload); err != nil {
		t.Fatalf("Broadcast failed: %v", err)
	}

	// 驗證 mockClient 成功自 send 管道接收廣播資料
	select {
	case data := <-mockClient.send:
		var received TelemetryPayload
		if err := json.Unmarshal(data, &received); err != nil {
			t.Fatalf("Unmarshal received json failed: %v", err)
		}

		if received.Type != "telemetry" {
			t.Errorf("expected type 'telemetry', got '%s'", received.Type)
		}
		if received.Timestamp != 1773292400000 {
			t.Errorf("expected timestamp 1773292400000, got %d", received.Timestamp)
		}
		if received.ChannelID != 101 {
			t.Errorf("expected channel_id 101, got %d", received.ChannelID)
		}
		if received.MaxTemp != 92.5 {
			t.Errorf("expected max_temp 92.5, got %f", received.MaxTemp)
		}
		if received.MaxTempPoint.X != 0.52 || received.MaxTempPoint.Y != 0.48 {
			t.Errorf("expected max_temp_point (0.52, 0.48), got (%f, %f)", received.MaxTempPoint.X, received.MaxTempPoint.Y)
		}
		if received.AlarmLevel != "FIRE_ALARM" {
			t.Errorf("expected alarm_level 'FIRE_ALARM', got '%s'", received.AlarmLevel)
		}
		if len(received.Detections) != 1 {
			t.Fatalf("expected 1 detection, got %d", len(received.Detections))
		}
		det := received.Detections[0]
		if det.Class != "flame" || det.Confidence != 0.91 {
			t.Errorf("detection mismatch: %+v", det)
		}
		if det.BBox[0] != 0.48 || det.BBox[1] != 0.44 || det.BBox[2] != 0.08 || det.BBox[3] != 0.12 {
			t.Errorf("bbox mismatch: %+v", det.BBox)
		}

	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for broadcast message in mock client channel")
	}

	// 測試客戶端註銷
	hub.unregister <- mockClient
	time.Sleep(50 * time.Millisecond)
	if count := hub.GetClientCount(); count != 0 {
		t.Fatalf("expected client count 0 after unregister, got %d", count)
	}
}

func TestHub20HzTicker(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	hub := NewHub()
	go hub.Run(ctx)

	mockClient := &Client{
		hub:  hub,
		send: make(chan []byte, 256),
	}
	hub.register <- mockClient
	time.Sleep(30 * time.Millisecond)

	// 啟動 20Hz Ticker
	go hub.Start20HzTelemetryTicker(ctx, 101)

	// 預期在 150ms 內應收到至少 2~3 幀 (20Hz = 每 50ms 一幀)
	receivedFrames := 0
	deadline := time.After(200 * time.Millisecond)

loop:
	for {
		select {
		case <-mockClient.send:
			receivedFrames++
			if receivedFrames >= 2 {
				break loop
			}
		case <-deadline:
			break loop
		}
	}

	if receivedFrames < 2 {
		t.Errorf("expected at least 2 telemetry frames in 200ms at 20Hz, got %d", receivedFrames)
	}
}
