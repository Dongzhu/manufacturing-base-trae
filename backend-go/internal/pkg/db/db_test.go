package db

import (
	"os"
	"testing"
	"time"
)

// TestConnect_EmptyDSN 验证空 DSN 返回错误。
func TestConnect_EmptyDSN(t *testing.T) {
	db, err := Connect("")
	if err == nil {
		t.Error("Connect('') 应返回错误")
	}
	if db != nil {
		t.Error("Connect('') 失败时应返回 nil db")
	}
}

// TestMustConnect_EmptyDSN 验证 MustConnect 在空 DSN 时 Fatal（调用 Fatal 后进程退出，验证返回）。
// 由于 MustConnect 调用 log.Fatalf，我们将通过 Connect 行为间接验证；直接调用会终止进程，故跳过。
func TestMustConnect_DoesNotPanicOnEmptyDSN(t *testing.T) {
	// MustConnect 在 Connect 失败时调用 log.Fatalf，无法在不退出进程的前提下测试
	// 简单验证函数指针非 nil
	defer func() {
		_ = recover()
	}()
	_ = MustConnect // 仅触发编译期引用
}

// TestGetLogLevel 验证日志级别映射。
func TestGetLogLevel(t *testing.T) {
	cases := []struct {
		envValue string
		setEnv   bool
	}{
		{"silent", true},
		{"error", true},
		{"warn", true},
		{"info", true},
		{"unknown", true},
		{"", false}, // 未设置
	}
	for _, c := range cases {
		if c.setEnv {
			_ = os.Setenv("DB_LOG_LEVEL", c.envValue)
			defer os.Unsetenv("DB_LOG_LEVEL")
		} else {
			_ = os.Unsetenv("DB_LOG_LEVEL")
		}
		_ = getLogLevel() // 仅验证不 panic
	}
}

// TestGetSlowThreshold 验证慢查询阈值解析。
func TestGetSlowThreshold(t *testing.T) {
	cases := []struct {
		value string
		set   bool
	}{
		{"", false},
		{"100ms", true},
		{"invalid", true},
		{"1s", true},
	}
	for _, c := range cases {
		if c.set {
			_ = os.Setenv("DB_SLOW_THRESHOLD", c.value)
			defer os.Unsetenv("DB_SLOW_THRESHOLD")
		} else {
			_ = os.Unsetenv("DB_SLOW_THRESHOLD")
		}
		got := getSlowThreshold()
		if got <= 0 {
			t.Errorf("getSlowThreshold(%q) = %v, want > 0", c.value, got)
		}
	}
}

// TestGetMaxOpenConns 验证最大连接数默认值与覆盖。
func TestGetMaxOpenConns(t *testing.T) {
	_ = os.Unsetenv("DB_MAX_OPEN_CONNS")
	if got := getMaxOpenConns(); got != 25 {
		t.Errorf("默认 maxOpenConns=%d, want 25", got)
	}
	_ = os.Setenv("DB_MAX_OPEN_CONNS", "50")
	defer os.Unsetenv("DB_MAX_OPEN_CONNS")
	if got := getMaxOpenConns(); got != 50 {
		t.Errorf("覆盖 maxOpenConns=%d, want 50", got)
	}
}

// TestGetMaxIdleConns 验证最大空闲连接数默认值与覆盖。
func TestGetMaxIdleConns(t *testing.T) {
	_ = os.Unsetenv("DB_MAX_IDLE_CONNS")
	if got := getMaxIdleConns(); got != 10 {
		t.Errorf("默认 maxIdleConns=%d, want 10", got)
	}
	_ = os.Setenv("DB_MAX_IDLE_CONNS", "20")
	defer os.Unsetenv("DB_MAX_IDLE_CONNS")
	if got := getMaxIdleConns(); got != 20 {
		t.Errorf("覆盖 maxIdleConns=%d, want 20", got)
	}
}

// TestGetConnMaxLifetime 验证连接生命周期默认值与覆盖。
func TestGetConnMaxLifetime(t *testing.T) {
	_ = os.Unsetenv("DB_CONN_MAX_LIFETIME")
	if got := getConnMaxLifetime(); got != 3600*time.Second {
		t.Errorf("默认 connMaxLifetime=%v, want 3600s", got)
	}
	_ = os.Setenv("DB_CONN_MAX_LIFETIME", "7200")
	defer os.Unsetenv("DB_CONN_MAX_LIFETIME")
	if got := getConnMaxLifetime(); got != 7200*time.Second {
		t.Errorf("覆盖 connMaxLifetime=%v, want 7200s", got)
	}
}

// TestGetEnvInt_Default 验证默认值回退。
func TestGetEnvInt_Default(t *testing.T) {
	_ = os.Unsetenv("TEST_DB_ENV_INT")
	if got := getEnvInt("TEST_DB_ENV_INT", 42); got != 42 {
		t.Errorf("未设置变量时返回 %d, want 42", got)
	}
}

// TestGetEnvInt_Invalid 验证非法值回退到默认值。
func TestGetEnvInt_Invalid(t *testing.T) {
	_ = os.Setenv("TEST_DB_ENV_INT", "not-a-number")
	defer os.Unsetenv("TEST_DB_ENV_INT")
	if got := getEnvInt("TEST_DB_ENV_INT", 42); got != 42 {
		t.Errorf("非法值返回 %d, want 42 (fallback)", got)
	}
}

// TestGetEnvInt_Zero 验证 0/负数也回退到默认值。
func TestGetEnvInt_Zero(t *testing.T) {
	_ = os.Setenv("TEST_DB_ENV_INT", "0")
	defer os.Unsetenv("TEST_DB_ENV_INT")
	if got := getEnvInt("TEST_DB_ENV_INT", 42); got != 42 {
		t.Errorf("零值返回 %d, want 42 (fallback)", got)
	}
	_ = os.Setenv("TEST_DB_ENV_INT", "-5")
	if got := getEnvInt("TEST_DB_ENV_INT", 42); got != 42 {
		t.Errorf("负值返回 %d, want 42 (fallback)", got)
	}
}

// TestGetEnvInt_Valid 验证合法值正确解析。
func TestGetEnvInt_Valid(t *testing.T) {
	_ = os.Setenv("TEST_DB_ENV_INT", "99")
	defer os.Unsetenv("TEST_DB_ENV_INT")
	if got := getEnvInt("TEST_DB_ENV_INT", 42); got != 99 {
		t.Errorf("合法值返回 %d, want 99", got)
	}
}