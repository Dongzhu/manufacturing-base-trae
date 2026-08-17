package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func resetCSRFEnvVars() {
	os.Unsetenv("CORS_ALLOWED_ORIGINS")
	os.Unsetenv("GIN_MODE")
	os.Unsetenv("DEV_CORS")
}

func TestCSRFProtection_SkipPaths(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/api/v1/auth/login", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d for skip path, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_SkipPrefixPaths(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/api/v1/auth/login/submit", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login/submit", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d for skip path prefix, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_SafeMethods(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	safeMethods := []string{http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace}

	for _, method := range safeMethods {
		gin.SetMode(gin.TestMode)
		r := gin.New()
		r.Use(CSRFProtection())
		r.Any("/test", func(c *gin.Context) {
			c.String(http.StatusOK, "OK")
		})

		req := httptest.NewRequest(method, "/test", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Errorf("Method %s: expected status %d, got %d", method, http.StatusOK, w.Code)
		}
	}
}

func TestCSRFProtection_OptionsPreflight(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("OPTIONS preflight: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_AllowedOrigin(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Allowed origin: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_DisallowedOrigin(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Origin", "http://evil.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Disallowed origin: expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

func TestCSRFProtection_RefererAllowed(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Referer", "http://example.com/page")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Allowed referer: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_RefererDisallowed(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Referer", "http://evil.com/page")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Disallowed referer: expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

func TestCSRFProtection_InvalidReferer(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Referer", "not-a-valid-url")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Errorf("Invalid referer: expected status %d, got %d", http.StatusForbidden, w.Code)
	}
}

func TestCSRFProtection_NoOriginOrReferer_InternalRequest(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Host = "localhost:8080"
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Internal request without origin/referer: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_CaseInsensitiveMatch(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "HTTP://EXAMPLE.COM")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Case-insensitive match: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_TrailingSlash(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com/")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Trailing slash match: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestLoadCSRFAllowedOrigins_Default(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	defer resetCSRFEnvVars()

	origins := loadCSRFAllowedOrigins()

	if len(origins) == 0 {
		t.Error("Expected default origins in production mode")
	}
	if origins[0] != "http://localhost:15057" {
		t.Errorf("Expected default localhost:15057, got %s", origins[0])
	}
}

func TestLoadCSRFAllowedOrigins_Custom(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://custom.com,http://another.com")
	defer resetCSRFEnvVars()

	origins := loadCSRFAllowedOrigins()

	if len(origins) != 2 {
		t.Errorf("Expected 2 custom origins, got %d", len(origins))
	}
}

func TestIsAllowedOrigin(t *testing.T) {
	allowed := []string{"http://example.com", "http://test.com"}

	tests := []struct {
		origin string
		want   bool
	}{
		{"http://example.com", true},
		{"http://test.com", true},
		{"http://evil.com", false},
		{"http://example.com/", true},
		{"HTTP://EXAMPLE.COM", true},
	}

	for _, tc := range tests {
		got := isAllowedOrigin(tc.origin, allowed)
		if got != tc.want {
			t.Errorf("isAllowedOrigin(%q) = %v, want %v", tc.origin, got, tc.want)
		}
	}
}

func TestIsCSRFDevMode_DevCorsEnv(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("DEV_CORS", "true")
	defer resetCSRFEnvVars()

	if !isCSRFDevMode() {
		t.Error("Expected isCSRFDevMode() to return true when DEV_CORS is set")
	}
}

func TestIsCSRFDevMode_GinModeDebug(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "debug")
	defer resetCSRFEnvVars()

	if !isCSRFDevMode() {
		t.Error("Expected isCSRFDevMode() to return true when GIN_MODE=debug")
	}
}

func TestIsCSRFDevMode_ReleaseMode(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	defer resetCSRFEnvVars()

	if isCSRFDevMode() {
		t.Error("Expected isCSRFDevMode() to return false when GIN_MODE=release")
	}
}

func TestIsCSRFDevMode_EmptyMode(t *testing.T) {
	resetCSRFEnvVars()
	os.Unsetenv("GIN_MODE")
	defer resetCSRFEnvVars()

	if !isCSRFDevMode() {
		t.Error("Expected isCSRFDevMode() to return true when GIN_MODE is empty (default debug)")
	}
}

func TestCSRFProtection_OriginWithTrailingSlash(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com/")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Origin with trailing slash: expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestCSRFProtection_RefererWithPath(t *testing.T) {
	resetCSRFEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetCSRFEnvVars()

	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CSRFProtection())
	r.POST("/api/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodPost, "/api/test", nil)
	req.Header.Set("Referer", "http://example.com/some/deep/path")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Referer with path: expected status %d, got %d", http.StatusOK, w.Code)
	}
}
