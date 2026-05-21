# Объяснение кода в `frontend/src/pages`

Ниже разобрана вся папка `frontend/src/pages` простыми словами.

Если коротко:

- `pages` — это экраны приложения
- каждая страница отвечает за конкретный URL
- страница обычно собирает вместе готовые формы, виджеты, API и навигацию

В этой папке сейчас есть такие страницы:

- `home/ui/HomePage.tsx`
- `login/ui/LoginPage.tsx`
- `register/ui/RegisterPage.tsx`
- `profile/ui/ProfilePage.tsx`
- `teams/ui/TeamsPage.tsx`
- `team-detail/ui/CreateTeamPage.tsx`
- `team-detail/ui/TeamDetailPage.tsx`
- `ideas/ui/IdeasPage.tsx`
- `participants/ui/ParticipantsPage.tsx`

---

## Как понимать папку `pages`

Самая простая логика такая:

- `entities` хранят данные и API
- `shared` даёт общие UI-компоненты
- `features` дают конкретные формы и пользовательские действия
- `widgets` собирают крупные готовые блоки интерфейса
- `pages` собирают всё это в полноценный экран

То есть `page` — это верхний уровень интерфейса.

---

## `home/ui/HomePage.tsx`

Файл: `frontend/src/pages/home/ui/HomePage.tsx`

### Что делает страница

Это главная страница приложения.

Она:

- показывает большой приветственный экран
- объясняет, для чего нужен сервис
- даёт кнопки быстрого перехода
- если пользователь не вошёл, отправляет его на регистрацию

### Главная логика

```tsx
import { useNavigate } from 'react-router-dom';
import { Button } from '@/shared/ui';
import { useAuthStore } from '@/entities/user/model/store';
import heroImage from '@/assets/hero.png';
```
Подключаем:

- навигацию
- общую кнопку
- auth-store
- картинку для главного экрана

```tsx
const workflowItems = [...]
const metrics = [...]
```
Это просто готовые данные для красивого интерфейса.

- `workflowItems` — блоки с этапами работы
- `metrics` — цифры и подписи на главном экране

```tsx
const navigate = useNavigate();
const isAuthenticated = useAuthStore((s) => s.isAuthenticated);
```
Берём:

- функцию навигации
- функцию проверки авторизации

Обрати внимание:
здесь берётся сама функция `isAuthenticated`, а не её результат.
Поэтому дальше она вызывается как `isAuthenticated()`.

```tsx
const handleCreateTeam = () => {
  if (!isAuthenticated()) {
    navigate('/register', { state: { from: '/teams/new' } });
    return;
  }

  navigate('/teams/new');
};
```
Если пользователь нажал "Создать команду":

- если он не авторизован, отправляем на регистрацию
- при этом запоминаем, что он хотел попасть на `/teams/new`
- если авторизован, открываем создание команды

Та же логика используется и в остальных обработчиках:

- `handleFindParticipant`
- `handleProposeIdea`
- `handleViewTeams`

То есть главная страница не просто показывает кнопки, а ещё решает, куда именно вести пользователя в зависимости от авторизации.

```tsx
return (...)
```
Дальше идёт в основном вёрстка:

- большой hero-блок
- кнопки действий
- список этапов
- карточки с описанием возможностей
- нижний призыв к действию

### Самая простая мысль

`HomePage` — это витрина приложения и точка входа в основные сценарии:

- найти людей
- создать команду
- предложить идею

---

## `login/ui/LoginPage.tsx`

Файл: `frontend/src/pages/login/ui/LoginPage.tsx`

### Код

```tsx
import { LoginForm } from '@/features/auth/ui/LoginForm';

export function LoginPage() {
  return (
    <div className="min-h-[calc(100vh-3.5rem)] flex items-center justify-center px-4">
      <LoginForm />
    </div>
  );
}
```

### Что делает страница

Это очень простая страница.

Она ничего не загружает сама и не содержит своей бизнес-логики.
Она просто:

- создаёт контейнер
- по центру экрана показывает `LoginForm`

