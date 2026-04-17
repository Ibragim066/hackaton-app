# HackHub

HackHub - это monorepo проекта для хакатона, в котором есть:

- frontend на `React + Vite`
- backend из нескольких Go-сервисов
- `PostgreSQL`
- единая точка входа через `gateway`

Проект покрывает базовые сценарии хакатон-платформы:

- регистрация и авторизация
- профиль участника
- поиск участников в команду
- создание и управление командами
- приглашения в команды
- публикация и голосование за идеи

## Быстрый старт

Требования:

- установлен `Docker`
- установлен `Docker Compose`
- запущен Docker daemon

Запуск всего проекта одной командой из корня:

```bash
make run
```

Команда:

- собирает контейнеры
- поднимает весь стек
- применяет миграции
- показывает статус сервисов

После запуска:

- frontend: `http://localhost:3000`
- gateway API: `http://localhost:8080`
- identity: `http://localhost:8081`
- team: `http://localhost:8082`
- idea: `http://localhost:8083`
- postgres: `localhost:5433`

Остановка:

```bash
make down
```

Логи:

```bash
make logs
```

Перезапуск:

```bash
make restart
```

## Архитектура

Backend разбит на отдельные сервисы:

- `identity` - авторизация, refresh token, профиль, список участников
- `team` - команды, приглашения, выход из команды
- `idea` - идеи, статусы, голосование
- `gateway` - reverse proxy и единая точка входа для frontend

Frontend работает через `gateway` по пути `/api`.

## Структура репозитория

```bash
backend/
  go.mod
  libs/
  services/
    gateway/
    identity/
    idea/
    team/

frontend/

docs/
  BACKEND_ARCHITECTURE.md
  GATEWAY_SERVICE.md
  IDENTITY_SERVICE.md
  TEAM_SERVICE.md
  GIT_WORKFLOW.md

docker-compose.yml
Makefile
README.md
```

## Основные команды

Запуск всего проекта:

```bash
make run
```

Сборка контейнеров:

```bash
make build
```

Применение миграций:

```bash
make migrate
```

Проверка контейнеров:

```bash
make ps
```

## Документация

Общая документация:

- [Backend Architecture](docs/BACKEND_ARCHITECTURE.md)
- [Git Workflow](docs/GIT_WORKFLOW.md)

Документация сервисов:

- [Identity Service](docs/IDENTITY_SERVICE.md)
- [Team Service](docs/TEAM_SERVICE.md)
- [Gateway Service](docs/GATEWAY_SERVICE.md)

## Как это запускается

`docker-compose.yml` поднимает:

- `postgres`
- `identity`
- `team`
- `idea`
- `gateway`
- `frontend`

`make run` использует `docker compose up -d --build`, затем выполняет миграции сервисов, которым нужна БД.

## Разработка

Если нужно работать с кодом локально:

- backend находится в `backend/services/*`
- frontend находится в `frontend`
- сервисные `Dockerfile` и `Makefile` лежат рядом с каждым сервисом

Но основной рекомендованный способ запуска проекта сейчас - через:

```bash
make run
```
