package httpapi

import (
	"testing"
	"time"
)

func TestRateLimiterAllowsConfiguredNumberPerMinute(t *testing.T) {
	limiter := NewRateLimiter(2)
	now := time.Date(2026, 6, 21, 12, 0, 0, 0, time.UTC)
	limiter.now = func() time.Time { return now }

	if !limiter.Allow("user-1") {
		t.Fatal("first request should pass")
	}
	if !limiter.Allow("user-1") {
		t.Fatal("second request should pass")
	}
	if limiter.Allow("user-1") {
		t.Fatal("third request should be rejected")
	}

	now = now.Add(time.Minute)
	if !limiter.Allow("user-1") {
		t.Fatal("request in next window should pass")
	}
}
