package orchestration

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type refreshConsumer interface {
	Handle(ctx context.Context, command usecase.ConsumeRefreshCommand) (usecase.ConsumeRefreshResult, error)
}

type RefreshCommand struct {
	RefreshToken string
}

type RefreshResult struct {
	AccessToken  string
	RefreshToken string
}

type RefreshHandler struct {
	consumeRefresh refreshConsumer
	issueSession   sessionIssuer
}

func NewRefreshHandler(consumeRefresh refreshConsumer, issueSession sessionIssuer) RefreshHandler {
	return RefreshHandler{consumeRefresh: consumeRefresh, issueSession: issueSession}
}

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
