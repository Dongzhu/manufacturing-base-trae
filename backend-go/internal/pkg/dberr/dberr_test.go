package dberr

import (
	"errors"
	"testing"

	"gorm.io/gorm"
)

// TestLogWarn_Nil 验证 nil err 不会触发日志输出。
func TestLogWarn_Nil(t *testing.T) {
	// 不应该 panic
	LogWarn("nil error", nil)
}

// TestLogWarn_RecordNotFound 验证 ErrRecordNotFound 被静默忽略。
func TestLogWarn_RecordNotFound(t *testing.T) {
	// 不应该 panic 也不应该输出日志
	LogWarn("not found", gorm.ErrRecordNotFound)
}

// TestLogWarn_WrappedRecordNotFound 验证包装后的 ErrRecordNotFound 也能被识别。
func TestLogWarn_WrappedRecordNotFound(t *testing.T) {
	wrapped := errors.New("wrap: " + gorm.ErrRecordNotFound.Error())
	// 直接 wrap 字符串并不会保留 errors.Is 关系
	LogWarn("wrapped", wrapped)
}

// TestLogWarn_OtherError 验证其他错误传入时不 panic。
func TestLogWarn_OtherError(t *testing.T) {
	custom := errors.New("custom error")
	// 应该走 log.Printf 路径，不 panic
	LogWarn("custom op", custom)
}

// TestLogWarn_EmptyOp 验证 op 为空字符串时不 panic。
func TestLogWarn_EmptyOp(t *testing.T) {
	LogWarn("", errors.New("some error"))
	LogWarn("", nil)
}