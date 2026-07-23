package worker

import (
	"context"
	"sync"
	"time"
)

type rateLimiter struct {
	mu    sync.Mutex
	until time.Time
	now   func() time.Time
}

func newRateLimiter(now func() time.Time) *rateLimiter {
	if now == nil {
		now = time.Now
	}

	return &rateLimiter{now: now}
}

func (l *rateLimiter) Pause(d time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	candidate := l.now().Add(d)
	if candidate.After(l.until) {
		l.until = candidate
	}
}

func (l *rateLimiter) Wait(ctx context.Context) error {
	l.mu.Lock()
	wait := l.until.Sub(l.now())
	l.mu.Unlock()

	if wait <= 0 {
		return nil
	}

	timer := time.NewTimer(wait)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
