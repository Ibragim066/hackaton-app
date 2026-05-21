# Объяснение кода в `frontend/src/app`

Ниже разобран весь код из папки `frontend/src/app` простыми словами.

В этой папке сейчас 3 файла:

- `providers/Providers.tsx`
- `routes/PrivateRoute.tsx`
- `routes/Router.tsx`

Если коротко, то:

- `Providers.tsx` подключает глобальные обёртки приложения
- `PrivateRoute.tsx` защищает приватные страницы
- `Router.tsx` описывает, какие страницы открываются по каким адресам

---

## `providers/Providers.tsx`

Файл: `frontend/src/app/providers/Providers.tsx`

### Весь код

```tsx
import { useEffect, type ReactNode } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { BrowserRouter } from 'react-router-dom';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
});

export function Providers({ children }: { children: ReactNode }) {
  const { token, user, setUser, logout } = useAuthStore();

  useEffect(() => {
    if (!token || user) return;

    let isActive = true;

    userApi.getProfile()
      .then((profile) => {
        if (isActive) {
          setUser(profile);
        }
      })
      .catch(() => {
        if (isActive) {
          logout();
        }
      });

    return () => {
      isActive = false;
    };
  }, [logout, setUser, token, user]);

  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        {children}
      </BrowserRouter>
    </QueryClientProvider>
  );
}
```

### Что делает этот файл в целом

Этот файл создаёт "внешнюю оболочку" для всего приложения.

Он:

- подключает React Query
- подключает роутер
- при наличии токена пытается загрузить профиль пользователя
- если профиль загрузить не удалось, разлогинивает пользователя

### Разбор по строкам и блокам

```tsx
import { useEffect, type ReactNode } from 'react';
```
Импортируем:

- `useEffect` для запуска кода после рендера компонента
- `ReactNode` для описания типа `children`

`children` это всё, что будет вложено внутрь компонента.

```tsx
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
```
Импортируем инструменты React Query.

- `QueryClient` это объект с настройками и кэшем запросов
- `QueryClientProvider` делает этот объект доступным всему приложению

```tsx
import { BrowserRouter } from 'react-router-dom';
```
Импортируем роутер браузера.

Он следит за адресом страницы и показывает нужный экран.

```tsx
import { userApi } from '@/entities/user/api/user-api';
```
Импортируем API для работы с пользователем.

Здесь он нужен, чтобы запросить профиль текущего пользователя.

```tsx
import { useAuthStore } from '@/entities/user/model/store';
```
Импортируем хранилище авторизации.

Отсюда берутся токен, пользователь и функции для изменения состояния.

```tsx
const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: 1,
    },
  },
});
```
Создаётся клиент React Query с настройками по умолчанию.

Что значат настройки:

- `staleTime: 30_000`  
  Данные считаются "свежими" 30 секунд.
  То есть React Query не будет слишком часто заново запрашивать их.

- `retry: 1`  
  Если запрос упал, React Query попробует повторить его 1 раз.

```tsx
export function Providers({ children }: { children: ReactNode }) {
```
Создаём компонент `Providers`.

Он принимает `children`, то есть всё приложение внутри себя.

```tsx
  const { token, user, setUser, logout } = useAuthStore();
```
Берём из хранилища:

- `token` токен авторизации
- `user` текущего пользователя
- `setUser` функцию сохранения пользователя
- `logout` функцию выхода

```tsx
  useEffect(() => {
```
Запускаем побочный эффект.

Этот код выполнится после рендера компонента и будет следить за зависимостями.

```tsx
    if (!token || user) return;
```
Если:

- токена нет
- или пользователь уже загружен

тогда ничего делать не нужно, выходим сразу.

Простая логика:

- без токена нет смысла запрашивать профиль
- если `user` уже есть, повторно загружать тоже не нужно

```tsx
    let isActive = true;
```
Создаём флаг, который показывает, что компонент ещё "жив".

Это защита от ситуации, когда запрос завершится уже после размонтирования компонента.

```tsx
    userApi.getProfile()
```
Отправляем запрос на сервер за профилем текущего пользователя.

```tsx
      .then((profile) => {
```
Если запрос успешный, сюда придёт профиль.

