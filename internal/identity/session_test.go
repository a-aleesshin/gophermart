package identity

import (
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSessionIssue(t *testing.T) {
	// Arrange
	id := mustSessionID(t, uuid.Must(uuid.NewV7()).String())
	userID := mustUserID(t)
	now := time.Now()
	expiresAt := now.Add(time.Hour)

	// Act
	session, err := SessionIssue(id, userID, "secret-hash", expiresAt, now)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !session.Id().Equals(id) {
		t.Errorf("Id() = %q, ожидался переданный %q", session.Id().String(), id.String())
	}
	if !session.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", session.UserID().String(), userID.String())
	}
	if session.SecretHash() != "secret-hash" {
		t.Errorf("SecretHash() = %q, ожидался %q", session.SecretHash(), "secret-hash")
	}
	if !session.Status().IsActive() {
		t.Errorf("новая сессия должна быть active, получен %q", session.Status().String())
	}
	if !session.ExpiresAt().Equal(expiresAt) {
		t.Errorf("ExpiresAt() = %v, ожидалось %v", session.ExpiresAt(), expiresAt)
	}
	if !session.CreatedAt().Equal(now) {
		t.Errorf("CreatedAt() = %v, ожидалось %v", session.CreatedAt(), now)
	}
	if session.UsedAt() != nil {
		t.Errorf("новая сессия не должна иметь usedAt, получено %v", session.UsedAt())
	}
}

func TestSession_IsExpired(t *testing.T) {
	// Arrange
	now := time.Now()

	tests := []struct {
		name      string
		expiresAt time.Time
		want      bool
	}{
		{name: "истекает в будущем", expiresAt: now.Add(time.Hour), want: false},
		{name: "истёк в прошлом", expiresAt: now.Add(-time.Hour), want: true},
		{name: "ровно сейчас — ещё не истёк", expiresAt: now, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			session := newSession(t, ActiveSessionStatus(), tt.expiresAt)

			// Act
			got := session.IsExpired(now)

			// Assert
			if got != tt.want {
				t.Errorf("IsExpired() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSession_IsUsableAt(t *testing.T) {
	// Arrange
	now := time.Now()
	future := now.Add(time.Hour)
	past := now.Add(-time.Hour)

	tests := []struct {
		name      string
		status    SessionStatus
		expiresAt time.Time
		want      bool
	}{
		{name: "active и не истекла", status: ActiveSessionStatus(), expiresAt: future, want: true},
		{name: "active но истекла", status: ActiveSessionStatus(), expiresAt: past, want: false},
		{name: "used и не истекла", status: UsedSessionStatus(), expiresAt: future, want: false},
		{name: "used и истекла", status: UsedSessionStatus(), expiresAt: past, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			session := newSession(t, tt.status, tt.expiresAt)

			// Act
			got := session.IsUsableAt(now)

			// Assert
			if got != tt.want {
				t.Errorf("IsUsableAt() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func TestSession_MarkUsed_FromActive(t *testing.T) {
	// Arrange
	now := time.Now()
	session := newSession(t, ActiveSessionStatus(), now.Add(time.Hour))

	// Act
	used, err := session.MarkUsed(now)

	// Assert
	if err != nil {
		t.Fatalf("неожиданная ошибка: %v", err)
	}
	if !used.Status().Equals(UsedSessionStatus()) {
		t.Errorf("статус = %q, ожидался used", used.Status().String())
	}
	if used.UsedAt() == nil {
		t.Fatal("usedAt должен быть выставлен")
	}
	if !used.UsedAt().Equal(now) {
		t.Errorf("usedAt = %v, ожидалось %v", used.UsedAt(), now)
	}

	// Иммутабельность: исходная сессия не изменилась.
	if !session.Status().IsActive() {
		t.Error("исходная сессия должна остаться active")
	}
	if session.UsedAt() != nil {
		t.Error("исходная сессия: usedAt должен остаться nil")
	}
}

func TestSession_MarkUsed_NotActive(t *testing.T) {
	// Arrange
	now := time.Now()

	tests := []struct {
		name   string
		status SessionStatus
	}{
		{name: "из used", status: UsedSessionStatus()},
		{name: "из invoke", status: InvokeSessionStatus()},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			session := newSession(t, tt.status, now.Add(time.Hour))

			// Act
			result, err := session.MarkUsed(now)

			// Assert
			if err != ErrSessionNotActive {
				t.Fatalf("ошибка = %v, ожидалась ErrSessionNotActive", err)
			}
			if !result.Status().Equals(tt.status) {
				t.Errorf("статус изменился на %q, ожидался прежний %q", result.Status().String(), tt.status.String())
			}
			if result.UsedAt() != nil {
				t.Error("usedAt не должен выставляться при отказе перехода")
			}
		})
	}
}

func newSession(t *testing.T, status SessionStatus, expiresAt time.Time) Session {
	t.Helper()

	return LoadSession(
		mustSessionID(t, uuid.Must(uuid.NewV7()).String()),
		mustUserID(t),
		"secret-hash",
		status,
		expiresAt,
		nil,
		time.Now(),
	)
}
