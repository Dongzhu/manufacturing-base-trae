package middleware

import (
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/manufacturing-base/backend-go/internal/api/response"
)

// ============================ SecurityHeaders ============================

// SecurityHeaders 设置安全响应头中间件，防范 XSS、点击劫持、MIME 嗅探等攻击
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 内容安全策略：限制资源加载来源
		c.Header("Content-Security-Policy",
			"default-src 'self'; "+
				"script-src 'self' 'unsafe-inline'; "+
				"style-src 'self' 'unsafe-inline'; "+
				"img-src 'self' data: blob:; "+
				"font-src 'self' data:; "+
				"connect-src 'self'; "+
				"frame-src 'self'; "+
				"object-src 'none'; "+
				"base-uri 'self'")
		// 禁止 MIME 类型嗅探
		c.Header("X-Content-Type-Options", "nosniff")
		// 防止点击劫持，仅允许同源 iframe 嵌入
		c.Header("X-Frame-Options", "SAMEORIGIN")
		// 启用浏览器 XSS 过滤器
		c.Header("X-XSS-Protection", "1; mode=block")
		// 控制 Referer 信息泄露
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		// 禁用不必要的浏览器功能
		c.Header("Permissions-Policy", "geolocation=(), microphone=(), camera=()")

		// 仅 HTTPS 时设置 HSTS，强制浏览器后续使用 HTTPS 访问
		if c.Request.TLS != nil || c.GetHeader("X-Forwarded-Proto") == "https" {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}

		c.Next()
	}
}

// ============================ RateLimit ============================

// rateLimitEntry 存储单个 IP 的请求计数和时间窗口起始时间
type rateLimitEntry struct {
	mu          sync.Mutex
	count       int
	windowStart time.Time
}

// RateLimiter 基于内存的速率限制器，使用 sync.Map 存储每个 IP 的请求记录
type RateLimiter struct {
	maxRequests int           // 每个时间窗口内允许的最大请求数
	window      time.Duration // 时间窗口大小
	entries     sync.Map      // key: IP 地址, value: *rateLimitEntry
	stop        chan struct{} // 停止信号
}

// NewRateLimiter 创建一个新的速率限制器并启动后台清理 goroutine
func NewRateLimiter(maxRequests int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		maxRequests: maxRequests,
		window:      window,
		stop:        make(chan struct{}),
	}
	go rl.cleanup()
	return rl
}

// Stop 停止后台清理 goroutine
func (rl *RateLimiter) Stop() {
	close(rl.stop)
}

// Handler 返回 Gin 中间件处理函数
func (rl *RateLimiter) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		ip := c.ClientIP()
		now := time.Now()

		// 为该 IP 加载或创建计数条目
		val, _ := rl.entries.LoadOrStore(ip, &rateLimitEntry{
			count:       0,
			windowStart: now,
		})
		entry := val.(*rateLimitEntry)

		entry.mu.Lock()
		// 时间窗口已过期，重置计数
		if now.Sub(entry.windowStart) >= rl.window {
			entry.windowStart = now
			entry.count = 0
		}
		entry.count++
		allowed := entry.count <= rl.maxRequests
		entry.mu.Unlock()

		if !allowed {
			response.Error(c, http.StatusTooManyRequests, 429, "请求过于频繁，请稍后再试")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RateLimit 创建速率限制中间件的便捷函数
func RateLimit(maxRequests int, window time.Duration) gin.HandlerFunc {
	return NewRateLimiter(maxRequests, window).Handler()
}

// cleanup 定期清理过期的速率限制记录，避免内存无限增长
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(rl.window)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			now := time.Now()
			rl.entries.Range(func(key, value any) bool {
				entry := value.(*rateLimitEntry)
				entry.mu.Lock()
				expired := now.Sub(entry.windowStart) >= rl.window
				entry.mu.Unlock()
				if expired {
					rl.entries.Delete(key)
				}
				return true
			})
		case <-rl.stop:
			return
		}
	}
}

// ============================ HTMLSanitize ============================

// safeTags 允许的 HTML 标签白名单
var safeTags = map[string]bool{
	"div": true, "span": true, "p": true, "br": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"table": true, "thead": true, "tbody": true, "tr": true, "td": true, "th": true,
	"ul": true, "ol": true, "li": true,
	"strong": true, "em": true,
	"img": true, "a": true, "hr": true,
	"label": true, "input": true, "select": true, "option": true, "textarea": true,
	"button": true, "fieldset": true, "legend": true,
	"style": true,
}