```tsx
        if (isActive) {
          setUser(profile);
        }
```
Если компонент всё ещё активен, сохраняем профиль в хранилище.

То есть приложение теперь знает, кто именно вошёл в систему.

```tsx
      })
      .catch(() => {
```
Если запрос завершился ошибкой, попадаем сюда.

```tsx
        if (isActive) {
          logout();
        }
```
Если компонент ещё активен, выполняем выход из аккаунта.

Смысл такой:

- токен есть
- но профиль по нему загрузить не удалось
- значит авторизация, скорее всего, уже недействительна

```tsx
      });
```
На этом цепочка запроса заканчивается.

```tsx
    return () => {
      isActive = false;
    };
```
Это функция очистки `useEffect`.

Она выполнится, когда компонент будет удалён со страницы.

Мы ставим `isActive = false`, чтобы после размонтирования не вызывать `setUser` или `logout`.

```tsx
  }, [logout, setUser, token, user]);
```
Список зависимостей `useEffect`.

Это значит: эффект заново проверяется, если изменятся:

- `logout`
- `setUser`
- `token`
- `user`

На практике самое важное здесь:

- появился токен
- появился пользователь
- пользователь пропал

```tsx
  return (
    <QueryClientProvider client={queryClient}>
      <BrowserRouter>
        {children}
      </BrowserRouter>
    </QueryClientProvider>
  );
```
Возвращаем JSX.

Что тут происходит:

- сверху `QueryClientProvider`, чтобы React Query работал во всём приложении
- внутри `BrowserRouter`, чтобы работала маршрутизация
- внутри уже само приложение: `{children}`

```tsx
}
```
Конец компонента.

### Итог по файлу

Этот файл подготавливает базовую инфраструктуру приложения:

- включает роутинг
- включает React Query
- восстанавливает пользователя по токену

---

## `routes/PrivateRoute.tsx`

Файл: `frontend/src/app/routes/PrivateRoute.tsx`

### Весь код

```tsx
import { Navigate, useLocation } from 'react-router-dom';
import { useAuthStore } from '@/entities/user/model/store';
import type { ReactNode } from 'react';

interface PrivateRouteProps {
  children: ReactNode;
}

export function PrivateRoute({ children }: PrivateRouteProps) {
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated());
  const location = useLocation();

  if (!isAuthenticated) {
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
  }

  return <>{children}</>;
}
```

### Что делает этот файл в целом

Этот компонент защищает страницы, на которые можно заходить только после входа в аккаунт.

Если пользователь не авторизован, его отправляют на `/login`.

### Разбор по строкам и блокам

```tsx
import { Navigate, useLocation } from 'react-router-dom';
```
Импортируем:

- `Navigate` для программного перенаправления
- `useLocation` чтобы узнать текущий адрес страницы

```tsx
import { useAuthStore } from '@/entities/user/model/store';
```
Импортируем хранилище авторизации.

```tsx
import type { ReactNode } from 'react';
```
Импортируем тип `ReactNode` для `children`.

```tsx
interface PrivateRouteProps {
  children: ReactNode;
}
```
Описываем тип пропсов компонента.

Здесь у компонента только один пропс: `children`.

```tsx
export function PrivateRoute({ children }: PrivateRouteProps) {
```
Создаём компонент `PrivateRoute`.

```tsx
  const isAuthenticated = useAuthStore((s) => s.isAuthenticated());
```
Берём из хранилища результат проверки: авторизован пользователь или нет.

То есть `isAuthenticated` будет `true` или `false`.

```tsx
  const location = useLocation();
```
Получаем информацию о текущем URL.

Это пригодится, чтобы помнить, откуда именно пользователя перекинули на логин.

```tsx
  if (!isAuthenticated) {
```
Если пользователь не авторизован, выполняем редирект.

```tsx
    return <Navigate to="/login" replace state={{ from: location.pathname }} />;
```
Перенаправляем на страницу логина.

Что означает каждая часть:

- `to="/login"`  
  отправить на `/login`

- `replace`  
  заменить текущую страницу в истории браузера, а не добавлять новую

- `state={{ from: location.pathname }}`  
  сохранить путь, с которого пришёл пользователь

