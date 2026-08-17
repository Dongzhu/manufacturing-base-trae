package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func resetBomGuardEnvVars() {
	os.Unsetenv("BOM_GUARD_STRICT")
}

func TestBOMGuardStrictMode_Default(t *testing.T) {
	// Per source comment: 严格模式下(BOM_GUARD_STRICT=true,默认false)
	// Default behavior: strict mode is false (env empty or unset)
	resetBomGuardEnvVars()
	defer resetBomGuardEnvVars()

	if bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be false by default (empty env)")
	}
}

func TestBOMGuardStrictMode_True(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "true")
	defer resetBomGuardEnvVars()

	if !bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be true")
	}
}

func TestBOMGuardStrictMode_False(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "false")
	defer resetBomGuardEnvVars()

	if bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be false")
	}
}

func TestBOMGuardStrictMode_One(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "1")
	defer resetBomGuardEnvVars()

	if !bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be true with '1'")
	}
}

func TestBOMGuardStrictMode_Zero(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "0")
	defer resetBomGuardEnvVars()

	if bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be false with '0'")
	}
}

func TestBOMGuardStrictMode_Off(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "off")
	defer resetBomGuardEnvVars()

	if bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be false with 'off'")
	}
}

func TestBOMGuardStrictMode_CaseInsensitive(t *testing.T) {
	testCases := []string{"TRUE", "True", "tRuE"}
	for _, v := range testCases {
		os.Setenv("BOM_GUARD_STRICT", v)
		defer os.Unsetenv("BOM_GUARD_STRICT")

		if !bomGuardStrictMode() {
			t.Errorf("Expected BOM_GUARD_STRICT to be true with '%s'", v)
		}
	}
}

func TestIsBOMWriteMethod(t *testing.T) {
	tests := []struct {
		method string
		want   bool
	}{
		{"POST", true},
		{"PUT", true},
		{"PATCH", true},
		{"DELETE", true},
		{"GET", false},
		{"HEAD", false},
		{"OPTIONS", false},
		{"post", true},
		{"put", true},
		{"patch", true},
		{"delete", true},
	}

	for _, tc := range tests {
		got := isBOMWriteMethod(tc.method)
		if got != tc.want {
			t.Errorf("isBOMWriteMethod(%q) = %v, want %v", tc.method, got, tc.want)
		}
	}
}

