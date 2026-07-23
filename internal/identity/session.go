package identity

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Session — refresh-сессия: серверная сторона refresh-токена. Хранит только
// SHA-256 от секрета; сам секрет клиенту отдаётся один раз при выпуске.
type Session struct {
	id         SessionID
	userID     valueobject.UserID
	secretHash string
	status     SessionStatus
	expiresAt  time.Time
	usedAt     *time.Time
	createdAt  time.Time
}

// SessionIssue выпускает новую активную сессию со сроком действия expiresAt.
func SessionIssue(id SessionID, userID valueobject.UserID, secretHash string, expiresAt time.Time, now time.Time) (Session, error) {
	return Session{
		id:         id,
		userID:     userID,
		secretHash: secretHash,
		status:     ActiveSessionStatus(),
		expiresAt:  expiresAt,
		createdAt:  now,
	}, nil
}

// LoadSession восстанавливает сессию из хранилища без валидации.
func LoadSession(id SessionID, userID valueobject.UserID, secretHash string, status SessionStatus, expiresAt time.Time, usedAt *time.Time, createdAt time.Time) Session {
	return Session{
		id:         id,
		userID:     userID,
		secretHash: secretHash,
		status:     status,
		expiresAt:  expiresAt,
		usedAt:     usedAt,
		createdAt:  createdAt,
	}
}

// IsUsableAt сообщает, что сессию можно ротировать: она активна и не истекла.
func (s Session) IsUsableAt(now time.Time) bool {
	return s.status.IsActive() && !s.IsExpired(now)
}

// IsExpired сообщает, что срок действия сессии истёк.
func (s Session) IsExpired(now time.Time) bool {
	return s.expiresAt.Before(now)
}

// MarkUsed гасит сессию при ротации refresh-токена.
// Возвращает ErrSessionNotActive, если сессия уже не активна.
func (s Session) MarkUsed(now time.Time) (Session, error) {
	if !s.status.IsActive() {
		return s, ErrSessionNotActive
	}

	s.status = UsedSessionStatus()
	s.usedAt = &now

	return s, nil
}

// Id возвращает идентификатор сессии.
func (s Session) Id() SessionID {
	return s.id
}

// UserID возвращает владельца сессии.
func (s Session) UserID() valueobject.UserID {
	return s.userID
}

// SecretHash возвращает SHA-256 от секрета refresh-токена.
func (s Session) SecretHash() string {
	return s.secretHash
}

// Status возвращает статус сессии.
func (s Session) Status() SessionStatus {
	return s.status
}

// ExpiresAt возвращает срок действия сессии.
func (s Session) ExpiresAt() time.Time {
	return s.expiresAt
}

// UsedAt возвращает время ротации; nil — сессия ещё не использована.
func (s Session) UsedAt() *time.Time {
	return s.usedAt
}

// CreatedAt возвращает время выпуска сессии.
func (s Session) CreatedAt() time.Time {
	return s.createdAt
}
