package ratelimit

import (
	"sync"
	"testing"
	"time"
)

// TestNewLoginRateLimiter 验证构造函数返回非 nil 实例。
func TestNewLoginRateLimiter(t *testing.T) {
	l := NewLoginRateLimiter()
	if l == nil {
		t.Fatal("NewLoginRateLimiter 返回 nil")
	}
	if l.ipLimit == nil || l.userLimit == nil {
		t.Fatal("限速器子组件未初始化")
	}
	if l.ipLimit.maxReqs <= 0 || l.userLimit.maxReqs <= 0 {
		t.Error("maxReqs 必须为正数")
	}
	if l.ipLimit.window <= 0 || l.userLimit.window <= 0 {
		t.Error("window 必须为正数")
	}
	if l.lockoutPeriod <= 0 {
		t.Error("lockoutPeriod 必须为正数")
	}
}

// TestCheck_AllowsFirstAttempt 验证第一次请求被允许。
func TestCheck_AllowsFirstAttempt(t *testing.T) {
	l := NewLoginRateLimiter()
	allowed, retryAfter := l.Check("127.0.0.1", "alice")
	if !allowed {
		t.Error("首次尝试应被允许")
	}
	if retryAfter != 0 {
		t.Errorf("retryAfter=%v, want 0", retryAfter)
	}
}

// TestCheck_AllowsUnderThreshold 验证未达到上限时持续允许。
func TestCheck_AllowsUnderThreshold(t *testing.T) {
	l := NewLoginRateLimiter()
	for i := 0; i < 5; i++ {
		allowed, _ := l.Check("127.0.0.1", "bob")
		if !allowed {
			t.Errorf("第 %d 次应被允许", i+1)
		}
	}
}

// TestRecordFailure_TriggersLockout 验证达到 maxReqs 次失败后用户被锁定。
func TestRecordFailure_TriggersLockout(t *testing.T) {
	l := NewLoginRateLimiter()
	// userLimit.maxReqs = 20
	for i := 0; i < 20; i++ {
		l.RecordFailure("alice")
	}
	locked, retryAfter := l.IsLocked("alice")
	if !locked {
		t.Error("达到 maxReqs 次失败后应触发锁定")
	}
	if retryAfter <= 0 {
		t.Errorf("retryAfter=%v, want > 0", retryAfter)
	}
	if retryAfter > l.lockoutPeriod {
		t.Errorf("retryAfter=%v 超过 lockoutPeriod=%v", retryAfter, l.lockoutPeriod)
	}
}

// TestRecordFailure_UnderThreshold 验证未达到阈值时不被锁定。
func TestRecordFailure_UnderThreshold(t *testing.T) {
	l := NewLoginRateLimiter()
	for i := 0; i < 5; i++ {
		l.RecordFailure("bob")
	}
	locked, _ := l.IsLocked("bob")
	if locked {
		t.Error("未达到 maxReqs 次失败不应被锁定")
	}
}

// TestCheck_LockedAccount 验证账号锁定时 Check 拒绝请求。
func TestCheck_LockedAccount(t *testing.T) {
	l := NewLoginRateLimiter()
	for i := 0; i < 20; i++ {
		l.RecordFailure("alice")
	}
	allowed, retryAfter := l.Check("127.0.0.1", "alice")
	if allowed {
		t.Error("已锁定的账号 Check 应返回 false")
	}
	if retryAfter <= 0 {
		t.Errorf("retryAfter=%v, want > 0", retryAfter)
	}
}

// TestClearFailures_AllowsLogin 验证 ClearFailures 后用户可再次尝试。
func TestClearFailures_AllowsLogin(t *testing.T) {
	l := NewLoginRateLimiter()
	for i := 0; i < 20; i++ {
		l.RecordFailure("alice")
	}
	l.ClearFailures("alice")
	locked, _ := l.IsLocked("alice")
	if locked {
		t.Error("ClearFailures 后账号应解除锁定")
	}
}

// TestClearFailures_NonExistent 验证清理不存在的用户名不 panic。
func TestClearFailures_NonExistent(t *testing.T) {
	l := NewLoginRateLimiter()
	l.ClearFailures("never_recorded")
}

