package httpserver_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

func listenOnFreePort(t *testing.T) (net.Listener, string) {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("выбор свободного порта: %v", err)
	}

	return listener, listener.Addr().String()
}

func TestServer_ShutsDownOnContextCancel(t *testing.T) {
	// Arrange
	server := httpserver.New(":0", http.NewServeMux(), discardLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	// Act
	go func() { done <- server.Run(ctx) }()

	// даём слушателю подняться, затем гасим
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Assert
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("Run вернул ошибку при штатной остановке: %v", err)
		}

	case <-time.After(3 * time.Second):
		t.Fatal("Run не завершился после отмены контекста")
	}
}

func TestServer_ReturnsListenError(t *testing.T) {
	// Arrange
	server := httpserver.New("некорректный-адрес", http.NewServeMux(), discardLogger())

	done := make(chan error, 1)

	// Act
	go func() { done <- server.Run(context.Background()) }()

	// Assert
	select {
	case err := <-done:
		if err == nil {
			t.Error("ожидалась ошибка прослушивания, получен nil")
		}

	case <-time.After(3 * time.Second):
		t.Fatal("Run не вернул ошибку прослушивания")
	}
}

func TestServer_ServesRequestsUntilShutdown(t *testing.T) {
	// Arrange
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ping", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	listener, address := listenOnFreePort(t)
	if err := listener.Close(); err != nil {
		t.Fatalf("освобождение порта: %v", err)
	}

	server := httpserver.New(address, mux, discardLogger())

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)
	go func() { done <- server.Run(ctx) }()

	time.Sleep(50 * time.Millisecond)

	// Act
	response, err := http.Get("http://" + address + "/ping")

	// Assert
	if err != nil {
		t.Fatalf("запрос к серверу: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusNoContent {
		t.Errorf("статус = %d, ожидался 204", response.StatusCode)
	}

	cancel()

	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("Run не завершился после отмены контекста")
	}
}
