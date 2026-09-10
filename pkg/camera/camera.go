/**
 * @file camera.go
 * @description 相機設備核心抽象介面與數據模型 / Core camera device abstraction interface and data models
 * @description_en Defines generic CameraDevice interface, telemetry frames, and normalization structures
 * @description_zh 定義通用相機設備介面、測溫遙測數據幀與座標歸一化結構體
 */

package camera

import (
	"context"
	"time"
)

// ========================================
// 通道與設備枚舉類型 / Channel & Device Enums
// ========================================

// ChannelType 代表視訊通道類型（可見光或熱成像）
type ChannelType string

const (
	// ChannelTypeVisible 可見光通道
	ChannelTypeVisible ChannelType = "VISIBLE"
	// ChannelTypeThermal 熱成像通道
	ChannelTypeThermal ChannelType = "THERMAL"
)

// ========================================
// 幾何座標模型 / Geometric Coordinate Models
// ========================================

// Point2D 二維空間座標點（歸一化浮點數 0.0 ~ 1.0）
type Point2D struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ========================================
// 設備與通道模型 / Device & Channel Information Models
// ========================================

// ChannelInfo 攝影機單一通道屬性描述
type ChannelInfo struct {
	ChannelID  int         `json:"channel_id"`
	Name       string      `json:"name"`
	Type       ChannelType `json:"type"`
	Resolution string      `json:"resolution"`
	FPS        int         `json:"fps"`
}

// DeviceInfo 設備探測成功後返回的元數據資訊
type DeviceInfo struct {
	Model           string        `json:"model"`
	SerialNumber    string        `json:"serial_number"`
	MACAddress      string        `json:"mac_address"`
	FirmwareVersion string        `json:"firmware_version"`
	Channels        []ChannelInfo `json:"channels"`
}

// CameraConfig 相機連接配置參數
type CameraConfig struct {
	IPAddress string `json:"ip_address"`
	HTTPPort  int    `json:"http_port"`
	RTSPPort  int    `json:"rtsp_port"`
	Username  string `json:"username"`
	Password  string `json:"password"`
	Vendor    string `json:"vendor"`
}

// ========================================
// 測溫遙測數據幀 / Telemetry Frame Definition
// ========================================

// TelemetryFrame 即時測溫數據幀，包含最高溫、最低溫、平均溫與歸一化座標點
type TelemetryFrame struct {
	CameraID        string    `json:"camera_id,omitempty"`
	ChannelID       int       `json:"channel_id"`
	MaxTemp         float64   `json:"max_temp"`
	MinTemp         float64   `json:"min_temp"`
	AvgTemp         float64   `json:"avg_temp"`
	MaxTempPoint    Point2D   `json:"max_temp_point"`
	RegionPoints    []Point2D `json:"region_points,omitempty"`
	TemperatureUnit string    `json:"temperature_unit"`
	Timestamp       time.Time `json:"timestamp"`
	AlertActive     bool      `json:"alert_active"`
}

// ========================================
// 相機設備核心抽象介面 / Camera Device Abstract Interface
// ========================================

// CameraDevice 定義所有廠牌攝影機必須實作的通用驅動介面
type CameraDevice interface {
	// Probe 探測設備網路、連接埠與帳密合法性，並取得設備與通道資訊
	Probe(ctx context.Context) (*DeviceInfo, error)

	// BuildRTSPURL 根據通道編號與碼流類型構建 RTSP 串流連線 URL
	BuildRTSPURL(channelID int, subStream bool) string

	// ParseThermalXML 解析相機 ISAPI 測溫報文 (XML) 為結構化遙測幀
	ParseThermalXML(xmlData []byte) (*TelemetryFrame, error)

	// NormalizeCoordinates 將相機私有座標系數值轉換為 [0.0, 1.0] 全域歸一化浮點座標
	NormalizeCoordinates(rawX, rawY float64) (normX, normY float64)
}
