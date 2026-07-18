package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestOK(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	testData := map[string]string{"key": "value"}

	r.GET("/test", func(c *gin.Context) {
		OK(c, testData)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("OK() status=%d, want %d", w.Code, http.StatusOK)
	}

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.Code != 0 {
		t.Errorf("OK() Code=%d, want 0", body.Code)
	}
	if body.Message != "success" {
		t.Errorf("OK() Message=%q, want %q", body.Message, "success")
	}
	if body.Data == nil {
		t.Error("OK() Data should not be nil")
	}
	if body.TraceID == "" {
		t.Error("OK() TraceID should not be empty")
	}
	if body.Timestamp == "" {
		t.Error("OK() Timestamp should not be empty")
	}
}

func TestOK_NilData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("OK() with nil data status=%d, want %d", w.Code, http.StatusOK)
	}

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.Data != nil {
		t.Error("OK() with nil data should have Data field omitted")
	}
}

func TestError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		Error(c, http.StatusBadRequest, 400, "bad request")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Error() status=%d, want %d", w.Code, http.StatusBadRequest)
	}

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.Code != 400 {
		t.Errorf("Error() Code=%d, want 400", body.Code)
	}
	if body.Message != "bad request" {
		t.Errorf("Error() Message=%q, want %q", body.Message, "bad request")
	}
	if body.Data != nil {
		t.Error("Error() Data should be nil")
	}
	if body.TraceID == "" {
		t.Error("Error() TraceID should not be empty")
	}
	if body.Timestamp == "" {
		t.Error("Error() Timestamp should not be empty")
	}
}

func TestError_Unauthorized(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		Error(c, http.StatusUnauthorized, 401, "unauthorized")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Error() status=%d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestError_InternalServerError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		Error(c, http.StatusInternalServerError, 500, "internal error")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("Error() status=%d, want %d", w.Code, http.StatusInternalServerError)
	}
}

func TestTraceID_FromContext(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	expectedTraceID := "test-trace-id-123"

	r.GET("/test", func(c *gin.Context) {
		c.Set("trace_id", expectedTraceID)
		OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.TraceID != expectedTraceID {
		t.Errorf("TraceID=%q, want %q", body.TraceID, expectedTraceID)
	}
}

func TestTraceID_Generated(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.TraceID == "" {
		t.Error("TraceID should be generated when not in context")
	}
	if len(body.TraceID) != 36 {
		t.Errorf("TraceID len=%d, want 36 (UUID format)", len(body.TraceID))
	}
}

func TestTimestamp_Format(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		OK(c, nil)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.Timestamp == "" {
		t.Error("Timestamp should not be empty")
	}

	_, err := time.Parse(time.RFC3339, body.Timestamp)
	if err != nil {
		t.Errorf("Timestamp format is not RFC3339: %q", body.Timestamp)
	}
}

func TestOK_ComplexData(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	testData := struct {
		ID     int    `json:"id"`
		Name   string `json:"name"`
		Active bool   `json:"active"`
	}{
		ID:     123,
		Name:   "Test Item",
		Active: true,
	}

	r.GET("/test", func(c *gin.Context) {
		OK(c, testData)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	data, ok := body.Data.(map[string]interface{})
	if !ok {
		t.Fatal("Body.Data should be map")
	}

	if data["id"] != float64(123) {
		t.Errorf("Data.id=%v, want 123", data["id"])
	}
	if data["name"] != "Test Item" {
		t.Errorf("Data.name=%q, want %q", data["name"], "Test Item")
	}
	if data["active"] != true {
		t.Errorf("Data.active=%v, want true", data["active"])
	}
}

func TestError_EmptyMessage(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	w := httptest.NewRecorder()

	r.GET("/test", func(c *gin.Context) {
		Error(c, http.StatusBadRequest, 400, "")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Error() status=%d, want %d", w.Code, http.StatusBadRequest)
	}

	var body Body
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("Failed to unmarshal response: %v", err)
	}

	if body.Code != 400 {
		t.Errorf("Error() Code=%d, want 400", body.Code)
	}
}