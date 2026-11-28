package main

import (
	"testing"
	"time"
)

func TestLoginLimiterWindowAndCapacity(t *testing.T) {
	limiter := newLoginLimiter(2, time.Minute)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if !limiter.Allow("ip", now) || !limiter.Allow("ip", now.Add(time.Second)) { t.Fatal("first two attempts should be allowed") }
	if limiter.Allow("ip", now.Add(2*time.Second)) { t.Fatal("third attempt inside window should be denied") }
	if !limiter.Allow("ip", now.Add(time.Minute)) { t.Fatal("attempt after window should be allowed") }
	limiter.maxKeys = 1
	if !limiter.Allow("other", now.Add(3*time.Minute)) { t.Fatal("expired key should be pruned to admit new key") }
}

func TestRemoteAddress(t *testing.T) {
	if got := remoteAddress("192.0.2.1:1234"); got != "192.0.2.1" { t.Fatalf("got %q", got) }
	if got := remoteAddress("not-an-address"); got != "not-an-address" { t.Fatalf("got %q", got) }
}
