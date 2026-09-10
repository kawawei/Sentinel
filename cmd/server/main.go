/**
 * @file main.go
 * @description Sentinel 核心引擎與後端伺服器入口點 / Sentinel Core Engine & Backend Server Entry Point
 * @description_en Initializes Gin RESTful engine, zerolog structured logging, /healthz and /api/v1/version endpoints with graceful shutdown
 * @description_zh 初始化 Gin RESTful 引擎、zerolog 結構化日誌、/healthz 存活探針與 /api/v1/version 端點，並實作平滑關機
 */

package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/sentinel/sentinel-core/internal/delivery/ws"
	"github.com/sentinel/sentinel-core/internal/domain/service"
	"github.com/sentinel/sentinel-core/internal/usecase/alarm"
	"github.com/sentinel/sentinel-core/pkg/camera"
	"github.com/sentinel/sentinel-core/pkg/camera/hikvision"
)

// ========================================
// 系統版本常數 / System Version Constants
// ========================================

const (
	// AppVersion 系統版本號
	AppVersion = "v1.0.2"
	// AppName 服務識別名稱
	AppName = "sentinel-core"
	// DefaultPort 預設監聽連接埠
	DefaultPort = "8080"
)

func main() {
	// ========================================
	// 結構化日誌初始化 / Logger Initialization
	// ========================================
	zerolog.TimeFieldFormat = time.RFC3339Nano

	// 若未指定生產環境 JSON 模式，預設使用終端彩色格式
	if os.Getenv("APP_ENV") != "production" {
		log.Logger = log.Output(zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: "2006-01-02 15:04:05.000",
		})
	}

	log.Info().
		Str("app", AppName).
		Str("version", AppVersion).
		Str("go_version", runtime.Version()).
		Str("os", runtime.GOOS).
		Str("arch", runtime.GOARCH).
		Msg("Initializing Sentinel Core Server...")

	// ========================================
	// WebSocket 遙測中心初始化 / WebSocket Hub Setup
	// ========================================
	hubCtx, hubCancel := context.WithCancel(context.Background())
	defer hubCancel()

	wsHub := ws.NewHub()
	go wsHub.Run(hubCtx)

	// 初始化雙光時空融合與遙測編排器
	telemetryOrch := alarm.NewTelemetryOrchestrator(wsHub, 101)
	go telemetryOrch.Start(hubCtx)

	// ========================================
	// 實體相機 ISAPI 即時測溫採集器啟動 / Hikvision Thermal Telemetry Collector
	// ========================================
	cameraIP := os.Getenv("CAMERA_IP")
	if cameraIP == "" {
		cameraIP = "192.168.18.64"
	}
	cameraUser := os.Getenv("CAMERA_USERNAME")
	if cameraUser == "" {
		cameraUser = "admin"
	}
	cameraPass := os.Getenv("CAMERA_PASSWORD")
	if cameraPass == "" {
		cameraPass = "<CAMERA_PASSWORD>"
	}

	collectorCfg := hikvision.CollectorConfig{
		CameraConfig: camera.CameraConfig{
			IPAddress: cameraIP,
			HTTPPort:  80,
			RTSPPort:  554,
			Username:  cameraUser,
			Password:  cameraPass,
			Vendor:    "hikvision",
		},
		PollInterval:  500 * time.Millisecond,
		TargetChannel: 201,
	}
	thermalCollector := hikvision.NewThermalCollector(collectorCfg, telemetryOrch)
	go thermalCollector.Start(hubCtx)

	// ========================================
	// Gin 引擎配置與路由初始化 / Gin Engine & Router Setup
	// ========================================
	router := setupRouter(wsHub, telemetryOrch)

	// ========================================
	// HTTP 伺服器啟動與平滑關機 / Server Startup & Graceful Shutdown
	// ========================================
	port := os.Getenv("PORT")
	if port == "" {
		port = DefaultPort
	}
	serverAddr := ":" + port

	srv := &http.Server{
		Addr:              serverAddr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// 於獨立協程啟動監聽
	go func() {
		log.Info().Str("addr", serverAddr).Msg("Sentinel Core HTTP Server listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("Server listen and serve failed")
		}
	}()

	// 監聽作業系統中斷信號 (SIGINT / SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Info().Str("signal", sig.String()).Msg("Shutdown signal received, shutting down gracefully...")

	// 停止 WebSocket 廣播 Hub
	hubCancel()

	// 5 秒超時強制關閉 HTTP 伺服器
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	} else {
		log.Info().Msg("Server exited successfully")
	}
}

// zerologMiddleware 整合 Gin 請求日誌至 zerolog
func zerologMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		raw := c.Request.URL.RawQuery

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()
		clientIP := c.ClientIP()
		method := c.Request.Method

		if raw != "" {
			path = path + "?" + raw
		}

		event := log.Info()
		if status >= 400 && status < 500 {
			event = log.Warn()
		} else if status >= 500 {
			event = log.Error()
		}

		event.
			Str("method", method).
			Str("path", path).
			Int("status", status).
			Str("client_ip", clientIP).
			Dur("latency", latency).
			Msg("HTTP Request")
	}
}

// AIDetectionRequest 接收 Python AI 服務推播請求
type AIDetectionRequest struct {
	CameraID   string                 `json:"camera_id"`
	Timestamp  int64                  `json:"timestamp"`
	Detections []service.YOLODetection `json:"detections"`
}

// ThermalTelemetryRequest 接收測溫數據請求
type ThermalTelemetryRequest struct {
	CameraID uint32               `json:"camera_id"`
	Thermal  service.ThermalFrame `json:"thermal"`
}

// setupRouter 構建並配置 Gin 路由引擎
func setupRouter(wsHub *ws.Hub, orch *alarm.TelemetryOrchestrator) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	router.Use(zerologMiddleware())
	router.Use(gin.Recovery())

	// 存活探針 (Liveness Probe - 支援 GET 與 HEAD 以適配 Docker healthcheck)
	healthHandler := func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":    "UP",
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		})
	}
	router.GET("/healthz", healthHandler)
	router.HEAD("/healthz", healthHandler)

	// WebSocket 20Hz 遙測即時推播端點
	if wsHub != nil {
		router.GET("/ws/telemetry", func(c *gin.Context) {
			ws.ServeWs(wsHub, c)
		})
	}

	// 系統版本資訊端點
	v1Group := router.Group("/api/v1")
	{
		v1Group.GET("/version", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"app_name":   AppName,
				"version":    AppVersion,
				"go_version": runtime.Version(),
				"os":         runtime.GOOS,
				"arch":       runtime.GOARCH,
				"timestamp":  time.Now().UTC().Format(time.RFC3339),
			})
		})

		// 內部微服務 IPC 遙測接入端點
		internal := v1Group.Group("/internal")
		{
			// 接收 Python AI 原生推論結果
			internal.POST("/ai-telemetry", func(c *gin.Context) {
				var req AIDetectionRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				if orch != nil {
					orch.IngestAIDetections(req.Detections)
				}
				c.JSON(http.StatusOK, gin.H{"status": "ACK", "received": len(req.Detections)})
			})

			// 接收相機熱成像測溫數據
			internal.POST("/thermal-telemetry", func(c *gin.Context) {
				var req ThermalTelemetryRequest
				if err := c.ShouldBindJSON(&req); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
					return
				}
				if orch != nil {
					orch.IngestThermalTelemetry(req.Thermal)
				}
				c.JSON(http.StatusOK, gin.H{"status": "ACK", "max_temp": req.Thermal.MaxTemp})
			})
		}
	}

	return router
}
