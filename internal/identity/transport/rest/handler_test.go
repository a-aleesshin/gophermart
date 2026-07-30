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

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	"github.com/a-aleesshin/gophermart/internal/identity/transport/rest"
)

var errBoom = errors.New("boom")

const cookieName = "refresh_token"

// --- фейки оркестраций ---

type fakeRegister struct {
	result orchestration.RegisterResult
	err    error
	calls  int
	gotCmd orchestration.RegisterCommand
}

func (f *fakeRegister) Execute(_ context.Context, cmd orchestration.RegisterCommand) (orchestration.RegisterResult, error) {
	f.calls++
	f.gotCmd = cmd

	return f.result, f.err
}

type fakeLogin struct {
	result orchestration.LoginResult
	err    error
	calls  int
	gotCmd orchestration.LoginCommand
}

func (f *fakeLogin) Execute(_ context.Context, cmd orchestration.LoginCommand) (orchestration.LoginResult, error) {
	f.calls++
	f.gotCmd = cmd

	return f.result, f.err
}

type fakeRefresh struct {
	result orchestration.RefreshResult
	err    error
	calls  int
	gotCmd orchestration.RefreshCommand
}

func (f *fakeRefresh) Execute(_ context.Context, cmd orchestration.RefreshCommand) (orchestration.RefreshResult, error) {
	f.calls++
	f.gotCmd = cmd

	return f.result, f.err
}

// --- хелперы ---

func newHandler(reg *fakeRegister, log *fakeLogin, ref *fakeRefresh) rest.Handler {
	return rest.NewHandler(reg, log, ref, rest.DefaultCookieConfig(time.Hour))
}

func postJSON(t *testing.T, path, body string) *http.Request {
	t.Helper()

	request := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")

	return request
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

func decodeAccessToken(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var payload struct {
		AccessToken string `json:"access_token"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
		t.Fatalf("тело ответа не JSON: %v (%q)", err, recorder.Body.String())
	}

	return payload.AccessToken
}

func cookieByName(recorder *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, cookie := range recorder.Result().Cookies() {
		if cookie.Name == name {
			return cookie
		}
	}

	return nil
}

// --- Register ---

func TestHandler_Register_Success(t *testing.T) {
	// Arrange
	register := &fakeRegister{result: orchestration.RegisterResult{
		AccessToken:  "access.jwt",
		RefreshToken: "gfid_id.secret",
	}}
	handler := newHandler(register, &fakeLogin{}, &fakeRefresh{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Register(recorder, postJSON(t, "/api/user/register", `{"login":"vasya","password":"secret123"}`))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if got := recorder.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, ожидался application/json", got)
	}
	if got := decodeAccessToken(t, recorder); got != "access.jwt" {
		t.Errorf("access_token = %q, ожидался %q", got, "access.jwt")
	}
	if got := recorder.Header().Get("Authorization"); got != "Bearer access.jwt" {
		t.Errorf("Authorization = %q, ожидался %q", got, "Bearer access.jwt")
	}

	// refresh уходит в httpOnly-cookie и НЕ в теле
	cookie := cookieByName(recorder, cookieName)
	if cookie == nil {
		t.Fatal("cookie с refresh-токеном не выставлена")
	}
	if cookie.Value != "gfid_id.secret" {
		t.Errorf("cookie = %q, ожидался refresh-токен", cookie.Value)
	}
	if !cookie.HttpOnly {
		t.Error("cookie должна быть HttpOnly")
	}
	if strings.Contains(recorder.Body.String(), "gfid_id.secret") {
		t.Error("refresh-токен просочился в тело ответа")
	}

	// команда собрана из запроса
	if register.gotCmd.Login.String() != "vasya" {
		t.Errorf("в оркестрацию ушёл логин %q, ожидался %q", register.gotCmd.Login.String(), "vasya")
	}
	if register.gotCmd.Password != "secret123" {
		t.Errorf("в оркестрацию ушёл пароль %q, ожидался %q", register.gotCmd.Password, "secret123")
	}
}

func TestHandler_Register_BadInput(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{name: "не JSON", body: `{`},
		{name: "логин слишком короткий", body: `{"login":"ab","password":"secret123"}`},
		{name: "пустой логин", body: `{"login":"","password":"secret123"}`},
		{name: "недопустимые символы в логине", body: `{"login":"вася","password":"secret123"}`},
		{name: "пустой пароль", body: `{"login":"vasya","password":""}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			register := &fakeRegister{}
			handler := newHandler(register, &fakeLogin{}, &fakeRefresh{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Register(recorder, postJSON(t, "/api/user/register", tt.body))

			// Assert
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("статус = %d, ожидался 400", recorder.Code)
			}
			if decodeError(t, recorder) == "" {
				t.Error("ожидалось непустое поле error")
			}
			// до оркестрации дело не дошло
			if register.calls != 0 {
				t.Errorf("оркестрация вызвана %d раз, ожидалось 0", register.calls)
			}
		})
	}
}

func TestHandler_Register_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "логин занят", err: identity.ErrLoginTaken, wantStatus: http.StatusConflict},
		{name: "внутренняя ошибка", err: errBoom, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			handler := newHandler(&fakeRegister{err: tt.err}, &fakeLogin{}, &fakeRefresh{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Register(recorder, postJSON(t, "/api/user/register", `{"login":"vasya","password":"secret123"}`))

			// Assert
			if recorder.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d", recorder.Code, tt.wantStatus)
			}
			if cookieByName(recorder, cookieName) != nil {
				t.Error("при ошибке cookie выставляться не должна")
			}
		})
	}
}

