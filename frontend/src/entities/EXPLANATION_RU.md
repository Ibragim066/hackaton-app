# Объяснение кода в `frontend/src/entities`

Ниже разобран весь код из папки `frontend/src/entities` простыми словами.

Если коротко, папка `entities` хранит "сущности" приложения:

- `user` — пользователь
- `team` — команда
- `idea` — идея
- `invite` — приглашение

У каждой сущности обычно есть:

- `model/types.ts` — какие данные у неё есть
- `api/...` — как фронтенд обращается к серверу по этой сущности

Отдельно у пользователя ещё есть `store.ts` — это глобальное хранилище авторизации.

---

## Как читать эту папку

Самая простая логика такая:

- `types.ts` отвечает на вопрос: "как выглядят данные"
- `api.ts` отвечает на вопрос: "как отправить запрос на сервер"
- `store.ts` отвечает на вопрос: "где в приложении хранится текущий пользователь и токен"

---

## `team/model/types.ts`

Файл: `frontend/src/entities/team/model/types.ts`

### Код

```ts
export interface Team {
  id: string;
  name: string;
  description: string;
  captain_id: string;
  members: TeamMember[];
  created_at: string;
}

export interface TeamMember {
  id: string;
  name: string;
  role: string;
  skills: string[];
}

export interface TeamListItem {
  id: string;
  name: string;
  member_count: number;
  captain: {
    id: string;
    name: string;
  };
}

export interface CreateTeamDTO {
  name: string;
  description?: string;
}
```

### Что делает файл

Этот файл описывает, как выглядят данные команды.

### Разбор

```ts
export interface Team {
```
Описываем полный объект команды.

```ts
  id: string;
```
У команды есть id.

```ts
  name: string;
```
Название команды.

```ts
  description: string;
```
Описание команды.

```ts
  captain_id: string;
```
ID капитана команды.

```ts
  members: TeamMember[];
```
Список участников команды.

`TeamMember[]` значит "массив объектов типа `TeamMember`".

```ts
  created_at: string;
```
Дата создания команды.

```ts
export interface TeamMember {
```
Описываем одного участника команды.

```ts
  id: string;
  name: string;
  role: string;
  skills: string[];
```
У участника есть id, имя, роль и список навыков.

```ts
export interface TeamListItem {
```
Это более короткая версия команды для списка.

То есть не вся полная команда, а только нужные поля для общего списка.

```ts
  member_count: number;
```
Сколько человек в команде.

```ts
  captain: {
    id: string;
    name: string;
  };
```
Краткая информация о капитане.

```ts
export interface CreateTeamDTO {
```
Тип данных для создания команды.

`DTO` обычно значит "какие данные мы отправляем на сервер".

```ts
  name: string;
  description?: string;
```
Для создания команды нужно имя.
Описание необязательное, потому что стоит `?`.

---

## `team/api/team-api.ts`

Файл: `frontend/src/entities/team/api/team-api.ts`

### Код

```ts
import { api } from '@/shared/api/client';
import type { Team, TeamListItem, CreateTeamDTO } from '../model/types';

export const teamApi = {
  create: (data: CreateTeamDTO) =>
    api.post<Team>('/teams', data),

  getAll: () =>
    api.get<TeamListItem[]>('/teams'),

  getById: (id: string) =>
    api.get<Team>(`/teams/${id}`),

  invite: (teamId: string, userId: string) =>
    api.post<{ invite_id: string; status: string }>(`/teams/${teamId}/invite`, { user_id: userId }),

  leave: (teamId: string) =>
    api.post<{ status: string }>(`/teams/${teamId}/leave`, {}),
};
```

### Что делает файл

Этот файл собирает все запросы, связанные с командами.

### Разбор

```ts
import { api } from '@/shared/api/client';
```
Подключаем общий API-клиент.

Он уже умеет:

- добавлять токен
- ловить ошибки
- обновлять токен при `401`

```ts
import type { Team, TeamListItem, CreateTeamDTO } from '../model/types';
```
Подключаем типы команды.

```ts
export const teamApi = {
```
Создаём объект со всеми запросами по командам.

