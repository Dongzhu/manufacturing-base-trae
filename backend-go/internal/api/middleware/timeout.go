package middleware

import (
	"context"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// TimeoutConfig 超时配置
type TimeoutConfig struct {
	// 默认请求超时时间
	Default time.Duration
	// 各路由超时时间（可选）
	PerRoute map[string]time.Duration
}

// defaultTimeout 默认超时配置（30秒）
var defaultTimeout = 30 * time.Second

// parseTimeoutEnv 从环境变量解析超时配置
func parseTimeoutEnv() time.Duration {
	if raw := os.Getenv("REQUEST_TIMEOUT_SECONDS"); raw != "" {
		if seconds, err := strconv.Atoi(raw); err == nil && seconds > 0 {
			return time.Duration(seconds) * time.Second
		}
	}
	return defaultTimeout
}

// Timeout 请求超时中间件
// 防止慢请求占用连接池导致服务不可用
func Timeout(cfg *TimeoutConfig) gin.HandlerFunc {
	timeout := parseTimeoutEnv()
	if cfg != nil && cfg.Default > 0 {
		timeout = cfg.Default
	}

	return func(c *gin.Context) {
		// 检查是否有针对此路由的特殊超时配置
		routeTimeout := timeout
		if cfg != nil && cfg.PerRoute != nil {
			if t, ok := cfg.PerRoute[c.FullPath()]; ok {
				routeTimeout = t
			}
		}

		// 创建带超时的 context
		ctx, cancel := context.WithTimeout(c.Request.Context(), routeTimeout)
		defer cancel()

		// 将超时 context 绑定到请求
		c.Request = c.Request.WithContext(ctx)

		// 创建响应写入通道
		done := make(chan struct{})

		// 在 goroutine 中执行处理
		go func() {
			c.Next()
			close(done)
		}()

		// 等待处理完成或超时
		select {
		case <-done:
			// 正常完成
		case <-ctx.Done():
			// 超时处理
			if ctx.Err() == context.DeadlineExceeded {
				log.Printf("请求超时: %s %s (超时: %v)", c.Request.Method, c.Request.URL.Path, routeTimeout)
				c.AbortWithStatusJSON(http.StatusGatewayTimeout, gin.H{
					"error":   "请求超时",
					"message": "服务器处理请求超时，请稍后重试",
					"timeout": routeTimeout.String(),
				})
				return
			}
		}
	}
}

