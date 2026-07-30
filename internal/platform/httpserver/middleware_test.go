package httpserver_test

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

func discardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func captureLogger() (*slog.Logger, *bytes.Buffer) {
	var buf bytes.Buffer

	return slog.New(slog.NewTextHandler(&buf, nil)), &buf
}

func decodeErrorBody(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var payload struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело ответа не JSON: %v (%q)", err, recorder.Body.String())
	}

	return payload.Error
}

func TestChain_OrderIsOutermostFirst(t *testing.T) {
	// Arrange
	var order []string

	mark := func(name string) httpserver.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}

	final := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		order = append(order, "handler")
	})

	// Act
	handler := httpserver.Chain(final, mark("first"), mark("second"))
	handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	// Assert — первый в списке должен отработать раньше всех
	want := []string{"first", "second", "handler"}
	if strings.Join(order, ",") != strings.Join(want, ",") {
		t.Errorf("порядок = %v, ожидался %v", order, want)
	}
}

func TestChain_NoMiddlewares(t *testing.T) {
	// Arrange
	called := false
	final := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })

	// Act
	httpserver.Chain(final).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	// Assert
	if !called {
		t.Error("обработчик без middleware должен вызываться напрямую")
	}
}

// --- Recover ---

func TestRecover_CatchesPanic(t *testing.T) {
	// Arrange
	log, logs := captureLogger()
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("что-то пошло не так")
	})
	recorder := httptest.NewRecorder()

	// Act
	httpserver.Recover(log)(panicking).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/user/register", nil))

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, ожидался application/json", got)
	}
	if got := decodeErrorBody(t, recorder); got != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %q, ожидался обобщённый текст статуса", got)
	}
	if strings.Contains(recorder.Body.String(), "что-то пошло не так") {
		t.Errorf("текст паники утёк в ответ: %q", recorder.Body.String())
	}
	if !strings.Contains(logs.String(), "что-то пошло не так") {
		t.Errorf("паника не залогирована: %q", logs.String())
	}
}

func TestRecover_PassesThroughWhenNoPanic(t *testing.T) {
	// Arrange
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	})
	recorder := httptest.NewRecorder()

	// Act
	httpserver.Recover(discardLogger())(ok).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	// Assert
	if recorder.Code != http.StatusCreated {
		t.Errorf("статус = %d, ожидался 201", recorder.Code)
	}
	if recorder.Body.String() != "ok" {
		t.Errorf("тело = %q, ожидалось %q", recorder.Body.String(), "ok")
	}
}

func TestRecover_InsideGzipReturns500(t *testing.T) {
	// Arrange
	log := discardLogger()
	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	handler := httpserver.Chain(panicking,
		httpserver.Recover(log),
		httpserver.RequestLogger(log),
		httpserver.Gzip,
		httpserver.Recover(log),
	)

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()

	// Act
	handler.ServeHTTP(recorder, request)

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, ожидался gzip", got)
	}

	reader, err := gzip.NewReader(recorder.Body)
	if err != nil {
		t.Fatalf("тело не является валидным gzip: %v", err)
	}
	defer reader.Close()

	body, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("распаковка тела: %v", err)
	}

	var payload struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		t.Fatalf("тело не JSON: %v (%q)", err, body)
	}
	if payload.Error != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %q, ожидался обобщённый текст статуса", payload.Error)
	}
	if strings.Contains(string(body), "boom") {
		t.Errorf("текст паники утёк в ответ: %q", body)
	}
}

// --- RequestLogger ---

func TestRequestLogger_LogsRequest(t *testing.T) {
	// Arrange
	log, logs := captureLogger()
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("body"))
	})
	recorder := httptest.NewRecorder()

	// Act
	httpserver.RequestLogger(log)(handler).
		ServeHTTP(recorder, httptest.NewRequest(http.MethodPost, "/api/user/login", nil))

	// Assert
	if recorder.Code != http.StatusCreated {
		t.Errorf("статус = %d, ожидался 201", recorder.Code)
	}
	if recorder.Body.String() != "body" {
		t.Errorf("тело = %q", recorder.Body.String())
	}

	logged := logs.String()
	for _, want := range []string{"POST", "/api/user/login", "status=201"} {
		if !strings.Contains(logged, want) {
			t.Errorf("в логе нет %q: %q", want, logged)
		}
	}
}

func TestRequestLogger_DefaultStatusIsOK(t *testing.T) {
	// Arrange
	log, logs := captureLogger()
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("implicit 200"))
	})

	// Act
	httpserver.RequestLogger(log)(handler).
		ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/", nil))

	// Assert
	if !strings.Contains(logs.String(), "status=200") {
		t.Errorf("ожидался status=200 в логе: %q", logs.String())
	}
}

// --- Gzip ---

func TestGzip_CompressesResponse(t *testing.T) {
	// Arrange
	const payload = `{"access_token":"value"}`
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(payload))
	})

	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	recorder := httptest.NewRecorder()

	// Act
	httpserver.Gzip(handler).ServeHTTP(recorder, request)

	// Assert
	if got := recorder.Header().Get("Content-Encoding"); got != "gzip" {
		t.Fatalf("Content-Encoding = %q, ожидался gzip", got)
	}

	reader, err := gzip.NewReader(recorder.Body)
	if err != nil {
		t.Fatalf("ответ не является gzip: %v", err)
	}
	defer reader.Close()

	decompressed, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("распаковка ответа: %v", err)
	}
	if string(decompressed) != payload {
		t.Errorf("после распаковки = %q, ожидалось %q", decompressed, payload)
	}
}

func TestGzip_SkipsWhenClientDoesNotAccept(t *testing.T) {
	// Arrange
	const payload = "plain body"
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(payload))
	})
	recorder := httptest.NewRecorder()

	// Act — без Accept-Encoding
	httpserver.Gzip(handler).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/", nil))

	// Assert
	if got := recorder.Header().Get("Content-Encoding"); got != "" {
		t.Errorf("Content-Encoding = %q, ожидался пустой", got)
	}
	if recorder.Body.String() != payload {
		t.Errorf("тело = %q, ожидалось несжатое %q", recorder.Body.String(), payload)
	}
}

func TestGzip_DecompressesRequest(t *testing.T) {
	// Arrange
	const payload = `{"login":"vasya","password":"secret123"}`

	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write([]byte(payload)); err != nil {
		t.Fatalf("подготовка тела: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("подготовка тела: %v", err)
	}

	var received string
	handler := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("чтение тела: %v", err)

			return
		}
		received = string(body)
	})

	request := httptest.NewRequest(http.MethodPost, "/api/user/login", &compressed)
	request.Header.Set("Content-Encoding", "gzip")

	// Act
	httpserver.Gzip(handler).ServeHTTP(httptest.NewRecorder(), request)

	// Assert — обработчик увидел распакованное тело
	if received != payload {
		t.Errorf("обработчик получил %q, ожидалось %q", received, payload)
	}
}

func TestGzip_RejectsBrokenRequestBody(t *testing.T) {
	// Arrange — заголовок обещает gzip, а тело им не является
	called := false
	handler := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { called = true })

	request := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("не gzip"))
	request.Header.Set("Content-Encoding", "gzip")
	recorder := httptest.NewRecorder()

	// Act
	httpserver.Gzip(handler).ServeHTTP(recorder, request)

	// Assert
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("статус = %d, ожидался 400", recorder.Code)
	}
	if called {
		t.Error("обработчик не должен вызываться при битом теле")
	}
	if got := decodeErrorBody(t, recorder); got != http.StatusText(http.StatusBadRequest) {
		t.Errorf("error = %q", got)
	}
}
