package httpserver

import (
	"context"

	"github.com/a-aleesshin/gophermart/internal/kernel/valueobject"
)

// userIDContextKey — приватный тип ключа: чужой пакет не сможет подменить
// значение в контексте.
type userIDContextKey struct{}

// WithUserID кладёт аутентифицированного пользователя в контекст запроса.
// Пишет сюда middleware аутентификации (identity), читают хендлеры любых фич.
//
// Носитель живёт в platform, а не в identity, из-за правила зависимостей
// (ADR 0001): иначе order и balance были бы вынуждены импортировать чужую фичу
// ради чтения актора. Сама проверка токена по-прежнему в identity — переехал
// только транспортный переносчик.
func WithUserID(ctx context.Context, userID valueobject.UserID) context.Context {
	return context.WithValue(ctx, userIDContextKey{}, userID)
}

// UserIDFrom достаёт актора из контекста запроса.
//
// Контекст — транспортный переносчик; в юзкейс актор передаётся явным
// аргументом, а не вытаскивается из контекста внутри бизнес-логики (ADR 0007).
func UserIDFrom(ctx context.Context) (valueobject.UserID, bool) {
	userID, ok := ctx.Value(userIDContextKey{}).(valueobject.UserID)

	return userID, ok
}