func TestHandler_Register_InternalErrorDoesNotLeak(t *testing.T) {
	// Arrange
	internal := errors.New("pq: relation \"accounts\" does not exist")
	handler := newHandler(&fakeRegister{err: internal}, &fakeLogin{}, &fakeRefresh{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Register(recorder, postJSON(t, "/api/user/register", `{"login":"vasya","password":"secret123"}`))

	// Assert
	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("статус = %d, ожидался 500", recorder.Code)
	}

	message := decodeError(t, recorder)
	if message != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %q, ожидался обобщённый текст статуса", message)
	}
	if strings.Contains(recorder.Body.String(), "accounts") {
		t.Errorf("внутренняя ошибка утекла в ответ: %q", recorder.Body.String())
	}
}

// --- Login ---

func TestHandler_Login_Success(t *testing.T) {
	// Arrange
	login := &fakeLogin{result: orchestration.LoginResult{
		AccessToken:  "access.jwt",
		RefreshToken: "gfid_id.secret",
	}}
	handler := newHandler(&fakeRegister{}, login, &fakeRefresh{})
	recorder := httptest.NewRecorder()

	// Act
	handler.Login(recorder, postJSON(t, "/api/user/login", `{"login":"vasya","password":"secret123"}`))

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	if got := decodeAccessToken(t, recorder); got != "access.jwt" {
		t.Errorf("access_token = %q", got)
	}
	if cookieByName(recorder, cookieName) == nil {
		t.Error("cookie с refresh-токеном не выставлена")
	}
	if login.gotCmd.Login.String() != "vasya" || login.gotCmd.Password != "secret123" {
		t.Errorf("в оркестрацию ушло %q/%q", login.gotCmd.Login.String(), login.gotCmd.Password)
	}
}

func TestHandler_Login_ErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "неверные креды", err: identity.ErrInvalidCredentials, wantStatus: http.StatusUnauthorized},
		{name: "внутренняя ошибка", err: errBoom, wantStatus: http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			handler := newHandler(&fakeRegister{}, &fakeLogin{err: tt.err}, &fakeRefresh{})
			recorder := httptest.NewRecorder()

			// Act
			handler.Login(recorder, postJSON(t, "/api/user/login", `{"login":"vasya","password":"secret123"}`))

			// Assert
			if recorder.Code != tt.wantStatus {
				t.Fatalf("статус = %d, ожидался %d", recorder.Code, tt.wantStatus)
			}
		})
	}
}

// --- Refresh ---

func TestHandler_Refresh_NoCookie(t *testing.T) {
	// Arrange
	refresh := &fakeRefresh{}
	handler := newHandler(&fakeRegister{}, &fakeLogin{}, refresh)
	recorder := httptest.NewRecorder()

	// Act — запрос без cookie
	handler.Refresh(recorder, httptest.NewRequest(http.MethodPost, "/api/user/refresh", nil))

	// Assert
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("статус = %d, ожидался 401", recorder.Code)
	}
	if refresh.calls != 0 {
		t.Errorf("оркестрация вызвана %d раз, ожидалось 0", refresh.calls)
	}
}

