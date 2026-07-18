package response

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Body struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	TraceID   string      `json:"trace_id"`
	Timestamp string      `json:"timestamp"`
}

func traceID(c *gin.Context) string {
	if id := c.GetString("trace_id"); id != "" {
		return id
	}
	return uuid.New().String()
}

func OK(c *gin.Context, data interface{}) {
	c.JSON(200, Body{
		Code:      0,
		Message:   "success",
		Data:      data,
		TraceID:   traceID(c),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

func Error(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		TraceID:   traceID(c),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}

// ErrorWithData 错误响应携带 data 字段（用于 409 冲突等需要 diff 信息的场景）
func ErrorWithData(c *gin.Context, httpStatus int, code int, message string, data interface{}) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		Data:      data,
		TraceID:   traceID(c),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	})
}
