package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/auth"
	"github.com/a-aleesshin/gophermart/internal/identity/credential"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type stubAccessTokenGenerator struct {
	token     auth.AccessToken
	err       error
	calls     int
	gotUserID valueobject.UserID
}

func (s *stubAccessTokenGenerator) Generate(userID valueobject.UserID) (auth.AccessToken, error) {
	s.calls++
	s.gotUserID = userID
	return s.token, s.err
}

type stubTokenHasher struct {
	hash      string
	err       error
	calls     int
	gotSecret string
}

func (s *stubTokenHasher) Hash(secret string) (string, error) {
	s.calls++
	s.gotSecret = secret
	return s.hash, s.err
}

type sessionRepoSpy struct {
	err   error
	calls int
	saved identity.Session
}

func (s *sessionRepoSpy) Save(_ context.Context, session identity.Session) error {
	s.calls++
	s.saved = session
	return s.err
}

// --- тесты ---

func TestIssueSessionHandler_Success(t *testing.T) {
	// Arrange
	account := mustAccount(t, mustLogin(t, "vasya"), mustPasswordHash(t, "$argon2id$stub"))
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	ttl := 30 * 24 * time.Hour

	accessTok := auth.NewAccessToken("gophermart", "clients", account.ID(), fixed, fixed.Add(time.Minute), "access.jwt")
	gen := &stubAccessTokenGenerator{token: accessTok}
	hasher := &stubTokenHasher{hash: "hashed-secret"}
	repo := &sessionRepoSpy{}
	handler := usecase.NewIssueSessionHandler(gen, hasher, repo, ttl, func() time.Time { return fixed })

	// Act
	result, err := handler.Handle(context.Background(), usecase.IssueSessionCommand{UserID: account.ID()})

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}

	// access-токен уходит как есть, генератору передан ID аккаунта
	if result.AccessToken != "access.jwt" {
		t.Errorf("AccessToken = %q, ожидался %q", result.AccessToken, "access.jwt")
	}
	if !gen.gotUserID.Equals(account.ID()) {
		t.Errorf("генератору передан UserID %q, ожидался %q", gen.gotUserID.String(), account.ID().String())
	}

	// refresh-токен — рабочий: парсится в credentialID + secret
	plain, perr := credential.PlainTokenParse(result.RefreshToken)
	if perr != nil {
		t.Fatalf("RefreshToken не парсится как plain-токен: %v", perr)
	}

	// сохранена ровно одна сессия
	if repo.calls != 1 {
		t.Fatalf("Save вызван %d раз, ожидался 1", repo.calls)
	}
	saved := repo.saved

	// хешировали секрет из выданного токена
	if hasher.gotSecret != plain.Secret() {
		t.Errorf("хешировали %q, а в токене секрет %q", hasher.gotSecret, plain.Secret())
	}
	// в сессии лежит ХЕШ, а не сам секрет
	if saved.SecretHash() != "hashed-secret" {
		t.Errorf("в сессии хеш %q, ожидался %q", saved.SecretHash(), "hashed-secret")
	}
	if saved.SecretHash() == plain.Secret() {
		t.Error("в сессии сохранён сырой секрет вместо хеша")
	}
	// id токена == id сессии (чтобы refresh нашёл сессию по credentialID)
	if plain.CredentialID() != saved.Id().String() {
		t.Errorf("credentialID токена %q != id сессии %q", plain.CredentialID(), saved.Id().String())
	}

	// поля сессии от фиксированных часов
	if !saved.UserID().Equals(account.ID()) {
		t.Errorf("сессия на UserID %q, ожидался %q", saved.UserID().String(), account.ID().String())
	}
	if !saved.Status().IsActive() {
		t.Errorf("сессия должна быть active, получен %q", saved.Status().String())
	}
	if !saved.CreatedAt().Equal(fixed) {
		t.Errorf("CreatedAt = %v, ожидалось %v", saved.CreatedAt(), fixed)
	}
	if !saved.ExpiresAt().Equal(fixed.Add(ttl)) {
		t.Errorf("ExpiresAt = %v, ожидалось %v", saved.ExpiresAt(), fixed.Add(ttl))
	}
	if saved.UsedAt() != nil {
		t.Errorf("новая сессия не должна иметь usedAt, получено %v", saved.UsedAt())
	}
}

func TestIssueSessionHandler_Errors(t *testing.T) {
	// Arrange
	account := mustAccount(t, mustLogin(t, "vasya"), mustPasswordHash(t, "$argon2id$stub"))
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	validTok := auth.NewAccessToken("gophermart", "clients", account.ID(), fixed, fixed.Add(time.Minute), "access.jwt")

	tests := []struct {
		name           string
		genErr         error
		hashErr        error
		saveErr        error
		wantSaveCalled bool
	}{
		{name: "ошибка генератора access", genErr: errBoom, wantSaveCalled: false},
		{name: "ошибка хешера", hashErr: errBoom, wantSaveCalled: false},
		{name: "ошибка Save", saveErr: errBoom, wantSaveCalled: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			gen := &stubAccessTokenGenerator{token: validTok, err: tt.genErr}
			hasher := &stubTokenHasher{hash: "hashed-secret", err: tt.hashErr}
			repo := &sessionRepoSpy{err: tt.saveErr}
			handler := usecase.NewIssueSessionHandler(gen, hasher, repo, time.Hour, func() time.Time { return fixed })

			// Act
			result, err := handler.Handle(context.Background(), usecase.IssueSessionCommand{UserID: account.ID()})

			// Assert
			if !errors.Is(err, errBoom) {
				t.Fatalf("ошибка = %v, ожидалась errBoom", err)
			}
			if result.AccessToken != "" || result.RefreshToken != "" {
				t.Errorf("при ошибке ожидался нулевой result, получено %+v", result)
			}
			if gotSaveCalled := repo.calls > 0; gotSaveCalled != tt.wantSaveCalled {
				t.Errorf("вызов Save = %v, ожидалось %v", gotSaveCalled, tt.wantSaveCalled)
			}
		})
	}
}
