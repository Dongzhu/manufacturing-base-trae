package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func resetOpPwdEnvVars() {
	os.Unsetenv("OPERATION_PASSWORD_ENABLED")
}

func TestOperationPasswordEnabled_Default(t *testing.T) {
	resetOpPwdEnvVars()
	defer resetOpPwdEnvVars()

	if !operationPasswordEnabled() {
		t.Error("Expected operation password to be enabled by default")
	}
}

func TestOperationPasswordEnabled_False(t *testing.T) {
	os.Setenv("OPERATION_PASSWORD_ENABLED", "false")
	defer resetOpPwdEnvVars()

	if operationPasswordEnabled() {
		t.Error("Expected operation password to be disabled with 'false'")
	}
}

func TestOperationPasswordEnabled_Zero(t *testing.T) {
	os.Setenv("OPERATION_PASSWORD_ENABLED", "0")
	defer resetOpPwdEnvVars()

	if operationPasswordEnabled() {
		t.Error("Expected operation password to be disabled with '0'")
	}
}

func TestOperationPasswordEnabled_Off(t *testing.T) {
	os.Setenv("OPERATION_PASSWORD_ENABLED", "off")
	defer resetOpPwdEnvVars()

	if operationPasswordEnabled() {
		t.Error("Expected operation password to be disabled with 'off'")
	}
}

func TestOperationPasswordEnabled_True(t *testing.T) {
	os.Setenv("OPERATION_PASSWORD_ENABLED", "true")
	defer resetOpPwdEnvVars()

	if !operationPasswordEnabled() {
		t.Error("Expected operation password to be enabled with 'true'")
	}
}

func TestOperationPasswordEnabled_CaseInsensitive(t *testing.T) {
	testCases := []string{"FALSE", "False", "fAlSe"}
	for _, v := range testCases {
		os.Setenv("OPERATION_PASSWORD_ENABLED", v)
		defer os.Unsetenv("OPERATION_PASSWORD_ENABLED")

		if operationPasswordEnabled() {
			t.Errorf("Expected operation password to be disabled with '%s'", v)
		}
	}
}

func TestOperationPasswordEnabled_WithSpaces(t *testing.T) {
	os.Setenv("OPERATION_PASSWORD_ENABLED", " false ")
	defer resetOpPwdEnvVars()

	if operationPasswordEnabled() {
		t.Error("Expected operation password to be disabled with spaces")
	}
}

func TestInferScopeFromPath_Project(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "projectId", Value: "proj-123"}}

	scope, refID := inferScopeFromPath(c)

	if scope != "project" {
		t.Errorf("Expected scope 'project', got %q", scope)
	}
	if refID != "proj-123" {
		t.Errorf("Expected refID 'proj-123', got %q", refID)
	}
}

func TestInferScopeFromPath_Batch(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "batchId", Value: "batch-456"}}

	scope, refID := inferScopeFromPath(c)

	if scope != "batch" {
		t.Errorf("Expected scope 'batch', got %q", scope)
	}
	if refID != "batch-456" {
		t.Errorf("Expected refID 'batch-456', got %q", refID)
	}
}

func TestInferScopeFromPath_Product(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "productId", Value: "prod-789"}}

	scope, refID := inferScopeFromPath(c)

	if scope != "product" {
		t.Errorf("Expected scope 'product', got %q", scope)
	}
	if refID != "prod-789" {
		t.Errorf("Expected refID 'prod-789', got %q", refID)
	}
}

func TestInferScopeFromPath_Empty(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{}

	scope, refID := inferScopeFromPath(c)

	if scope != "" {
		t.Errorf("Expected empty scope, got %q", scope)
	}
	if refID != "" {
		t.Errorf("Expected empty refID, got %q", refID)
	}
}

func TestInferScopeFromPath_MultipleParams(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{
		{Key: "projectId", Value: "proj-123"},
		{Key: "batchId", Value: "batch-456"},
	}

	scope, refID := inferScopeFromPath(c)

	if scope != "project" {
		t.Errorf("Expected scope 'project' (first match), got %q", scope)
	}
	if refID != "proj-123" {
		t.Errorf("Expected refID 'proj-123' (first match), got %q", refID)
	}
}

func TestInferScopeFromPath_EmptyValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Params = []gin.Param{{Key: "projectId", Value: ""}}

	scope, refID := inferScopeFromPath(c)

	if scope != "" {
		t.Errorf("Expected empty scope for empty value, got %q", scope)
	}
	if refID != "" {
		t.Errorf("Expected empty refID for empty value, got %q", refID)
	}
}

func TestGetScopePassword_Exists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set("scope_password", "secret123")

	pwd := GetScopePassword(c)

	if pwd != "secret123" {
		t.Errorf("Expected 'secret123', got %q", pwd)
	}
}

func TestGetScopePassword_NotExists(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())

	pwd := GetScopePassword(c)

	if pwd != "" {
		t.Errorf("Expected empty string, got %q", pwd)
	}
}

func TestGetScopePassword_WrongType(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Set("scope_password", 12345)

	pwd := GetScopePassword(c)

	if pwd != "" {
		t.Errorf("Expected empty string for wrong type, got %q", pwd)
	}
}

func TestRequireOperationPassword_Disabled(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("OPERATION_PASSWORD_ENABLED", "false")
	defer resetOpPwdEnvVars()

	r.Use(RequireOperationPassword(nil, nil))
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Disabled operation password should pass through: got %d, want %d", w.Code, http.StatusOK)
	}
}

func TestRequireOperationPassword_MissingPassword(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	resetOpPwdEnvVars()
	defer resetOpPwdEnvVars()

	r.Use(RequireOperationPassword(nil, nil))
	r.POST("/test", func(c *gin.Context) {
		c.Set(ContextUserIDKey, "user-123")
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Missing password: got %d, want %d", w.Code, http.StatusForbidden)
	}
}

func TestRequireOperationPassword_MissingUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	resetOpPwdEnvVars()
	defer resetOpPwdEnvVars()

	r.Use(RequireOperationPassword(nil, nil))
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("X-Operation-Password", "secret")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Missing user ID: got %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestIsOperationPasswordEnabled_Yes(t *testing.T) {
	for _, v := range []string{"yes", "Yes", "YES", "1", "on"} {
		os.Setenv("OPERATION_PASSWORD_ENABLED", v)
		defer os.Unsetenv("OPERATION_PASSWORD_ENABLED")

		if !operationPasswordEnabled() {
			t.Errorf("Expected enabled for '%s'", v)
		}
	}
}