Например, если он хотел открыть `/profile`, можно потом знать, что его изначальная цель была `/profile`.

```tsx
  }
```
Конец проверки на авторизацию.

```tsx
  return <>{children}</>;
```
Если пользователь авторизован, просто показываем содержимое страницы.

`<>...</>` это короткая запись `React.Fragment`, то есть обёртка без лишнего HTML-элемента.

```tsx
}
```
Конец компонента.

### Итог по файлу

Этот файл отвечает за правило:

"если не вошёл в систему, на приватные страницы заходить нельзя"

---

## `routes/Router.tsx`

Файл: `frontend/src/app/routes/Router.tsx`

### Весь код

```tsx
import { Routes, Route } from 'react-router-dom';
import { Header } from '@/widgets/header/ui/Header';
import { PrivateRoute } from './PrivateRoute';

import { HomePage } from '@/pages/home/ui/HomePage';
import { LoginPage } from '@/pages/login/ui/LoginPage';
import { RegisterPage } from '@/pages/register/ui/RegisterPage';
import { ProfilePage } from '@/pages/profile/ui/ProfilePage';
import { TeamsPage } from '@/pages/teams/ui/TeamsPage';
import { TeamDetailPage } from '@/pages/team-detail/ui/TeamDetailPage';
import { CreateTeamPage } from '@/pages/team-detail/ui/CreateTeamPage';
import { IdeasPage } from '@/pages/ideas/ui/IdeasPage';
import { ParticipantsPage } from '@/pages/participants/ui/ParticipantsPage';

export function Router() {
  return (
    <div className="app-shell">
      <Header />
      <main className="app-main">
        <Routes>
          <Route path="/" element={<HomePage />} />
          <Route path="/login" element={<LoginPage />} />
          <Route path="/register" element={<RegisterPage />} />
          <Route path="/profile" element={<PrivateRoute><ProfilePage /></PrivateRoute>} />
          <Route path="/teams" element={<PrivateRoute><TeamsPage /></PrivateRoute>} />
          <Route path="/teams/new" element={<PrivateRoute><CreateTeamPage /></PrivateRoute>} />
          <Route path="/teams/:id" element={<PrivateRoute><TeamDetailPage /></PrivateRoute>} />
          <Route path="/ideas" element={<PrivateRoute><IdeasPage /></PrivateRoute>} />
          <Route path="/participants" element={<PrivateRoute><ParticipantsPage /></PrivateRoute>} />
        </Routes>
      </main>
    </div>
  );
}
```

### Что делает этот файл в целом

Этот файл описывает маршруты приложения.

Он говорит:

- какой компонент показывать по какому URL
- какие страницы доступны всем
- какие страницы доступны только авторизованным пользователям

### Разбор по строкам и блокам

```tsx
import { Routes, Route } from 'react-router-dom';
```
Импортируем компоненты маршрутизации.

- `Routes` это контейнер со всеми маршрутами
- `Route` это одно правило: какой путь какому компоненту соответствует

```tsx
import { Header } from '@/widgets/header/ui/Header';
```
Импортируем шапку сайта.

Она будет отображаться на всех страницах, потому что стоит выше маршрутов.

```tsx
import { PrivateRoute } from './PrivateRoute';
```
Импортируем защиту приватных страниц.

```tsx
import { HomePage } from '@/pages/home/ui/HomePage';
import { LoginPage } from '@/pages/login/ui/LoginPage';
import { RegisterPage } from '@/pages/register/ui/RegisterPage';
import { ProfilePage } from '@/pages/profile/ui/ProfilePage';
import { TeamsPage } from '@/pages/teams/ui/TeamsPage';
import { TeamDetailPage } from '@/pages/team-detail/ui/TeamDetailPage';
import { CreateTeamPage } from '@/pages/team-detail/ui/CreateTeamPage';
import { IdeasPage } from '@/pages/ideas/ui/IdeasPage';
import { ParticipantsPage } from '@/pages/participants/ui/ParticipantsPage';
```
Импортируем все страницы, которые могут открываться по URL.

```tsx
export function Router() {
```
Создаём компонент `Router`.

