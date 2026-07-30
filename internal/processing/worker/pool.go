// Package worker — фоновый пул процессинга.
package worker

import (
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	"github.com/a-aleesshin/gophermart/internal/accrual"
	"github.com/a-aleesshin/gophermart/internal/order"
)

type orderSource interface {
	ListPending(ctx context.Context, limit int) ([]order.Order, error)
}

type orderProcessor interface {
	Handle(ctx context.Context, o order.Order) error
}

// Config — настройки пула; нулевые значения заменяются дефолтами
// (4 воркера, тик 1 секунда, батч 50 заказов).
type Config struct {
	Workers      int
	PollInterval time.Duration
	BatchSize    int
}

func (c Config) withDefaults() Config {
	if c.Workers <= 0 {
		c.Workers = 4
	}
	if c.PollInterval <= 0 {
		c.PollInterval = time.Second
	}
	if c.BatchSize <= 0 {
		c.BatchSize = 50
	}

	return c
}

// Pool — пул горутин фоновой обработки заказов.
type Pool struct {
	source    orderSource
	processor orderProcessor
	cfg       Config
	log       *slog.Logger
	limiter   *rateLimiter
}

// New собирает пул с общим rate-limiter'ом на всех воркеров.
func New(source orderSource, processor orderProcessor, cfg Config, log *slog.Logger) *Pool {
	return &Pool{
		source:    source,
		processor: processor,
		cfg:       cfg.withDefaults(),
		log:       log,
		limiter:   newRateLimiter(time.Now),
	}
}

// Run запускает воркеров и цикл поллинга; блокируется до отмены ctx,
// затем дожидается завершения всех воркеров.
func (p *Pool) Run(ctx context.Context) error {
	jobs := make(chan order.Order, p.cfg.Workers)

	var wg sync.WaitGroup

	wg.Add(p.cfg.Workers)
	for range p.cfg.Workers {
		go func() {
			defer wg.Done()
			p.work(ctx, jobs)
		}()
	}

	p.log.Info("процессинг запущен", "workers", p.cfg.Workers, "poll_interval", p.cfg.PollInterval)

	p.poll(ctx, jobs)

	wg.Wait()
	p.log.Info("процессинг остановлен")

	return nil
}

func (p *Pool) poll(ctx context.Context, jobs chan<- order.Order) {
	defer close(jobs)

	ticker := time.NewTicker(p.cfg.PollInterval)
	defer ticker.Stop()

	for {
		p.dispatch(ctx, jobs)

		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (p *Pool) dispatch(ctx context.Context, jobs chan<- order.Order) {
	orders, err := p.source.ListPending(ctx, p.cfg.BatchSize)
	if err != nil {
		if ctx.Err() != nil {
			return
		}

		p.log.Error("процессинг: чтение необработанных заказов", "error", err)

		return
	}

	for _, o := range orders {
		select {
		case jobs <- o:
		case <-ctx.Done():
			return
		}
	}
}

func (p *Pool) work(ctx context.Context, jobs <-chan order.Order) {
	for o := range jobs {
		if ctx.Err() != nil {
			return
		}

		if err := p.limiter.Wait(ctx); err != nil {
			return
		}

		p.process(ctx, o)
	}
}

func (p *Pool) process(ctx context.Context, o order.Order) {
	err := p.processor.Handle(ctx, o)
	if err == nil {
		return
	}

	var tooMany *accrual.TooManyRequestsError
	if errors.As(err, &tooMany) {
		p.limiter.Pause(tooMany.RetryAfter)
		p.log.Warn("процессинг: превышен лимит запросов, пауза", "retry_after", tooMany.RetryAfter)

		return
	}

	p.log.Error("процессинг: обработка заказа",
		"number", o.Number().String(),
		"error", err,
	)
}
