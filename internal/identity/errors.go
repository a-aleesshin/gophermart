package identity

import "errors"

// Ошибки домена аутентификации: конфликты регистрации, неверные учётные
// данные и невалидные refresh-сессии.
var (
	ErrLoginTaken = errors.New("логин уже занят")

	ErrAccountNotFound = errors.New("аккаунт не найден")

	ErrInvalidCredentials = errors.New("неверная пара логин/пароль")
	ErrSessionNotActive   = errors.New("сессия не активна")
	ErrSessionNotFound    = errors.New("сессия не найдена")
	ErrInvalidRefresh     = errors.New("невалидный refresh-токен")
	ErrRefreshReused      = errors.New("refresh-токен уже был использован")
)
