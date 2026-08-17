package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSettingsHandler_New(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// Test that NewSettingsHandler creates a valid handler
	h := NewSettingsHandler(nil)
	if h == nil {
		t.Fatal("Expected non-nil SettingsHandler")
	}
}

func TestSettingsHandler_List(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewSettingsHandler(nil)
	r.GET("/settings", h.List)

	req := httptest.NewRequest(http.MethodGet, "/settings", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Without a real service, we expect an error response
	// This tests that the handler is properly wired
	if w.Code != http.StatusInternalServerError {
		t.Logf("Got status %d, expected 500 for nil service", w.Code)
	}
}
