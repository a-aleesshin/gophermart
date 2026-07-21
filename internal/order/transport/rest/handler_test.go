package rest_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/order"
	"github.com/a-aleesshin/gophermart/internal/order/transport/rest"
	"github.com/a-aleesshin/gophermart/internal/order/usecase"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

var errBoom = errors.New("boom")

const validNumber = "12345678903"

// --- фейки юзкейсов ---

type fakeUploader struct {
	result   usecase.UploadOrderResult
	err      error
	calls    int
	gotActor valueobject.UserID
	gotCmd   usecase.UploadOrderCommand
}

func (f *fakeUploader) Handle(
	_ context.Context,
	actor valueobject.UserID,
	command usecase.UploadOrderCommand,
) (usecase.UploadOrderResult, error) {
	f.calls++
	f.gotActor = actor
	f.gotCmd = command

	return f.result, f.err
}

type fakeLister struct {
	result   usecase.ListOrdersResult
	err      error
	calls    int
	gotActor valueobject.UserID
}

func (f *fakeLister) Handle(_ context.Context, actor valueobject.UserID) (usecase.ListOrdersResult, error) {
	f.calls++
	f.gotActor = actor

	return f.result, f.err
}

// --- хелперы ---

func mustNumber(t *testing.T, value string) order.Number {
	t.Helper()

	number, err := order.NewNumber(value)
	if err != nil {
		t.Fatalf("подготовка Number из %q: %v", value, err)
	}

	return number
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}

// withActor кладёт актора в контекст так же, как это делает Authenticator.
func withActor(request *http.Request, actor valueobject.UserID) *http.Request {
	return request.WithContext(httpserver.WithUserID(request.Context(), actor))
}

func postNumber(t *testing.T, body string, actor valueobject.UserID) *http.Request {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader(body))
	request.Header.Set("Content-Type", "text/plain")

	return withActor(request, actor)
}

