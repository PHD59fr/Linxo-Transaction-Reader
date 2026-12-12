package api

import (
	"sync"
	"time"
)

const (
	maxAuthFailures   = 10
	authFailureWindow = time.Minute
)

// authLimiter counts failed authentications per client IP over a fixed window.
type authLimiter struct {
	mu       sync.Mutex
	start    time.Time
	failures map[string]int
}

func newAuthLimiter() *authLimiter {
	return &authLimiter{start: time.Now(), failures: make(map[string]int)}
}

// reset starts a new window once the current one is over. l.mu must be held.
func (l *authLimiter) reset() {
	if time.Since(l.start) >= authFailureWindow {
		l.start = time.Now()
		l.failures = make(map[string]int)
	}
}

func (l *authLimiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reset()
	return l.failures[ip] >= maxAuthFailures
}

func (l *authLimiter) fail(ip string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.reset()
	l.failures[ip]++
}