```ts
  create: (data: CreateTeamDTO) =>
    api.post<Team>('/teams', data),
```
Отправляет `POST /teams`.

Смысл:

- берёт данные новой команды
- отправляет их на сервер
- ожидает в ответ полную команду типа `Team`

```ts
  getAll: () =>
    api.get<TeamListItem[]>('/teams'),
```
Получает список всех команд.

Ожидает массив коротких объектов `TeamListItem`.

```ts
  getById: (id: string) =>
    api.get<Team>(`/teams/${id}`),
```
Получает одну команду по её id.

Например, если `id = "5"`, запрос будет на `/teams/5`.

```ts
  invite: (teamId: string, userId: string) =>
    api.post<{ invite_id: string; status: string }>(`/teams/${teamId}/invite`, { user_id: userId }),
```
Отправляет приглашение пользователю в команду.

Серверу отправляется:

```ts
{ user_id: userId }
```

В ответ ожидается id приглашения и его статус.

```ts
  leave: (teamId: string) =>
    api.post<{ status: string }>(`/teams/${teamId}/leave`, {}),
```
Позволяет текущему пользователю выйти из команды.

Отправляется пустой объект `{}`.

```ts
};
```
Конец объекта `teamApi`.

---

## `idea/model/types.ts`

Файл: `frontend/src/entities/idea/model/types.ts`

### Код

```ts
export type IdeaStatus = 'draft' | 'voting' | 'approved' | 'in_progress';

export interface Idea {
  id: string;
  title: string;
  description: string;
  author_id: string;
  author: {
    id: string;
    name: string;
  };
  status: IdeaStatus;
  avg_score: number;
  votes_count: number;
  created_at: string;
}

export interface CreateIdeaDTO {
  title: string;
  description: string;
}

export interface VoteDTO {
  score: number;
}

export interface VoteResult {
  idea_id: string;
  avg_score: number;
  votes_count: number;
}
```

### Что делает файл

Описывает, как выглядят идеи и голосование за идеи.

### Разбор

```ts
export type IdeaStatus = 'draft' | 'voting' | 'approved' | 'in_progress';
```
Это список допустимых статусов идеи.

Идея может быть только в одном из этих состояний.

```ts
export interface Idea {
```
Полный объект идеи.

```ts
  id: string;
  title: string;
  description: string;
```
Основные поля идеи: id, заголовок и описание.

```ts
  author_id: string;
```
ID автора идеи.

```ts
  author: {
    id: string;
    name: string;
  };
```
Краткая информация об авторе.

```ts
  status: IdeaStatus;
```
Статус идеи.

```ts
  avg_score: number;
  votes_count: number;
```
Средняя оценка и количество голосов.

```ts
  created_at: string;
```
Дата создания идеи.

```ts
export interface CreateIdeaDTO {
  title: string;
  description: string;
}
```
Какие данные нужны, чтобы создать идею.

```ts
export interface VoteDTO {
  score: number;
}
```
Какие данные отправляются при голосовании.

```ts
export interface VoteResult {
  idea_id: string;
  avg_score: number;
  votes_count: number;
}
```
Что приходит в ответ после голосования.

---

## `idea/api/idea-api.ts`

Файл: `frontend/src/entities/idea/api/idea-api.ts`

### Что делает файл в целом

Этот файл отправляет запросы по идеям.

Но здесь есть важная особенность:

он не просто делает запросы, а ещё "нормализует" ответ сервера.

Это значит:

- если сервер прислал числа вместо строк, код приводит их к строкам
- если каких-то полей нет, код ставит значения по умолчанию

### Код и разбор

```ts
import { api } from '@/shared/api/client';
import type { Idea, CreateIdeaDTO, VoteDTO, VoteResult, IdeaStatus } from '../model/types';
```
Подключаем общий API-клиент и типы идеи.

```ts
type IdeaResponse = Omit<Idea, 'id' | 'author_id' | 'author'> & {
  id: string | number;
  author_id: string | number;
  author?: {
    id: string | number;
    name: string;
  };
};
```
Описываем "сырой" ответ от сервера.

Почему нужен отдельный тип:

- в приложении мы хотим, чтобы `id` всегда был строкой
- но сервер может прислать `id` как число
- `author` вообще может отсутствовать

