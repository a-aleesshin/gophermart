package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

type fakeAccountFinder struct {
	account  identity.Account
	err      error
	calls    int
	gotLogin identity.Login
}

func (f *fakeAccountFinder) FindByLogin(_ context.Context, login identity.Login) (identity.Account, error) {
	f.calls++
	f.gotLogin = login
	return f.account, f.err
}

type fakeVerifier struct {
	ok          bool
	err         error
	calls       int
	gotPassword string
	gotHash     identity.PasswordHash
}

func (f *fakeVerifier) Verify(password string, hash identity.PasswordHash) (bool, error) {
	f.calls++
	f.gotPassword = password
	f.gotHash = hash
	return f.ok, f.err
}

// --- тесты ---

func TestVerifyCredentialsHandler_Success(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	accHash := mustPasswordHash(t, "$argon2id$real")
	account := mustAccount(t, login, accHash)
	finder := &fakeAccountFinder{account: account}
	verifier := &fakeVerifier{ok: true}
	dummy := mustPasswordHash(t, "$argon2id$dummy")
	handler := usecase.NewVerifyCredentialsHandler(finder, verifier, dummy)
	cmd := usecase.VerifyCredentialsCommand{Login: login, Password: "secret123"}

	// Act
	result, err := handler.Handle(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !result.Id.Equals(account.ID()) {
		t.Errorf("result.Id = %q, ожидался ID аккаунта %q", result.Id.String(), account.ID().String())
	}
	if verifier.gotPassword != "secret123" {
		t.Errorf("верификатору передан пароль %q, ожидался %q", verifier.gotPassword, "secret123")
	}
	if verifier.gotHash.String() != accHash.String() {
		t.Errorf("проверялся хеш %q, ожидался хеш аккаунта %q", verifier.gotHash.String(), accHash.String())
	}
}

func TestVerifyCredentialsHandler_Failures(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	accHash := mustPasswordHash(t, "$argon2id$real")
	dummy := mustPasswordHash(t, "$argon2id$dummy")
	account := mustAccount(t, login, accHash)

	tests := []struct {
		name             string
		account          identity.Account
		findErr          error
		verifyOk         bool
		verifyErr        error
		wantErr          error
		wantVerifyCalled bool
		wantDummyHash    bool // при вызове verify: ожидается ли dummy-хеш вместо хеша аккаунта
	}{
		{
			name:             "неверный пароль",
			account:          account,
			verifyOk:         false,
			wantErr:          identity.ErrInvalidCredentials,
			wantVerifyCalled: true,
			wantDummyHash:    false,
		},
		{
			name:             "логин не найден (timing-hardening)",
			account:          identity.Account{},
			findErr:          identity.ErrAccountNotFound,
			verifyOk:         false,
			wantErr:          identity.ErrInvalidCredentials,
			wantVerifyCalled: true, // verify всё равно зовётся — чтобы время ответа не выдавало отсутствие логина
			wantDummyHash:    true,
		},
		{
			name:             "ошибка FindByLogin",
			account:          identity.Account{},
			findErr:          errBoom,
			wantErr:          errBoom,
			wantVerifyCalled: false,
		},
		{
			name:             "ошибка верификатора",
			account:          account,
			verifyErr:        errBoom,
			wantErr:          errBoom,
			wantVerifyCalled: true,
			wantDummyHash:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			finder := &fakeAccountFinder{account: tt.account, err: tt.findErr}
			verifier := &fakeVerifier{ok: tt.verifyOk, err: tt.verifyErr}
			handler := usecase.NewVerifyCredentialsHandler(finder, verifier, dummy)
			cmd := usecase.VerifyCredentialsCommand{Login: login, Password: "secret123"}

			// Act
			result, err := handler.Handle(context.Background(), cmd)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
			}
			if !result.Id.IsZero() {
				t.Errorf("при ошибке ожидался нулевой result, получен %q", result.Id.String())
			}

			gotVerifyCalled := verifier.calls > 0
			if gotVerifyCalled != tt.wantVerifyCalled {
				t.Fatalf("вызов verify = %v, ожидалось %v", gotVerifyCalled, tt.wantVerifyCalled)
			}

			if tt.wantVerifyCalled {
				wantHash := accHash
				if tt.wantDummyHash {
					wantHash = dummy
				}
				if verifier.gotHash.String() != wantHash.String() {
					t.Errorf("verify получил хеш %q, ожидался %q", verifier.gotHash.String(), wantHash.String())
				}
			}
		})
	}
}

// --- хелперы ---

func mustAccount(t *testing.T, login identity.Login, hash identity.PasswordHash) identity.Account {
	t.Helper()

	account, err := identity.NewAccount(login, hash)
	if err != nil {
		t.Fatalf("подготовка Account: %v", err)
	}

	return account
}
