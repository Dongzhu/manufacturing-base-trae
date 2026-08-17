package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestTrace_GeneratesNewTraceID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		traceID, exists := c.Get("trace_id")
		if !exists {
			t.Error("Expected trace_id to be set in context")
		}
		if traceID == "" {
			t.Error("Expected trace_id to be non-empty")
		}
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if w.Header().Get("X-Trace-Id") == "" {
		t.Error("Expected X-Trace-Id header to be set")
	}
}

func TestTrace_UsesProvidedTraceID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		traceID, _ := c.Get("trace_id")
		c.String(http.StatusOK, traceID.(string))
	})

	providedTraceID := "custom-trace-123"
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Trace-Id", providedTraceID)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	if w.Header().Get("X-Trace-Id") != providedTraceID {
		t.Errorf("Expected X-Trace-Id header %q, got %q", providedTraceID, w.Header().Get("X-Trace-Id"))
	}

	if w.Body.String() != providedTraceID {
		t.Errorf("Expected body %q, got %q", providedTraceID, w.Body.String())
	}
}

func TestTrace_UniqueIDsForEachRequest(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		traceID, _ := c.Get("trace_id")
		c.String(http.StatusOK, traceID.(string))
	})

	var traceIDs []string
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		traceIDs = append(traceIDs, w.Header().Get("X-Trace-Id"))
	}

	// Check all trace IDs are unique
	seen := make(map[string]bool)
	for _, id := range traceIDs {
		if seen[id] {
			t.Errorf("Duplicate trace ID found: %s", id)
		}
		seen[id] = true
	}
}

func TestTrace_ResponseHeaderOnly(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Check only X-Trace-Id header is set (not other headers)
	traceID := w.Header().Get("X-Trace-Id")
	if traceID == "" {
		t.Error("X-Trace-Id should be set in response headers")
	}
}

func TestTrace_AllMethods(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())

	methods := []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		r.Handle(method, "/test-"+method, func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})

		req := httptest.NewRequest(method, "/test-"+method, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Header().Get("X-Trace-Id") == "" {
			t.Errorf("X-Trace-Id should be set for method %s", method)
		}
	}
}

func TestTrace_EmptyHeaderValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		traceID, _ := c.Get("trace_id")
		c.String(http.StatusOK, traceID.(string))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Trace-Id", "")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Empty header should result in a new trace ID being generated
	if w.Header().Get("X-Trace-Id") == "" {
		t.Error("X-Trace-Id should be generated even when header is empty")
	}
}

func TestTrace_ContextPreservesTraceID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())

	var capturedTraceID string

	r.GET("/test", func(c *gin.Context) {
		traceID, exists := c.Get("trace_id")
		if !exists {
			t.Error("trace_id should exist in context")
		}
		capturedTraceID = traceID.(string)
		c.Next()
	}, func(c *gin.Context) {
		traceID, exists := c.Get("trace_id")
		if !exists {
			t.Error("trace_id should exist in next handler")
		}
		if traceID.(string) != capturedTraceID {
			t.Error("trace_id should be consistent across handlers")
		}
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if capturedTraceID == "" {
		t.Error("trace_id should be captured")
	}
	if w.Header().Get("X-Trace-Id") != capturedTraceID {
		t.Error("response header should match context value")
	}
}

func TestTrace_IDFormat(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(Trace())
	r.GET("/test", func(c *gin.Context) {
		traceID, _ := c.Get("trace_id")
		c.String(http.StatusOK, traceID.(string))
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	traceID := w.Header().Get("X-Trace-Id")
	// UUID format: 8-4-4-4-12 characters
	if len(traceID) != 36 {
		t.Errorf("Expected UUID format (36 chars), got %d chars: %s", len(traceID), traceID)
	}
}