`Omit<...>` значит: взять тип `Idea`, но убрать из него некоторые поля и переописать их заново.

```ts
type VoteResultResponse = Omit<VoteResult, 'idea_id'> & {
  idea_id: string | number;
};
```
То же самое для результата голосования:

- в приложении `idea_id` ожидается как строка
- сервер может прислать строку или число

```ts
function normalizeIdea(idea: IdeaResponse): Idea {
```
Функция приводит "сырой" объект идеи к нормальному виду, который нужен фронтенду.

```ts
  return {
    ...idea,
```
Берём все поля из исходной идеи.

```ts
    id: String(idea.id),
    author_id: String(idea.author_id),
```
Превращаем `id` и `author_id` в строки.

Даже если сервер прислал число, после этого будет строка.

```ts
    avg_score: idea.avg_score ?? 0,
    votes_count: idea.votes_count ?? 0,
```
Если сервер не прислал `avg_score` или `votes_count`, ставим `0`.

```ts
    author: {
      id: String(idea.author?.id ?? idea.author_id),
      name: idea.author?.name ?? 'Аноним',
    },
```
Создаём объект автора.

Логика такая:

- если `author` пришёл, берём его
- если нет, используем `author_id`
- если нет имени, ставим `'Аноним'`

```ts
  };
}
```
Возвращаем уже нормализованную идею.

```ts
function normalizeVoteResult(result: VoteResultResponse): VoteResult {
```
Функция нормализации результата голосования.

```ts
  return {
    ...result,
    idea_id: String(result.idea_id),
  };
}
```
Просто превращает `idea_id` в строку.

```ts
export const ideaApi = {
```
Создаём объект со всеми запросами по идеям.

```ts
  create: async (data: CreateIdeaDTO) =>
    normalizeIdea(await api.post<IdeaResponse>('/ideas', data)),
```
Создаёт идею.

Ход работы:

1. отправляет `POST /ideas`
2. получает ответ сервера
3. нормализует его
4. возвращает уже чистый объект `Idea`

```ts
  getAll: async (status?: IdeaStatus) => {
```
Получает список идей.

`status?` значит фильтр по статусу необязательный.

```ts
    const query = status ? `?status=${status}` : '';
```
Если статус передали, добавляем query-параметр.

Например:

- без статуса -> `/ideas`
- со статусом `voting` -> `/ideas?status=voting`

```ts
    const ideas = await api.get<IdeaResponse[]>(`/ideas${query}`);
    return ideas.map(normalizeIdea);
```
Получаем массив идей и прогоняем каждую через `normalizeIdea`.

```ts
  },
```
Конец метода `getAll`.

```ts
  getById: async (id: string) =>
    normalizeIdea(await api.get<IdeaResponse>(`/ideas/${id}`)),
```
Получает одну идею по id и нормализует её.

```ts
  update: async (id: string, data: Partial<CreateIdeaDTO>) =>
    normalizeIdea(await api.patch<IdeaResponse>(`/ideas/${id}`, data)),
```
Обновляет идею частично.

`Partial<CreateIdeaDTO>` значит можно передать только часть полей.

Например, только `title`, без `description`.

```ts
  changeStatus: async (id: string, status: IdeaStatus) =>
    normalizeIdea(await api.patch<IdeaResponse>(`/ideas/${id}/status`, { status })),
```
Меняет статус идеи.

```ts
  vote: async (id: string, data: VoteDTO) =>
    normalizeVoteResult(await api.post<VoteResultResponse>(`/ideas/${id}/vote`, data)),
```
Отправляет голос за идею и нормализует результат.

```ts
};
```
Конец `ideaApi`.

### Главная мысль по этому файлу

Этот файл нужен не только для запросов, но и для приведения ответов сервера к стабильному формату.

---

## `invite/model/types.ts`

Файл: `frontend/src/entities/invite/model/types.ts`

### Код

```ts
export type InviteStatus =
  | 'pending_captain'
  | 'approved'
  | 'rejected_captain'
  | 'accepted'
  | 'declined';

export interface Invite {
  invite_id: string;
  team_id: string;
  inviter_id: string;
  invitee_id: string;
  status: InviteStatus;
  created_at: string;
}

export interface CreateInviteDTO {
  user_id: string;
}
```

