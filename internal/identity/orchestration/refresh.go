package orchestration

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type refreshConsumer interface {
	Handle(ctx context.Context, command usecase.ConsumeRefreshCommand) (usecase.ConsumeRefreshResult, error)
}

// RefreshCommand — предъявленный refresh-токен.
type RefreshCommand struct {
	RefreshToken string
}

// RefreshResult — новая пара токенов после ротации.
type RefreshResult struct {
	AccessToken  string
	RefreshToken string
}

// RefreshHandler — процесс ротации: ConsumeRefresh → IssueSession.
type RefreshHandler struct {
	consumeRefresh refreshConsumer
	issueSession   sessionIssuer
}

// NewRefreshHandler собирает процесс ротации.
func NewRefreshHandler(consumeRefresh refreshConsumer, issueSession sessionIssuer) RefreshHandler {
	return RefreshHandler{consumeRefresh: consumeRefresh, issueSession: issueSession}
}

// Execute гасит предъявленный refresh-токен и выпускает новую пару.
func (h RefreshHandler) Execute(ctx context.Context, command RefreshCommand) (RefreshResult, error) {
	consumed, err := h.consumeRefresh.Handle(ctx, usecase.ConsumeRefreshCommand{
		RefreshToken: command.RefreshToken,
	})
	if err != nil {
		return RefreshResult{}, err
	}

	issued, err := h.issueSession.Handle(ctx, usecase.IssueSessionCommand{
		UserID: consumed.UserID,
	})
	if err != nil {
		return RefreshResult{}, err
	}

	return RefreshResult{
		AccessToken:  issued.AccessToken,
		RefreshToken: issued.RefreshToken,
	}, nil
}
