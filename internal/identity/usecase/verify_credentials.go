package usecase

import (
	"context"
	"errors"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type AccountFinder interface {
	FindByLogin(ctx context.Context, login identity.Login) (identity.Account, error)
}

type PasswordVerifier interface {
	Verify(password string, hash identity.PasswordHash) (bool, error)
}

type VerifyCredentialsCommand struct {
	Login    identity.Login
	Password string
}

type VerifyCredentialsResult struct {
	Id valueobject.UserID
}

type VerifyCredentialsHandler struct {
	accounts  AccountFinder
	verifier  PasswordVerifier
	dummyHash identity.PasswordHash
}

func NewVerifyCredentialsHandler(
	accounts AccountFinder,
	verifier PasswordVerifier,
	dummyHash identity.PasswordHash,
) VerifyCredentialsHandler {
	return VerifyCredentialsHandler{accounts: accounts, verifier: verifier, dummyHash: dummyHash}
}

func (h VerifyCredentialsHandler) Handle(ctx context.Context, command VerifyCredentialsCommand) (VerifyCredentialsResult, error) {
	account, err := h.accounts.FindByLogin(ctx, command.Login)

	found := true
	hash := account.PasswordHash()

	switch {
	case errors.Is(err, identity.ErrAccountNotFound):
		found = false
		hash = h.dummyHash
	case err != nil:
		return VerifyCredentialsResult{}, err
	}

	ok, err := h.verifier.Verify(command.Password, hash)

	if err != nil {
		return VerifyCredentialsResult{}, err
	}

	if !found || !ok {
		return VerifyCredentialsResult{}, identity.ErrInvalidCredentials
	}

	return VerifyCredentialsResult{Id: account.ID()}, nil
}
