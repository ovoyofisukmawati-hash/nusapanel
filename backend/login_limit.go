package main

import (
	"net"
	"strings"
	"sync"
	"time"
)

// loginLimiter is a bounded, per-process fixed-window guard. It deliberately
// uses RemoteAddr only; forwarded headers are attacker-controlled unless a
// trusted-proxy boundary is explicitly implemented.
type loginLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	buckets  map[string]loginBucket
	maxKeys  int
}

type loginBucket struct {
	start time.Time
	count int
}

func newLoginLimiter(limit int, window time.Duration) *loginLimiter {
	return &loginLimiter{limit: limit, window: window, buckets: make(map[string]loginBucket), maxKeys: 4096}
}

func (l *loginLimiter) Allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if b, ok := l.buckets[key]; ok {
		if now.Sub(b.start) < l.window {
			if b.count >= l.limit { return false }
			b.count++
			l.buckets[key] = b
			return true
		}
		l.buckets[key] = loginBucket{start: now, count: 1}
		return true
	}
	if len(l.buckets) >= l.maxKeys {
		for k, b := range l.buckets {
			if now.Sub(b.start) >= l.window { delete(l.buckets, k) }
		}
		if len(l.buckets) >= l.maxKeys { return false }
	}
	l.buckets[key] = loginBucket{start: now, count: 1}
	return true
}

func remoteAddress(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil { return host }
	return strings.TrimSpace(remoteAddr)
}