### Самая простая мысль

`LoginPage` — это оболочка вокруг формы входа.

---

## `register/ui/RegisterPage.tsx`

Файл: `frontend/src/pages/register/ui/RegisterPage.tsx`

### Код

```tsx
import { RegisterForm } from '@/features/auth/ui/RegisterForm';

export function RegisterPage() {
  return (
    <div className="min-h-[calc(100vh-3.5rem)] flex items-center justify-center px-4">
      <RegisterForm />
    </div>
  );
}
```

### Что делает страница

Тоже очень простая страница.

Она:

- создаёт контейнер на весь экран
- по центру показывает форму регистрации

### Самая простая мысль

`RegisterPage` — это оболочка вокруг формы регистрации.

---

## `profile/ui/ProfilePage.tsx`

Файл: `frontend/src/pages/profile/ui/ProfilePage.tsx`

### Что делает страница

Это страница профиля пользователя.

Она:

- загружает профиль, если он ещё не лежит в store
- сохраняет профиль в auth-store
- показывает лоадер во время загрузки
- показывает ошибку, если сессия сломалась
- отображает входящие приглашения и форму профиля

### Разбор логики

```tsx
import { useEffect } from 'react';
import { useQuery } from '@tanstack/react-query';
```
Подключаем:

- `useEffect` для побочного эффекта
- `useQuery` для загрузки данных

```tsx
import { ProfileForm } from '@/features/profile/ui/ProfileForm';
import { IncomingInvites } from '@/features/teams/ui/IncomingInvites';
```
Подключаем два готовых блока:

- форму редактирования профиля
- блок входящих приглашений

```tsx
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import { Button, Spinner } from '@/shared/ui';
```
Подключаем API пользователя, auth-store и общие UI-компоненты.

```tsx
const { token, user, setUser, logout } = useAuthStore();
```
Берём из store:

- токен
- текущего пользователя
- функцию сохранения пользователя
- функцию выхода

```tsx
const { data: profile, isLoading, isError } = useQuery({
  queryKey: ['profile', 'me'],
  queryFn: userApi.getProfile,
  enabled: !!token && !user,
  retry: 1,
});
```
Запрашиваем профиль.

Что важно:

- `queryKey` — имя запроса в React Query
- `queryFn` — функция запроса
- `enabled: !!token && !user` означает:
  загружать профиль только если токен есть, а пользователя в store ещё нет
- `retry: 1` — если запрос упал, попробовать ещё один раз

```tsx
useEffect(() => {
  if (profile) {
    setUser(profile);
  }
}, [profile, setUser]);
```
Если профиль успешно загрузился, сохраняем его в auth-store.

То есть:

- React Query загрузил данные
- store теперь тоже знает пользователя

```tsx
if (!user && isLoading) {
  return (...лоадер...)
}
```
Если пользователя ещё нет и запрос ещё идёт, показываем экран загрузки.

```tsx
if (!user && isError) {
  return (...ошибка...)
}
```
Если пользователя нет и запрос сломался, показываем ошибку.

В этом блоке есть кнопка:

```tsx
<Button className="mt-4" variant="danger" onClick={logout}>
  Выйти
</Button>
```

То есть если сессия устарела, человеку предлагают выйти и войти заново.

```tsx
return (
  <div className="py-8">
    <IncomingInvites />
    <ProfileForm />
  </div>
);
```
Если всё нормально, показываем саму страницу:

- сначала входящие приглашения
- потом форму профиля

### Самая простая мысль

`ProfilePage` — это страница, которая восстанавливает и показывает данные текущего пользователя.

---

## `teams/ui/TeamsPage.tsx`

Файл: `frontend/src/pages/teams/ui/TeamsPage.tsx`

### Что делает страница

Это страница списка команд.

Она:

- загружает все команды
- показывает кнопку создания команды
- скрывает кнопку, если пользователь уже в команде
- показывает карточки команд

### Разбор логики

```tsx
const navigate = useNavigate();
const { user, isAuthenticated } = useAuthStore();
```
Берём навигацию и данные из store.