func TestIsBOMScopePath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-scope/project/123", true},
		{"/bom-scope/batch/456", true},
		{"/bom-scope/product/789", true},
		{"/bom-scope/export/excel", false},
		{"/bom-guard/session", false},
		{"/api/users", false},
		{"/bom/item", false},
	}

	for _, tc := range tests {
		got := isBOMScopePath(tc.path)
		if got != tc.want {
			t.Errorf("isBOMScopePath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestIsBOMGuardPath(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-guard/session", true},
		{"/bom-guard/commit", true},
		{"/bom-guard/rollback", true},
		{"/bom-scope/project/123", false},
		{"/api/users", false},
	}

	for _, tc := range tests {
		got := isBOMGuardPath(tc.path)
		if got != tc.want {
			t.Errorf("isBOMGuardPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestRequireBOMGuardApproval_BOMGuardPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(RequireBOMGuardApproval(nil))
	r.POST("/bom-guard/commit", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/bom-guard/commit", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("BOMGuard path should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireBOMGuardApproval_NonBOMScopePath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(RequireBOMGuardApproval(nil))
	r.POST("/api/users", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/users", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Non-BOM scope path should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireBOMGuardApproval_GetMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(RequireBOMGuardApproval(nil))
	r.GET("/bom-scope/project/123", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/bom-scope/project/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("GET method should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireBOMGuardApproval_NonWriteMethod(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(RequireBOMGuardApproval(nil))
	r.HEAD("/bom-scope/project/123", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodHead, "/bom-scope/project/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("HEAD method should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireBOMGuardApproval_InternalCommit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	// Enable strict mode
	os.Setenv("BOM_GUARD_STRICT", "true")
	defer resetBomGuardEnvVars()

	// Mark as internal commit BEFORE the BOM guard middleware runs
	// (mimics how bomguard commit service flags downstream calls)
	r.Use(func(c *gin.Context) {
		MarkBOMGuardInternalCommit(c)
		c.Next()
	})
	r.Use(RequireBOMGuardApproval(nil))
	r.POST("/bom-scope/project/123", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/project/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Internal commit should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireBOMGuardApproval_NonStrictMode_NoHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("BOM_GUARD_STRICT", "false")
	defer resetBomGuardEnvVars()

	r.Use(RequireBOMGuardApproval(nil))
	r.POST("/bom-scope/project/123", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/project/123", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Non-strict mode without headers should pass: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestMarkBOMGuardInternalCommit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	MarkBOMGuardInternalCommit(c)

	v, exists := c.Get(BOMGuardInternalCommitKey)
	if !exists {
		t.Error("BOMGuardInternalCommitKey should be set")
	}
	if v != true {
		t.Errorf("BOMGuardInternalCommitKey should be true, got %v", v)
	}
}

func TestBOMGuardConstants(t *testing.T) {
	if BOMGuardInternalCommitKey != "bomguard_internal_commit" {
		t.Errorf("BOMGuardInternalCommitKey = %q, want %q", BOMGuardInternalCommitKey, "bomguard_internal_commit")
	}
	if BOMGuardSessionIDHeader != "X-BOM-Guard-Session-ID" {
		t.Errorf("BOMGuardSessionIDHeader = %q, want %q", BOMGuardSessionIDHeader, "X-BOM-Guard-Session-ID")
	}
	if BOMGuardRequestIDHeader != "X-BOM-Guard-Request-ID" {
		t.Errorf("BOMGuardRequestIDHeader = %q, want %q", BOMGuardRequestIDHeader, "X-BOM-Guard-Request-ID")
	}
}

func TestRequireBOMGuardApproval_MultipleWriteMethods(t *testing.T) {
	gin.SetMode(gin.TestMode)
	os.Setenv("BOM_GUARD_STRICT", "false")
	defer resetBomGuardEnvVars()

	writeMethods := []string{http.MethodPut, http.MethodPatch, http.MethodDelete}

	for _, method := range writeMethods {
		r := gin.New()
		r.Use(RequireBOMGuardApproval(nil))
		r.Any("/bom-scope/project/123", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})

		req := httptest.NewRequest(method, "/bom-scope/project/123", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("%s method in non-strict mode: got %d, want %d", method, w.Code, http.StatusOK)
		}
	}
}

func TestIsBOMScopePath_CaseSensitive(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-scope/project/123", true},
		{"/BOM-SCOPE/project/123", false},
		{"/bom-scope-extra/project/123", false},
	}

	for _, tc := range tests {
		got := isBOMScopePath(tc.path)
		if got != tc.want {
			t.Errorf("isBOMScopePath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestIsBOMGuardPath_CaseSensitive(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{"/bom-guard/session", true},
		{"/BOM-GUARD/session", false},
	}

	for _, tc := range tests {
		got := isBOMGuardPath(tc.path)
		if got != tc.want {
			t.Errorf("isBOMGuardPath(%q) = %v, want %v", tc.path, got, tc.want)
		}
	}
}

func TestBOMGuardStrictMode_WithSpaces(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", " true ")
	defer resetBomGuardEnvVars()

	if !bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be true with spaces")
	}
}

func TestBOMGuardStrictMode_InvalidValue(t *testing.T) {
	os.Setenv("BOM_GUARD_STRICT", "invalid")
	defer resetBomGuardEnvVars()

	if bomGuardStrictMode() {
		t.Error("Expected BOM_GUARD_STRICT to be false with invalid value")
	}
}

func TestRequireBOMGuardApproval_ExportPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("BOM_GUARD_STRICT", "false")
	defer resetBomGuardEnvVars()

	r.Use(RequireBOMGuardApproval(nil))
	r.POST("/bom-scope/export/excel", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/bom-scope/export/excel", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Export path should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}
