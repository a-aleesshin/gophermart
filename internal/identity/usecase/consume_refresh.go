package usecase

import (
	"context"
	"crypto/subtle"
	"errors"
	"time"

	"github.com/a-aleesshin/gophermart/internal/identity"
	"github.com/a-aleesshin/gophermart/internal/identity/credential"
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// SessionStore — порт чтения и сохранения сессий для ConsumeRefreshHandler.
type SessionStore interface {
	FindByID(ctx context.Context, id identity.SessionID) (identity.Session, error)
	Save(ctx context.Context, session identity.Session) error
}

// ConsumeRefreshCommand — предъявленный клиентом refresh-токен.
type ConsumeRefreshCommand struct {
	RefreshToken string
}

// ConsumeRefreshResult — владелец погашенной сессии.
type ConsumeRefreshResult struct {
	UserID valueobject.UserID
}

// ConsumeRefreshHandler проверяет и гасит refresh-токен при ротации.
type ConsumeRefreshHandler struct {
	sessions SessionStore
	hasher   TokenHasher
	now      func() time.Time
}

// NewConsumeRefreshHandler собирает обработчик; nil вместо now заменяется time.Now.
func NewConsumeRefreshHandler(sessions SessionStore, hasher TokenHasher, now func() time.Time) ConsumeRefreshHandler {
	if now == nil {
		now = time.Now
	}

	return ConsumeRefreshHandler{sessions: sessions, hasher: hasher, now: now}
}

// Handle проверяет предъявленный refresh-токен и гасит его сессию (ротация).
// Битый, неизвестный или истёкший токен — identity.ErrInvalidRefresh;
// повторное предъявление уже ротированного — identity.ErrRefreshReused.
func (h ConsumeRefreshHandler) Handle(ctx context.Context, command ConsumeRefreshCommand) (ConsumeRefreshResult, error) {
	plain, err := credential.PlainTokenParse(command.RefreshToken)
	if err != nil {
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}

	sessionID, err := identity.ParseSessionID(plain.CredentialID())
	if err != nil {
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}

	session, err := h.sessions.FindByID(ctx, sessionID)
	if errors.Is(err, identity.ErrSessionNotFound) {
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}
	if err != nil {
		return ConsumeRefreshResult{}, err
	}

	presentedHash, err := h.hasher.Hash(plain.Secret())
	if err != nil {
		return ConsumeRefreshResult{}, err
	}
	if subtle.ConstantTimeCompare([]byte(presentedHash), []byte(session.SecretHash())) != 1 {
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}

	if session.Status().Equals(identity.UsedSessionStatus()) {
		return ConsumeRefreshResult{}, identity.ErrRefreshReused
	}

	now := h.now()
	if !session.IsUsableAt(now) {
		// не active (revoked) или истёк
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}

	used, err := session.MarkUsed(now)
	if err != nil {
		return ConsumeRefreshResult{}, identity.ErrInvalidRefresh
	}
	if err := h.sessions.Save(ctx, used); err != nil {
		return ConsumeRefreshResult{}, err
	}

	return ConsumeRefreshResult{UserID: session.UserID()}, nil
}
