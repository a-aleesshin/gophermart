package orchestration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

var errBoom = errors.New("boom")

// --- фейки шагов ---

type fakeCreateAccount struct {
	result usecase.CreateAccountResult
	err    error
	calls  int
	gotCmd usecase.CreateAccountCommand
}

func (f *fakeCreateAccount) Handle(_ context.Context, cmd usecase.CreateAccountCommand) (usecase.CreateAccountResult, error) {
	f.calls++
	f.gotCmd = cmd
	return f.result, f.err
}

type fakeIssueSession struct {
	result usecase.IssueSessionResult
	err    error
	calls  int
	gotCmd usecase.IssueSessionCommand
}

func (f *fakeIssueSession) Handle(_ context.Context, cmd usecase.IssueSessionCommand) (usecase.IssueSessionResult, error) {
	f.calls++
	f.gotCmd = cmd
	return f.result, f.err
}

// --- тесты ---

func TestRegisterHandler_Success(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	userID := mustUserID(t)
	createAccount := &fakeCreateAccount{result: usecase.CreateAccountResult{Id: userID}}
	issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "access.jwt", RefreshToken: "gfid_x.y"}}
	handler := orchestration.NewRegisterHandler(createAccount, issueSession)
	cmd := orchestration.RegisterCommand{Login: login, Password: "secret123"}

	// Act
	result, err := handler.Execute(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.AccessToken != "access.jwt" || result.RefreshToken != "gfid_x.y" {
		t.Errorf("result = %+v, ожидались токены из issueSession", result)
	}

	// createAccount получил логин и пароль из команды
	if !createAccount.gotCmd.Login.Equals(login) {
		t.Errorf("createAccount получил логин %q, ожидался %q", createAccount.gotCmd.Login.String(), login.String())
	}
	if createAccount.gotCmd.Password != "secret123" {
		t.Errorf("createAccount получил пароль %q, ожидался %q", createAccount.gotCmd.Password, "secret123")
	}

	// поток: id из createAccount уходит в issueSession
	if !issueSession.gotCmd.UserID.Equals(userID) {
		t.Errorf("issueSession получил UserID %q, ожидался %q", issueSession.gotCmd.UserID.String(), userID.String())
	}

	if createAccount.calls != 1 {
		t.Errorf("createAccount вызван %d раз, ожидался 1", createAccount.calls)
	}
	if issueSession.calls != 1 {
		t.Errorf("issueSession вызван %d раз, ожидался 1", issueSession.calls)
	}
}

func TestRegisterHandler_Errors(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	userID := mustUserID(t)

	tests := []struct {
		name            string
		createErr       error
		issueErr        error
		wantIssueCalled bool
	}{
		{name: "ошибка создания аккаунта", createErr: errBoom, wantIssueCalled: false},
		{name: "ошибка выпуска сессии", issueErr: errBoom, wantIssueCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			createAccount := &fakeCreateAccount{result: usecase.CreateAccountResult{Id: userID}, err: tt.createErr}
			issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "a", RefreshToken: "r"}, err: tt.issueErr}
			handler := orchestration.NewRegisterHandler(createAccount, issueSession)
			cmd := orchestration.RegisterCommand{Login: login, Password: "secret123"}

			// Act
			result, err := handler.Execute(context.Background(), cmd)

			// Assert
			if !errors.Is(err, errBoom) {
				t.Fatalf("ошибка = %v, ожидалась errBoom", err)
			}
			if result.AccessToken != "" || result.RefreshToken != "" {
				t.Errorf("при ошибке ожидался нулевой result, получено %+v", result)
			}
			if gotIssueCalled := issueSession.calls > 0; gotIssueCalled != tt.wantIssueCalled {
				t.Errorf("вызов issueSession = %v, ожидалось %v", gotIssueCalled, tt.wantIssueCalled)
			}
		})
	}
}

// --- хелперы ---

func mustLogin(t *testing.T, value string) identity.Login {
	t.Helper()

	login, err := identity.NewLogin(value)
	if err != nil {
		t.Fatalf("подготовка Login из %q: %v", value, err)
	}

	return login
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}
