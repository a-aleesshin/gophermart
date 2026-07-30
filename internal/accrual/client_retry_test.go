package accrual_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/accrual"
)

func TestClient_Fetch_RetriesTransient5xx(t *testing.T) {
	// Arrange
	var requests int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if atomic.AddInt32(&requests, 1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)

			return
		}

		_, _ = w.Write([]byte(`{"order":"12345678903","status":"PROCESSED","accrual":500}`))
	}))
	t.Cleanup(server.Close)

	client := accrual.NewClient(server.URL, server.Client())

	// Act
	result, err := client.Fetch(context.Background(), "12345678903")

	// Assert
	if err != nil {
		t.Fatalf("Fetch не восстановился после 500: %v", err)
	}
	if result.Status() != accrual.StatusProcessed {
		t.Errorf("статус = %v, ожидался Processed", result.Status())
	}
	if got := atomic.LoadInt32(&requests); got != 2 {
		t.Errorf("сделано %d запросов, ожидалось 2 (500 + ретрай)", got)
	}
}