func TestHandler_Refresh_Success(t *testing.T) {
	// Arrange
	refresh := &fakeRefresh{result: orchestration.RefreshResult{
		AccessToken:  "new.access",
		RefreshToken: "gfid_new.secret",
	}}
	handler := newHandler(&fakeRegister{}, &fakeLogin{}, refresh)
	recorder := httptest.NewRecorder()

	request := httptest.NewRequest(http.MethodPost, "/api/user/refresh", nil)
	request.AddCookie(&http.Cookie{Name: cookieName, Value: "gfid_old.secret"})

	// Act
	handler.Refresh(recorder, request)

	// Assert
	if recorder.Code != http.StatusOK {
		t.Fatalf("статус = %d, ожидался 200 (тело: %q)", recorder.Code, recorder.Body.String())
	}
	// предъявленный токен взят из cookie
	if refresh.gotCmd.RefreshToken != "gfid_old.secret" {
		t.Errorf("в оркестрацию ушёл токен %q, ожидался из cookie", refresh.gotCmd.RefreshToken)
	}
	if got := decodeAccessToken(t, recorder); got != "new.access" {
		t.Errorf("access_token = %q, ожидался новый", got)
	}
	// cookie перевыставлена новым значением (ротация)
	cookie := cookieByName(recorder, cookieName)
	if cookie == nil {
		t.Fatal("новая cookie не выставлена")
	}
	if cookie.Value != "gfid_new.secret" {
		t.Errorf("cookie = %q, ожидался новый refresh-токен", cookie.Value)
	}
}

func TestHandler_Refresh_ErrorsClearCookie(t *testing.T) {
	tests := []struct {
		name string
		err  error
	}{
		{name: "невалидный refresh", err: identity.ErrInvalidRefresh},
		{name: "переиспользование", err: identity.ErrRefreshReused},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			handler := newHandler(&fakeRegister{}, &fakeLogin{}, &fakeRefresh{err: tt.err})
			recorder := httptest.NewRecorder()

			request := httptest.NewRequest(http.MethodPost, "/api/user/refresh", nil)
			request.AddCookie(&http.Cookie{Name: cookieName, Value: "gfid_old.secret"})

			// Act
			handler.Refresh(recorder, request)

			// Assert
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("статус = %d, ожидался 401", recorder.Code)
			}

			// мёртвая cookie гасится, чтобы клиент не долбился ей снова
			cookie := cookieByName(recorder, cookieName)
			if cookie == nil {
				t.Fatal("ожидалась cookie с гашением")
			}
			if cookie.MaxAge >= 0 {
				t.Errorf("MaxAge = %d, ожидалось отрицательное (гашение)", cookie.MaxAge)
			}
		})
	}
}

// --- Routes ---

func TestHandler_Routes(t *testing.T) {
	// Arrange
	handler := newHandler(
		&fakeRegister{result: orchestration.RegisterResult{AccessToken: "a", RefreshToken: "r"}},
		&fakeLogin{result: orchestration.LoginResult{AccessToken: "a", RefreshToken: "r"}},
		&fakeRefresh{result: orchestration.RefreshResult{AccessToken: "a", RefreshToken: "r"}},
	)

	router := chi.NewRouter()
	handler.Routes(router)

	tests := []struct {
		name string
		path string
	}{
		{name: "register", path: "/api/user/register"},
		{name: "login", path: "/api/user/login"},
		{name: "refresh", path: "/api/user/refresh"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := postJSON(t, tt.path, `{"login":"vasya","password":"secret123"}`)
			request.AddCookie(&http.Cookie{Name: cookieName, Value: "gfid_old.secret"})

			// Act
			router.ServeHTTP(recorder, request)

			// Assert — маршрут найден (не 404 и не 405)
			if recorder.Code == http.StatusNotFound || recorder.Code == http.StatusMethodNotAllowed {
				t.Errorf("POST %s вернул %d — маршрут не зарегистрирован", tt.path, recorder.Code)
			}
		})
	}
}