// safeAttrs 允许的 HTML 属性白名单
var safeAttrs = map[string]bool{
	"class": true, "id": true, "style": true, "href": true, "src": true,
	"alt": true, "title": true, "width": true, "height": true,
	"colspan": true, "rowspan": true, "type": true, "name": true, "value": true,
	"placeholder": true, "required": true, "disabled": true, "readonly": true,
	"checked": true, "selected": true, "min": true, "max": true, "step": true,
	"for": true,
}

// safeInputTypes 允许的 input type 值
var safeInputTypes = map[string]bool{
	"text": true, "number": true, "checkbox": true, "radio": true, "date": true,
}

// safeURLPrefixes 允许的 URL 前缀（用于 href / src 属性校验）
var safeURLPrefixes = []string{"http://", "https://", "/", "#", "data:image/"}

// 预编译正则表达式，避免重复编译开销
var (
	// 匹配危险标签及其内容（script, iframe, object, embed）
	dangerousWithContentRe = regexp.MustCompile(`(?is)<script\b[^>]*>.*?</script\s*>`)
	// 匹配危险标签及其内容（iframe）
	dangerousIframeRe = regexp.MustCompile(`(?is)<iframe\b[^>]*>.*?</iframe\s*>`)
	// 匹配危险标签及其内容（object）
	dangerousObjectRe = regexp.MustCompile(`(?is)<object\b[^>]*>.*?</object\s*>`)
	// 匹配危险标签及其内容（embed）
	dangerousEmbedRe = regexp.MustCompile(`(?is)<embed\b[^>]*>.*?</embed\s*>`)
	// 匹配剩余的危险标签（未闭合或自闭合）
	dangerousTagRe = regexp.MustCompile(`(?is)</?(script|iframe|object|embed)\b[^>]*>`)
	// 匹配 form 标签（保留内部内容）
	formTagRe = regexp.MustCompile(`(?i)</?form\b[^>]*>`)
	// 匹配所有 HTML 标签，捕获组：1=闭合斜杠, 2=标签名, 3=属性串
	tagRe = regexp.MustCompile(`(?i)<(/?)(\w+)([^>]*)>`)
	// 匹配 HTML 属性，捕获组：1=属性名, 3=双引号值, 4=单引号值, 5=无引号值
	attrRe = regexp.MustCompile(`(?i)\s+([\w-]+)(?:\s*=\s*("([^"]*)"|'([^']*)'|([^\s>]+)))?`)
	// 匹配 <style> 标签块（含内容），用于清理 style 内容中的 javascript: 协议
	styleBlockRe = regexp.MustCompile(`(?is)<style\b[^>]*>.*?</style>`)
	// 匹配 javascript: 协议（大小写不敏感）
	jsProtocolRe = regexp.MustCompile(`(?i)javascript:`)
)

// SanitizeHTML 净化 HTML 内容，移除危险的标签和属性，防止 XSS 攻击
func SanitizeHTML(input string) string {
	if input == "" {
		return ""
	}

	// 1. 移除危险标签及其内容（script, iframe, object, embed）
	input = dangerousWithContentRe.ReplaceAllString(input, "")
	input = dangerousIframeRe.ReplaceAllString(input, "")
	input = dangerousObjectRe.ReplaceAllString(input, "")
	input = dangerousEmbedRe.ReplaceAllString(input, "")
	// 移除剩余的危险标签（未闭合或自闭合的情况）
	input = dangerousTagRe.ReplaceAllString(input, "")

	// 2. 移除 form 标签（保留内部内容如表单控件）
	input = formTagRe.ReplaceAllString(input, "")

	// 3. 逐个处理所有剩余的 HTML 标签：白名单过滤 + 属性清理
	input = tagRe.ReplaceAllStringFunc(input, sanitizeTag)

	// 4. 移除 <style> 标签内容中的 javascript: 协议
	input = styleBlockRe.ReplaceAllStringFunc(input, func(block string) string {
		return jsProtocolRe.ReplaceAllString(block, "")
	})

	return input
}

