// Package accrual — anti-corruption layer к внешней системе расчёта
// начислений: HTTP-клиент GET /api/orders/{number} и перевод внешних
// статусов в наш Result. Формат внешнего сервиса известен только этому пакету.
package accrual

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// ErrOrderNotRegistered — система расчёта ответила 204: заказ ей неизвестен.
var ErrOrderNotRegistered = errors.New("accrual: заказ не зарегистрирован в системе расчёта")

const defaultRetryAfter = time.Minute

// TooManyRequestsError — система расчёта ответила 429; RetryAfter — пауза
// из заголовка Retry-After (минута, если заголовок отсутствует или кривой).
type TooManyRequestsError struct {
	RetryAfter time.Duration
}

// Error реализует error.
func (e *TooManyRequestsError) Error() string {
	return fmt.Sprintf("accrual: превышен лимит запросов, повтор через %s", e.RetryAfter)
}

type responseDTO struct {
	Order   string             `json:"order"`
	Status  string             `json:"status"`
	Accrual *valueobject.Money `json:"accrual"`
}

// Client — HTTP-клиент системы расчёта начислений.
type Client struct {
	baseURL string
	http    doer
}

// NewClient собирает клиент; nil вместо httpClient заменяется http.DefaultClient.
func NewClient(baseURL string, httpClient *http.Client) Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return Client{baseURL: baseURL, http: newRetryDoer(httpClient, defaultRetryConfig())}
}

// Fetch запрашивает расчёт по номеру заказа. Возвращает ErrOrderNotRegistered
// на 204 и *TooManyRequestsError на 429.
func (c Client) Fetch(ctx context.Context, number string) (Result, error) {
	url := c.baseURL + "/api/orders/" + number

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Result{}, fmt.Errorf("accrual: сборка запроса: %w", err)
	}

	response, err := c.http.Do(request)
	if err != nil {
		return Result{}, fmt.Errorf("accrual: запрос к системе расчёта: %w", err)
	}
	defer response.Body.Close()

	switch response.StatusCode {
	case http.StatusOK:
		return decodeResult(response)

	case http.StatusNoContent:
		return Result{}, ErrOrderNotRegistered

	case http.StatusTooManyRequests:
		return Result{}, &TooManyRequestsError{RetryAfter: retryAfter(response.Header)}

	default:
		return Result{}, fmt.Errorf("accrual: неожиданный статус %d", response.StatusCode)
	}
}

func decodeResult(response *http.Response) (Result, error) {
	var dto responseDTO
	if err := json.NewDecoder(response.Body).Decode(&dto); err != nil {
		return Result{}, fmt.Errorf("accrual: разбор ответа: %w", err)
	}

	return newResult(dto.Status, dto.Accrual)
}

func retryAfter(header http.Header) time.Duration {
	value := header.Get("Retry-After")
	if value == "" {
		return defaultRetryAfter
	}

	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return defaultRetryAfter
	}

	return time.Duration(seconds) * time.Second
}
