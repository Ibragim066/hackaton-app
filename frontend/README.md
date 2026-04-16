# Frontend: Team Manager (`21 HackHub`)

Практическая документация по клиентской части проекта.

## Что это

Frontend для хакатон-платформы, где пользователь может:

- зарегистрироваться и войти;
- заполнить профиль (роль, навыки, статус поиска команды);
- работать с командами, приглашениями и идеями;
- смотреть участников в разделе «Ищу тиму».

Технологии: `React 19`, `TypeScript`, `Vite 8`, `React Query`, `Zustand`, `React Router`, `Tailwind CSS v4`.

## Требования

- `Node.js` 20+ (рекомендуется LTS)
- `npm` 10+

Проверка:

```bash
node -v
npm -v
```

## Быстрый старт

1. Установить зависимости:

```bash
npm install
```

2. Запустить dev-сервер:

```bash
npm run dev
```

3. Открыть в браузере:

```text
http://localhost:5173
```

## Скрипты

- `npm run dev` — запуск в режиме разработки.
- `npm run build` — production-сборка (`tsc -b && vite build`).
- `npm run preview` — локальный просмотр production-сборки.
- `npm run lint` — проверка ESLint.

## Интеграция с backend

По умолчанию API-база в коде:

- `VITE_API_URL` из env, если задана;
- иначе `/api`.

В `vite.config.ts` включен proxy:

- `/api` -> `http://localhost:8081`

Это значит, что в локальной разработке frontend ожидает backend на `8081`.

## Переменные окружения

Создайте `.env.local` (опционально), если нужен внешний API:

```env
VITE_API_URL=http://localhost:8081/api
```

Если переменная не задана, будет использован proxy `/api`.

## Авторизация и хранение сессии

- Токен и профиль сохраняются через Zustand `persist`.
- Ключ в `localStorage`: `auth-storage`.
- HTTP-клиент автоматически добавляет `Authorization: Bearer <token>`.

## Структура frontend

```text
src/
  app/          # провайдеры, роутинг, guard
  pages/        # страницы
  features/     # формы и сценарии
  entities/     # API + типы по сущностям
  widgets/      # крупные UI-блоки
  shared/       # общий UI и api client
```

Ключевые файлы:

- `src/app/providers/Providers.tsx` — QueryClient + BrowserRouter + авто-загрузка профиля.
- `src/app/routes/Router.tsx` — маршруты.
- `src/shared/api/client.ts` — общий `fetch`-клиент.
- `src/entities/*/api/*.ts` — API-адаптеры по сущностям.

## API-контур frontend

Frontend использует следующие API-маршруты:

- Авторизация и профиль:
  - `POST /api/auth/register`
  - `POST /api/auth/login`
  - `GET /api/profile/me`
  - `PUT /api/profile/me`
  - `GET /api/participants?role=&skill=&looking=`
- Команды:
  - `POST /api/teams`
  - `GET /api/teams`
  - `GET /api/teams/:id`
  - `POST /api/teams/:id/invite`
  - `POST /api/teams/:id/leave`
- Приглашения:
  - `POST /api/invites/:id/approve`
  - `POST /api/invites/:id/reject`
  - `POST /api/invites/:id/accept`
  - `POST /api/invites/:id/decline`
  - `GET /api/invites/incoming`
  - `GET /api/invites/outgoing`
- Идеи:
  - `POST /api/ideas`
  - `GET /api/ideas?status=`
  - `GET /api/ideas/:id`
  - `PATCH /api/ideas/:id`
  - `POST /api/ideas/:id/vote`

## Проверка качества перед коммитом

```bash
npm run lint
npm run build
```

## Частые проблемы

### `Failed to fetch` / 404 по `/api/...`

Проверьте, что backend запущен на `http://localhost:8081` или задан корректный `VITE_API_URL`.

### После входа сразу разлогинивает

Frontend после логина запрашивает `/api/profile/me`. Если endpoint недоступен или токен невалидный, выполняется `logout()`.

### Порт 5173 занят

Запустите:

```bash
npm run dev -- --port 5174
```