```tsx
  return (
    <div className="app-shell">
```
Создаём внешнюю обёртку приложения.

Класс `app-shell` нужен для стилей.

```tsx
      <Header />
```
Показываем шапку сайта.

Она будет общей для всех страниц.

```tsx
      <main className="app-main">
```
Основная область страницы.

Здесь будет меняться содержимое в зависимости от URL.

```tsx
        <Routes>
```
Начинаем список маршрутов.

```tsx
          <Route path="/" element={<HomePage />} />
```
Если адрес `/`, показываем главную страницу.

```tsx
          <Route path="/login" element={<LoginPage />} />
```
Если адрес `/login`, показываем страницу входа.

```tsx
          <Route path="/register" element={<RegisterPage />} />
```
Если адрес `/register`, показываем страницу регистрации.

```tsx
          <Route path="/profile" element={<PrivateRoute><ProfilePage /></PrivateRoute>} />
```
Если адрес `/profile`, показываем страницу профиля.

Но не напрямую, а через `PrivateRoute`.

Значит:

- если пользователь вошёл, покажется `ProfilePage`
- если нет, его отправят на `/login`

```tsx
          <Route path="/teams" element={<PrivateRoute><TeamsPage /></PrivateRoute>} />
```
Маршрут списка команд.
Тоже доступен только авторизованным пользователям.

```tsx
          <Route path="/teams/new" element={<PrivateRoute><CreateTeamPage /></PrivateRoute>} />
```
Маршрут создания новой команды.
Тоже защищён.

```tsx
          <Route path="/teams/:id" element={<PrivateRoute><TeamDetailPage /></PrivateRoute>} />
```
Маршрут страницы конкретной команды.

`:id` значит переменная часть URL.

Например:

- `/teams/1`
- `/teams/25`
- `/teams/abc`

Во всех этих случаях откроется `TeamDetailPage`, а значение `id` можно будет прочитать внутри страницы.

```tsx
          <Route path="/ideas" element={<PrivateRoute><IdeasPage /></PrivateRoute>} />
```
Маршрут страницы идей.
Тоже только для авторизованных.

```tsx
          <Route path="/participants" element={<PrivateRoute><ParticipantsPage /></PrivateRoute>} />
```
Маршрут страницы участников.
Тоже защищён.

```tsx
        </Routes>
```
Конец списка маршрутов.

```tsx
      </main>
    </div>
  );
```
Закрываем основную область и внешнюю обёртку.

```tsx
}
```
Конец компонента.

### Итог по файлу

Этот файл задаёт карту приложения:

- `/` -> главная
- `/login` -> логин
- `/register` -> регистрация
- `/profile` -> профиль, только после входа
- `/teams` -> команды, только после входа
- `/teams/new` -> создание команды, только после входа
- `/teams/:id` -> конкретная команда, только после входа
- `/ideas` -> идеи, только после входа
- `/participants` -> участники, только после входа

---

## Как эти 3 файла работают вместе

Если совсем просто, логика такая:

1. `Providers.tsx` подключает базовые возможности приложения
2. `Router.tsx` решает, какую страницу показывать
3. `PrivateRoute.tsx` проверяет, можно ли пускать пользователя на закрытые страницы

### Пример живого сценария

Допустим, пользователь открывает `/profile`.

Что происходит:

1. Роутер видит путь `/profile`
2. Он хочет показать `ProfilePage`
3. Но перед этим маршрут обёрнут в `PrivateRoute`
4. `PrivateRoute` проверяет, авторизован ли пользователь
5. Если да, страница открывается
6. Если нет, пользователь уходит на `/login`

Параллельно `Providers.tsx` может:

- увидеть токен
- загрузить профиль пользователя
- положить этого пользователя в общее хранилище

---

## Самая короткая версия

- `Providers.tsx` поднимает глобальные настройки и восстанавливает пользователя
- `PrivateRoute.tsx` не пускает неавторизованных на закрытые страницы
- `Router.tsx` связывает URL-адреса со страницами

Если нужно, следующим шагом можно сделать такой же файл для любой другой папки, например:

- `frontend/src/shared`
- `frontend/src/entities`
- `frontend/src/pages`
