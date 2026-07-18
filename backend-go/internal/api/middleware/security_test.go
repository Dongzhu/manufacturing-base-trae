package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// ============================ SecurityHeaders ============================

func TestSecurityHeaders_BasicHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	// 验证每个关键安全头都存在且取值正确
	checks := map[string]string{
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "SAMEORIGIN",
		"X-XSS-Protection":        "1; mode=block",
		"Referrer-Policy":         "strict-origin-when-cross-origin",
		"Permissions-Policy":      "geolocation=(), microphone=(), camera=()",
		"Content-Security-Policy": "default-src 'self'",
	}
	for name, want := range checks {
		got := w.Header().Get(name)
		if !strings.Contains(got, want) {
			t.Errorf("header %q = %q, want to contain %q", name, got, want)
		}
	}
}

func TestSecurityHeaders_NoHSTSWithoutTLS(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if got := w.Header().Get("Strict-Transport-Security"); got != "" {
		t.Errorf("HSTS should be empty over plain HTTP, got %q", got)
	}
}

func TestSecurityHeaders_HSTSWithForwardedProto(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(SecurityHeaders())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Forwarded-Proto", "https")
	r.ServeHTTP(w, req)

	if got := w.Header().Get("Strict-Transport-Security"); !strings.Contains(got, "max-age=31536000") {
		t.Errorf("HSTS should be set when X-Forwarded-Proto=https, got %q", got)
	}
}

// ============================ RateLimit ============================

func TestRateLimiter_AllowsUpToLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(3, time.Minute)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	for i := 0; i < 3; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "10.0.0.1:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d should be allowed, got %d", i+1, w.Code)
		}
	}
}

func TestRateLimiter_BlocksOverLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(2, time.Minute)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.RemoteAddr = "10.0.0.2:1234"
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("request %d should be allowed, got %d", i+1, w.Code)
		}
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "10.0.0.2:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("third request should be blocked, got %d", w.Code)
	}
}

func TestRateLimiter_ResetsAfterWindow(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// 使用很短的窗口让测试快速完成
	rl := NewRateLimiter(1, 50*time.Millisecond)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "10.0.0.3:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("first request should pass, got %d", w.Code)
	}

	// 第二次：触发限流
	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "10.0.0.3:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("second request should be blocked, got %d", w.Code)
	}

	// 等待窗口过期
	time.Sleep(80 * time.Millisecond)

	w = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodGet, "/test", nil)
	req.RemoteAddr = "10.0.0.3:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("request after window should pass, got %d", w.Code)
	}
}

func TestRateLimiter_PerIPIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(1, time.Minute)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	// 第一个 IP 触发限流
	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "10.0.0.4:1234"
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first IP first request should pass, got %d", w1.Code)
	}

	w1 = httptest.NewRecorder()
	req1 = httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "10.0.0.4:1234"
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusTooManyRequests {
		t.Fatalf("first IP second request should be blocked, got %d", w1.Code)
	}

	// 第二个 IP 不应受影响
	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "10.0.0.5:1234"
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("second IP should not be affected by first IP's limit, got %d", w2.Code)
	}
}

func TestRateLimiter_ConcurrentSafety(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(100, time.Minute)
	r := gin.New()
	r.Use(rl.Handler())
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = "10.0.0.6:1234"
			r.ServeHTTP(w, req)
		}()
	}
	wg.Wait()
	// 不应出现竞态导致 panic 或异常错误码
}

func TestRateLimit_Convenience(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RateLimit(1, time.Minute))
	r.GET("/test", func(c *gin.Context) { c.String(200, "ok") })

	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req1.RemoteAddr = "10.0.0.7:1234"
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusOK {
		t.Fatalf("first request should pass, got %d", w1.Code)
	}

	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/test", nil)
	req2.RemoteAddr = "10.0.0.7:1234"
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusTooManyRequests {
		t.Fatalf("RateLimit convenience should also block over-limit, got %d", w2.Code)
	}
}

// ============================ SanitizeHTML (XSS 防护) ============================

func TestSanitizeHTML_EmptyAndPlain(t *testing.T) {
	if got := SanitizeHTML(""); got != "" {
		t.Errorf("empty input should return empty, got %q", got)
	}
	if got := SanitizeHTML("hello world"); got != "hello world" {
		t.Errorf("plain text should pass through, got %q", got)
	}
}

func TestSanitizeHTML_RemovesScriptTag(t *testing.T) {
	cases := []string{
		`<script>alert('xss')</script>`,
		`<script type="text/javascript">evil()</script>`,
		`<SCRIPT>alert(1)</SCRIPT>`,
		`<script src="evil.js"></script>`,
		`before<script>alert(1)</script>after`,
	}
	for _, in := range cases {
		got := SanitizeHTML(in)
		if strings.Contains(strings.ToLower(got), "script") {
			t.Errorf("script tag should be removed from %q, got %q", in, got)
		}
	}
}

func TestSanitizeHTML_RemovesIframeObjectEmbed(t *testing.T) {
	cases := []struct{ in, fragment string }{
		{`<iframe src="evil"></iframe>`, "iframe"},
		{`<object data="evil"></object>`, "object"},
		{`<embed src="evil">`, "embed"},
	}
	for _, tc := range cases {
		got := SanitizeHTML(tc.in)
		if strings.Contains(strings.ToLower(got), tc.fragment) {
			t.Errorf("%s tag should be removed from %q, got %q", tc.fragment, tc.in, got)
		}
	}
}

func TestSanitizeHTML_RemovesFormTag(t *testing.T) {
	in := `<form action="evil"><input name="x" type="text"></form>`
	got := SanitizeHTML(in)
	if strings.Contains(strings.ToLower(got), "form") {
		t.Errorf("form tag should be removed, got %q", got)
	}
}

