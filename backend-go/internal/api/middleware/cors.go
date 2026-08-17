package middleware

import (
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

// devLocalOrigins 开发环境默认允许的本地前端端口
var devLocalOrigins = []string{
	"http://localhost:3000",
	"http://localhost:4173",
	"http://localhost:5173",
	"http://localhost:15057",
	"http://127.0.0.1:3000",
	"http://127.0.0.1:4173",
	"http://127.0.0.1:5173",
	"http://127.0.0.1:15057",
}

func CORS() gin.HandlerFunc {
	allowed, wildcard := loadAllowedOrigins()

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		method := c.Request.Method

		// 通配符模式：允许所有来源
		if wildcard {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Trace-Id, X-Backend-Preference, X-Requested-With")
			c.Header("Access-Control-Expose-Headers", "X-Trace-Id")
			c.Header("Access-Control-Max-Age", "3600")
			if method == "OPTIONS" {
				c.AbortWithStatus(204)
				return
			}
			c.Next()
			return
		}

		// 预检请求直接返回 CORS 头
		if method == "OPTIONS" {
			if origin != "" && isOriginAllowed(origin, allowed) {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Access-Control-Allow-Credentials", "true")
			}
			c.Header("Vary", "Origin")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Trace-Id, X-Backend-Preference, X-Requested-With")
			c.Header("Access-Control-Expose-Headers", "X-Trace-Id")
			c.Header("Access-Control-Max-Age", "3600")
			c.AbortWithStatus(204)
			return
		}

		// 非预检请求：设置 CORS 头
		if origin != "" && isOriginAllowed(origin, allowed) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Trace-Id, X-Backend-Preference, X-Requested-With")
		c.Header("Access-Control-Expose-Headers", "X-Trace-Id")

		c.Next()
	}
}

// isDevMode 判断是否为开发模式:
//   - GIN_MODE=debug (或未设置,默认 debug)
//   - 存在 DEV_CORS 环境变量(非空值即启用)
func isDevMode() bool {
	if os.Getenv("DEV_CORS") != "" {
		return true
	}
	ginMode := os.Getenv("GIN_MODE")
	// GIN_MODE 为空时 gin 默认使用 debug 模式
	return ginMode == "" || ginMode == "debug"
}

func loadAllowedOrigins() (map[string]bool, bool) {
	raw := os.Getenv("CORS_ALLOWED_ORIGINS")
	if raw == "" {
		if isDevMode() {
			// 开发环境: 允许常用前端端口,便于本地调试
			log.Println("middleware/cors: 开发模式(CORS),默认允许 localhost 前端端口。生产环境请设置 CORS_ALLOWED_ORIGINS")
			out := make(map[string]bool)
			for _, o := range devLocalOrigins {
				out[o] = true
			}
			out["http://localhost:15057"] = true
			return out, false
		}
		log.Println("middleware/cors: CORS_ALLOWED_ORIGINS 未配置，默认仅允许 http://localhost:15057。生产环境必须显式配置白名单")
		return map[string]bool{"http://localhost:15057": true}, false
	}

	// 检查是否配置为通配符
	rawLower := strings.ToLower(strings.TrimSpace(raw))
	if rawLower == "*" || rawLower == "*.*" {
		log.Println("middleware/cors: CORS_ALLOWED_ORIGINS=*, 允许所有来源 (不安全，生产环境不建议)")
		return nil, true // nil map + true wildcard flag
	}

	out := make(map[string]bool)
	for _, o := range strings.Split(raw, ",") {
		o = strings.TrimSpace(o)
		if o != "" {
			out[o] = true
		}
	}
	if len(out) == 0 {
		log.Println("middleware/cors: CORS_ALLOWED_ORIGINS 配置为空，默认仅允许 http://localhost:15057")
		return map[string]bool{"http://localhost:15057": true}, false
	}
	// 开发模式下,将本地端口追加到显式配置中
	if isDevMode() {
		for _, o := range devLocalOrigins {
			out[o] = true
		}
		out["http://localhost:15057"] = true
	}
	return out, false
}

func isOriginAllowed(origin string, allowed map[string]bool) bool {
	// 精确匹配
	if allowed[origin] {
		return true
	}
	// 尝试不带末尾斜杠
	originNoSlash := strings.TrimSuffix(origin, "/")
	if allowed[originNoSlash] {
		return true
	}
	// 尝试小写匹配
	originLower := strings.ToLower(origin)
	originNoSlashLower := strings.ToLower(originNoSlash)
	if allowed[originLower] || allowed[originNoSlashLower] {
		return true
	}
	// 记录未匹配的 origin 用于调试
	log.Printf("CORS: origin %s not in whitelist", origin)
	return false
}
