# 0007. Аутентификация: токены и актор

Аутентификация на основе подписанных токенов (JWT). Проверка токена живёт в
контексте `identity`.

## Токены и пароли

- `identity/auth/password.go` argon2id для хранения паролей.
- `identity/auth/token.go` подпись и разбор JWT (access, опционально refresh).
- `identity/auth/session.go` `Tokens{Access, Refresh}`, `SessionIssuer`.

## Middleware

`identity/rest/middleware.go` `Authenticator`: проверяет Bearer-токен, собирает
`kernel.AuthUser` и кладёт его в request-контекст на границе транспорта.
Middleware живёт в `identity`, а не в `platform`, потому что проверка токена про
идентичность.

## Актор явный параметр

`kernel.AuthUser` (тонкая идентичность, не агрегат `identity.Account`) приходит в
юзкейс явным аргументом: `Execute(ctx, actor, cmd)`. Контекст только для отмены,
бизнес-параметр через него не протаскивается. «Кто» (`actor`) отделён от «что»
(`cmd`) задел под авторизацию, а не только аутентификацию.

Исключения: процессы `identity` (register/login/refresh) актора не принимают —
они его ещё не имеют; `processing` системная фоновая операция, актора нет.

## Способности и процессы

`identity` разделяет атомарные способности и процессы:

- `usecase/` `CreateAccount`, `VerifyCredentials`, `IssueTokens`, `ParseRefresh`.
- `orchestration/` `Register`, `Login`, `Refresh`, композирующие способности.

Общая транзакция здесь не нужна: создание аккаунта durable-шаг, выпуск токена по
согласованности независим. Оркестрация ≠ сага.
