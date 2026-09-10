/**
 * @file driver_test.go
 * @description 海康威視驅動單元測試 / Hikvision Driver Unit Tests
 * @description_en Tests ISAPI HTTP Digest authentication, XML thermometry parsing, and coordinate normalization
 * @description_zh 測試 ISAPI HTTP Digest 認證探測、XML 測溫報文解析與座標歸一化功能
 */

package hikvision

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/sentinel/sentinel-core/pkg/camera"
)

// ========================================
// 座標歸一化測試 / Coordinate Normalization Tests
// ========================================

func TestCoordinateNormalization(t *testing.T) {
	TestNormalizeCoordinates(t)
}

func TestNormalizeCoordinates(t *testing.T) {
	driver := NewHikvisionDriver(camera.CameraConfig{})

	tests := []struct {
		name     string
		rawX     float64
		rawY     float64
		expectedX float64
		expectedY float64
	}{
		{"Origin", 0, 0, 0.0, 0.0},
		{"Center", 500, 500, 0.5, 0.5},
		{"Maximum", 1000, 1000, 1.0, 1.0},
		{"Arbitrary", 452, 628, 0.452, 0.628},
		{"Negative Clamp", -10, -50, 0.0, 0.0},
		{"Overbound Clamp", 1200, 1500, 1.0, 1.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := driver.NormalizeCoordinates(tc.rawX, tc.rawY)
			if x != tc.expectedX || y != tc.expectedY {
				t.Errorf("NormalizeCoordinates(%.1f, %.1f) = (%.3f, %.3f), expected (%.3f, %.3f)",
					tc.rawX, tc.rawY, x, y, tc.expectedX, tc.expectedY)
			}
		})
	}
}

// ========================================
// XML 測溫解析測試 / XML Thermometry Parsing Tests
// ========================================

func TestParseThermalXML(t *testing.T) {
	t.Run("EventNotificationAlert", func(t *testing.T) {
		TestParseThermalXML_EventNotificationAlert(t)
	})
	t.Run("DirectThermometry", func(t *testing.T) {
		TestParseThermalXML_DirectThermometry(t)
	})
}

func TestParseThermalXML_EventNotificationAlert(t *testing.T) {
	driver := NewHikvisionDriver(camera.CameraConfig{})

	xmlSample := `<?xml version="1.0" encoding="UTF-8"?>
<EventNotificationAlert version="2.0" xmlns="http://www.hikvision.com/ver20/XMLSchema">
  <ipAddress>192.168.18.64</ipAddress>
  <portNo>80</portNo>
  <protocol>HTTP</protocol>
  <macAddress>1c:6e:e6:01:4d:c5</macAddress>
  <channelID>201</channelID>
  <dateTime>2026-09-10T14:30:22+08:00</dateTime>
  <activePostCount>1</activePostCount>
  <eventType>thermometry</eventType>
  <eventState>active</eventState>
  <eventDescription>Thermometry Alarm</eventDescription>
  <Thermometry>
    <maxTemperature>85.4</maxTemperature>
    <minTemperature>24.1</minTemperature>
    <averageTemperature>36.8</averageTemperature>
    <temperatureUnit>celsius</temperatureUnit>
    <targetDistance>10.0</targetDistance>
    <emissivity>0.95</emissivity>
    <HighestPoint>
      <positionX>452</positionX>
      <positionY>628</positionY>
    </HighestPoint>
    <RegionCoordinatesList>
      <RegionCoordinates>
        <positionX>300</positionX>
        <positionY>400</positionY>
      </RegionCoordinates>
      <RegionCoordinates>
        <positionX>600</positionX>
        <positionY>400</positionY>
      </RegionCoordinates>
    </RegionCoordinatesList>
  </Thermometry>
</EventNotificationAlert>`

	frame, err := driver.ParseThermalXML([]byte(xmlSample))
	if err != nil {
		t.Fatalf("unexpected error parsing EventNotificationAlert: %v", err)
	}

	if frame.ChannelID != 201 {
		t.Errorf("expected ChannelID=201, got %d", frame.ChannelID)
	}
	if frame.MaxTemp != 85.4 {
		t.Errorf("expected MaxTemp=85.4, got %f", frame.MaxTemp)
	}
	if frame.MinTemp != 24.1 {
		t.Errorf("expected MinTemp=24.1, got %f", frame.MinTemp)
	}
	if frame.AvgTemp != 36.8 {
		t.Errorf("expected AvgTemp=36.8, got %f", frame.AvgTemp)
	}
	if frame.MaxTempPoint.X != 0.452 || frame.MaxTempPoint.Y != 0.628 {
		t.Errorf("expected MaxTempPoint=(0.452, 0.628), got (%.3f, %.3f)",
			frame.MaxTempPoint.X, frame.MaxTempPoint.Y)
	}
	if len(frame.RegionPoints) != 2 {
		t.Fatalf("expected 2 region points, got %d", len(frame.RegionPoints))
	}
	if frame.RegionPoints[0].X != 0.3 || frame.RegionPoints[0].Y != 0.4 {
		t.Errorf("expected regionPoint[0]=(0.3, 0.4), got (%.1f, %.1f)",
			frame.RegionPoints[0].X, frame.RegionPoints[0].Y)
	}
	if !frame.AlertActive {
		t.Errorf("expected AlertActive=true, got false")
	}
}

