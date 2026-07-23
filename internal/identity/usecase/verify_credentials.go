package usecase

import (
	"context"
	"errors"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// AccountFinder — порт поиска аккаунта для VerifyCredentialsHandler.
type AccountFinder interface {
	FindByLogin(ctx context.Context, login identity.Login) (identity.Account, error)
}

// PasswordVerifier — порт сверки пароля с хешем.
type PasswordVerifier interface {
	Verify(password string, hash identity.PasswordHash) (bool, error)
}

// VerifyCredentialsCommand — предъявленная пара логин/пароль.
type VerifyCredentialsCommand struct {
	Login    identity.Login
	Password string
}

// VerifyCredentialsResult — идентификатор аутентифицированного пользователя.
type VerifyCredentialsResult struct {
	Id valueobject.UserID
}

// VerifyCredentialsHandler проверяет пару логин/пароль.
type VerifyCredentialsHandler struct {
	accounts  AccountFinder
	verifier  PasswordVerifier
	dummyHash identity.PasswordHash
}

// NewVerifyCredentialsHandler собирает обработчик; dummyHash прогоняется
// при отсутствии логина, чтобы время ответа не выдавало его существование.
func NewVerifyCredentialsHandler(
	accounts AccountFinder,
	verifier PasswordVerifier,
	dummyHash identity.PasswordHash,
) VerifyCredentialsHandler {
	return VerifyCredentialsHandler{accounts: accounts, verifier: verifier, dummyHash: dummyHash}
}

// Handle сверяет учётные данные. И для неизвестного логина, и для неверного
// пароля возвращается единый identity.ErrInvalidCredentials.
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
