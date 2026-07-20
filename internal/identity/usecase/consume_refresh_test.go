package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/credential"
	"github.com/a-aleesshin/gophermart/internal/identity/usecase"
)

// --- фейк порта ---

type fakeSessionStore struct {
	session   identity.Session
	findErr   error
	saveErr   error
	findCalls int
	saveCalls int
	gotFindID identity.SessionID
	saved     identity.Session
}

func (f *fakeSessionStore) FindByID(_ context.Context, id identity.SessionID) (identity.Session, error) {
	f.findCalls++
	f.gotFindID = id
	return f.session, f.findErr
}

func (f *fakeSessionStore) Save(_ context.Context, session identity.Session) error {
	f.saveCalls++
	f.saved = session
	return f.saveErr
}

// --- хелперы ---

func newSessionID(t *testing.T) identity.SessionID {
	t.Helper()

	id, err := identity.NewSessionID()
	if err != nil {
		t.Fatalf("подготовка SessionID: %v", err)
	}

	return id
}

func plainTokenFor(t *testing.T, sessionID identity.SessionID, secret string) string {
	t.Helper()

	pt, err := credential.PlainTokenFromParts(sessionID.String(), secret)
	if err != nil {
		t.Fatalf("подготовка refresh-токена: %v", err)
	}

	return pt.Reveal()
}

// --- тесты ---

func TestConsumeRefreshHandler_Success(t *testing.T) {
	// Arrange
	userID := mustAccount(t, mustLogin(t, "vasya"), mustPasswordHash(t, "$argon2id$stub")).ID()
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)

	const secret, storedHash = "the-secret", "stored-hash"
	sessionID := newSessionID(t)
	session := identity.LoadSession(
		sessionID, userID, storedHash,
		identity.ActiveSessionStatus(),
		fixed.Add(time.Hour), nil, fixed.Add(-time.Hour),
	)

	store := &fakeSessionStore{session: session}
	hasher := &stubTokenHasher{hash: storedHash} // Hash(secret) == session.SecretHash()
	handler := usecase.NewConsumeRefreshHandler(store, hasher, func() time.Time { return fixed })
	cmd := usecase.ConsumeRefreshCommand{RefreshToken: plainTokenFor(t, sessionID, secret)}

	// Act
	result, err := handler.Handle(context.Background(), cmd)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !result.UserID.Equals(userID) {
		t.Errorf("UserID = %q, ожидался %q", result.UserID.String(), userID.String())
	}
	// нашли сессию по id из токена
	if !store.gotFindID.Equals(sessionID) {
		t.Errorf("FindByID вызван с %q, ожидался %q", store.gotFindID.String(), sessionID.String())
	}
	// хешировали именно предъявленный секрет
	if hasher.gotSecret != secret {
		t.Errorf("хешировали %q, ожидался секрет %q", hasher.gotSecret, secret)
	}
	// старая сессия погашена и сохранена
	if store.saveCalls != 1 {
		t.Fatalf("Save вызван %d раз, ожидался 1", store.saveCalls)
	}
	if !store.saved.Status().Equals(identity.UsedSessionStatus()) {
		t.Errorf("старая сессия не помечена used, статус %q", store.saved.Status().String())
	}
	if store.saved.UsedAt() == nil || !store.saved.UsedAt().Equal(fixed) {
		t.Errorf("usedAt = %v, ожидалось %v", store.saved.UsedAt(), fixed)
	}
}

func TestConsumeRefreshHandler_Errors(t *testing.T) {
	// Arrange
	userID := mustAccount(t, mustLogin(t, "vasya"), mustPasswordHash(t, "$argon2id$stub")).ID()
	fixed := time.Date(2026, 7, 18, 12, 0, 0, 0, time.UTC)
	future := fixed.Add(time.Hour)
	past := fixed.Add(-time.Hour)

	const secret, storedHash = "the-secret", "stored-hash"

	loadSession := func(sessionID identity.SessionID, status identity.SessionStatus, expiresAt time.Time) identity.Session {
		return identity.LoadSession(sessionID, userID, storedHash, status, expiresAt, nil, past)
	}

	tests := []struct {
		name           string
		setup          func(t *testing.T) (token string, store *fakeSessionStore, hasher *stubTokenHasher)
		wantErr        error
		wantSaveCalled bool
	}{
		{
			name: "битый формат токена",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				return "garbage-without-dot", &fakeSessionStore{}, &stubTokenHasher{hash: storedHash}
			},
			wantErr: identity.ErrInvalidRefresh,
		},
		{
			name: "credentialID не uuid",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				return credential.Prefix + "not-a-uuid.somesecret", &fakeSessionStore{}, &stubTokenHasher{hash: storedHash}
			},
			wantErr: identity.ErrInvalidRefresh,
		},
		{
			name: "сессия не найдена",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret), &fakeSessionStore{findErr: identity.ErrSessionNotFound}, &stubTokenHasher{hash: storedHash}
			},
			wantErr: identity.ErrInvalidRefresh,
		},
		{
			name: "инфра-ошибка FindByID",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret), &fakeSessionStore{findErr: errBoom}, &stubTokenHasher{hash: storedHash}
			},
			wantErr: errBoom,
		},
		{
			name: "секрет не совпал",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret),
					&fakeSessionStore{session: loadSession(id, identity.ActiveSessionStatus(), future)},
					&stubTokenHasher{hash: "another-hash"} // != storedHash
			},
			wantErr: identity.ErrInvalidRefresh,
		},
		{
			name: "переиспользование (used)",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret),
					&fakeSessionStore{session: loadSession(id, identity.UsedSessionStatus(), future)},
					&stubTokenHasher{hash: storedHash}
			},
			wantErr: identity.ErrRefreshReused,
		},
		{
			name: "истёк",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret),
					&fakeSessionStore{session: loadSession(id, identity.ActiveSessionStatus(), past)},
					&stubTokenHasher{hash: storedHash}
			},
			wantErr: identity.ErrInvalidRefresh,
		},
		{
			name: "ошибка Save",
			setup: func(t *testing.T) (string, *fakeSessionStore, *stubTokenHasher) {
				id := newSessionID(t)
				return plainTokenFor(t, id, secret),
					&fakeSessionStore{session: loadSession(id, identity.ActiveSessionStatus(), future), saveErr: errBoom},
					&stubTokenHasher{hash: storedHash}
			},
			wantErr:        errBoom,
			wantSaveCalled: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			token, store, hasher := tt.setup(t)
			handler := usecase.NewConsumeRefreshHandler(store, hasher, func() time.Time { return fixed })

			// Act
			result, err := handler.Handle(context.Background(), usecase.ConsumeRefreshCommand{RefreshToken: token})

			// Assert
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ошибка = %v, ожидалась %v", err, tt.wantErr)
			}
			if !result.UserID.IsZero() {
				t.Errorf("при ошибке ожидался нулевой UserID, получен %q", result.UserID.String())
			}
			if gotSaveCalled := store.saveCalls > 0; gotSaveCalled != tt.wantSaveCalled {
				t.Errorf("вызов Save = %v, ожидалось %v", gotSaveCalled, tt.wantSaveCalled)
			}
		})
	}
}
