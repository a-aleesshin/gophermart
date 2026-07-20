package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

var errBoom = errors.New("boom")

// --- фейки портов ---

type fakeAccountRepo struct {
	existsResult bool
	existsErr    error
	createErr    error

	existsCalls int
	createCalls int
	created     identity.Account
}

func (f *fakeAccountRepo) ExistsByLogin(_ context.Context, _ identity.Login) (bool, error) {
	f.existsCalls++
	return f.existsResult, f.existsErr
}

func (f *fakeAccountRepo) Create(_ context.Context, account identity.Account) error {
	f.createCalls++
	f.created = account
	return f.createErr
}

type fakeHasher struct {
	hash        identity.PasswordHash
	err         error
	calls       int
	gotPassword string
}

func (f *fakeHasher) Hash(password string) (identity.PasswordHash, error) {
	f.calls++
	f.gotPassword = password
	return f.hash, f.err
}

func TestCreateAccountHandler_Success(t *testing.T) {
	// Arrange
	login := mustLogin(t, "vasya")
	hash := mustPasswordHash(t, "$argon2id$stub")
	repo := &fakeAccountRepo{existsResult: false}
	hasher := &fakeHasher{hash: hash}
	handler := usecase.NewCreateAccountHandler(repo, hasher)
	cmd := usecase.CreateAccountCommand{Login: login, Password: "secret123"}

	// Act
	result, err := handler.Handle(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if result.Id.IsZero() {
		t.Error("ожидался сгенерированный Id")
	}
	if hasher.gotPassword != "secret123" {
		t.Errorf("хешеру передан пароль %q, ожидался %q", hasher.gotPassword, "secret123")
	}
	if repo.createCalls != 1 {
		t.Fatalf("Create вызван %d раз, ожидался 1", repo.createCalls)
	}
	if !repo.created.Login().Equals(login) {
		t.Errorf("в Create передан логин %q, ожидался %q", repo.created.Login().String(), login.String())
	}
	if repo.created.PasswordHash().String() != hash.String() {
		t.Errorf("в Create передан хеш %q, ожидался %q", repo.created.PasswordHash().String(), hash.String())
	}
	if !repo.created.ID().Equals(result.Id) {
		t.Errorf("result.Id %q не совпал с ID сохранённого аккаунта %q", result.Id.String(), repo.created.ID().String())
	}
}

func TestCreateAccountHandler_Errors(t *testing.T) {
	// Arrange — общий валидный хеш для веток, где хешер отрабатывает.
	validHash := mustPasswordHash(t, "$argon2id$stub")

	tests := []struct {
		name             string
		existsResult     bool
		existsErr        error
		hashErr          error
		createErr        error
		wantErr          error
		wantHashCalled   bool
		wantCreateCalled bool
	}{
		{
			name:             "логин занят (пре-проверка)",
			existsResult:     true,
			wantErr:          identity.ErrLoginTaken,
			wantHashCalled:   false,
			wantCreateCalled: false,
		},
		{
			name:             "ошибка ExistsByLogin",
			existsErr:        errBoom,
			wantErr:          errBoom,
			wantHashCalled:   false,
			wantCreateCalled: false,
		},
		{
			name:             "ошибка хешера",
			hashErr:          errBoom,
			wantErr:          errBoom,
			wantHashCalled:   true,
			wantCreateCalled: false,
		},
		{
			name:             "гонка: Create вернул ErrLoginTaken",
			createErr:        identity.ErrLoginTaken,
			wantErr:          identity.ErrLoginTaken,
			wantHashCalled:   true,
			wantCreateCalled: true,
		},
		{
			name:             "общая ошибка Create",
			createErr:        errBoom,
			wantErr:          errBoom,
			wantHashCalled:   true,
			wantCreateCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			repo := &fakeAccountRepo{
				existsResult: tt.existsResult,
				existsErr:    tt.existsErr,
				createErr:    tt.createErr,
			}
			hasher := &fakeHasher{hash: validHash, err: tt.hashErr}
			handler := usecase.NewCreateAccountHandler(repo, hasher)
			cmd := usecase.CreateAccountCommand{Login: mustLogin(t, "vasya"), Password: "secret123"}

			// Act
			result, err := handler.Handle(context.Background(), cmd)

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
			}
			if !result.Id.IsZero() {
				t.Errorf("при ошибке ожидался нулевой result, получен %q", result.Id.String())
			}
			if gotHashCalled := hasher.calls > 0; gotHashCalled != tt.wantHashCalled {
				t.Errorf("вызов хешера = %v, ожидалось %v", gotHashCalled, tt.wantHashCalled)
			}
			if gotCreateCalled := repo.createCalls > 0; gotCreateCalled != tt.wantCreateCalled {
				t.Errorf("вызов Create = %v, ожидалось %v", gotCreateCalled, tt.wantCreateCalled)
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

func mustPasswordHash(t *testing.T, encoded string) identity.PasswordHash {
	t.Helper()

	hash, err := identity.NewPasswordHash(encoded)
	if err != nil {
		t.Fatalf("подготовка PasswordHash из %q: %v", encoded, err)
	}

	return hash
}
