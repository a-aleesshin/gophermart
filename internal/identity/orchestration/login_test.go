package orchestration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type fakeVerifyCredentials struct {
	result usecase.VerifyCredentialsResult
	err    error
	calls  int
	gotCmd usecase.VerifyCredentialsCommand
}

func (f *fakeVerifyCredentials) Handle(_ context.Context, cmd usecase.VerifyCredentialsCommand) (usecase.VerifyCredentialsResult, error) {
	f.calls++
	f.gotCmd = cmd
	return f.result, f.err
}

func TestLoginHandler_Success(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	userID := mustUserID(t)
	verify := &fakeVerifyCredentials{result: usecase.VerifyCredentialsResult{Id: userID}}
	issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "access.jwt", RefreshToken: "gfid_x.y"}}
	handler := orchestration.NewLoginHandler(verify, issueSession)
	cmd := orchestration.LoginCommand{Login: login, Password: "secret123"}

	// Act
	result, err := handler.Execute(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.AccessToken != "access.jwt" || result.RefreshToken != "gfid_x.y" {
		t.Errorf("result = %+v, ожидались токены из issueSession", result)
	}

	// verify получил логин и пароль из команды
	if !verify.gotCmd.Login.Equals(login) {
		t.Errorf("verify получил логин %q, ожидался %q", verify.gotCmd.Login.String(), login.String())
	}
	if verify.gotCmd.Password != "secret123" {
		t.Errorf("verify получил пароль %q, ожидался %q", verify.gotCmd.Password, "secret123")
	}

	// поток: id из verify уходит в issueSession
	if !issueSession.gotCmd.UserID.Equals(userID) {
		t.Errorf("issueSession получил UserID %q, ожидался %q", issueSession.gotCmd.UserID.String(), userID.String())
	}

	if verify.calls != 1 {
		t.Errorf("verify вызван %d раз, ожидался 1", verify.calls)
	}
	if issueSession.calls != 1 {
		t.Errorf("issueSession вызван %d раз, ожидался 1", issueSession.calls)
	}
}

func TestLoginHandler_Errors(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	userID := mustUserID(t)

	tests := []struct {
		name            string
		verifyErr       error
		issueErr        error
		wantErr         error
		wantIssueCalled bool
	}{
		{
			name:            "неверные креды",
			verifyErr:       identity.ErrInvalidCredentials,
			wantErr:         identity.ErrInvalidCredentials,
			wantIssueCalled: false,
		},
		{
			name:            "ошибка выпуска сессии",
			issueErr:        errBoom,
			wantErr:         errBoom,
			wantIssueCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			verify := &fakeVerifyCredentials{result: usecase.VerifyCredentialsResult{Id: userID}, err: tt.verifyErr}
			issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "a", RefreshToken: "r"}, err: tt.issueErr}
			handler := orchestration.NewLoginHandler(verify, issueSession)
			cmd := orchestration.LoginCommand{Login: login, Password: "secret123"}

			// Act
			result, err := handler.Execute(context.Background(), cmd)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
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
