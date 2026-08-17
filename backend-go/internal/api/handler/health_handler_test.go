package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestHealthHandler_Get_WithDB(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Test with nil DB and nil cache (degraded mode)
	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var body map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}

	if body["status"] != "ok" {
		t.Errorf("Expected status 'ok', got %v", body["status"])
	}

	data, ok := body["data"].(map[string]interface{})
	if !ok {
		t.Fatal("Expected 'data' field in response")
	}

	if data["status"] != "ok" {
		t.Errorf("Expected data.status 'ok', got %v", data["status"])
	}

	// Check version
	if data["version"] != Version {
		t.Errorf("Expected version %s, got %v", Version, data["version"])
	}
}

func TestHealthHandler_Get_DatabaseStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)

	data := body["data"].(map[string]interface{})
	dbStatus := data["database"].(map[string]interface{})

	if dbStatus["status"] != "not_configured" {
		t.Errorf("Expected database status 'not_configured', got %v", dbStatus["status"])
	}
}

func TestHealthHandler_Get_CacheStatus(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)

	data := body["data"].(map[string]interface{})
	cacheStatus := data["cache"].(map[string]interface{})

	if cacheStatus["status"] != "not_configured" {
		t.Errorf("Expected cache status 'not_configured', got %v", cacheStatus["status"])
	}
}

func TestHealthHandler_Get_RuntimeInfo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)

	data := body["data"].(map[string]interface{})
	runtime := data["runtime"].(map[string]interface{})

	if runtime["goroutines"] == nil {
		t.Error("Expected 'goroutines' in runtime info")
	}
	if runtime["go_version"] == nil {
		t.Error("Expected 'go_version' in runtime info")
	}
	if runtime["num_cpu"] == nil {
		t.Error("Expected 'num_cpu' in runtime info")
	}
}

func TestHealthHandler_Get_Timestamp(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var body map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &body)

	data := body["data"].(map[string]interface{})

	if data["timestamp"] == nil {
		t.Error("Expected 'timestamp' in response")
	}
}

func TestHealthHandler_Get_MultipleRequests(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Request %d: Expected status %d, got %d", i, http.StatusOK, w.Code)
		}
	}
}

func TestHealthHandler_Get_ResponseFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewHealthHandler(nil, nil)
	r.GET("/health", h.Get)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	contentType := w.Header().Get("Content-Type")
	if contentType == "" {
		t.Error("Expected Content-Type header to be set")
	}
}

func TestVersion(t *testing.T) {
	if Version == "" {
		t.Error("Version should not be empty")
	}
}
