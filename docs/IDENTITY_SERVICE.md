# Identity service

## Описание

Сервис `identity` - отвечает за авторизацию пользователей и так же позволяет управлять профилем пользователя.

## Структура

```bash
cmd/
  identity/
    main.go

internal/
  adapters/
    httpapi/
      router.go
      middleware.go
      user_handlers.go
    repository/
      user_repo.go
    security/
      bcrypt_hasher.go
    token/
      jwt.go
  config/
    config.go
  domain/
    user.go
    errors.go
  usecase/
    errors.go
    ports.go
    service.go
Makefile
Dockerfile
```

## Endpoints

- `POST /api/auth/register` - регистрация пользователя
- `POST /api/auth/login` - авторизация пользователя
- `POST /api/auth/refresh` - обновление `access token`
- `POST /api/auth/logout` - завершение сессии
- `GET /api/profile/me` - получения профиля пользователя
- `PUT /api/profile/me` - обновление профиля пользователя
- `GET /api/participants` - список участников с фильтрами

## Регистрация

При регистрации клиент отправляет:

```json
{
  "name": "Mikail",
  "email": "user@example.com",
  "password": "secret123"
}
```

Что делает сервис:

- проверяет, что пользователь с таким `email` еще не существует
- хеширует пароль через `bcrypt`
- создает пользователя с системной ролью `participant`
- создает стартовый профиль:
  - `name` из запроса
  - `skills = []`
  - `looking_for_team = true`
- сохраняет пользователя в БД

Успешный ответ:

```json
{
  "id": 1
}
```

## Вход

При входе клиент отправляет:

```json
{
  "email": "user@example.com",
  "password": "secret123"
}
```

Что делает сервис:

- ищет пользователя по `email`
- сравнивает переданный пароль с сохраненным `password_hash`
- при успешной проверке генерирует `access token`
- создает `refresh session`
- выставляет `HttpOnly cookie` с `refresh token`

Успешный ответ:

```json
{
  "token": "jwt-token",
  "access_token": "jwt-token"
}
```

При неверных данных сервис возвращает ошибку без уточнения, что именно неверно: `email` или пароль.

## JWT

После успешного входа клиент сохраняет `JWT` и передает его в защищенные запросы через заголовок:

```http
Authorization: Bearer <token>
```

JWT содержит:

- `ID` пользователя
- `Role` пользователя (`participant`, `captain`, `organizer`)
- стандартные `registered claims`:
  - `iss`
  - `sub`
  - `iat`
  - `exp`

Токен подписывается на стороне `identity` и затем используется middleware на защищенных маршрутах.

## Refresh Token

После логина сервис дополнительно создает `refresh token`.

Поведение:

- `refresh token` хранится в `HttpOnly cookie` `refresh_token`
- в БД создается запись `refresh_tokens` с `jti`, `user_id`, `expires_at`
- при `POST /api/auth/refresh` текущий `refresh token` валидируется, старая сессия отзывается и выдается новая пара токенов
- при `POST /api/auth/logout` cookie очищается, а активная `refresh session` отзывается

Успешный ответ `POST /api/auth/refresh`:

```json
{
  "token": "new-access-token",
  "access_token": "new-access-token"
}
```

## Protected Routes

Маршруты профиля защищены через `auth middleware`:

- `GET /api/profile/me`
- `PUT /api/profile/me`

Что делает middleware:

- читает `Authorization: Bearer <token>`
- валидирует подпись и срок жизни `JWT`
- извлекает `claims`
- кладет `user_id` и `role` в `request context`

Дальше handler получает пользователя уже не из тела запроса и не из path, а из `JWT claims`.

## Профиль

Текущий профиль пользователя возвращается в формате:

```json
{
  "id": "1",
  "email": "user@example.com",
  "name": "Mikail",
  "bio": "",
  "team_role": "backend",
  "system_role": "participant",
  "skills": ["go", "postgres"],
  "looking_for_team": true,
  "team_id": null,
  "is_organizer": false,
  "created_at": "2026-04-16T10:00:00Z"
}
```

Важно:

- `system_role` - роль доступа в системе: `participant | captain | organizer`
- `team_role` - роль участника в команде: `frontend | backend | fullstack | designer | qa | pm`

Это разные сущности и они не должны смешиваться.

## Participants

Для страницы поиска команды сервис отдает список пользователей:

- `GET /api/participants`

Поддерживаемые query-параметры:

- `role` - фильтр по `team_role`
- `skill` - фильтр по навыку
- `looking=true` - только пользователи, ищущие команду

Ответ возвращается массивом профилей в том же формате, что и `GET /api/profile/me`.

## Как запустить сервис

Для запуска данного сервиса сначала надо:

- Поднять Postgres через `docker compose` из корня проекта.
- Перейти в директорию `backend/services/identity`
- Передать `environment variables`:

```bash
JWT_SECRET=a8QR/5SDKN9E5SniCWt01hAcB5Q7s6yFu5B3zNNrBKI=
JWT_ISSUER=identity-service
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h
HTTP_PORT=:8081

DB_HOST=postgres
DB_PORT=5432
DB_USER=team-manager
DB_PASSWORD=team-manager-pass
DB_NAME=team-manager
```

Данные `environment variables` можно передать через флаг `-e` или через файл `.env`.

- Применить миграции: `make migrate-up`

- Запустить сервис: `make run`
