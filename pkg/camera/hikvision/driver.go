/**
 * @file driver.go
 * @description 海康威視 ISAPI 攝影機驅動實作 / Hikvision ISAPI camera driver implementation
 * @description_en Implements CameraDevice interface for Hikvision ISAPI protocol, HTTP Digest authentication, XML thermometry parser, and coordinate normalization
 * @description_zh 實作海康威視 ISAPI 協議之 CameraDevice 介面，涵蓋 HTTP Digest 認證探測、XML 測溫報文解析與座標歸一化
 */

package hikvision

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/sentinel/sentinel-core/pkg/camera"
)

// ========================================
// 錯誤定義 / Error Definitions
// ========================================

var (
	// ErrCameraAuthFailed 相機 Digest 認證失敗
	ErrCameraAuthFailed = errors.New("camera digest authentication failed: invalid credentials")
	// ErrInvalidXMLFormat XML 格式無效或無法解析
	ErrInvalidXMLFormat = errors.New("invalid thermometry XML format")
	// ErrEmptyPayload 空的測溫報文內容
	ErrEmptyPayload = errors.New("empty payload data")
)

// ========================================
// 海康 ISAPI XML 實體模型 / Hikvision ISAPI XML Models
// ========================================

// ISAPIDeviceInfoXML 海康設備資訊 XML 結構
type ISAPIDeviceInfoXML struct {
	XMLName         xml.Name `xml:"DeviceInfo"`
	DeviceName      string   `xml:"deviceName"`
	DeviceID        string   `xml:"deviceID"`
	Model           string   `xml:"model"`
	SerialNumber    string   `xml:"serialNumber"`
	MACAddress      string   `xml:"macAddress"`
	FirmwareVersion string   `xml:"firmwareVersion"`
}

// PointXML 海康私有座標點 (0~1000)
type PointXML struct {
	PositionX float64 `xml:"positionX"`
	PositionY float64 `xml:"positionY"`
}

// RegionCoordinatesListXML 區域座標串列
type RegionCoordinatesListXML struct {
	Coordinates []PointXML `xml:"RegionCoordinates"`
}

// ThermometryXML 測溫核心數據 XML 結構
type ThermometryXML struct {
	XMLName             xml.Name                  `xml:"Thermometry"`
	MaxTemperature      float64                   `xml:"maxTemperature"`
	MinTemperature      float64                   `xml:"minTemperature"`
	AverageTemperature  float64                   `xml:"averageTemperature"`
	TemperatureUnit     string                    `xml:"temperatureUnit"`
	TargetDistance      float64                   `xml:"targetDistance"`
	Emissivity          float64                   `xml:"emissivity"`
	HighestPoint        PointXML                  `xml:"HighestPoint"`
	LowestPoint         PointXML                  `xml:"LowestPoint"`
	RegionCoordinates   *RegionCoordinatesListXML `xml:"RegionCoordinatesList"`
}

// EventNotificationAlertXML 海康主動告警報文 XML 結構
type EventNotificationAlertXML struct {
	XMLName          xml.Name        `xml:"EventNotificationAlert"`
	Version          string          `xml:"version,attr"`
	IPAddress        string          `xml:"ipAddress"`
	PortNo           int             `xml:"portNo"`
	Protocol         string          `xml:"protocol"`
	MACAddress       string          `xml:"macAddress"`
	ChannelID        int             `xml:"channelID"`
	DateTime         string          `xml:"dateTime"`
	ActivePostCount  int             `xml:"activePostCount"`
	EventType        string          `xml:"eventType"`
	EventState       string          `xml:"eventState"`
	EventDescription string          `xml:"eventDescription"`
	Thermometry      *ThermometryXML `xml:"Thermometry"`
}

// ========================================
// 驅動結構體與建構函式 / Driver Structure & Constructor
// ========================================

// HikvisionDriver 海康威視 ISAPI 驅動實作
type HikvisionDriver struct {
	config     camera.CameraConfig
	httpClient *http.Client
}

// NewHikvisionDriver 建立海康威視驅動實例
func NewHikvisionDriver(cfg camera.CameraConfig, client ...*http.Client) *HikvisionDriver {
	var c *http.Client
	if len(client) > 0 && client[0] != nil {
		c = client[0]
	} else {
		c = &http.Client{
			Timeout: 10 * time.Second,
		}
	}

	return &HikvisionDriver{
		config:     cfg,
		httpClient: c,
	}
}

// ========================================
// 相機設備介面實作 / CameraDevice Interface Implementation
// ========================================

