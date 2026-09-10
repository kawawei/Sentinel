/**
 * @file hub.go
 * @description WebSocket 即時遙測廣播中心 / WebSocket Real-time Telemetry Broadcast Hub
 * @description_en Manages active WebSocket client connection pool, 20Hz telemetry broadcast pipeline, and heartbeats
 * @description_zh 管理活躍 WebSocket 客戶端連線池、20Hz 遙測廣播管道與安全並發分發機制
 */

package ws

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog/log"
)

// ========================================
// 廣播資料負載契約 / Broadcast Payload Contract
// ========================================

// Point 二維座標
type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// DetectionPayload 偵測目標負載
type DetectionPayload struct {
	Class      string     `json:"class"`      // 類別: flame, smoke 等
	Confidence float64    `json:"confidence"` // 置信度
	BBox       [4]float64 `json:"bbox"`       // [x, y, w, h] 歸一化座標
}

// TelemetryPayload 20Hz 遙測廣播資料協定
type TelemetryPayload struct {
	Type         string             `json:"type"`                // 固定為 "telemetry"
	Timestamp    int64              `json:"timestamp"`           // 毫秒時間戳
	ChannelID    uint32             `json:"channel_id"`          // 攝影機通道 ID
	MaxTemp      float64            `json:"max_temp"`            // 最高溫 (°C)
	MinTemp      float64            `json:"min_temp,omitempty"`  // 最低溫 (°C)
	AvgTemp      float64            `json:"avg_temp,omitempty"`  // 平均溫 (°C)
	MaxTempPoint        Point              `json:"max_temp_point"`         // 熱成像最高溫座標
	MaxTempPointVisible Point              `json:"max_temp_point_visible"` // 映射至可見光畫面之最高溫座標
	Detections          []DetectionPayload `json:"detections"`             // AI 辨識框
	AlarmLevel          string             `json:"alarm_level"`            // FIRE_ALARM, SUPERVISORY, NORMAL
}

// ========================================
// Hub 連線池與排程器 / Hub Pool & Scheduler
// ========================================

// Hub 管理所有連線之 Client 與廣播管道
type Hub struct {
	mu         sync.RWMutex
	clients    map[*Client]bool
	broadcast  chan []byte
	register   chan *Client
	unregister chan *Client
	clientNum  int64
	closed     atomic.Bool
}

// NewHub 建立 WebSocket 廣播中心實例
func NewHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte, 512),
		register:   make(chan *Client, 64),
		unregister: make(chan *Client, 64),
	}
}

// Run 啟動 Hub 核心事件循環
func (h *Hub) Run(ctx context.Context) {
	log.Info().Msg("WebSocket Telemetry Hub started")
	defer log.Info().Msg("WebSocket Telemetry Hub stopped")

	for {
		select {
		case <-ctx.Done():
			h.closed.Store(true)
			h.mu.Lock()
			for client := range h.clients {
				close(client.send)
				if client.conn != nil {
					client.conn.Close()
				}
				delete(h.clients, client)
			}
			h.mu.Unlock()
			return

		case client := <-h.register:
			h.mu.Lock()
			h.clients[client] = true
			atomic.AddInt64(&h.clientNum, 1)
			h.mu.Unlock()
			log.Debug().
				Int64("total_clients", atomic.LoadInt64(&h.clientNum)).
				Msg("WebSocket client registered")

		case client := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				atomic.AddInt64(&h.clientNum, -1)
			}
			h.mu.Unlock()
			log.Debug().
				Int64("total_clients", atomic.LoadInt64(&h.clientNum)).
				Msg("WebSocket client unregistered")

		case message := <-h.broadcast:
			h.mu.RLock()
			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					// 客戶端緩衝已滿，標記異常並關閉
					go func(c *Client) {
						h.unregister <- c
					}(client)
				}
			}
			h.mu.RUnlock()
		}
	}
}

// Broadcast 發布遙測數據至廣播通道
func (h *Hub) Broadcast(payload *TelemetryPayload) error {
	if h.closed.Load() {
		return nil
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	select {
	case h.broadcast <- data:
	default:
		// 廣播隊列暫時滿載，跳過該幀以保證低延遲 (20Hz 即時性原則)
		log.Warn().Msg("WebSocket broadcast buffer full, frame skipped")
	}
	return nil
}

// BroadcastRaw 直接發布已序列化之二進位/JSON 訊息
func (h *Hub) BroadcastRaw(data []byte) {
	if h.closed.Load() {
		return
	}
	select {
	case h.broadcast <- data:
	default:
	}
}

// GetClientCount 取得目前連線客戶端總數
func (h *Hub) GetClientCount() int {
	return int(atomic.LoadInt64(&h.clientNum))
}

// Start20HzTelemetryTicker 啟動 20Hz (50ms) 遙測心跳廣播發射器 (若無外部推流時之保活/模擬流)
func (h *Hub) Start20HzTelemetryTicker(ctx context.Context, channelID uint32) {
	ticker := time.NewTicker(50 * time.Millisecond) // 20Hz = 1000ms / 20 = 50ms
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case t := <-ticker.C:
			// 若目前無客戶端監聽，節省運算資源
			if h.GetClientCount() == 0 {
				continue
			}

			payload := &TelemetryPayload{
				Type:      "telemetry",
				Timestamp: t.UnixMilli(),
				ChannelID: channelID,
				MaxTemp:   28.5,
				MaxTempPoint: Point{
					X: 0.50,
					Y: 0.50,
				},
				Detections: []DetectionPayload{},
				AlarmLevel: "NORMAL",
			}
			_ = h.Broadcast(payload)
		}
	}
}
