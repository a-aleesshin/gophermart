package orchestration_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/orchestration"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type fakeConsumeRefresh struct {
	result usecase.ConsumeRefreshResult
	err    error
	calls  int
	gotCmd usecase.ConsumeRefreshCommand
}

func (f *fakeConsumeRefresh) Handle(_ context.Context, cmd usecase.ConsumeRefreshCommand) (usecase.ConsumeRefreshResult, error) {
	f.calls++
	f.gotCmd = cmd
	return f.result, f.err
}

func TestRefreshHandler_Success(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	consume := &fakeConsumeRefresh{result: usecase.ConsumeRefreshResult{UserID: userID}}
	issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "new.access", RefreshToken: "gfid_new.secret"}}
	handler := orchestration.NewRefreshHandler(consume, issueSession)
	cmd := orchestration.RefreshCommand{RefreshToken: "gfid_old.secret"}

	// Act
	result, err := handler.Execute(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.AccessToken != "new.access" || result.RefreshToken != "gfid_new.secret" {
		t.Errorf("result = %+v, ожидались новые токены из issueSession", result)
	}

	// consume получил предъявленный refresh-токен
	if consume.gotCmd.RefreshToken != "gfid_old.secret" {
		t.Errorf("consume получил токен %q, ожидался %q", consume.gotCmd.RefreshToken, "gfid_old.secret")
	}
	// поток: userID из consume уходит в issueSession
	if !issueSession.gotCmd.UserID.Equals(userID) {
		t.Errorf("issueSession получил UserID %q, ожидался %q", issueSession.gotCmd.UserID.String(), userID.String())
	}

	if consume.calls != 1 {
		t.Errorf("consume вызван %d раз, ожидался 1", consume.calls)
	}
	if issueSession.calls != 1 {
		t.Errorf("issueSession вызван %d раз, ожидался 1", issueSession.calls)
	}
}

func TestRefreshHandler_Errors(t *testing.T) {
	// Arrange
	userID := mustUserID(t)

	tests := []struct {
		name            string
		consumeErr      error
		issueErr        error
		wantErr         error
		wantIssueCalled bool
	}{
		{
			name:            "невалидный refresh",
			consumeErr:      identity.ErrInvalidRefresh,
			wantErr:         identity.ErrInvalidRefresh,
			wantIssueCalled: false,
		},
		{
			name:            "переиспользование токена",
			consumeErr:      identity.ErrRefreshReused,
			wantErr:         identity.ErrRefreshReused,
			wantIssueCalled: false,
		},
		{
			name:            "ошибка выпуска новой сессии",
			issueErr:        errBoom,
			wantErr:         errBoom,
			wantIssueCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			consume := &fakeConsumeRefresh{result: usecase.ConsumeRefreshResult{UserID: userID}, err: tt.consumeErr}
			issueSession := &fakeIssueSession{result: usecase.IssueSessionResult{AccessToken: "a", RefreshToken: "r"}, err: tt.issueErr}
			handler := orchestration.NewRefreshHandler(consume, issueSession)
			cmd := orchestration.RefreshCommand{RefreshToken: "gfid_old.secret"}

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
