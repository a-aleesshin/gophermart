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

	"github.com/a-aleesshin/gophermart/internal/balance"
	"github.com/a-aleesshin/gophermart/internal/balance/transport/rest"
	"github.com/a-aleesshin/gophermart/internal/balance/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
	"github.com/a-aleesshin/gophermart/internal/platform/httpserver"
)

var errBoom = errors.New("boom")

type fakeBalanceGetter struct {
	result   usecase.GetBalanceResult
	err      error
	calls    int
	gotActor valueobject.UserID
}

func (f *fakeBalanceGetter) Handle(_ context.Context, actor valueobject.UserID) (usecase.GetBalanceResult, error) {
	f.calls++
	f.gotActor = actor

	return f.result, f.err
}

type fakeWithdrawer struct {
	err      error
	calls    int
	gotActor valueobject.UserID
	gotCmd   usecase.WithdrawCommand
}

func (f *fakeWithdrawer) Handle(_ context.Context, actor valueobject.UserID, command usecase.WithdrawCommand) error {
	f.calls++
	f.gotActor = actor
	f.gotCmd = command

	return f.err
}

type fakeWithdrawalLister struct {
	result   usecase.ListWithdrawalsResult
	err      error
	calls    int
	gotActor valueobject.UserID
}

func (f *fakeWithdrawalLister) Handle(_ context.Context, actor valueobject.UserID) (usecase.ListWithdrawalsResult, error) {
	f.calls++
	f.gotActor = actor

	return f.result, f.err
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}

func mustOrderNumber(t *testing.T, value string) balance.OrderNumber {
	t.Helper()

	number, err := balance.NewOrderNumber(value)
	if err != nil {
		t.Fatalf("подготовка OrderNumber из %q: %v", value, err)
	}

	return number
}

func withActor(request *http.Request, actor valueobject.UserID) *http.Request {
	return request.WithContext(httpserver.WithUserID(request.Context(), actor))
}

func postWithdraw(t *testing.T, body string, actor valueobject.UserID) *http.Request {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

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

func TestHandler_GetBalance_Success(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	getter := &fakeBalanceGetter{result: usecase.GetBalanceResult{
		Balance: balance.Load(actor, valueobject.NewMoney(50050), valueobject.NewMoney(4200)),
	}}
	handler := rest.NewHandler(getter, &fakeWithdrawer{}, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.GetBalance(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/balance", nil), actor))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, ожидался application/json", got)
	}
	if !getter.gotActor.Equals(actor) {
		t.Errorf("юзкейс получил актора %q, ожидался %q", getter.gotActor.String(), actor.String())
	}

	// Money сериализуется числом: current дробным, withdrawn целым
	var payload map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело не JSON: %v (%q)", err, recorder.Body.String())
	}
	if payload["current"] != 500.5 {
		t.Errorf("current = %v, ожидалось 500.5", payload["current"])
	}
	if payload["withdrawn"] != float64(42) {
		t.Errorf("withdrawn = %v, ожидалось 42", payload["withdrawn"])
	}
}

