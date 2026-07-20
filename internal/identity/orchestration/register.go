package orchestration

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type accountCreator interface {
	Handle(ctx context.Context, command usecase.CreateAccountCommand) (usecase.CreateAccountResult, error)
}

type sessionIssuer interface {
	Handle(ctx context.Context, command usecase.IssueSessionCommand) (usecase.IssueSessionResult, error)
}

type RegisterCommand struct {
	Login    identity.Login
	Password string
}

type RegisterResult struct {
	AccessToken  string
	RefreshToken string
}

type RegisterHandler struct {
	createAccount accountCreator
	issueSession  sessionIssuer
}

func NewRegisterHandler(createAccount accountCreator, issueSession sessionIssuer) RegisterHandler {
	return RegisterHandler{createAccount: createAccount, issueSession: issueSession}
}

func (h RegisterHandler) Execute(ctx context.Context, command RegisterCommand) (RegisterResult, error) {
	created, err := h.createAccount.Handle(ctx, usecase.CreateAccountCommand{
		Login:    command.Login,
		Password: command.Password,
	})
	if err != nil {
		return RegisterResult{}, err
	}

	issued, err := h.issueSession.Handle(ctx, usecase.IssueSessionCommand{
		UserID: created.Id,
	})
	if err != nil {
		return RegisterResult{}, err
	}

	return RegisterResult{
		AccessToken:  issued.AccessToken,
		RefreshToken: issued.RefreshToken,
	}, nil
}