func decodeError(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var payload struct {
		Error string `json:"error"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело ответа не JSON: %v (%q)", err, recorder.Body.String())
	}

	return payload.Error
}

// --- Upload ---

func TestHandler_Upload_Accepted(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	uploader := &fakeUploader{result: usecase.UploadOrderResult{AlreadyUploaded: false}}
	handler := rest.NewHandler(uploader, &fakeLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Upload(recorder, postNumber(t, validNumber, actor))

	// Assert
	if recorder.Code != http.StatusAccepted {
		t.Fatalf("статус = %d, ожидался 202 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	// актор взят из контекста, номер разобран из тела
	if !uploader.gotActor.Equals(actor) {
		t.Errorf("юзкейс получил актора %q, ожидался %q", uploader.gotActor.String(), actor.String())
	}
	if uploader.gotCmd.Number.String() != validNumber {
		t.Errorf("юзкейс получил номер %q, ожидался %q", uploader.gotCmd.Number.String(), validNumber)
	}
}

// Повторная загрузка своего номера — 200, а не 202.
func TestHandler_Upload_AlreadyUploaded(t *testing.T) {
	// Arrange
	uploader := &fakeUploader{result: usecase.UploadOrderResult{AlreadyUploaded: true}}
	handler := rest.NewHandler(uploader, &fakeLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Upload(recorder, postNumber(t, validNumber, mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200", recorder.Code)
	}
}

func TestHandler_Upload_WithoutActor(t *testing.T) {
	// Arrange — контекст без актора: middleware не отработал
	uploader := &fakeUploader{}
	handler := rest.NewHandler(uploader, &fakeLister{})
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest(http.MethodPost, "/api/user/orders", strings.NewReader(validNumber))

	// Act
	handler.Upload(recorder, request)

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if uploader.calls != 0 {
		t.Errorf("юзкейс вызван %d раз, ожидалось 0", uploader.calls)
	}
}

// Граница 400 против 422: «тело не похоже на запрос» против «это не номер».
func TestHandler_Upload_BadInput(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{name: "пустое тело", body: "", wantStatus: http.StatusBadRequest},
		{name: "только пробелы", body: "   ", wantStatus: http.StatusBadRequest},
		{name: "тело длиннее лимита", body: strings.Repeat("1", 200), wantStatus: http.StatusBadRequest},

		{name: "буквы", body: "abc", wantStatus: http.StatusUnprocessableEntity},
		{name: "цифры с дефисом", body: "1234-5678903", wantStatus: http.StatusUnprocessableEntity},
		{name: "не проходит Луна", body: "12345678901", wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			uploader := &fakeUploader{}
			handler := rest.NewHandler(uploader, &fakeLister{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Upload(recorder, postNumber(t, tt.body, mustUserID(t)))

			// Assert
			if recorder.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d (тело: %q)", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if decodeError(t, recorder) == "" {
				t.Error("ожидалось непустое поле error")
			}
			// до юзкейса дело не дошло
			if uploader.calls != 0 {
				t.Errorf("юзкейс вызван %d раз, ожидалось 0", uploader.calls)
			}
		})
	}
}

func TestHandler_Upload_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "номер чужой", err: order.ErrOwnedByAnother, wantStatus: http.StatusConflict},
		{name: "внутренняя ошибка", err: errBoom, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			handler := rest.NewHandler(&fakeUploader{err: tt.err}, &fakeLister{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Upload(recorder, postNumber(t, validNumber, mustUserID(t)))

			// Assert
			if recorder.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

func TestHandler_Upload_InternalErrorDoesNotLeak(t *testing.T) {
	// Arrange
	internal := errors.New(`pq: relation "orders" does not exist`)
	handler := rest.NewHandler(&fakeUploader{err: internal}, &fakeLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Upload(recorder, postNumber(t, validNumber, mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}
	if got := decodeError(t, recorder); got != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %q, ожидался обобщённый текст статуса", got)
	}
	if strings.Contains(recorder.Body.String(), "orders") {
		t.Errorf("внутренняя ошибка утекла в ответ: %q", recorder.Body.String())
	}
}

// --- List ---

func TestHandler_List_ReturnsOrders(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	uploadedAt := time.Date(2026, 7, 20, 15, 15, 45, 0, time.UTC)
	accrual := valueobject.NewMoney(50050)

	lister := &fakeLister{result: usecase.ListOrdersResult{Orders: []order.Order{
		order.OrderLoad(mustNumber(t, "9278923470"), actor, order.StatusProcessed(), &accrual, uploadedAt),
		order.OrderLoad(mustNumber(t, validNumber), actor, order.StatusNew(), nil, uploadedAt.Add(-time.Hour)),
	}}}

	handler := rest.NewHandler(&fakeUploader{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.List(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/orders", nil), actor))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, ожидался application/json", got)
	}
	if !lister.gotActor.Equals(actor) {
		t.Errorf("юзкейс получил актора %q, ожидался %q", lister.gotActor.String(), actor.String())
	}

	var payload []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело не JSON-массив: %v (%q)", err, recorder.Body.String())
	}

	if len(payload) != 2 {
		t.Fatalf("получено %d элементов, ожидалось 2", len(payload))
	}

	// первый — с начислением
	if payload[0]["number"] != "9278923470" {
		t.Errorf("number = %v, ожидался 9278923470", payload[0]["number"])
	}
	if payload[0]["status"] != "PROCESSED" {
		t.Errorf("status = %v, ожидался PROCESSED", payload[0]["status"])
	}
	if payload[0]["accrual"] != 500.5 {
		t.Errorf("accrual = %v, ожидалось 500.5", payload[0]["accrual"])
	}
	if payload[0]["uploaded_at"] != uploadedAt.Format(time.RFC3339) {
		t.Errorf("uploaded_at = %v, ожидалось %v", payload[0]["uploaded_at"], uploadedAt.Format(time.RFC3339))
	}

	// второй — без начисления: поля быть НЕ должно (ТЗ), а не accrual: 0
	if _, present := payload[1]["accrual"]; present {
		t.Errorf("у заказа без начисления поле accrual должно отсутствовать: %v", payload[1])
	}
	if payload[1]["status"] != "NEW" {
		t.Errorf("status = %v, ожидался NEW", payload[1]["status"])
	}
}

// Пустой список — 204 без тела, а не 200 с пустым массивом.
func TestHandler_List_EmptyReturns204(t *testing.T) {
	// Arrange
	lister := &fakeLister{result: usecase.ListOrdersResult{Orders: nil}}
	handler := rest.NewHandler(&fakeUploader{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.List(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/orders", nil), mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("статус = %d, ожидался 204", recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("при 204 тело должно быть пустым, получено %q", recorder.Body.String())
	}
}

func TestHandler_List_WithoutActor(t *testing.T) {
	// Arrange
	lister := &fakeLister{}
	handler := rest.NewHandler(&fakeUploader{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.List(recorder, httptest.NewRequest(http.MethodGet, "/api/user/orders", nil))

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if lister.calls != 0 {
		t.Errorf("юзкейс вызван %d раз, ожидалось 0", lister.calls)
	}
}

func TestHandler_List_PropagatesError(t *testing.T) {
	// Arrange
	handler := rest.NewHandler(&fakeUploader{}, &fakeLister{err: errBoom})
	recorder := httptest.NewRecorder()

	// Act
	handler.List(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/orders", nil), mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}
}

// --- Routes ---

// Оба маршрута обязаны быть внутри группы с middleware аутентификации:
// эндпоинт мимо неё — дыра в авторизации.
func TestHandler_Routes_AreAuthenticated(t *testing.T) {
	// Arrange
	actor := mustUserID(t)

	handler := rest.NewHandler(
		&fakeUploader{},
		&fakeLister{result: usecase.ListOrdersResult{Orders: nil}},
	)

	authenticateCalls := 0
	authenticate := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authenticateCalls++
			next.ServeHTTP(w, withActor(r, actor))
		})
	}

	router := chi.NewRouter()
	handler.Routes(router, authenticate)

	tests := []struct {
		name    string
		method  string
		body    string
		notWant int
	}{
		{name: "POST /api/user/orders", method: http.MethodPost, body: validNumber},
		{name: "GET /api/user/orders", method: http.MethodGet},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			before := authenticateCalls
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, "/api/user/orders", strings.NewReader(tt.body))

			// Act
			router.ServeHTTP(recorder, request)

			// Assert — маршрут найден
			if recorder.Code == http.StatusNotFound || recorder.Code == http.StatusMethodNotAllowed {
				t.Fatalf("%s вернул %d — маршрут не зарегистрирован", tt.name, recorder.Code)
			}
			// и прошёл через middleware аутентификации
			if authenticateCalls != before+1 {
				t.Errorf("middleware аутентификации не вызван для %s", tt.name)
			}
		})
	}
}
