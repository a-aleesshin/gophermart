package accrual

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

var errTransport = errors.New("transport boom")

type call struct {
	status int
	err    error
}

type sequenceDoer struct {
	calls   []call
	invoked int
}

func (d *sequenceDoer) Do(*http.Request) (*http.Response, error) {
	index := d.invoked
	d.invoked++

	if index >= len(d.calls) {
		index = len(d.calls) - 1
	}

	c := d.calls[index]
	if c.err != nil {
		return nil, c.err
	}

	return &http.Response{
		StatusCode: c.status,
		Body:       io.NopCloser(strings.NewReader("body")),
	}, nil
}

func fastRetry(next doer) retryDoer {
	return newRetryDoer(next, retryConfig{
		attempts:    3,
		baseBackoff: time.Millisecond,
		maxBackoff:  time.Millisecond,
	})
}

func request(t *testing.T, ctx context.Context) *http.Request {
	t.Helper()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://accrual/api/orders/1", nil)
	if err != nil {
		t.Fatalf("подготовка запроса: %v", err)
	}

	return req
}

func TestRetryDoer_RetriesOn5xxThenSucceeds(t *testing.T) {
	// Arrange
	next := &sequenceDoer{calls: []call{{status: 500}, {status: 500}, {status: 200}}}
	doer := fastRetry(next)

	// Act
	resp, err := doer.Do(request(t, context.Background()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("статус = %d, ожидался 200", resp.StatusCode)
	}
	if next.invoked != 3 {
		t.Errorf("сделано %d попыток, ожидалось 3", next.invoked)
	}
}

func TestRetryDoer_ExhaustsOn5xx(t *testing.T) {
	// Arrange — все попытки 500
	next := &sequenceDoer{calls: []call{{status: 500}}}
	doer := fastRetry(next)

	// Act
	resp, err := doer.Do(request(t, context.Background()))

	// Assert — отдаёт последний 5xx-ответ, пусть Fetch трактует его как ошибку
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.StatusCode != 500 {
		t.Errorf("статус = %d, ожидался 500", resp.StatusCode)
	}
	if next.invoked != 3 {
		t.Errorf("сделано %d попыток, ожидалось 3", next.invoked)
	}
}

func TestRetryDoer_DoesNotRetryClientCodes(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{name: "429 не ретраится", status: http.StatusTooManyRequests},
		{name: "400 не ретраится", status: http.StatusBadRequest},
		{name: "204 не ретраится", status: http.StatusNoContent},
		{name: "200 не ретраится", status: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			next := &sequenceDoer{calls: []call{{status: tt.status}}}
			doer := fastRetry(next)

			// Act
			resp, err := doer.Do(request(t, context.Background()))

			// Assert
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if resp.StatusCode != tt.status {
				t.Errorf("статус = %d, ожидался %d", resp.StatusCode, tt.status)
			}
			if next.invoked != 1 {
				t.Errorf("сделано %d попыток, ожидалась 1 (без ретрая)", next.invoked)
			}
		})
	}
}

func TestRetryDoer_RetriesTransportError(t *testing.T) {
	// Arrange — две транспортные ошибки, потом успех
	next := &sequenceDoer{calls: []call{{err: errTransport}, {err: errTransport}, {status: 200}}}
	doer := fastRetry(next)

	// Act
	resp, err := doer.Do(request(t, context.Background()))

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Errorf("статус = %d, ожидался 200", resp.StatusCode)
	}
	if next.invoked != 3 {
		t.Errorf("сделано %d попыток, ожидалось 3", next.invoked)
	}
}

func TestRetryDoer_TransportErrorExhausted(t *testing.T) {
	// Arrange — всегда транспортная ошибка
	next := &sequenceDoer{calls: []call{{err: errTransport}}}
	doer := fastRetry(next)

	// Act
	_, err := doer.Do(request(t, context.Background()))

	// Assert — исходная ошибка пробрасывается
	if !errors.Is(err, errTransport) {
		t.Fatalf("ошибка = %v, ожидалась errTransport", err)
	}
	if next.invoked != 3 {
		t.Errorf("сделано %d попыток, ожидалось 3", next.invoked)
	}
}

func TestRetryDoer_RespectsContextDuringBackoff(t *testing.T) {
	// Arrange
	next := &sequenceDoer{calls: []call{{status: 500}}}
	doer := fastRetry(next)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// Act
	_, err := doer.Do(request(t, ctx))

	// Assert
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ошибка = %v, ожидалась context.Canceled", err)
	}
	if next.invoked != 1 {
		t.Errorf("сделано %d попыток, ожидалась 1 (до отмены в бэкоффе)", next.invoked)
	}
}
