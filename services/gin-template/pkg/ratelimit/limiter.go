// Package ratelimit 提供一个进程内的固定窗口限流器，用于登录失败次数控制。
// 单实例部署够用；多实例时需要换成 Redis 实现。
package ratelimit

import (
	"sync"
	"time"
)

type record struct {
	count        int
	windowStart  time.Time
	blockedUntil time.Time
}

// Limiter 失败计数限流器
type Limiter struct {
	mu      sync.Mutex
	entries map[string]*record
	limit   int
	window  time.Duration
	block   time.Duration
}

// New 创建限流器：window 内失败 limit 次，则封禁 block 时长
func New(limit int, window, block time.Duration) *Limiter {
	return &Limiter{
		entries: make(map[string]*record),
		limit:   limit,
		window:  window,
		block:   block,
	}
}

// Blocked 返回剩余封禁时长；未封禁返回 0
func (l *Limiter) Blocked(key string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()

	entry, ok := l.entries[key]
	if !ok {
		return 0
	}
	if wait := time.Until(entry.blockedUntil); wait > 0 {
		return wait
	}
	return 0
}

// Fail 记录一次失败；达到阈值后开始封禁
func (l *Limiter) Fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.windowStart) > l.window {
		entry = &record{windowStart: now}
		l.entries[key] = entry
	}

	entry.count++
	if entry.count >= l.limit {
		entry.blockedUntil = now.Add(l.block)
		entry.count = 0
		entry.windowStart = now
	}

	l.gc(now)
}

// Allow 纯计数限流：同一个 key 在窗口内最多调用 limit 次。
// 与 Fail/Blocked 的区别是每次调用都计数（不区分成功失败），用于「发验证码」「注册」这类要压总量的接口。
func (l *Limiter) Allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	entry, ok := l.entries[key]
	if !ok || now.Sub(entry.windowStart) > l.window {
		entry = &record{windowStart: now}
		l.entries[key] = entry
	}

	entry.count++
	if entry.count > l.limit {
		l.gc(now)
		return false
	}
	l.gc(now)
	return true
}

// Reset 成功后清空计数
func (l *Limiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.entries, key)
}

// gc 防止 map 无限增长
func (l *Limiter) gc(now time.Time) {
	if len(l.entries) < 5000 {
		return
	}
	for key, entry := range l.entries {
		if now.After(entry.blockedUntil) && now.Sub(entry.windowStart) > l.window {
			delete(l.entries, key)
		}
	}
}
