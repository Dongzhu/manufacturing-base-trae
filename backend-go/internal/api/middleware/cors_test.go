package middleware

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupCORSGinTest() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func resetEnvVars() {
	os.Unsetenv("CORS_ALLOWED_ORIGINS")
	os.Unsetenv("GIN_MODE")
	os.Unsetenv("DEV_CORS")
}

func TestCORS_WildcardMode(t *testing.T) {
	resetEnvVars()
	os.Setenv("CORS_ALLOWED_ORIGINS", "*")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://evil.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Expected wildcard Access-Control-Allow-Origin header")
	}
}

func TestCORS_WildcardDotMode(t *testing.T) {
	resetEnvVars()
	os.Setenv("CORS_ALLOWED_ORIGINS", "*.*")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://any.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("Expected wildcard Access-Control-Allow-Origin header")
	}
}

func TestCORS_OptionsRequest_AllowedOrigin(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("OPTIONS request: got status %d, want %d", w.Code, http.StatusNoContent)
	}
	if w.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Error("Expected Access-Control-Allow-Credentials header")
	}
}

func TestCORS_OptionsRequest_DisallowedOrigin(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://evil.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("Should not set Access-Control-Allow-Origin for disallowed origin")
	}
}

func TestCORS_AllowedOrigin_WithTrailingSlash(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com/")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Error("Expected Access-Control-Allow-Origin for origin without trailing slash")
	}
}

func TestCORS_AllowedOrigin_CaseInsensitive(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "HTTP://EXAMPLE.COM")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://example.com" {
		t.Error("Expected case-insensitive origin matching")
	}
}

func TestCORS_ExposeHeaders(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Expose-Headers") != "X-Trace-Id" {
		t.Error("Expected X-Trace-Id in Access-Control-Expose-Headers")
	}
}

func TestCORS_MaxAge(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodOptions, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Max-Age") != "3600" {
		t.Error("Expected Access-Control-Max-Age header to be 3600")
	}
}

func TestCORS_EmptyConfig_Production(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://localhost:15057")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:15057" {
		t.Error("Expected default localhost origin in production mode")
	}
}

func TestCORS_EmptyConfig_DevMode(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "debug")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:3000" {
		t.Error("Expected localhost:3000 origin in dev mode")
	}
}

func TestCORS_VaryHeader(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	os.Setenv("CORS_ALLOWED_ORIGINS", "http://example.com")
	defer resetEnvVars()

	r := setupCORSGinTest()
	r.Use(CORS())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("Origin", "http://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Header().Get("Vary") != "Origin" {
		t.Error("Expected Vary: Origin header")
	}
}

func TestIsDevMode_DevCorsEnv(t *testing.T) {
	resetEnvVars()
	os.Setenv("DEV_CORS", "true")
	defer resetEnvVars()

	if !isDevMode() {
		t.Error("Expected isDevMode() to return true when DEV_CORS is set")
	}
}

func TestIsDevMode_GinModeDebug(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "debug")
	defer resetEnvVars()

	if !isDevMode() {
		t.Error("Expected isDevMode() to return true when GIN_MODE=debug")
	}
}

func TestIsDevMode_EmptyMode(t *testing.T) {
	resetEnvVars()
	os.Unsetenv("GIN_MODE")
	defer resetEnvVars()

	if !isDevMode() {
		t.Error("Expected isDevMode() to return true when GIN_MODE is empty (default debug)")
	}
}

func TestIsDevMode_ReleaseMode(t *testing.T) {
	resetEnvVars()
	os.Setenv("GIN_MODE", "release")
	defer resetEnvVars()

	if isDevMode() {
		t.Error("Expected isDevMode() to return false when GIN_MODE=release")
	}
}

func TestCORS_IsOriginAllowed(t *testing.T) {
	allowed := map[string]bool{"http://example.com": true, "http://test.com": true}

	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{"exact match", "http://example.com", true},
		{"no match", "http://evil.com", false},
		{"with trailing slash", "http://example.com/", true},
		{"case insensitive", "HTTP://EXAMPLE.COM", true},
		{"partial match", "http://example.com.evil.com", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := isOriginAllowed(tc.origin, allowed)
			if got != tc.want {
				t.Errorf("isOriginAllowed(%q) = %v, want %v", tc.origin, got, tc.want)
			}
		})
	}
}

func TestIsOriginAllowed_MultipleSpaces(t *testing.T) {
	allowed := map[string]bool{"http://example.com ": true, " http://test.com": true}

	got := isOriginAllowed("http://example.com", allowed)
	if !got {
		t.Error("Expected to match origin with leading space in allowed list")
	}
}