```tsx
const { data: teams, isLoading } = useQuery({
  queryKey: ['teams'],
  queryFn: () => teamApi.getAll(),
});
```
Загружаем список команд.

```tsx
const handleCreateTeam = () => {
  if (!isAuthenticated()) {
    navigate('/register', { state: { from: '/teams/new' } });
    return;
  }

  navigate('/teams/new');
};
```
Если человек хочет создать команду:

- без авторизации отправляем на регистрацию
- с авторизацией открываем страницу создания команды

```tsx
{!user?.team_id && (
  <Button onClick={handleCreateTeam}>Создать команду</Button>
)}
```
Кнопка показывается только если у пользователя ещё нет команды.

```tsx
{isLoading && <Spinner />}
```
Во время загрузки показывается спиннер.

```tsx
{teams && teams.length === 0 && (
  <p>Пока нет команд</p>
)}
```
Если список пустой, показываем сообщение.

```tsx
{teams?.map((team) => (
  <TeamCard key={team.id} team={team} />
))}
```
Если команды пришли, рисуем карточку для каждой.

### Самая простая мысль

`TeamsPage` — это список всех команд с возможностью перейти к созданию новой.

---

## `team-detail/ui/CreateTeamPage.tsx`

Файл: `frontend/src/pages/team-detail/ui/CreateTeamPage.tsx`

### Код

```tsx
import { CreateTeamForm } from '@/features/teams/ui/CreateTeamForm';

export function CreateTeamPage() {
  return (
    <div className="py-8">
      <CreateTeamForm />
    </div>
  );
}
```

### Что делает страница

Это простая обёртка вокруг формы создания команды.

### Самая простая мысль

`CreateTeamPage` не содержит бизнес-логики сама по себе.
Она просто отображает `CreateTeamForm`.

---

## `team-detail/ui/TeamDetailPage.tsx`

Файл: `frontend/src/pages/team-detail/ui/TeamDetailPage.tsx`

### Что делает страница

Это страница одной конкретной команды.

Она:

- получает `id` команды из URL
- загружает данные команды
- показывает участников
- определяет, капитан ли текущий пользователь
- позволяет капитану видеть приглашения и звать новых людей
- позволяет участнику выйти из команды

### Разбор логики

```tsx
const { id } = useParams<{ id: string }>();
```
Берём `id` команды из URL.

Например, для `/teams/15` `id` будет `"15"`.

```tsx
const navigate = useNavigate();
const user = useAuthStore((s) => s.user);
const updateUser = useAuthStore((s) => s.updateUser);
const queryClient = useQueryClient();
```
Берём:

- навигацию
- текущего пользователя
- функцию обновления пользователя в store
- `queryClient`, чтобы потом обновлять кэш запросов

```tsx
const { data: team, isLoading } = useQuery({
  queryKey: ['team', id],
  queryFn: () => teamApi.getById(id!),
  enabled: !!id,
});
```
Загружаем команду по id.

`enabled: !!id` означает: выполнять запрос только если id вообще есть.

```tsx
const leaveMutation = useMutation({
  mutationFn: () => teamApi.leave(id!),
  onSuccess: () => {
    updateUser({ team_id: null, looking_for_team: true });
    queryClient.invalidateQueries({ queryKey: ['teams'] });
    queryClient.invalidateQueries({ queryKey: ['team', id] });
    queryClient.invalidateQueries({ queryKey: ['participants'] });
    navigate('/teams');
  },
});
```
Создаём мутацию для выхода из команды.

Что происходит после успешного выхода:

- в store у пользователя очищается `team_id`
- пользователю ставится `looking_for_team: true`
- список команд обновляется
- текущая команда обновляется
- список участников обновляется
- пользователя перекидывает назад на `/teams`

```tsx
const isCaptain = user?.id === team?.captain_id;
const isMember = team?.members.some((m) => m.id === user?.id);
const isTeamFull = (team?.members.length ?? 0) >= 5;
```
Вычисляем три важных флага:

- `isCaptain` — текущий пользователь капитан или нет
- `isMember` — входит ли пользователь в эту команду
- `isTeamFull` — заполнена ли команда

```tsx
if (isLoading) {
  return <Spinner />;
}
```
Во время загрузки показываем спиннер.

```tsx
if (!team) {
  return <p>Команда не найдена</p>;
}
```
Если команда не нашлась, показываем сообщение.

```tsx
{team.members.map((member) => (
  ...
))}
```
Показываем всех участников команды.

Для каждого участника рисуется карточка с:

- именем
- бейджем капитана, если это капитан
- ролью
- навыками

```tsx
{isCaptain && (
  <PendingInvites teamId={id!} />
)}
```
Если текущий пользователь капитан, он видит блок ожидающих приглашений.

```tsx
{isCaptain && (
  isTeamFull ? ... : <InviteUserForm teamId={id!} />
)}
```
Если текущий пользователь капитан:

- и команда уже полная, показываем сообщение "команда заполнена"
- иначе показываем форму приглашения нового участника

```tsx
{isMember && (
  <Button variant="danger" onClick={() => leaveMutation.mutate()}>
    ...
  </Button>
)}
```
Если пользователь состоит в команде, ему доступна кнопка выхода.

```tsx
{leaveMutation.isPending ? 'Выход...' : 'Покинуть команду'}
```
Во время выхода текст кнопки меняется.

```tsx
{leaveMutation.isError && (
  <p>Не удалось выйти из команды. Попробуйте ещё раз.</p>
)}
```
Если выход не удался, показываем ошибку.

### Самая простая мысль

`TeamDetailPage` — это экран управления одной командой.

---

## `ideas/ui/IdeasPage.tsx`

Файл: `frontend/src/pages/ideas/ui/IdeasPage.tsx`

### Что делает страница

Это страница идей.

Она:

- загружает список идей
- фильтрует идеи по статусу
- показывает топ идей
- умеет открывать форму создания новой идеи
- если пользователь не вошёл, при попытке создать идею ведёт на регистрацию

### Разбор логики

```tsx
const statusFilters = [...]
```
Это список кнопок-фильтров по статусу:

- все
- голосование
- черновики
- одобрено
- в работе

```tsx
const { isAuthenticated } = useAuthStore();
const [statusFilter, setStatusFilter] = useState<string>('');
const [showCreateForm, setShowCreateForm] = useState(false);
```
Здесь есть:

- функция проверки авторизации
- текущее значение фильтра
- флаг, показывать ли форму создания идеи

```tsx
const { data: ideas, isLoading } = useQuery({
  queryKey: ['ideas', statusFilter],
  queryFn: () => ideaApi.getAll(statusFilter as IdeaStatus | undefined),
});
```
Загружаем идеи.

Важно:

- в `queryKey` входит `statusFilter`
- значит при смене фильтра React Query выполнит новый запрос

```tsx
const handleCreateIdea = () => {
  if (!isAuthenticated()) {
    navigate('/register', { state: { from: '/ideas' } });
    return;
  }

  setShowCreateForm(!showCreateForm);
};
```
Если пользователь нажал "Предложить идею":

- без авторизации его ведут на регистрацию
- с авторизацией просто открывают или скрывают форму

```tsx
{showCreateForm && (
  <CreateIdeaForm />
)}
```
Если флаг включён, показываем форму создания идеи.

```tsx
<IdeasTop />
```
Показываем блок с топом идей.

```tsx
{statusFilters.map((f) => (
  <Button
    variant={statusFilter === f.value ? 'primary' : 'secondary'}
    onClick={() => setStatusFilter(f.value)}
  >
    {f.label}
  </Button>
))}
```
Рисуем кнопки фильтра.

Активная кнопка имеет один стиль, остальные — другой.

```tsx
{isLoading && <Spinner />}
```
Во время загрузки показываем спиннер.

```tsx
{(ideas?.length ?? 0) === 0 && !isLoading && (
  <p>Пока нет идей</p>
)}
```
Если список пустой и загрузка закончилась, показываем сообщение.

