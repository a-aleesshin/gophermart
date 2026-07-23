package balance

import (
	"testing"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

func TestEmpty(t *testing.T) {
	// Arrange
	userID := mustUserID(t)

	// Act
	account := Empty(userID)

	// Assert
	if !account.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", account.UserID().String(), userID.String())
	}
	if !account.Current().IsZero() {
		t.Errorf("Current() = %s, ожидался ноль", account.Current())
	}
	if !account.Withdrawn().IsZero() {
		t.Errorf("Withdrawn() = %s, ожидался ноль", account.Withdrawn())
	}
}

func TestLoad(t *testing.T) {
	// Arrange
	userID := mustUserID(t)
	current := valueobject.NewMoney(50050)  // 500.5
	withdrawn := valueobject.NewMoney(4200) // 42

	// Act
	account := Load(userID, current, withdrawn)

	// Assert
	if !account.UserID().Equals(userID) {
		t.Errorf("UserID() = %q, ожидался %q", account.UserID().String(), userID.String())
	}
	if !account.Current().Equals(current) {
		t.Errorf("Current() = %s, ожидалось %s", account.Current(), current)
	}
	if !account.Withdrawn().Equals(withdrawn) {
		t.Errorf("Withdrawn() = %s, ожидалось %s", account.Withdrawn(), withdrawn)
	}
}

func TestBalance_HasEnough(t *testing.T) {
	// Arrange
	userID := mustUserID(t)

	tests := []struct {
		name    string
		current int64
		sum     int64
		want    bool
	}{
		{name: "средств больше суммы", current: 50000, sum: 30000, want: true},
		{name: "средств ровно на сумму", current: 50000, sum: 50000, want: true},
		{name: "не хватает одной сотой", current: 50000, sum: 50001, want: false},
		{name: "пустой счёт", current: 0, sum: 1, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			account := Load(userID, valueobject.NewMoney(tt.current), valueobject.NewMoney(0))

			// Act
			got := account.HasEnough(valueobject.NewMoney(tt.sum))

			// Assert
			if got != tt.want {
				t.Errorf("HasEnough() = %v, ожидалось %v", got, tt.want)
			}
		})
	}
}

func mustUserID(t *testing.T) valueobject.UserID {
	t.Helper()

	id, err := valueobject.NewUserID()
	if err != nil {
		t.Fatalf("подготовка UserID: %v", err)
	}

	return id
}
