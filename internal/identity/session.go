package identity

import (
	"time"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Session struct {
	id         SessionID
	userID     valueobject.UserID
	secretHash string
	status     SessionStatus
	expiresAt  time.Time
	usedAt     *time.Time
	createdAt  time.Time
}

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

func (s Session) IsUsableAt(now time.Time) bool {
	return s.status.IsActive() && !s.IsExpired(now)
}

func (s Session) IsExpired(now time.Time) bool {
	return s.expiresAt.Before(now)
}

func (s Session) MarkUsed(now time.Time) (Session, error) {
	if !s.status.IsActive() {
		return s, ErrSessionNotActive
	}

	s.status = UsedSessionStatus()
	s.usedAt = &now

	return s, nil
}

func (s Session) Id() SessionID {
	return s.id
}

func (s Session) UserID() valueobject.UserID {
	return s.userID
}

func (s Session) SecretHash() string {
	return s.secretHash
}

func (s Session) Status() SessionStatus {
	return s.status
}

func (s Session) ExpiresAt() time.Time {
	return s.expiresAt
}

func (s Session) UsedAt() *time.Time {
	return s.usedAt
}

func (s Session) CreatedAt() time.Time {
	return s.createdAt
}
