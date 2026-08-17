package middleware

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
)

// CSRFProtection 基于 Origin/Referer 校验的 CSRF 防护
// 适用于 Authorization Header 鉴权（无 Cookie）的 API
// 若未来改 Cookie 鉴权，需配合双重提交 Cookie 模式
// 公开端点路径（登录等）默认跳过CSRF检查
var csrfSkipPaths = []string{
	"/api/v1/auth/login",
	"/api/v1/auth/refresh",
	"/health",
	"/api/v1/health",
}

func CSRFProtection() gin.HandlerFunc {
	allowedOrigins := loadCSRFAllowedOrigins()

	return func(c *gin.Context) {
		// 跳过公开端点
		path := c.Request.URL.Path
		for _, skipPath := range csrfSkipPaths {
			if path == skipPath || strings.HasPrefix(path, skipPath+"/") {
				c.Next()
				return
			}
		}

		method := c.Request.Method

		// 仅校验非幂等方法（POST/PUT/PATCH/DELETE）
		if method == http.MethodGet || method == http.MethodHead || method == http.MethodOptions || method == http.MethodTrace {
			c.Next()
			return
		}

		// 预检请求直接通过（浏览器发送的 OPTIONS 请求）
		if method == http.MethodOptions {
			c.Next()
			return
		}

		origin := c.Request.Header.Get("Origin")
		referer := c.Request.Header.Get("Referer")

		// 无 origin/referer：检查是否是同源请求或服务器内部调用
		if origin == "" && referer == "" {
			// 检查请求是否来自同源（Host 头匹配）
			host := c.Request.Host
			requestHost := c.Request.URL.Host
			if host == requestHost || host == "" {
				// 同源请求或内部调用，放行
				c.Next()
				return
			}
			// 外部调用但无 origin/referer：记录但不拒绝（兼容移动端和内部服务）
			c.Next()
			return
		}

		// 校验Origin
		if origin != "" {
			if !isAllowedOrigin(origin, allowedOrigins) {
				log.Printf("CSRF protection: origin %s not allowed, allowed: %v", origin, allowedOrigins)
				response.Error(c, http.StatusForbidden, 403, "跨域请求被拒绝 (CSRF防护)")
				c.Abort()
				return
			}
		} else if referer != "" {
			// 校验Referer
			u, err := url.Parse(referer)
			if err != nil {
				log.Printf("CSRF protection: failed to parse referer %s: %v", referer, err)
				response.Error(c, http.StatusForbidden, 403, "跨域请求被拒绝 (CSRF防护)")
				c.Abort()
				return
			}
			refererOrigin := u.Scheme + "://" + u.Host
			if !isAllowedOrigin(refererOrigin, allowedOrigins) {
				log.Printf("CSRF protection: referer origin %s not allowed, allowed: %v", refererOrigin, allowedOrigins)
				response.Error(c, http.StatusForbidden, 403, "跨域请求被拒绝 (CSRF防护)")
				c.Abort()
				return
			}
		}
		c.Next()
	}
}

// loadCSRFAllowedOrigins 从环境变量加载允许的CSRF来源
// 默认为开发环境 localhost 和 127.0.0.1，生产环境必须显式配置
func loadCSRFAllowedOrigins() []string {
	raw := os.Getenv("CORS_ALLOWED_ORIGINS")
	if raw == "" {
		// 无配置时根据开发模式决定 - 与 cors.go 保持一致
		if isCSRFDevMode() {
			return []string{
				"http://localhost:15057",
				"http://localhost:5173",
				"http://localhost:3000",
				"http://localhost:4173",
				"http://127.0.0.1:15057",
				"http://127.0.0.1:5173",
				"http://127.0.0.1:3000",
				"http://127.0.0.1:4173",
			}
		}
		// 生产模式：仅允许必要的端口
		return []string{"http://localhost:15057"}
	}

	origins := strings.Split(raw, ",")
	result := make([]string, 0, len(origins))
	for _, o := range origins {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}

	// 开发模式下，将本地开发端口追加到用户配置
	if isCSRFDevMode() {
		devOrigins := []string{
			"http://localhost:15057",
			"http://localhost:5173",
			"http://localhost:3000",
			"http://localhost:4173",
			"http://127.0.0.1:15057",
			"http://127.0.0.1:5173",
			"http://127.0.0.1:3000",
			"http://127.0.0.1:4173",
		}
		// 检查是否已存在
		exists := make(map[string]bool)
		for _, o := range result {
			exists[strings.ToLower(o)] = true
		}
		for _, dev := range devOrigins {
			if !exists[strings.ToLower(dev)] {
				result = append(result, dev)
			}
		}
	}

	if len(result) == 0 {
		// 配置为空时返回默认
		return []string{"http://localhost:15057"}
	}
	return result
}

// isCSRFDevMode 与 CORS 中间件保持一致的开发模式判断
func isCSRFDevMode() bool {
	if os.Getenv("DEV_CORS") != "" {
		return true
	}
	ginMode := os.Getenv("GIN_MODE")
	return ginMode == "" || ginMode == "debug"
}

// isAllowedOrigin 检查origin是否在允许列表中
func isAllowedOrigin(origin string, allowed []string) bool {
	// 移除末尾斜杠以便比较
	origin = strings.TrimSuffix(origin, "/")
	
	for _, o := range allowed {
		// 移除末尾斜杠
		o = strings.TrimSuffix(o, "/")
		if strings.EqualFold(strings.TrimSpace(o), origin) {
			return true
		}
	}
	return false
}
