package worker

import (
	"context"
	"testing"
	"time"
)

type clock struct {
	now time.Time
}

func (c *clock) Now() time.Time { return c.now }

func TestRateLimiter_NoPausePassesImmediately(t *testing.T) {
	// Arrange
	clk := &clock{now: time.Now()}
	limiter := newRateLimiter(clk.Now)

	// Act & Assert
	if err := limiter.Wait(context.Background()); err != nil {
		t.Fatalf("Wait без паузы вернул ошибку: %v", err)
	}
}

func TestRateLimiter_WaitsUntilPauseElapses(t *testing.T) {
	// Arrange
	clk := &clock{now: time.Now()}
	limiter := newRateLimiter(clk.Now)

	limiter.Pause(time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	// Act
	err := limiter.Wait(ctx)

	// Assert
	if err == nil {
		t.Fatal("Wait должен был блокировать до истечения паузы")
	}

	// Arrange
	clk.now = clk.now.Add(2 * time.Minute)

	// Act & Assert
	if err := limiter.Wait(context.Background()); err != nil {
		t.Fatalf("после истечения паузы Wait вернул ошибку: %v", err)
	}
}

func TestRateLimiter_PauseTakesLatest(t *testing.T) {
	// Arrange
	clk := &clock{now: time.Now()}
	limiter := newRateLimiter(clk.Now)

	limiter.Pause(time.Hour)
	limiter.Pause(time.Second)

	clk.now = clk.now.Add(2 * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()

	// Act
	err := limiter.Wait(ctx)

	// Assert
	if err == nil {
		t.Error("короткая пауза не должна укорачивать длинную")
	}
}

func TestRateLimiter_WaitRespectsContext(t *testing.T) {
	// Arrange
	clk := &clock{now: time.Now()}
	limiter := newRateLimiter(clk.Now)
	limiter.Pause(time.Hour)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act
	err := limiter.Wait(ctx)

	// Assert
	if err == nil {
		t.Error("Wait должен вернуть ошибку на отменённом контексте")
	}
}