// Probe 探測設備網路、連接埠與帳密合法性，並取得設備與通道資訊
func (d *HikvisionDriver) Probe(ctx context.Context) (*camera.DeviceInfo, error) {
	apiPath := "/ISAPI/System/deviceInfo"
	endpoint := fmt.Sprintf("http://%s:%d%s", d.config.IPAddress, d.config.HTTPPort, apiPath)

	bodyBytes, err := d.doDigestGet(ctx, endpoint, apiPath)
	if err != nil {
		return nil, fmt.Errorf("probe failed for %s: %w", endpoint, err)
	}

	var devInfoXML ISAPIDeviceInfoXML
	if err := xml.Unmarshal(bodyBytes, &devInfoXML); err != nil {
		return nil, fmt.Errorf("failed to unmarshal device info XML: %w", err)
	}

	model := devInfoXML.Model
	if model == "" {
		model = "TPV-IASW-M3-D"
	}
	serialNumber := devInfoXML.SerialNumber
	macAddress := devInfoXML.MACAddress
	firmwareVersion := devInfoXML.FirmwareVersion

	// 構建雙光標準通道清單（依據 SPEC 3.2 API-CAM-01）
	channels := []camera.ChannelInfo{
		{
			ChannelID:  101,
			Name:       "Visible Main",
			Type:       camera.ChannelTypeVisible,
			Resolution: "2688x1520",
			FPS:        30,
		},
		{
			ChannelID:  102,
			Name:       "Visible Sub",
			Type:       camera.ChannelTypeVisible,
			Resolution: "704x480",
			FPS:        30,
		},
		{
			ChannelID:  201,
			Name:       "Thermal Main",
			Type:       camera.ChannelTypeThermal,
			Resolution: "1280x720",
			FPS:        25,
		},
		{
			ChannelID:  202,
			Name:       "Thermal Sub",
			Type:       camera.ChannelTypeThermal,
			Resolution: "320x240",
			FPS:        25,
		},
	}

	return &camera.DeviceInfo{
		Model:           model,
		SerialNumber:    serialNumber,
		MACAddress:      macAddress,
		FirmwareVersion: firmwareVersion,
		Channels:        channels,
	}, nil
}

// BuildRTSPURL 根據通道編號與碼流類型構建 RTSP 串流連線 URL
func (d *HikvisionDriver) BuildRTSPURL(channelID int, subStream bool) string {
	actualChannel := channelID
	if subStream {
		if channelID%100 == 1 {
			actualChannel = channelID + 1
		}
	}

	port := d.config.RTSPPort
	if port == 0 {
		port = 554
	}

	encodedUser := url.QueryEscape(d.config.Username)
	encodedPass := url.QueryEscape(d.config.Password)

	return fmt.Sprintf("rtsp://%s:%s@%s:%d/Streaming/Channels/%d",
		encodedUser,
		encodedPass,
		d.config.IPAddress,
		port,
		actualChannel,
	)
}

// ParseThermalXML 解析相機 ISAPI 測溫報文 (XML) 為結構化遙測幀
func (d *HikvisionDriver) ParseThermalXML(xmlData []byte) (*camera.TelemetryFrame, error) {
	trimmed := bytes.TrimSpace(xmlData)
	if len(trimmed) == 0 {
		return nil, ErrEmptyPayload
	}

	// 情況 1：外層為 <EventNotificationAlert>
	if bytes.Contains(trimmed, []byte("<EventNotificationAlert")) {
		var alert EventNotificationAlertXML
		if err := xml.Unmarshal(trimmed, &alert); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidXMLFormat, err)
		}

		if alert.Thermometry == nil {
			return nil, fmt.Errorf("%w: missing Thermometry node in EventNotificationAlert", ErrInvalidXMLFormat)
		}

		return d.buildFrameFromThermometry(alert.Thermometry, alert.ChannelID, alert.DateTime, alert.EventState == "active")
	}

	// 情況 2：根節點直接為 <Thermometry>
	if bytes.Contains(trimmed, []byte("<Thermometry")) {
		var therm ThermometryXML
		if err := xml.Unmarshal(trimmed, &therm); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidXMLFormat, err)
		}

		return d.buildFrameFromThermometry(&therm, 201, "", true)
	}

	return nil, fmt.Errorf("%w: unrecognized root element", ErrInvalidXMLFormat)
}

// NormalizeCoordinates 將海康私有座標系 [0, 1000] 轉換為 [0.0, 1.0] 全域歸一化浮點座標
func (d *HikvisionDriver) NormalizeCoordinates(rawX, rawY float64) (normX, normY float64) {
	normX = math.Max(0.0, math.Min(1.0, rawX/1000.0))
	normY = math.Max(0.0, math.Min(1.0, rawY/1000.0))
	return normX, normY
}

// ========================================
// 內部輔助函數 / Internal Helper Functions
// ========================================

