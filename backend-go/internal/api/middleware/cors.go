package middleware

import (
	"log"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	allowed := loadAllowedOrigins()

	return func(c *gin.Context) {
		origin := c.Request.Header.Get("Origin")
		if origin != "" && isOriginAllowed(origin, allowed) {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Vary", "Origin")
		}
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, X-Trace-Id, X-Backend-Preference")
		c.Header("Access-Control-Expose-Headers", "X-Trace-Id")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func loadAllowedOrigins() map[string]bool {
	raw := os.Getenv("CORS_ALLOWED_ORIGINS")
	if raw == "" {
		log.Println("middleware/cors: CORS_ALLOWED_ORIGINS 未配置，默认仅允许 http://localhost:15057。生产环境必须显式配置白名单")
		return map[string]bool{"http://localhost:15057": true}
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
		return map[string]bool{"http://localhost:15057": true}
	}
	return out
}

func isOriginAllowed(origin string, allowed map[string]bool) bool {
	return allowed[origin]
}
