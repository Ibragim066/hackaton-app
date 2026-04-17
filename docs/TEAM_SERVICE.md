# Team service

## Описание

Сервис `team` отвечает за:

- создание команд
- выдачу списка команд и детальной карточки команды
- lifecycle приглашений в команду
- выход участника из команды

Сервис использует `JWT access token`, выданный `identity`, и работает с общей PostgreSQL базой.

## Структура

```bash
cmd/
  team/
    main.go

internal/
  adapters/
    auth/
      jwt.go
    httpapi/
      router.go
      middleware.go
      handlers.go
    repository/
      repository.go
  config/
    config.go
  domain/
    team.go
    errors.go
  usecase/
    errors.go
    ports.go
    service.go
Makefile
Dockerfile
```

## Endpoints

- `POST /api/teams` - создать команду
- `GET /api/teams` - получить список команд
- `GET /api/teams/{id}` - получить команду
- `POST /api/teams/{id}/invite` - отправить приглашение в команду
- `POST /api/teams/{id}/leave` - выйти из команды
- `GET /api/invites/incoming` - входящие приглашения пользователя
- `GET /api/invites/outgoing` - исходящие приглашения команды
- `POST /api/invites/{id}/approve` - капитан одобряет приглашение
- `POST /api/invites/{id}/reject` - капитан отклоняет приглашение
- `POST /api/invites/{id}/accept` - приглашенный принимает приглашение
- `POST /api/invites/{id}/decline` - приглашенный отклоняет приглашение

## Создание команды

Клиент отправляет:

```json
{
  "name": "Core Team",
  "description": "Go + React team"
}
```

Что делает сервис:

- валидирует `JWT`
- проверяет, что пользователь еще не состоит в команде
- создает запись в `teams`
- назначает создателя капитаном
- обновляет пользователя в `users`:
  - `team_id = created_team_id`
  - `role = captain`
  - `looking_for_team = false`

Успешный ответ:

```json
{
  "id": "1"
}
```

## Формат команды

`GET /api/teams/{id}` возвращает:

```json
{
  "id": "1",
  "name": "Core Team",
  "description": "Go + React team",
  "captain_id": "7",
  "members": [
    {
      "id": "7",
      "name": "Mikail",
      "role": "backend",
      "skills": ["go", "postgres"]
    }
  ],
  "created_at": "2026-04-17T12:00:00Z"
}
```

`GET /api/teams` возвращает:

```json
[
  {
    "id": "1",
    "name": "Core Team",
    "member_count": 3,
    "captain": {
      "id": "7",
      "name": "Mikail"
    }
  }
]
```

## Приглашения

Для приглашения клиент отправляет:

```json
{
  "user_id": "15"
}
```

Ограничения:

- приглашать можно только в свою команду
- приглашенный пользователь не должен уже состоять в команде
- команда ограничена `5` участниками
- нельзя создать дубликат активного приглашения

Статусы:

- `pending_captain`
- `approved`
- `rejected_captain`
- `accepted`
- `declined`

Если приглашение создает капитан, оно сразу получает `approved`.
Если приглашение создает обычный участник команды, оно попадает в `pending_captain`.

## Выход из команды

При `POST /api/teams/{id}/leave` сервис:

- удаляет связь пользователя с командой через `users.team_id = NULL`
- возвращает `looking_for_team = true`
- переводит вышедшего капитана в `role = participant`
- если капитан вышел не последним, назначает нового капитана
- если участников больше не осталось, удаляет команду

## Как запустить сервис

```bash
JWT_SECRET=a8QR/5SDKN9E5SniCWt01hAcB5Q7s6yFu5B3zNNrBKI=
HTTP_PORT=:8082

DB_HOST=postgres
DB_PORT=5432
DB_USER=team-manager
DB_PASSWORD=team-manager-pass
DB_NAME=team-manager
```

Дальше:

- поднять Postgres
- перейти в `backend/services/team`
- применить миграции: `make migrate-up`
- запустить сервис: `make run`