```tsx
{ideas?.map((idea) => (
  <IdeaCard key={idea.id} idea={idea} />
))}
```
Если идеи есть, рисуем карточку для каждой.

### Самая простая мысль

`IdeasPage` — это экран списка идей с фильтрами и созданием новой идеи.

---

## `participants/ui/ParticipantsPage.tsx`

Файл: `frontend/src/pages/participants/ui/ParticipantsPage.tsx`

### Что делает страница

Это страница поиска участников.

Она:

- показывает фильтр по роли
- показывает фильтр по навыку
- загружает только тех, кто ищет команду
- показывает карточки участников

### Разбор логики

```tsx
const roleOptions = [
  { value: '', label: 'Все роли' },
  { value: 'frontend', label: 'Фронтенд' },
  ...
];
```
Это список вариантов для фильтра по роли.

```tsx
const [roleFilter, setRoleFilter] = useState('');
const [skillFilter, setSkillFilter] = useState('');
```
Два состояния:

- выбранная роль
- введённый навык

```tsx
const { data: participants, isLoading } = useQuery({
  queryKey: ['participants', roleFilter, skillFilter],
  queryFn: () =>
    userApi.getParticipants({
      role: roleFilter || undefined,
      skill: skillFilter || undefined,
      looking: true,
    }),
});
```
Загружаем список участников.

Важно:

- если роль пустая, на сервер она не отправляется
- если навык пустой, он тоже не отправляется
- `looking: true` означает:
  нужны только те пользователи, которые ищут команду

Так как `roleFilter` и `skillFilter` входят в `queryKey`, запрос будет заново выполняться при изменении фильтров.

```tsx
<Select
  options={roleOptions}
  value={roleFilter}
  onChange={(e) => setRoleFilter(e.target.value)}
/>
```
Это фильтр по роли.

```tsx
<Input
  placeholder="Навык, например React"
  value={skillFilter}
  onChange={(e) => setSkillFilter(e.target.value)}
/>
```
Это фильтр по навыку.

```tsx
{isLoading && <Spinner />}
```
Во время загрузки показываем спиннер.

```tsx
{participants && participants.length === 0 && (
  <p>Нет участников, ищущих команду</p>
)}
```
Если никто не найден, показываем сообщение.

```tsx
{participants?.map((p) => (
  <ParticipantCard key={p.id} user={p} />
))}
```
Если участники есть, рисуем карточку для каждого.

### Самая простая мысль

`ParticipantsPage` — это экран поиска людей в команду по роли и навыкам.

---

## Как все страницы работают вместе

Если совсем просто:

1. `Router.tsx` решает, какую страницу открыть по URL
2. Страница загружает данные или показывает нужную форму
3. Внутри страницы используются:
   - `entities` для API и данных
   - `features` для форм и действий
   - `widgets` для готовых блоков
   - `shared` для мелких UI-компонентов

### Пример живого сценария: открыть команду

1. Пользователь идёт на `/teams/15`
2. Открывается `TeamDetailPage`
3. Страница читает `id = 15`
4. Делает запрос `teamApi.getById('15')`
5. Показывает состав команды
6. Если пользователь капитан, показывает приглашения и форму приглашения
7. Если пользователь участник команды, даёт кнопку "Покинуть команду"

### Пример живого сценария: открыть идеи

1. Пользователь идёт на `/ideas`
2. Открывается `IdeasPage`
3. Страница запрашивает идеи
4. Пользователь нажимает на фильтр
5. Меняется `statusFilter`
6. React Query делает новый запрос
7. На экране показывается уже отфильтрованный список

---

## Самая короткая версия

- `HomePage` — главная витрина приложения
- `LoginPage` — экран входа
- `RegisterPage` — экран регистрации
- `ProfilePage` — профиль и входящие приглашения
- `TeamsPage` — список команд
- `CreateTeamPage` — экран создания команды
- `TeamDetailPage` — страница одной команды
- `IdeasPage` — идеи, фильтры, топ и создание идеи
- `ParticipantsPage` — поиск участников по роли и навыку
