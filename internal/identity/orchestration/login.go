package orchestration

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type credentialsVerifier interface {
	Handle(ctx context.Context, command usecase.VerifyCredentialsCommand) (usecase.VerifyCredentialsResult, error)
}

type LoginCommand struct {
	Login    identity.Login
	Password string
}

type LoginResult struct {
	AccessToken  string
	RefreshToken string
}

type LoginHandler struct {
	verifyCredentials credentialsVerifier
	issueSession      sessionIssuer
}

func NewLoginHandler(verifyCredentials credentialsVerifier, issueSession sessionIssuer) LoginHandler {
	return LoginHandler{verifyCredentials: verifyCredentials, issueSession: issueSession}
}

func (h LoginHandler) Execute(ctx context.Context, command LoginCommand) (LoginResult, error) {
	verified, err := h.verifyCredentials.Handle(ctx, usecase.VerifyCredentialsCommand{
		Login:    command.Login,
		Password: command.Password,
	})
	if err != nil {
		return LoginResult{}, err
	}

	issued, err := h.issueSession.Handle(ctx, usecase.IssueSessionCommand{
		UserID: verified.Id,
	})
	if err != nil {
		return LoginResult{}, err
	}

	return LoginResult{
		AccessToken:  issued.AccessToken,
		RefreshToken: issued.RefreshToken,
	}, nil
}