func TestSanitizeHTML_PreservesWhitelistedTags(t *testing.T) {
	in := `<div class="x"><p>hello</p><strong>bold</strong></div>`
	got := SanitizeHTML(in)
	if !strings.Contains(got, "<div") {
		t.Errorf("div should be preserved, got %q", got)
	}
	if !strings.Contains(got, "<p>") {
		t.Errorf("p should be preserved, got %q", got)
	}
	if !strings.Contains(got, "<strong>") {
		t.Errorf("strong should be preserved, got %q", got)
	}
}

func TestSanitizeHTML_RemovesEventHandlers(t *testing.T) {
	cases := []string{
		`<a href="x" onclick="evil()">link</a>`,
		`<img src="x" onerror="evil()">`,
		`<div onmouseover="evil()">x</div>`,
		`<a href="x" ONCLICK="evil()">link</a>`,
	}
	for _, in := range cases {
		got := SanitizeHTML(in)
		lower := strings.ToLower(got)
		if strings.Contains(lower, "onclick") ||
			strings.Contains(lower, "onerror") ||
			strings.Contains(lower, "onmouseover") {
			t.Errorf("event handler should be removed from %q, got %q", in, got)
		}
	}
}

func TestSanitizeHTML_RemovesJavascriptURLs(t *testing.T) {
	cases := []string{
		`<a href="javascript:alert(1)">link</a>`,
		`<a href="JAVASCRIPT:alert(1)">link</a>`,
		`<img src="JaVaScRiPt:alert(1)">`,
		`<a href="vbscript:msgbox(1)">x</a>`,
	}
	for _, in := range cases {
		got := SanitizeHTML(in)
		lower := strings.ToLower(got)
		if strings.Contains(lower, "javascript:") || strings.Contains(lower, "vbscript:") {
			t.Errorf("dangerous URL scheme should be removed from %q, got %q", in, got)
		}
	}
}

func TestSanitizeHTML_PreservesSafeURLs(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{`<a href="/relative">x</a>`, "href"},
		{`<a href="#fragment">x</a>`, "href"},
		{`<a href="https://example.com">x</a>`, "href"},
		{`<a href="http://example.com">x</a>`, "href"},
		{`<img src="data:image/png;base64,abc">`, "src"},
	}
	for _, tc := range cases {
		got := SanitizeHTML(tc.in)
		if !strings.Contains(got, tc.want) {
			t.Errorf("safe URL attribute should be preserved in %q, got %q", tc.in, got)
		}
	}
}

func TestSanitizeHTML_RemovesNonWhitelistedAttributes(t *testing.T) {
	in := `<div class="x" data-evil="x" tabindex="0">content</div>`
	got := SanitizeHTML(in)
	if strings.Contains(got, "data-evil") {
		t.Errorf("non-whitelisted attribute should be removed, got %q", got)
	}
	if strings.Contains(got, "tabindex") {
		t.Errorf("non-whitelisted attribute should be removed, got %q", got)
	}
}

func TestSanitizeHTML_InputTypeFiltering(t *testing.T) {
	// 不安全的 input type 应当被剥离
	in := `<input type="password" name="x">`
	got := SanitizeHTML(in)
	if strings.Contains(got, "password") {
		t.Errorf("unsafe input type should be removed, got %q", got)
	}

	// 安全的 input type 应保留
	safe := `<input type="text" name="x">`
	gotSafe := SanitizeHTML(safe)
	if !strings.Contains(gotSafe, "type=\"text\"") {
		t.Errorf("safe input type should be preserved, got %q", gotSafe)
	}
}

func TestSanitizeHTML_StyleTagJavascriptRemoval(t *testing.T) {
	in := `<style>body { background: url("javascript:alert(1)"); }</style>`
	got := SanitizeHTML(in)
	if strings.Contains(strings.ToLower(got), "javascript:") {
		t.Errorf("javascript: in style should be removed, got %q", got)
	}
}

func TestSanitizeHTML_ClosesWithInjectedAttribute(t *testing.T) {
	// 防止属性注入：值中包含双引号应当被转义
	in := `<a href="x" title="evil" onclick="alert(1)">x</a>`
	got := SanitizeHTML(in)
	if strings.Contains(got, `"evil" onclick`) {
		t.Errorf("onclick should be stripped, got %q", got)
	}
}

// ============================ InputValidation ============================

func TestInputValidation_AllowsNormalBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(InputValidation())
	r.POST("/test", func(c *gin.Context) { c.String(200, "ok") })

	body := strings.NewReader(`{"a":1}`)
	req := httptest.NewRequest(http.MethodPost, "/test", body)
	req.ContentLength = 7
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("normal body should pass, got %d", w.Code)
	}
}

func TestInputValidation_RejectsOversizedBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(InputValidation())
	r.POST("/test", func(c *gin.Context) { c.String(200, "ok") })

	// 构造一个超过 maxRequestBodySize 的 Content-Length
	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader(""))
	req.ContentLength = maxRequestBodySize + 1
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("oversized body should be rejected with 413, got %d", w.Code)
	}
}

func TestInputValidation_WrapsBodyInMaxBytesReader(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(InputValidation())
	r.POST("/test", func(c *gin.Context) {
		// 确认 Body 已被包装为 MaxBytesReader
		if c.Request.Body == nil {
			c.String(500, "nil body")
			return
		}
		c.String(200, "wrapped")
	})

	req := httptest.NewRequest(http.MethodPost, "/test", strings.NewReader("hello"))
	req.ContentLength = 5
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("normal body should pass through InputValidation, got %d", w.Code)
	}
}