### Что делает файл

Описывает, как выглядит приглашение в команду.

### Разбор

```ts
export type InviteStatus = ...
```
Список возможных статусов приглашения.

Например:

- ожидает решения капитана
- одобрено
- отклонено
- принято
- отклонено пользователем

```ts
export interface Invite {
```
Полный объект приглашения.

```ts
  invite_id: string;
  team_id: string;
  inviter_id: string;
  invitee_id: string;
```
ID приглашения, команды, пригласившего и приглашённого.

```ts
  status: InviteStatus;
```
Текущий статус приглашения.

```ts
  created_at: string;
```
Дата создания.

```ts
export interface CreateInviteDTO {
  user_id: string;
}
```
Тип данных для создания приглашения.

---

## `invite/api/invite-api.ts`

Файл: `frontend/src/entities/invite/api/invite-api.ts`

### Код и разбор

```ts
import { api } from '@/shared/api/client';
import type { Invite } from '../model/types';
```
Подключаем API-клиент и тип приглашения.

```ts
export const inviteApi = {
```
Создаём объект с запросами по приглашениям.

```ts
  approve: (inviteId: string) =>
    api.post<{ invite_id: string; status: string }>(`/invites/${inviteId}/approve`, {}),
```
Одобрить приглашение.

```ts
  reject: (inviteId: string) =>
    api.post<{ invite_id: string; status: string }>(`/invites/${inviteId}/reject`, {}),
```
Отклонить приглашение на этапе капитана.

```ts
  accept: (inviteId: string) =>
    api.post<{ team_id: string; status: string }>(`/invites/${inviteId}/accept`, {}),
```
Принять приглашение пользователем.

```ts
  decline: (inviteId: string) =>
    api.post<{ status: string }>(`/invites/${inviteId}/decline`, {}),
```
Отклонить приглашение пользователем.

```ts
  getIncoming: () =>
    api.get<Invite[]>('/invites/incoming'),
```
Получить входящие приглашения.

То есть приглашения, которые пришли текущему пользователю.

```ts
  getOutgoing: () =>
    api.get<Invite[]>('/invites/outgoing'),
```
Получить исходящие приглашения.

То есть приглашения, которые отправил текущий пользователь или его команда.

```ts
};
```
Конец `inviteApi`.

---

## `user/model/types.ts`

Файл: `frontend/src/entities/user/model/types.ts`

### Код

```ts
export type TeamRole = 'frontend' | 'backend' | 'fullstack' | 'designer' | 'qa' | 'pm';
export type SystemRole = 'participant' | 'captain' | 'organizer';

export interface User {
  id: string;
  email: string;
  name: string;
  bio: string;
  team_role: TeamRole | null;
  system_role: SystemRole;
  skills: string[];
  looking_for_team: boolean;
  team_id: string | null;
  is_organizer: boolean;
  created_at: string;
}

export interface CreateUserDTO {
  name: string;
  email: string;
  password: string;
}

export interface LoginDTO {
  email: string;
  password: string;
}

export interface RegisterResponse {
  id: number;
}

export interface AuthTokenResponse {
  token: string;
  access_token?: string;
}

export interface UpdateProfileDTO {
  name: string;
  bio: string;
  team_role: TeamRole | null;
  skills: string[];
  looking_for_team: boolean;
}
```

### Что делает файл

Описывает всё, что связано с пользователем и авторизацией.

### Разбор

```ts
export type TeamRole = ...
```
Роль пользователя в команде.

Например:

- frontend
- backend
- designer

```ts
export type SystemRole = ...
```
Системная роль пользователя в приложении.

Например:

- обычный участник
- капитан
- организатор

```ts
export interface User {
```
Полный объект пользователя.

```ts
  id: string;
  email: string;
  name: string;
  bio: string;
```
Основные данные пользователя.

```ts
  team_role: TeamRole | null;
```
Его роль в команде.

Может быть `null`, если роль не выбрана.

```ts
  system_role: SystemRole;
```
Роль в системе.

```ts
  skills: string[];
```
Список навыков.

