package ratelimit

import (
	"sync"
	"time"
)

// LoginRateLimiter 登录专用限速器
// 双重限速：IP 级别（防单 IP 攻击）+ Username 级别（防撞库）
// 采用滑动窗口算法，精确控制登录尝试频率
type LoginRateLimiter struct {
	ipLimit       *slidingWindow
	userLimit     *slidingWindow
	lockoutPeriod time.Duration // 账号锁定时长
}

type slidingWindow struct {
	mu      sync.Mutex
	entries map[string]*windowEntry
	window  time.Duration
	maxReqs int
}

type windowEntry struct {
	timestamps  []time.Time
	lockedUntil time.Time
}

// NewLoginRateLimiter 创建新的登录限速器
// ipLimit: 5分钟内每IP最多10次尝试
// userLimit: 1小时内每用户名最多20次失败，触发15分钟锁定
func NewLoginRateLimiter() *LoginRateLimiter {
	return &LoginRateLimiter{
		ipLimit: &slidingWindow{
			entries: make(map[string]*windowEntry),
			window:  5 * time.Minute,
			maxReqs: 10, // 5分钟内每IP最多10次登录尝试
		},
		userLimit: &slidingWindow{
			entries: make(map[string]*windowEntry),
			window:  1 * time.Hour,
			maxReqs: 20, // 1小时内每用户名最多20次失败
		},
		lockoutPeriod: 15 * time.Minute, // 连续失败锁定15分钟
	}
}

// Check 检查是否允许登录尝试
// 返回值: allowed-是否允许, retryAfter-需等待时长
func (l *LoginRateLimiter) Check(ip, username string) (allowed bool, retryAfter time.Duration) {
	now := time.Now()

	// 检查账号是否被锁定
	if entry, ok := l.userLimit.entries[username]; ok {
		if now.Before(entry.lockedUntil) {
			return false, time.Until(entry.lockedUntil)
		}
	}

	// IP级别限速检查
	if !l.ipLimit.allow(ip) {
		return false, l.ipLimit.window
	}

	return true, 0
}

// RecordFailure 记录登录失败，用于追踪和锁定
func (l *LoginRateLimiter) RecordFailure(username string) {
	l.userLimit.mu.Lock()
	defer l.userLimit.mu.Unlock()

	now := time.Now()
	entry, ok := l.userLimit.entries[username]
	if !ok {
		entry = &windowEntry{}
		l.userLimit.entries[username] = entry
	}

	entry.timestamps = append(entry.timestamps, now)

	// 清理过期时间戳
	cutoff := now.Add(-l.userLimit.window)
	valid := entry.timestamps[:0]
	for _, t := range entry.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	entry.timestamps = valid

	// 触发锁定阈值：1小时内20次失败
	if len(entry.timestamps) >= l.userLimit.maxReqs {
		entry.lockedUntil = now.Add(l.lockoutPeriod)
	}
}

// ClearFailures 清除失败记录（登录成功时调用）
func (l *LoginRateLimiter) ClearFailures(username string) {
	l.userLimit.mu.Lock()
	defer l.userLimit.mu.Unlock()
	delete(l.userLimit.entries, username)
}

func (l *slidingWindow) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	entry, ok := l.entries[key]
	if !ok {
		entry = &windowEntry{}
		l.entries[key] = entry
	}

	// 清理过期时间戳
	cutoff := now.Add(-l.window)
	valid := entry.timestamps[:0]
	for _, t := range entry.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	entry.timestamps = valid

	// 检查是否超限
	if len(entry.timestamps) >= l.maxReqs {
		return false
	}

	entry.timestamps = append(entry.timestamps, now)
	return true
}

// IsLocked 检查用户名是否被锁定
func (l *LoginRateLimiter) IsLocked(username string) (bool, time.Duration) {
	l.userLimit.mu.Lock()
	defer l.userLimit.mu.Unlock()

	entry, ok := l.userLimit.entries[username]
	if !ok {
		return false, 0
	}

	now := time.Now()
	// 清理窗口外的时间戳，若清理后不足阈值则自动解除锁定
	cutoff := now.Add(-l.userLimit.window)
	valid := entry.timestamps[:0]
	for _, t := range entry.timestamps {
		if t.After(cutoff) {
			valid = append(valid, t)
		}
	}
	entry.timestamps = valid
	if len(valid) < l.userLimit.maxReqs {
		entry.lockedUntil = time.Time{}
	}

	if now.Before(entry.lockedUntil) {
		return true, time.Until(entry.lockedUntil)
	}

	return false, 0
}