func TestParseThermalXML_DirectThermometry(t *testing.T) {
	driver := NewHikvisionDriver(camera.CameraConfig{})

	xmlSample := `<?xml version="1.0" encoding="UTF-8"?>
<Thermometry version="2.0" xmlns="http://www.hikvision.com/ver20/XMLSchema">
  <maxTemperature>105.2</maxTemperature>
  <minTemperature>28.0</minTemperature>
  <averageTemperature>42.5</averageTemperature>
  <temperatureUnit>celsius</temperatureUnit>
  <HighestPoint>
    <positionX>800</positionX>
    <positionY>250</positionY>
  </HighestPoint>
</Thermometry>`

	frame, err := driver.ParseThermalXML([]byte(xmlSample))
	if err != nil {
		t.Fatalf("unexpected error parsing direct Thermometry: %v", err)
	}

	if frame.MaxTemp != 105.2 {
		t.Errorf("expected MaxTemp=105.2, got %f", frame.MaxTemp)
	}
	if frame.MaxTempPoint.X != 0.8 || frame.MaxTempPoint.Y != 0.25 {
		t.Errorf("expected MaxTempPoint=(0.8, 0.25), got (%.2f, %.2f)",
			frame.MaxTempPoint.X, frame.MaxTempPoint.Y)
	}
}

// ========================================
// RTSP URL 構建測試 / RTSP URL Builder Tests
// ========================================

func TestBuildRTSPURL(t *testing.T) {
	cfg := camera.CameraConfig{
		IPAddress: "192.168.1.100",
		RTSPPort:  554,
		Username:  "admin",
		Password:  "pass@123",
	}
	driver := NewHikvisionDriver(cfg)

	// 主碼流 101
	mainURL := driver.BuildRTSPURL(101, false)
	expectedMain := "rtsp://admin:pass%40123@192.168.1.100:554/Streaming/Channels/101"
	if mainURL != expectedMain {
		t.Errorf("expected %s, got %s", expectedMain, mainURL)
	}

	// 子碼流 101 -> 102
	subURL := driver.BuildRTSPURL(101, true)
	expectedSub := "rtsp://admin:pass%40123@192.168.1.100:554/Streaming/Channels/102"
	if subURL != expectedSub {
		t.Errorf("expected %s, got %s", expectedSub, subURL)
	}
}

// ========================================
// HTTP Digest 認證探測測試 / HTTP Digest Probe Tests
// ========================================

type mockRoundTripper func(req *http.Request) (*http.Response, error)

func (m mockRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return m(req)
}

func TestProbeWithDigestAuth(t *testing.T) {
	realm := "IP Camera (TPV-IASW)"
	nonce := "49e48c1e8a4a2b9"
	username := "admin"
	password := "Secret123!"

	mockClient := &http.Client{
		Transport: mockRoundTripper(func(req *http.Request) (*http.Response, error) {
			if req.URL.Path != "/ISAPI/System/deviceInfo" {
				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader("404 not found")),
					Header:     make(http.Header),
				}, nil
			}

			authHeader := req.Header.Get("Authorization")
			if authHeader == "" {
				h := make(http.Header)
				h.Set("WWW-Authenticate", fmt.Sprintf(`Digest realm="%s", nonce="%s", qop="auth"`, realm, nonce))
				return &http.Response{
					StatusCode: http.StatusUnauthorized,
					Body:       io.NopCloser(strings.NewReader("Unauthorized")),
					Header:     h,
				}, nil
			}

			// 驗證 Digest
			if !strings.Contains(authHeader, username) || !strings.Contains(authHeader, realm) {
				return &http.Response{
					StatusCode: http.StatusUnauthorized,
					Body:       io.NopCloser(strings.NewReader("Unauthorized")),
					Header:     make(http.Header),
				}, nil
			}

			// 認證成功，回傳 DeviceInfo XML
			xmlResponse := `<?xml version="1.0" encoding="UTF-8"?>
<DeviceInfo version="2.0" xmlns="http://www.hikvision.com/ver20/XMLSchema">
  <deviceName>IP CAMERA</deviceName>
  <deviceID>88</deviceID>
  <model>TPV-IASW-M3-D</model>
  <serialNumber>TPV-IASW-M3-D20250222ACWREA3793844</serialNumber>
  <macAddress>1c:6e:e6:01:4d:c5</macAddress>
  <firmwareVersion>V5.5.98</firmwareVersion>
</DeviceInfo>`
			h := make(http.Header)
			h.Set("Content-Type", "application/xml")
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader(xmlResponse)),
				Header:     h,
			}, nil
		}),
	}

	cfg := camera.CameraConfig{
		IPAddress: "192.168.18.64",
		HTTPPort:  80,
		Username:  username,
		Password:  password,
	}
	driver := NewHikvisionDriver(cfg, mockClient)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	devInfo, err := driver.Probe(ctx)
	if err != nil {
		t.Fatalf("Probe failed: %v", err)
	}

	if devInfo.Model != "TPV-IASW-M3-D" {
		t.Errorf("expected model TPV-IASW-M3-D, got %s", devInfo.Model)
	}
	if devInfo.SerialNumber != "TPV-IASW-M3-D20250222ACWREA3793844" {
		t.Errorf("expected serialNumber TPV-IASW-M3-D20250222ACWREA3793844, got %s", devInfo.SerialNumber)
	}
	if len(devInfo.Channels) != 4 {
		t.Errorf("expected 4 channels, got %d", len(devInfo.Channels))
	}
}