```ts
  looking_for_team: boolean;
```
Ищет ли пользователь команду.

```ts
  team_id: string | null;
```
ID команды пользователя.

Если команды нет, будет `null`.

```ts
  is_organizer: boolean;
```
Удобный флаг, который сразу показывает, является ли пользователь организатором.

```ts
  created_at: string;
```
Дата регистрации или создания пользователя.

```ts
export interface CreateUserDTO {
  name: string;
  email: string;
  password: string;
}
```
Данные для регистрации.

```ts
export interface LoginDTO {
  email: string;
  password: string;
}
```
Данные для входа.

```ts
export interface RegisterResponse {
  id: number;
}
```
Что сервер возвращает после регистрации.

```ts
export interface AuthTokenResponse {
  token: string;
  access_token?: string;
}
```
Ответ сервера с токеном.

Здесь предусмотрены оба варианта:

- `token`
- `access_token`

Потому что сервер может использовать разные названия.

```ts
export interface UpdateProfileDTO {
  name: string;
  bio: string;
  team_role: TeamRole | null;
  skills: string[];
  looking_for_team: boolean;
}
```
Какие поля можно отправлять при обновлении профиля.

---

## `user/api/user-api.ts`

Файл: `frontend/src/entities/user/api/user-api.ts`

### Что делает файл

Собирает все запросы, связанные с пользователем:

- регистрация
- логин
- логаут
- обновление токена
- профиль
- список участников

### Код и разбор

```ts
import { api } from '@/shared/api/client';
import type {
  AuthTokenResponse,
  CreateUserDTO,
  LoginDTO,
  RegisterResponse,
  UpdateProfileDTO,
  User,
} from '../model/types';
```
Подключаем API-клиент и типы пользователя.

```ts
export const userApi = {
```
Создаём объект со всеми методами по пользователю.

```ts
  register: (data: CreateUserDTO) =>
    api.post<RegisterResponse>('/auth/register', data),
```
Регистрация нового пользователя.

```ts
  login: (data: LoginDTO) =>
    api.post<AuthTokenResponse>('/auth/login', data),
```
Вход пользователя.

Ожидаем токен в ответ.

```ts
  refresh: () =>
    api.post<AuthTokenResponse>('/auth/refresh', {}),
```
Запрос нового токена.

```ts
  logout: () =>
    api.post<void>('/auth/logout', {}),
```
Выход из аккаунта.

`void` значит, что ответ нам не важен.

```ts
  getProfile: () =>
    api.get<User>('/profile/me'),
```
Получить профиль текущего пользователя.

`/profile/me` означает "мой профиль".

```ts
  updateProfile: (data: UpdateProfileDTO) =>
    api.put<User>('/profile/me', data),
```
Обновить профиль текущего пользователя.

```ts
  getParticipants: (params?: { role?: string; skill?: string; looking?: boolean }) => {
```
Получить список участников с фильтрами.

Фильтры необязательны.

```ts
    const searchParams = new URLSearchParams();
```
Создаём объект для удобной сборки query-параметров в URL.

```ts
    if (params?.role) searchParams.set('role', params.role);
    if (params?.skill) searchParams.set('skill', params.skill);
    if (params?.looking) searchParams.set('looking', 'true');
```
Если фильтры переданы, добавляем их в URL.

Например, можно получить:

- роль
- навык
- только тех, кто ищет команду

```ts
    const query = searchParams.toString();
```
Превращаем параметры в строку вида:

`role=frontend&skill=react`

```ts
    return api.get<User[]>(`/participants${query ? `?${query}` : ''}`);
```
Если строка не пустая, добавляем её к URL.

Например:

- `/participants`
- `/participants?role=frontend`
- `/participants?role=frontend&looking=true`

```ts
  },
};
```
Конец `userApi`.

---

## `user/model/store.ts`

Файл: `frontend/src/entities/user/model/store.ts`

### Что делает файл в целом

Это одно из самых важных мест в папке `entities`.

Здесь хранится состояние авторизации:

- токен
- текущий пользователь
- функции для обновления этих данных

Используется библиотека `zustand`.

### Код и разбор

```ts
import { create } from 'zustand';
import { persist } from 'zustand/middleware';
import type { User } from './types';
```
Подключаем:

