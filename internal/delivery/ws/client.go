/**
 * @file client.go
 * @description WebSocket 客戶端連線生命週期與心跳管理 / WebSocket Client Connection Lifecycle & Heartbeat
 * @description_en Handles WebSocket handshake upgrade, read/write pumps, and ping-pong heartbeat maintenance
 * @description_zh 處理 WebSocket 握手升級、讀寫分流協程 (Pumps) 與 Ping-Pong 雙向心跳保活機制
 */

package ws

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/rs/zerolog/log"
)

// ========================================
// 通訊超時與限制常數 / Timing & Size Constraints
// ========================================

const (
	// writeWait 寫入訊息逾時時間
	writeWait = 10 * time.Second

	// pongWait 接收客戶端 Pong 心跳逾時時間
	pongWait = 60 * time.Second

	// pingPeriod 發送 Ping 心跳週期 (必須小於 pongWait)
	pingPeriod = (pongWait * 9) / 10

	// maxMessageSize 單一接收訊息最大允許位元組數 (512KB)
	maxMessageSize = 512 * 1024
)

// upgrader 定義 HTTP 至 WebSocket 協定升級器
var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// 允許跨來源請求 (CORS)，由外層 Gin 中間件統一進行安全校驗
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// ========================================
// Client 客戶端結構與生命週期 / Client Struct & Lifecycle
// ========================================

// Client 代表單一連線之 WebSocket 客戶端實體
type Client struct {
	hub  *Hub
	conn *websocket.Conn
	send chan []byte
}

// readPump 監聽來自客戶端之連線事件與心跳回應 (Pong)
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	c.conn.SetReadLimit(maxMessageSize)
	_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		_ = c.conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Warn().Err(err).Msg("WebSocket unexpected close error in readPump")
			}
			break
		}
		// 遙測端點為唯讀分發，忽略來自客戶端的上行數據
	}
}

// writePump 依據心跳間隔與發送佇列向客戶端推送數據
func (c *Client) writePump() {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if !ok {
				// Hub 已關閉 send channel
				_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// 即時遙測具有強時效性：若傳送佇列積壓，排空過期幀並僅發送最新一筆
			latestMsg := message
		drainLoop:
			for {
				select {
				case next, more := <-c.send:
					if !more {
						_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
						return
					}
					latestMsg = next
				default:
					break drainLoop
				}
			}

			// 單一 TextMessage 乾淨發送單一 JSON，杜絕黏包
			if err := c.conn.WriteMessage(websocket.TextMessage, latestMsg); err != nil {
				return
			}

		case <-ticker.C:
			// 發送心跳 Ping 封包
			_ = c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ========================================
// HTTP 路由適配器 / HTTP Route Adapter
// ========================================

// ServeWs 處理 /ws/telemetry 路由升級並註冊 Client 至 Hub
func ServeWs(hub *Hub, c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Error().Err(err).Msg("WebSocket upgrade failed")
		return
	}

	client := &Client{
		hub:  hub,
		conn: conn,
		send: make(chan []byte, 256),
	}

	hub.register <- client

	// 於獨立協程啟動讀寫泵
	go client.writePump()
	go client.readPump()
}