// sanitizeTag 处理单个 HTML 标签，移除不在白名单中的标签及危险属性
func sanitizeTag(tag string) string {
	matches := tagRe.FindStringSubmatch(tag)
	if len(matches) < 4 {
		return ""
	}
	closing := matches[1]
	tagName := strings.ToLower(matches[2])
	attrs := matches[3]

	// 闭合标签：仅保留白名单内的，不保留属性
	if closing != "" {
		if safeTags[tagName] {
			return "</" + tagName + ">"
		}
		return ""
	}

	// 非白名单标签直接移除（保留标签间的文本内容）
	if !safeTags[tagName] {
		return ""
	}

	// input 标签特殊处理：仅允许安全的 type 值
	if tagName == "input" {
		typeVal := getAttrValue(attrs, "type")
		if typeVal == "" {
			typeVal = "text" // HTML 默认 type 为 text
		}
		if !safeInputTypes[strings.ToLower(typeVal)] {
			return ""
		}
	}

	// 检测自闭合斜杠（如 <br />）
	selfClosing := strings.HasSuffix(strings.TrimSpace(attrs), "/")

	// 清理属性
	cleanedAttrs := cleanAttributes(attrs)

	// 构建清理后的标签
	result := "<" + tagName + cleanedAttrs
	if selfClosing {
		result += " /"
	}
	result += ">"
	return result
}

// cleanAttributes 清理 HTML 属性串，移除事件属性、javascript: 协议及非白名单属性
func cleanAttributes(attrs string) string {
	matches := attrRe.FindAllStringSubmatch(attrs, -1)
	var cleaned strings.Builder
	for _, m := range matches {
		attrName := strings.ToLower(m[1])

		// 提取属性值
		attrVal := ""
		hasValue := false
		if m[3] != "" {
			attrVal = m[3]
			hasValue = true
		} else if m[4] != "" {
			attrVal = m[4]
			hasValue = true
		} else if m[5] != "" {
			attrVal = m[5]
			hasValue = true
		}

		// 移除 on* 事件属性（onclick, onload, onerror 等）
		if strings.HasPrefix(attrName, "on") {
			continue
		}

		// 仅保留白名单内的属性
		if !safeAttrs[attrName] {
			continue
		}

		// 移除包含 javascript: 协议的属性值
		if hasValue && strings.Contains(strings.ToLower(attrVal), "javascript:") {
			continue
		}

		// 校验 href 和 src 属性的 URL，仅允许安全协议
		if hasValue && (attrName == "href" || attrName == "src") {
			if !isSafeURL(attrVal) {
				continue
			}
		}

		// 输出清理后的属性
		if hasValue {
			cleaned.WriteString(" ")
			cleaned.WriteString(attrName)
			cleaned.WriteString(`="`)
			// 转义值中的双引号，防止属性注入
			cleaned.WriteString(strings.ReplaceAll(attrVal, `"`, "&quot;"))
			cleaned.WriteString(`"`)
		} else {
			// 布尔属性（如 required, disabled）
			cleaned.WriteString(" ")
			cleaned.WriteString(attrName)
		}
	}
	return cleaned.String()
}

// getAttrValue 从属性字符串中提取指定属性的值
func getAttrValue(attrs string, name string) string {
	matches := attrRe.FindAllStringSubmatch(attrs, -1)
	for _, m := range matches {
		if strings.ToLower(m[1]) == name {
			if m[3] != "" {
				return m[3]
			}
			if m[4] != "" {
				return m[4]
			}
			if m[5] != "" {
				return m[5]
			}
			return ""
		}
	}
	return ""
}

// isSafeURL 检查 URL 是否使用安全协议（http://, https://, /, #, data:image/）
func isSafeURL(url string) bool {
	lower := strings.ToLower(url)
	for _, prefix := range safeURLPrefixes {
		if strings.HasPrefix(lower, prefix) {
			return true
		}
	}
	return false
}

// ============================ InputValidation ============================

// maxRequestBodySize 请求体最大大小：10MB
const maxRequestBodySize = 10 * 1024 * 1024

// InputValidation 请求体大小限制中间件，防止超大请求体攻击
func InputValidation() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 检查 Content-Length 是否超过限制，提前拒绝
		if c.Request.ContentLength > maxRequestBodySize {
			response.Error(c, http.StatusRequestEntityTooLarge, 413, "请求体过大")
			c.Abort()
			return
		}
		// 限制实际读取的请求体大小，防止 Content-Length 缺失或伪造时的超大请求体攻击
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodySize)
		c.Next()
	}
}
