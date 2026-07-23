package accrual_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/accrual"
)

// serverStub описывает, чем ответит поддельная система расчёта.
type serverStub struct {
	status     int
	body       string
	retryAfter string
}

func newClient(t *testing.T, stub serverStub) (accrual.Client, *string) {
	t.Helper()

	var gotPath string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path

		if stub.retryAfter != "" {
			w.Header().Set("Retry-After", stub.retryAfter)
		}
		if stub.status != 0 {
			w.WriteHeader(stub.status)
		}
		if stub.body != "" {
			_, _ = w.Write([]byte(stub.body))
		}
	}))
	t.Cleanup(server.Close)

	return accrual.NewClient(server.URL, server.Client()), &gotPath
}

func TestClient_Fetch_Processed(t *testing.T) {
	// Arrange
	client, gotPath := newClient(t, serverStub{
		status: http.StatusOK,
		body:   `{"order":"12345678903","status":"PROCESSED","accrual":500}`,
	})

	// Act
	result, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	// путь собран верно
	if *gotPath != "/api/orders/12345678903" {
		t.Errorf("запрошен путь %q, ожидался /api/orders/12345678903", *gotPath)
	}
	if result.Status() != accrual.StatusProcessed {
		t.Errorf("статус = %v, ожидался Processed", result.Status())
	}
	accrualSum, has := result.Accrual()
	if !has {
		t.Fatal("ожидалось начисление")
	}
	if accrualSum.Minor() != 50000 {
		t.Errorf("начисление = %d минорных, ожидалось 50000 (500 баллов)", accrualSum.Minor())
	}
}

// PROCESSED без поля accrual: заказ рассчитан, но начисления нет.
func TestClient_Fetch_ProcessedWithoutAccrual(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{
		status: http.StatusOK,
		body:   `{"order":"12345678903","status":"PROCESSED"}`,
	})

	// Act
	result, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.Status() != accrual.StatusProcessed {
		t.Errorf("статус = %v, ожидался Processed", result.Status())
	}
	if _, has := result.Accrual(); has {
		t.Error("начисления быть не должно")
	}
}

// REGISTERED и PROCESSING оба схлопываются в StatusProcessing.
func TestClient_Fetch_StatusMapping(t *testing.T) {
	tests := []struct {
		name       string
		external   string
		wantStatus accrual.Status
	}{
		{name: "REGISTERED → Processing", external: "REGISTERED", wantStatus: accrual.StatusProcessing},
		{name: "PROCESSING → Processing", external: "PROCESSING", wantStatus: accrual.StatusProcessing},
		{name: "INVALID → Invalid", external: "INVALID", wantStatus: accrual.StatusInvalid},
		{name: "PROCESSED → Processed", external: "PROCESSED", wantStatus: accrual.StatusProcessed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			client, _ := newClient(t, serverStub{
				status: http.StatusOK,
				body:   `{"order":"12345678903","status":"` + tt.external + `"}`,
			})

			// Act
			result, err := client.Fetch(context.Background(), "12345678903")

			// Assert
			if err != nil {
				t.Fatalf("неожиданная ошибка: %v", err)
			}
			if result.Status() != tt.wantStatus {
				t.Errorf("статус = %v, ожидался %v", result.Status(), tt.wantStatus)
			}
		})
	}
}

func TestClient_Fetch_UnknownStatus(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{
		status: http.StatusOK,
		body:   `{"order":"12345678903","status":"WAT"}`,
	})

	// Act
	_, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	if !errors.Is(err, accrual.ErrUnknownStatus) {
		t.Fatalf("ошибка = %v, ожидалась ErrUnknownStatus", err)
	}
}

// 204 — заказ не зарегистрирован: отдельный исход, не общий сбой.
func TestClient_Fetch_NotRegistered(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{status: http.StatusNoContent})

	// Act
	_, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	if !errors.Is(err, accrual.ErrOrderNotRegistered) {
		t.Fatalf("ошибка = %v, ожидалась ErrOrderNotRegistered", err)
	}
}

// 429 несёт паузу из Retry-After: по ней воркер тормозит.
func TestClient_Fetch_TooManyRequests(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{
		status:     http.StatusTooManyRequests,
		retryAfter: "60",
		body:       "No more than N requests per minute allowed",
	})

	// Act
	_, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	var tooMany *accrual.TooManyRequestsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("ошибка = %v, ожидалась *TooManyRequestsError", err)
	}
	if tooMany.RetryAfter != time.Minute {
		t.Errorf("RetryAfter = %v, ожидалось 60s", tooMany.RetryAfter)
	}
}

// 429 без Retry-After → дефолтная пауза, а не мгновенный повтор.
func TestClient_Fetch_TooManyRequestsWithoutHeader(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{status: http.StatusTooManyRequests})

	// Act
	_, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	var tooMany *accrual.TooManyRequestsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("ошибка = %v, ожидалась *TooManyRequestsError", err)
	}
	if tooMany.RetryAfter <= 0 {
		t.Errorf("RetryAfter = %v, ожидалась положительная дефолтная пауза", tooMany.RetryAfter)
	}
}

func TestClient_Fetch_ServerError(t *testing.T) {
	// Arrange
	client, _ := newClient(t, serverStub{status: http.StatusInternalServerError})

	// Act
	_, err := client.Fetch(context.Background(), "12345678903")

	// Assert — 500 это сбой, но НЕ один из особых исходов
	if err == nil {
		t.Fatal("ожидалась ошибка на 500")
	}
	if errors.Is(err, accrual.ErrOrderNotRegistered) {
		t.Error("500 не должен маскироваться под ErrOrderNotRegistered")
	}
	var tooMany *accrual.TooManyRequestsError
	if errors.As(err, &tooMany) {
		t.Error("500 не должен выглядеть как TooManyRequestsError")
	}
}
