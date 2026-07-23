// Package balance — доменный контекст счёта лояльности: баланс пользователя,
// списания и собственный номер заказа с проверкой по алгоритму Луна.
package balance

import (
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// Balance — счёт лояльности: доступные баллы и сумма списаний за всё время.
type Balance struct {
	userID    valueobject.UserID
	current   valueobject.Money
	withdrawn valueobject.Money
}

// Empty — нулевой счёт пользователя, у которого ещё не было начислений.
func Empty(userID valueobject.UserID) Balance {
	return Balance{userID: userID}
}

// Load восстанавливает счёт из хранилища.
func Load(userID valueobject.UserID, current, withdrawn valueobject.Money) Balance {
	return Balance{userID: userID, current: current, withdrawn: withdrawn}
}

// UserID возвращает владельца счёта.
func (b Balance) UserID() valueobject.UserID { return b.userID }

// Current возвращает доступные баллы.
func (b Balance) Current() valueobject.Money { return b.current }

// Withdrawn возвращает сумму списаний за весь период.
func (b Balance) Withdrawn() valueobject.Money { return b.withdrawn }

// HasEnough сообщает, хватает ли доступных баллов на списание sum.
func (b Balance) HasEnough(sum valueobject.Money) bool {
	return !b.current.LessThan(sum)
}
