package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestTimeout_DefaultTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("REQUEST_TIMEOUT_SECONDS", "")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	r.Use(Timeout(nil))
	r.GET("/test", func(c *gin.Context) {
		time.Sleep(10 * time.Millisecond)
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestTimeout_CustomDefaultTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &TimeoutConfig{
		Default: 50 * time.Millisecond,
	}

	r.Use(Timeout(cfg))
	r.GET("/test", func(c *gin.Context) {
		time.Sleep(100 * time.Millisecond)
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("Expected status %d, got %d", http.StatusGatewayTimeout, w.Code)
	}
}

func TestTimeout_EnvVarTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("REQUEST_TIMEOUT_SECONDS", "1")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	r.Use(Timeout(nil))
	r.GET("/test", func(c *gin.Context) {
		time.Sleep(1500 * time.Millisecond)
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("Expected status %d, got %d", http.StatusGatewayTimeout, w.Code)
	}
}

func TestTimeout_InvalidEnvVar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("REQUEST_TIMEOUT_SECONDS", "invalid")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	r.Use(Timeout(nil))
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestTimeout_NegativeEnvVar(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	os.Setenv("REQUEST_TIMEOUT_SECONDS", "-1")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	r.Use(Timeout(nil))
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

func TestTimeout_PerRouteTimeout(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &TimeoutConfig{
		Default: 50 * time.Millisecond,
		PerRoute: map[string]time.Duration{
			"/fast": 200 * time.Millisecond,
		},
	}

	r.Use(Timeout(cfg))
	r.GET("/fast", func(c *gin.Context) {
		time.Sleep(100 * time.Millisecond)
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/fast", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d (per-route timeout should be longer)", http.StatusOK, w.Code)
	}
}

func TestTimeout_ContextCancellation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &TimeoutConfig{
		Default: 100 * time.Millisecond,
	}

	r.Use(Timeout(cfg))
	r.GET("/test", func(c *gin.Context) {
		ctx := c.Request.Context()
		select {
		case <-time.After(200 * time.Millisecond):
			c.String(http.StatusOK, "OK")
		case <-ctx.Done():
			c.String(http.StatusGatewayTimeout, "timeout")
		}
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusGatewayTimeout {
		t.Errorf("Expected status %d, got %d", http.StatusGatewayTimeout, w.Code)
	}
}

func TestParseTimeoutEnv(t *testing.T) {
	os.Setenv("REQUEST_TIMEOUT_SECONDS", "60")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	got := parseTimeoutEnv()
	want := 60 * time.Second

	if got != want {
		t.Errorf("parseTimeoutEnv() = %v, want %v", got, want)
	}
}

func TestParseTimeoutEnv_Default(t *testing.T) {
	os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	got := parseTimeoutEnv()
	want := defaultTimeout

	if got != want {
		t.Errorf("parseTimeoutEnv() = %v, want %v", got, want)
	}
}

func TestParseTimeoutEnv_Invalid(t *testing.T) {
	os.Setenv("REQUEST_TIMEOUT_SECONDS", "not-a-number")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	got := parseTimeoutEnv()
	want := defaultTimeout

	if got != want {
		t.Errorf("parseTimeoutEnv() with invalid value = %v, want %v", got, want)
	}
}

func TestParseTimeoutEnv_Zero(t *testing.T) {
	os.Setenv("REQUEST_TIMEOUT_SECONDS", "0")
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	got := parseTimeoutEnv()
	want := defaultTimeout

	if got != want {
		t.Errorf("parseTimeoutEnv() with zero = %v, want %v", got, want)
	}
}

func TestTimeoutConfig(t *testing.T) {
	cfg := TimeoutConfig{
		Default: 30 * time.Second,
		PerRoute: map[string]time.Duration{
			"/api": 10 * time.Second,
		},
	}

	if cfg.Default != 30*time.Second {
		t.Errorf("Expected Default timeout of 30s")
	}
	if cfg.PerRoute["/api"] != 10*time.Second {
		t.Errorf("Expected /api timeout of 10s")
	}
}

func TestTimeout_ZeroConfig(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	r.Use(Timeout(&TimeoutConfig{Default: 0}))
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}
}

// Benchmark for parseTimeoutEnv
func BenchmarkParseTimeoutEnv(b *testing.B) {
	os.Setenv("REQUEST_TIMEOUT_SECONDS", strconv.Itoa(60))
	defer os.Unsetenv("REQUEST_TIMEOUT_SECONDS")

	for i := 0; i < b.N; i++ {
		parseTimeoutEnv()
	}
}

// Benchmark for Timeout middleware
func BenchmarkTimeout(b *testing.B) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	cfg := &TimeoutConfig{Default: 30 * time.Second}
	r.Use(Timeout(cfg))
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "OK")
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w = httptest.NewRecorder()
		r.ServeHTTP(w, req)
	}
}

// Helper to check context deadline
func checkContextDeadline(t *testing.T, ctx context.Context) {
	select {
	case <-time.After(1 * time.Second):
		t.Error("Context should have deadline set")
	case <-ctx.Done():
		if ctx.Err() != context.DeadlineExceeded {
			t.Errorf("Context error should be DeadlineExceeded, got %v", ctx.Err())
		}
	}
}