// buildFrameFromThermometry 從 ThermometryXML 轉換為標準 TelemetryFrame
func (d *HikvisionDriver) buildFrameFromThermometry(
	therm *ThermometryXML,
	channelID int,
	dateTimeStr string,
	alertActive bool,
) (*camera.TelemetryFrame, error) {
	normX, normY := d.NormalizeCoordinates(therm.HighestPoint.PositionX, therm.HighestPoint.PositionY)

	timestamp := time.Now().UTC()
	if dateTimeStr != "" {
		if parsedTime, err := time.Parse(time.RFC3339, dateTimeStr); err == nil {
			timestamp = parsedTime
		} else if parsedTime, err := time.Parse("2006-01-02T15:04:05", dateTimeStr); err == nil {
			timestamp = parsedTime
		}
	}

	unit := therm.TemperatureUnit
	if unit == "" {
		unit = "celsius"
	}

	var regionPoints []camera.Point2D
	if therm.RegionCoordinates != nil && len(therm.RegionCoordinates.Coordinates) > 0 {
		regionPoints = make([]camera.Point2D, 0, len(therm.RegionCoordinates.Coordinates))
		for _, pt := range therm.RegionCoordinates.Coordinates {
			px, py := d.NormalizeCoordinates(pt.PositionX, pt.PositionY)
			regionPoints = append(regionPoints, camera.Point2D{X: px, Y: py})
		}
	}

	return &camera.TelemetryFrame{
		ChannelID:       channelID,
		MaxTemp:         therm.MaxTemperature,
		MinTemp:         therm.MinTemperature,
		AvgTemp:         therm.AverageTemperature,
		MaxTempPoint:    camera.Point2D{X: normX, Y: normY},
		RegionPoints:    regionPoints,
		TemperatureUnit: unit,
		Timestamp:       timestamp,
		AlertActive:     alertActive,
	}, nil
}

// doDigestGet 執行具備 HTTP Digest 認證之 GET 請求
func (d *HikvisionDriver) doDigestGet(ctx context.Context, reqURL, uri string) ([]byte, error) {
	// 第 1 次請求（未帶憑證，預期獲取 401 Unauthorized 及 WWW-Authenticate Header）
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusOK {
		return io.ReadAll(resp.Body)
	}

	if resp.StatusCode != http.StatusUnauthorized {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	authHeader := resp.Header.Get("WWW-Authenticate")
	if authHeader == "" || !strings.HasPrefix(strings.ToLower(authHeader), "digest") {
		return nil, ErrCameraAuthFailed
	}

	// 解析 Digest Challenge
	digestParams := parseDigestChallenge(authHeader)
	realm := digestParams["realm"]
	nonce := digestParams["nonce"]
	qop := digestParams["qop"]
	algorithm := digestParams["algorithm"]

	if realm == "" || nonce == "" {
		return nil, fmt.Errorf("%w: missing realm or nonce in challenge", ErrCameraAuthFailed)
	}

	// 計算 Digest Response (RFC 2617 / RFC 7616)
	ha1 := md5Hex(fmt.Sprintf("%s:%s:%s", d.config.Username, realm, d.config.Password))
	ha2 := md5Hex(fmt.Sprintf("%s:%s", http.MethodGet, uri))

	var authVal string
	nc := "00000001"
	cnonce := generateCNonce()

	if strings.Contains(strings.ToLower(qop), "auth") {
		response := md5Hex(fmt.Sprintf("%s:%s:%s:%s:auth:%s", ha1, nonce, nc, cnonce, ha2))
		authVal = fmt.Sprintf(
			`Digest username="%s", realm="%s", nonce="%s", uri="%s", qop=auth, nc=%s, cnonce="%s", response="%s"`,
			d.config.Username, realm, nonce, uri, nc, cnonce, response,
		)
	} else {
		response := md5Hex(fmt.Sprintf("%s:%s:%s", ha1, nonce, ha2))
		authVal = fmt.Sprintf(
			`Digest username="%s", realm="%s", nonce="%s", uri="%s", response="%s"`,
			d.config.Username, realm, nonce, uri, response,
		)
	}

	if algorithm != "" {
		authVal += fmt.Sprintf(`, algorithm="%s"`, algorithm)
	}

	// 第 2 次請求（帶有 Authorization: Digest）
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	req2.Header.Set("Authorization", authVal)

	resp2, err := d.httpClient.Do(req2)
	if err != nil {
		return nil, err
	}
	defer resp2.Body.Close()

	if resp2.StatusCode == http.StatusUnauthorized {
		return nil, ErrCameraAuthFailed
	}

	if resp2.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("authenticated request failed with status: %d", resp2.StatusCode)
	}

	return io.ReadAll(resp2.Body)
}

// parseDigestChallenge 解析 WWW-Authenticate 標頭之鍵值對
func parseDigestChallenge(header string) map[string]string {
	result := make(map[string]string)
	trimmed := strings.TrimPrefix(header, "Digest ")
	trimmed = strings.TrimPrefix(trimmed, "digest ")

	parts := strings.Split(trimmed, ",")
	for _, part := range parts {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) == 2 {
			key := strings.ToLower(strings.TrimSpace(kv[0]))
			val := strings.Trim(strings.TrimSpace(kv[1]), `"`)
			result[key] = val
		}
	}
	return result
}

// md5Hex 計算字串的 MD5 哈希並回傳 16 進位字串
func md5Hex(data string) string {
	hash := md5.Sum([]byte(data))
	return hex.EncodeToString(hash[:])
}

// generateCNonce 產生隨機 Client Nonce
func generateCNonce() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b)
}