func TestHandler_GetBalance_WithoutActor(t *testing.T) {
	// Arrange
	getter := &fakeBalanceGetter{}
	handler := rest.NewHandler(getter, &fakeWithdrawer{}, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	// Act — контекст без актора
	handler.GetBalance(recorder, httptest.NewRequest(http.MethodGet, "/api/user/balance", nil))

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if getter.calls != 0 {
		t.Errorf("юзкейс вызван %d раз, ожидалось 0", getter.calls)
	}
}

func TestHandler_GetBalance_PropagatesError(t *testing.T) {
	// Arrange
	handler := rest.NewHandler(&fakeBalanceGetter{err: errBoom}, &fakeWithdrawer{}, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.GetBalance(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/balance", nil), mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}
}

// --- Withdraw ---

func TestHandler_Withdraw_Success(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	withdrawer := &fakeWithdrawer{}
	handler := rest.NewHandler(&fakeBalanceGetter{}, withdrawer, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Withdraw(recorder, postWithdraw(t, `{"order":"2377225624","sum":751}`, actor))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if !withdrawer.gotActor.Equals(actor) {
		t.Errorf("юзкейс получил актора %q, ожидался %q", withdrawer.gotActor.String(), actor.String())
	}
	if withdrawer.gotCmd.OrderNumber.String() != "2377225624" {
		t.Errorf("номер = %q, ожидался 2377225624", withdrawer.gotCmd.OrderNumber.String())
	}
	if withdrawer.gotCmd.Sum.Minor() != 75100 {
		t.Errorf("сумма = %d минорных, ожидалось 75100", withdrawer.gotCmd.Sum.Minor())
	}
}

func TestHandler_Withdraw_FractionalSum(t *testing.T) {
	// Arrange
	withdrawer := &fakeWithdrawer{}
	handler := rest.NewHandler(&fakeBalanceGetter{}, withdrawer, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Withdraw(recorder, postWithdraw(t, `{"order":"2377225624","sum":500.5}`, mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if withdrawer.gotCmd.Sum.Minor() != 50050 {
		t.Errorf("сумма = %d минорных, ожидалось 50050", withdrawer.gotCmd.Sum.Minor())
	}
}

func TestHandler_Withdraw_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		usecaseErr error
		wantStatus int
		wantCalled bool
	}{
		{name: "битый JSON", body: `{`, wantStatus: http.StatusBadRequest, wantCalled: false},
		{name: "нет поля sum", body: `{"order":"2377225624"}`, wantStatus: http.StatusBadRequest, wantCalled: false},
		{name: "номер не проходит Луна", body: `{"order":"2377225625","sum":751}`, wantStatus: http.StatusUnprocessableEntity, wantCalled: false},
		{name: "номер с буквами", body: `{"order":"abc","sum":751}`, wantStatus: http.StatusUnprocessableEntity, wantCalled: false},

		{name: "недостаточно средств", body: `{"order":"2377225624","sum":751}`, usecaseErr: balance.ErrInsufficientFunds, wantStatus: http.StatusPaymentRequired, wantCalled: true},
		{name: "неположительная сумма из юзкейса", body: `{"order":"2377225624","sum":0}`, usecaseErr: balance.ErrSumNotPositive, wantStatus: http.StatusUnprocessableEntity, wantCalled: true},
		{name: "внутренняя ошибка", body: `{"order":"2377225624","sum":751}`, usecaseErr: errBoom, wantStatus: http.StatusInternalServerError, wantCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			withdrawer := &fakeWithdrawer{err: tt.usecaseErr}
			handler := rest.NewHandler(&fakeBalanceGetter{}, withdrawer, &fakeWithdrawalLister{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Withdraw(recorder, postWithdraw(t, tt.body, mustUserID(t)))

			// Assert
			if recorder.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d (тело: %q)", recorder.Code, tt.wantStatus, recorder.Body.String())
			}
			if decodeError(t, recorder) == "" {
				t.Error("ожидалось непустое поле error")
			}
			if gotCalled := withdrawer.calls > 0; gotCalled != tt.wantCalled {
				t.Errorf("вызов юзкейса = %v, ожидалось %v", gotCalled, tt.wantCalled)
			}
		})
	}
}

func TestHandler_Withdraw_WithoutActor(t *testing.T) {
	// Arrange
	withdrawer := &fakeWithdrawer{}
	handler := rest.NewHandler(&fakeBalanceGetter{}, withdrawer, &fakeWithdrawalLister{})
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest(http.MethodPost, "/api/user/balance/withdraw",
		strings.NewReader(`{"order":"2377225624","sum":751}`))

	// Act
	handler.Withdraw(recorder, request)

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if withdrawer.calls != 0 {
		t.Errorf("юзкейс вызван %d раз, ожидалось 0", withdrawer.calls)
	}
}

// --- ListWithdrawals ---

func TestHandler_ListWithdrawals_ReturnsList(t *testing.T) {
	// Arrange
	actor := mustUserID(t)
	processedAt := time.Date(2026, 7, 20, 16, 9, 57, 0, time.UTC)

	lister := &fakeWithdrawalLister{result: usecase.ListWithdrawalsResult{Withdrawals: []balance.Withdrawal{
		balance.LoadWithdrawal(mustOrderNumber(t, "2377225624"), valueobject.NewMoney(50000), processedAt),
	}}}
	handler := rest.NewHandler(&fakeBalanceGetter{}, &fakeWithdrawer{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.ListWithdrawals(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil), actor))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}

	var payload []map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело не JSON-массив: %v (%q)", err, recorder.Body.String())
	}
	if len(payload) != 1 {
		t.Fatalf("получено %d элементов, ожидался 1", len(payload))
	}
	if payload[0]["order"] != "2377225624" {
		t.Errorf("order = %v, ожидался 2377225624", payload[0]["order"])
	}
	if payload[0]["sum"] != float64(500) {
		t.Errorf("sum = %v, ожидалось 500", payload[0]["sum"])
	}
	if payload[0]["processed_at"] != processedAt.Format(time.RFC3339) {
		t.Errorf("processed_at = %v, ожидалось %v", payload[0]["processed_at"], processedAt.Format(time.RFC3339))
	}
}

func TestHandler_ListWithdrawals_EmptyReturns204(t *testing.T) {
	// Arrange
	lister := &fakeWithdrawalLister{result: usecase.ListWithdrawalsResult{Withdrawals: nil}}
	handler := rest.NewHandler(&fakeBalanceGetter{}, &fakeWithdrawer{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.ListWithdrawals(recorder, withActor(httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil), mustUserID(t)))

	// Assert
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("статус = %d, ожидался 204", recorder.Code)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("при 204 тело должно быть пустым, получено %q", recorder.Body.String())
	}
}

func TestHandler_ListWithdrawals_WithoutActor(t *testing.T) {
	// Arrange
	lister := &fakeWithdrawalLister{}
	handler := rest.NewHandler(&fakeBalanceGetter{}, &fakeWithdrawer{}, lister)
	recorder := httptest.NewRecorder()

	// Act
	handler.ListWithdrawals(recorder, httptest.NewRequest(http.MethodGet, "/api/user/withdrawals", nil))

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if lister.calls != 0 {
		t.Errorf("юзкейс вызван %d раз, ожидалось 0", lister.calls)
	}
}

// --- Routes ---

func TestHandler_Routes_AreAuthenticated(t *testing.T) {
	// Arrange
	actor := mustUserID(t)

	handler := rest.NewHandler(
		&fakeBalanceGetter{result: usecase.GetBalanceResult{Balance: balance.Empty(actor)}},
		&fakeWithdrawer{},
		&fakeWithdrawalLister{result: usecase.ListWithdrawalsResult{Withdrawals: nil}},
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
		name   string
		method string
		path   string
		body   string
	}{
		{name: "GET /api/user/balance", method: http.MethodGet, path: "/api/user/balance"},
		{name: "POST /api/user/balance/withdraw", method: http.MethodPost, path: "/api/user/balance/withdraw", body: `{"order":"2377225624","sum":751}`},
		{name: "GET /api/user/withdrawals", method: http.MethodGet, path: "/api/user/withdrawals"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			before := authenticateCalls
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))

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
