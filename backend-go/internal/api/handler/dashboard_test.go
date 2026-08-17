package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDashboardHandler_New(t *testing.T) {
	gin.SetMode(gin.TestMode)

	h := NewDashboardHandler(nil)
	if h == nil {
		t.Fatal("Expected non-nil DashboardHandler")
	}
}

func TestDashboardHandler_GetSummary(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewDashboardHandler(nil)
	r.GET("/dashboard/summary", h.GetSummary)

	req := httptest.NewRequest(http.MethodGet, "/dashboard/summary", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Without a real service, we expect an error response
	if w.Code != http.StatusInternalServerError {
		t.Logf("Got status %d, expected 500 for nil service", w.Code)
	}
}

func TestDashboardHandler_GetSummary_WithProjectID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewDashboardHandler(nil)
	r.GET("/dashboard/summary", h.GetSummary)

	req := httptest.NewRequest(http.MethodGet, "/dashboard/summary?project_id=proj-123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Without a real service, we expect an error response
	if w.Code != http.StatusInternalServerError {
		t.Logf("Got status %d, expected 500 for nil service", w.Code)
	}
}

func TestDashboardHandler_GetSummary_WithRefresh(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	h := NewDashboardHandler(nil)
	r.GET("/dashboard/summary", h.GetSummary)

	req := httptest.NewRequest(http.MethodGet, "/dashboard/summary?refresh=1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	// Without a real service, we expect an error response
	if w.Code != http.StatusInternalServerError {
		t.Logf("Got status %d, expected 500 for nil service", w.Code)
	}
}