// TestIsLocked_NonExistent 验证 IsLocked 对未记录的用户返回 false。
func TestIsLocked_NonExistent(t *testing.T) {
	l := NewLoginRateLimiter()
	locked, retryAfter := l.IsLocked("ghost")
	if locked {
		t.Error("未记录的用户不应被锁定")
	}
	if retryAfter != 0 {
		t.Errorf("retryAfter=%v, want 0", retryAfter)
	}
}

// TestRecordFailure_MultipleUsers 验证不同用户的失败计数独立。
func TestRecordFailure_MultipleUsers(t *testing.T) {
	l := NewLoginRateLimiter()
	for i := 0; i < 20; i++ {
		l.RecordFailure("alice")
	}
	for i := 0; i < 5; i++ {
		l.RecordFailure("bob")
	}
	lockedA, _ := l.IsLocked("alice")
	lockedB, _ := l.IsLocked("bob")
	if !lockedA {
		t.Error("alice 触发锁定失败")
	}
	if lockedB {
		t.Error("bob 失败次数不足不应被锁定")
	}
}

// TestCheck_IPLimit 验证 IP 级别限速（10 次）。
func TestCheck_IPLimit(t *testing.T) {
	l := NewLoginRateLimiter()
	// ipLimit.maxReqs = 10；前 10 次应允许，第 11 次被拒
	for i := 0; i < 10; i++ {
		allowed, _ := l.Check("10.0.0.1", "u1")
		if !allowed {
			t.Fatalf("IP 第 %d 次应被允许", i+1)
		}
	}
	allowed, _ := l.Check("10.0.0.1", "u2")
	if allowed {
		t.Error("IP 第 11 次应被拒")
	}
}

// TestRecordFailure_Concurrent 验证并发记录失败不会破坏内部状态。
func TestRecordFailure_Concurrent(t *testing.T) {
	l := NewLoginRateLimiter()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l.RecordFailure("concurrent_user")
		}()
	}
	wg.Wait()
	locked, _ := l.IsLocked("concurrent_user")
	if !locked {
		t.Error("并发 50 次失败后应触发锁定")
	}
}

// TestCheck_Concurrent 验证并发 Check 不会破坏内部状态。
func TestCheck_Concurrent(t *testing.T) {
	l := NewLoginRateLimiter()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l.Check("1.1.1.1", "u")
		}()
	}
	wg.Wait()
}

// TestRecordFailure_RetentionWindow 验证窗口外的失败记录被清理。
// 通过短窗口 + sleep 验证清理逻辑生效。
func TestRecordFailure_RetentionWindow(t *testing.T) {
	l := NewLoginRateLimiter()
	// 把窗口设为很短（10ms）并注入失败
	l.userLimit.window = 10 * time.Millisecond
	for i := 0; i < 19; i++ {
		l.RecordFailure("alice")
	}
	// 等到窗口过期
	time.Sleep(20 * time.Millisecond)
	// 再次记录——历史 19 条都已被清理，仅剩本次
	l.RecordFailure("alice")
	locked, _ := l.IsLocked("alice")
	if locked {
		t.Error("窗口外记录被清理后不应被锁定（仅保留 1 条有效记录）")
	}
}

// TestRecordFailure_WindowExpiryUnlocks 验证窗口外重新计数后不再触发锁定。
func TestRecordFailure_WindowExpiryUnlocks(t *testing.T) {
	l := NewLoginRateLimiter()
	l.userLimit.window = 5 * time.Millisecond
	l.userLimit.maxReqs = 3
	for i := 0; i < 3; i++ {
		l.RecordFailure("alice")
	}
	locked, _ := l.IsLocked("alice")
	if !locked {
		t.Fatal("3 次失败后应触发锁定")
	}
	// 等待窗口过期后清理所有历史（包括本次）
	time.Sleep(10 * time.Millisecond)
	// 重新调用 RecordFailure：因窗口外，旧的 3 条被清理；仅 1 条有效，不应触发锁定
	l.RecordFailure("alice")
	locked, _ = l.IsLocked("alice")
	if locked {
		t.Error("窗口外重新计数后（仅 1 条有效记录）不应被锁定")
	}
}