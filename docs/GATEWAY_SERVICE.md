# Service gateway

## Описание

Данный сервис отвечает за проксирование запросов к другим сервисам.

## Маршрутизация

Gateway поднимает единую точку входа и перенаправляет:

- `/api/auth/*`, `/api/profile/*`, `/api/participants` -> `identity`
- `/api/teams*`, `/api/invites/*` -> `team`
- `/api/ideas*` -> `idea`

## Environment variables

```bash
HTTP_PORT=:8080
IDENTITY_URL=http://identity:8081
TEAM_URL=http://team:8082
IDEA_URL=http://idea:8083
```