- `create` — чтобы создать store
- `persist` — чтобы сохранять store между перезагрузками страницы
- тип `User`

```ts
interface AuthState {
```
Описываем, что лежит в auth-store.

```ts
  token: string | null;
  user: User | null;
```
В store лежат:

- токен
- текущий пользователь

Они могут быть `null`, если пользователь не вошёл.

```ts
  setToken: (token: string) => void;
  setUser: (user: User) => void;
  updateUser: (data: Partial<User>) => void;
  logout: () => void;
  isAuthenticated: () => boolean;
```
А ещё в store есть функции:

- записать токен
- записать пользователя
- обновить часть данных пользователя
- выйти из аккаунта
- проверить, авторизован ли пользователь

```ts
export const useAuthStore = create<AuthState>()(
```
Создаём store с типом `AuthState`.

```ts
  persist(
```
Оборачиваем store в `persist`.

Это значит, что данные будут сохраняться, например, в `localStorage`, и не пропадут после обновления страницы.

```ts
    (set, get) => ({
```
Это функция, которая описывает само состояние и методы.

- `set` меняет state
- `get` читает текущее state

```ts
      token: null,
      user: null,
```
Начальные значения: пользователь не авторизован.

```ts
      setToken: (token) => set({ token }),
```
Функция записи токена.

```ts
      setUser: (user) => set({ user }),
```
Функция записи пользователя.

```ts
      updateUser: (data) => set((state) => (
        state.user ? { user: { ...state.user, ...data } } : state
      )),
```
Функция частичного обновления пользователя.

Логика такая:

- если `user` есть, берём старый объект
- поверх него накладываем новые поля
- если пользователя нет, ничего не меняем

```ts
      logout: () => set({ token: null, user: null }),
```
Полный выход из аккаунта.

Очищаем и токен, и пользователя.

```ts
      isAuthenticated: () => !!get().token,
```
Проверка авторизации.

`!!` превращает значение в `true` или `false`.

Если токен есть, пользователь считается авторизованным.

```ts
    }),
    {
      name: 'auth-storage',
    }
  )
);
```
Настройки `persist`.

`name: 'auth-storage'` — имя ключа, под которым store будет храниться в браузере.

```ts
export function getStoredUserId(): string | null {
```
Отдельная вспомогательная функция.

Она нужна, чтобы быстро получить id пользователя из store, даже вне React-компонента.

```ts
  const state = useAuthStore.getState();
```
Берём текущее состояние store напрямую.

```ts
  return state.user?.id ?? null;
```
Возвращаем `id` пользователя, если он есть.
Если нет — `null`.

### Главная мысль по этому файлу

Этот файл — центральное место для авторизации на фронтенде.

Именно отсюда приложение понимает:

- вошёл пользователь или нет
- кто сейчас вошёл
- какой у него токен

---

## Как все части `entities` работают вместе

Если совсем просто:

1. `types.ts` описывают форму данных
2. `api.ts` ходят на сервер
3. `user/model/store.ts` хранит авторизацию и текущего пользователя

### Пример живого сценария: логин

1. Страница логина вызывает `userApi.login(...)`
2. Сервер возвращает токен
3. Токен сохраняется в `useAuthStore`
4. Потом приложение может запросить `userApi.getProfile()`
5. Профиль пользователя кладётся в `useAuthStore`
6. Теперь всё приложение знает, кто вошёл

### Пример живого сценария: идеи

1. Страница идей вызывает `ideaApi.getAll()`
2. Сервер возвращает список идей
3. `ideaApi` нормализует данные
4. Компонент получает уже удобный и стабильный формат

### Пример живого сценария: команды

1. Страница команды вызывает `teamApi.getById(id)`
2. Сервер возвращает данные команды
3. Компонент показывает название, описание, участников

---

## Самая короткая версия

- `team` — данные и запросы по командам
- `idea` — данные и запросы по идеям, плюс нормализация ответа сервера
- `invite` — данные и запросы по приглашениям
- `user` — данные пользователя, запросы авторизации и глобальный auth-store

Если нужно, следующим шагом я могу сделать такой же файл для:
