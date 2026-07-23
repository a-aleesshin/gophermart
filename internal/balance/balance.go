package balance

import (
	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

type Balance struct {
	userID    valueobject.UserID
	current   valueobject.Money
	withdrawn valueobject.Money
}

func Empty(userID valueobject.UserID) Balance {
	return Balance{userID: userID}
}

func Load(userID valueobject.UserID, current, withdrawn valueobject.Money) Balance {
	return Balance{userID: userID, current: current, withdrawn: withdrawn}
}

func (b Balance) UserID() valueobject.UserID { return b.userID }

func (b Balance) Current() valueobject.Money { return b.current }

func (b Balance) Withdrawn() valueobject.Money { return b.withdrawn }

func (b Balance) HasEnough(sum valueobject.Money) bool {
	return !b.current.LessThan(sum)
}
