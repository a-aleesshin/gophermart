package accrual

import (
	"context"
	"io"
	"math/rand/v2"
	"net/http"
	"time"
)

// doer — минимальный контракт http.Client. Через него Fetch работает с любым
// исполнителем запроса, поэтому ретраи добавляются обёрткой, а код Fetch не
// меняется (по-прежнему c.http.Do).
type doer interface {
	Do(req *http.Request) (*http.Response, error)
}

type retryConfig struct {
	attempts    int
	baseBackoff time.Duration
	maxBackoff  time.Duration
}

func defaultRetryConfig() retryConfig {
	return retryConfig{
		attempts:    3,
		baseBackoff: 100 * time.Millisecond,
		maxBackoff:  2 * time.Second,
	}
}

// retryDoer повторяет запрос при транспортных ошибках и 5xx.
//
// Что НЕ ретраится и уходит наверх как есть:
//   - 429 — его обрабатывает воркер своим общим rate-limiter'ом; ретрай здесь
//     спрятал бы сигнал «сбавь темп»;
//   - прочие 4xx — постоянные ошибки клиента;
//   - 2xx/204 — успех.
//
// Повторяются только идемпотентные запросы; у accrual все запросы — GET.
type retryDoer struct {
	next doer
	cfg  retryConfig
}

func newRetryDoer(next doer, cfg retryConfig) retryDoer {
	if cfg.attempts < 1 {
		cfg.attempts = 1
	}

	return retryDoer{next: next, cfg: cfg}
}

func (d retryDoer) Do(req *http.Request) (*http.Response, error) {
	var (
		resp *http.Response
		err  error
	)

	for attempt := 1; attempt <= d.cfg.attempts; attempt++ {
		if attempt > 1 {
			if waitErr := sleep(req.Context(), d.backoff(attempt-1)); waitErr != nil {
				return nil, waitErr
			}
		}

		resp, err = d.next.Do(req)

		switch {
		case err != nil:
			// транспортная ошибка — повторяем

		case resp.StatusCode < http.StatusInternalServerError:
			// успех или неретраибельный код (в т.ч. 429/4xx) — отдаём как есть
			return resp, nil

		default:
			// 5xx — повторяем; тело освобождаем, кроме последней попытки,
			// чтобы соединение вернулось в пул.
			if attempt < d.cfg.attempts {
				drainAndClose(resp.Body)
			}
		}
	}

	// Попытки исчерпаны — отдаём последний результат (транспортную ошибку или
	// 5xx-ответ), пусть Fetch трактует его как обычно.
	return resp, err
}

// backoff — экспоненциальная задержка с полным джиттером и потолком. Джиттер
// разводит воркеров, чтобы после общего сбоя они не били по системе синхронно.
func (d retryDoer) backoff(retry int) time.Duration {
	exp := d.cfg.baseBackoff << (retry - 1)
	if exp <= 0 || exp > d.cfg.maxBackoff {
		exp = d.cfg.maxBackoff
	}

	return time.Duration(rand.Int64N(int64(exp)))
}

func sleep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}

	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// drainAndClose дочитывает немного тела и закрывает его, чтобы keep-alive
// соединение вернулось в пул.
func drainAndClose(body io.ReadCloser) {
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 4096))
	_ = body.Close()
}
