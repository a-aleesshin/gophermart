package worker

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func testOrder(t *testing.T, number string) order.Order {
	t.Helper()

	num, err := order.NewNumber(number)
	if err != nil {
		t.Fatalf("подготовка номера: %v", err)
	}

	userID, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return order.OrderLoad(num, userID, order.StatusNew(), nil, time.Now())
}

type fakeSource struct {
	mu       sync.Mutex
	orders   []order.Order
	returned bool
}

func (s *fakeSource) ListPending(_ context.Context, _ int) ([]order.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.returned {
		return nil, nil
	}
	s.returned = true

	return s.orders, nil
}

type spyProcessor struct {
	handled chan string
	err     error
}

func (p *spyProcessor) Handle(_ context.Context, o order.Order) error {
	p.handled <- o.Number().String()

	return p.err
}

func TestPool_ProcessesPendingOrders(t *testing.T) {
	// Arrange
	source := &fakeSource{orders: []order.Order{
		testOrder(t, "12345678903"),
		testOrder(t, "9278923470"),
	}}
	processor := &spyProcessor{handled: make(chan string, 2)}

	pool := New(source, processor, Config{Workers: 2, PollInterval: 5 * time.Millisecond, BatchSize: 10}, discardLogger())

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		_ = pool.Run(ctx)
		close(done)
	}()

	// Act & Assert — оба заказа обработаны
	seen := map[string]bool{}
	for range 2 {
		select {
		case number := <-processor.handled:
			seen[number] = true
		case <-time.After(2 * time.Second):
			t.Fatalf("заказы не обработаны за отведённое время, обработано: %v", seen)
		}
	}

	if !seen["12345678903"] || !seen["9278923470"] {
		t.Errorf("обработаны не все заказы: %v", seen)
	}

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился после отмены контекста")
	}
}

func TestPool_StopsOnContextCancel(t *testing.T) {
	// Arrange
	source := &fakeSource{orders: nil}
	processor := &spyProcessor{handled: make(chan string, 1)}

	pool := New(source, processor, Config{Workers: 1, PollInterval: 5 * time.Millisecond}, discardLogger())

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan struct{})
	go func() {
		_ = pool.Run(ctx)
		close(done)
	}()

	// Act
	time.Sleep(20 * time.Millisecond)
	cancel()

	// Assert
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Run не завершился после отмены контекста")
	}
}

func TestConfig_WithDefaults(t *testing.T) {
	// Act
	cfg := Config{}.withDefaults()

	// Assert
	if cfg.Workers <= 0 {
		t.Errorf("Workers = %d, ожидалось положительное умолчание", cfg.Workers)
	}
	if cfg.PollInterval <= 0 {
		t.Errorf("PollInterval = %v, ожидалось положительное умолчание", cfg.PollInterval)
	}
	if cfg.BatchSize <= 0 {
		t.Errorf("BatchSize = %d, ожидалось положительное умолчание", cfg.BatchSize)
	}

	custom := Config{Workers: 8, PollInterval: time.Minute, BatchSize: 100}.withDefaults()
	if custom.Workers != 8 || custom.PollInterval != time.Minute || custom.BatchSize != 100 {
		t.Errorf("withDefaults перетёр заданные значения: %+v", custom)
	}
}
