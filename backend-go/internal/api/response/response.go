package response

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Body 统一响应结构 (对齐 Java Result<T>)
// code: 200=成功, 4xx=客户端错误, 5xx=服务端错误, 6xx+=业务错误码
type Body struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	Errors    interface{} `json:"errors,omitempty"`
	TraceID   string      `json:"trace_id"`
	Timestamp int64       `json:"timestamp"`
}

// PageData 分页数据结构
type PageData struct {
	List       interface{} `json:"list"`
	Pagination Pagination  `json:"pagination"`
}

// Pagination 分页信息
type Pagination struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"pageSize"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"totalPages"`
}

func traceID(c *gin.Context) string {
	if id := c.GetString("trace_id"); id != "" {
		return id
	}
	return uuid.New().String()
}

// Success 成功响应 (code=200)
func Success(c *gin.Context, data interface{}) {
	c.JSON(200, Body{
		Code:      200,
		Message:   "操作成功",
		Data:      data,
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// OK Success的别名，保持向后兼容
func OK(c *gin.Context, data interface{}) {
	Success(c, data)
}

// SuccessWithMessage 成功响应(自定义消息)
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(200, Body{
		Code:      200,
		Message:   message,
		Data:      data,
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// SuccessPage 分页成功响应
func SuccessPage(c *gin.Context, list interface{}, page, pageSize int, total int64) {
	totalPages := int(total) / pageSize
	if int(total)%pageSize > 0 {
		totalPages++
	}
	c.JSON(200, Body{
		Code:    200,
		Message: "操作成功",
		Data: PageData{
			List: list,
			Pagination: Pagination{
				Page:       page,
				PageSize:   pageSize,
				Total:      total,
				TotalPages: totalPages,
			},
		},
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// Error 错误响应 (code从业务错误码中取)
func Error(c *gin.Context, httpStatus int, code int, message string) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// ErrorWithErrors 带验证错误的响应
func ErrorWithErrors(c *gin.Context, httpStatus int, code int, message string, errors interface{}) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		Errors:    errors,
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// ErrorWithData 错误响应携带 data 字段（用于 409 冲突等需要 diff 信息的场景）
func ErrorWithData(c *gin.Context, httpStatus int, code int, message string, data interface{}) {
	c.JSON(httpStatus, Body{
		Code:      code,
		Message:   message,
		Data:      data,
		TraceID:   traceID(c),
		Timestamp: time.Now().UnixMilli(),
	})
}

// 业务错误码常量 (对齐 UNIFIED_ERROR_AND_LOG_SPEC.md)
const (
	// 通用错误码
	ErrCodeSuccess         = 200
	ErrCodeFailed          = 500
	ErrCodeValidateFailed  = 400
	ErrCodeUnauthorized    = 401
	ErrCodeForbidden       = 403
	ErrCodeNotFound        = 404
	ErrCodeInternalError   = 500

	// 认证模块 (6xx)
	ErrCodeUserNotFound       = 601
	ErrCodeUserDisabled        = 602
	ErrCodeUserLocked          = 603
	ErrCodePasswordError       = 605
	ErrCodeTokenInvalid        = 612
	ErrCodeTokenExpired        = 613

	// 仓储模块 (14xx)
	ErrCodeStockInsufficient    = 1401
	ErrCodeWarehouseNotFound   = 1403
	ErrCodeLocationNotFound     = 1404
	ErrCodeMaterialNotFound     = 1405
	ErrCodeInboundNotFound     = 1406
	ErrCodeOutboundNotFound    = 1407
	ErrCodeInvalidStatus       = 1420
)
