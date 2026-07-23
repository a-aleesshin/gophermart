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

var ErrOrderNotRegistered = errors.New("accrual: заказ не зарегистрирован в системе расчёта")

const defaultRetryAfter = time.Minute

type TooManyRequestsError struct {
	RetryAfter time.Duration
}

func (e *TooManyRequestsError) Error() string {
	return fmt.Sprintf("accrual: превышен лимит запросов, повтор через %s", e.RetryAfter)
}

type responseDTO struct {
	Order   string             `json:"order"`
	Status  string             `json:"status"`
	Accrual *valueobject.Money `json:"accrual"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func NewClient(baseURL string, httpClient *http.Client) Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}

	return Client{baseURL: baseURL, http: httpClient}
}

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
