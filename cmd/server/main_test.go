/**
 * @file main_test.go
 * @description 核心服務路由與健康檢查端點單元測試 / Core Server Router & Healthcheck Endpoints Unit Tests
 * @description_en Tests /healthz and /api/v1/version HTTP responses
 * @description_zh 測試 /healthz 存活探針與 /api/v1/version 系統版本端點之 HTTP 響應
 */

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ========================================
// 存活探針測試 / Healthcheck Liveness Probe Tests
// ========================================

func TestHealthzEndpoint(t *testing.T) {
	router := setupRouter(nil, nil)

	req, _ := http.NewRequest(http.MethodGet, "/healthz", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if resp["status"] != "UP" {
		t.Errorf("expected status UP, got %s", resp["status"])
	}

	if resp["timestamp"] == "" {
		t.Errorf("expected non-empty timestamp")
	}
}

// ========================================
// 系統版本資訊測試 / Version Info Endpoint Tests
// ========================================

func TestVersionEndpoint(t *testing.T) {
	router := setupRouter(nil, nil)

	req, _ := http.NewRequest(http.MethodGet, "/api/v1/version", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var resp map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response body: %v", err)
	}

	if resp["version"] != AppVersion {
		t.Errorf("expected version %s, got %s", AppVersion, resp["version"])
	}

	if resp["app_name"] != AppName {
		t.Errorf("expected app_name %s, got %s", AppName, resp["app_name"])
	}

	if resp["go_version"] == "" {
		t.Errorf("expected non-empty go_version")
	}
}

// ========================================
// 綜合端點驗證 / Server Endpoints Test Suite
// ========================================

func TestServerEndpoints(t *testing.T) {
	t.Run("Healthz", func(t *testing.T) {
		TestHealthzEndpoint(t)
	})
	t.Run("Version", func(t *testing.T) {
		TestVersionEndpoint(t)
	})
}
