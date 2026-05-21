# Объяснение кода в `frontend/src/features`

Ниже разобрана вся папка `frontend/src/features` простыми словами.

Если коротко:

- `features` — это конкретные действия пользователя
- не просто данные и не просто страница целиком
- а именно законченные сценарии: войти, зарегистрироваться, обновить профиль, создать команду, отправить приглашение, принять приглашение, создать идею

Сейчас в этой папке есть такие файлы:

- `auth/ui/LoginForm.tsx`
- `auth/ui/RegisterForm.tsx`
- `profile/ui/ProfileForm.tsx`
- `ideas/ui/CreateIdeaForm.tsx`
- `teams/ui/CreateTeamForm.tsx`
- `teams/ui/InviteUserForm.tsx`
- `teams/ui/IncomingInvites.tsx`
- `teams/ui/PendingInvites.tsx`

---

## Как понимать папку `features`

Самая простая логика такая:

- `entities` — хранят типы, API и store
- `widgets` — собирают более крупные готовые блоки
- `pages` — это целые экраны
- `features` — это конкретные пользовательские операции

Примеры:

- форма логина — feature
- форма регистрации — feature
- форма редактирования профиля — feature
- блок принятия приглашения — feature

То есть `feature` — это уже кусок бизнес-логики, с которым пользователь реально взаимодействует.

---

## `auth/ui/LoginForm.tsx`

Файл: `frontend/src/features/auth/ui/LoginForm.tsx`

### Что делает компонент

Это форма входа.

Она:

- хранит email и пароль в локальном состоянии
- отправляет запрос на логин
- сохраняет токен
- после входа загружает профиль
- сохраняет профиль в store
- переводит пользователя туда, куда он собирался попасть до логина

### Разбор логики

```tsx
import { useState } from 'react';
import { Link, useLocation, useNavigate } from 'react-router-dom';
import { useMutation } from '@tanstack/react-query';
```
Подключаем:

- `useState` для состояния формы
- роутинг
- `useMutation` для отправки запроса

```tsx
import { Button, Input } from '@/shared/ui';
import { userApi } from '@/entities/user/api/user-api';
import { useAuthStore } from '@/entities/user/model/store';
import type { AuthTokenResponse, LoginDTO } from '@/entities/user/model/types';
```
Подключаем:

- общие UI-компоненты
- API пользователя
- auth-store
- типы формы и ответа сервера

```tsx
const navigate = useNavigate();
const location = useLocation();
const { setToken, setUser, logout } = useAuthStore();
const from = (location.state as { from?: string } | null)?.from ?? '/';
```
Берём:

- функцию перехода
- текущий location
- методы auth-store

`from` — это адрес, куда нужно отправить пользователя после успешного входа.

Если такого адреса нет, отправляем на главную `/`.

```tsx
const [form, setForm] = useState<LoginDTO>({ email: '', password: '' });
const [error, setError] = useState('');
```
Локальное состояние:

- поля формы
- текст ошибки

```tsx
const mutation = useMutation({
  mutationFn: (data: LoginDTO) => userApi.login(data),
```
Создаём мутацию для запроса логина.

```tsx
  onSuccess: async ({ token, access_token }: AuthTokenResponse) => {
    setToken(access_token ?? token);
```
Если логин успешный:

- берём токен из ответа
- сохраняем его в store

```tsx
    try {
      const profile = await userApi.getProfile();
      setUser(profile);
      navigate(from, { replace: true });
    } catch {
      logout();
      setError('Не удалось загрузить профиль после входа');
    }
```
После сохранения токена сразу загружаем профиль.

Если профиль загрузился:

- сохраняем пользователя в store
- переводим человека на нужную страницу

Если профиль не загрузился:

- очищаем сессию через `logout()`
- показываем ошибку

Это важно: логин считается по-настоящему завершённым только если удалось получить профиль.

```tsx
  onError: () => {
    setError('Неверный email или пароль');
  },
});
```
Если сам запрос логина не удался, показываем понятную ошибку.

```tsx
const handleSubmit = (e: React.FormEvent) => {
  e.preventDefault();
  setError('');
  mutation.mutate(form);
};
```
При отправке формы:

- отменяем стандартное поведение браузера
- очищаем старую ошибку
- запускаем мутацию

```tsx
<Input ... />
```
Поля `Email` и `Пароль` — обычные контролируемые input.

```tsx
<Button type="submit" disabled={mutation.isPending}>
  {mutation.isPending ? 'Входим...' : 'Войти'}
</Button>
```
Пока запрос идёт, кнопка блокируется и меняет текст.

```tsx
<Link to="/register" state={{ from }}>
```
Ссылка на регистрацию тоже передаёт `from`, чтобы после регистрации можно было продолжить нужный путь.

### Самая простая мысль

`LoginForm` не просто логинит пользователя, а полностью восстанавливает его сессию:

- токен
- профиль
- возврат на нужную страницу

---

## `auth/ui/RegisterForm.tsx`

Файл: `frontend/src/features/auth/ui/RegisterForm.tsx`

### Что делает компонент

Это форма регистрации.

Она:

- собирает имя, email и пароль
- делает простую клиентскую проверку
- отправляет регистрацию на сервер
- после успеха отправляет пользователя на страницу логина

### Разбор логики

```tsx
const navigate = useNavigate();
const location = useLocation();
const from = (location.state as { from?: string } | null)?.from ?? '/profile';
```
Берём адрес, куда пользователь хотел попасть.

Если такого адреса нет, по умолчанию после входа он, скорее всего, пойдёт в профиль.

```tsx
const [form, setForm] = useState<CreateUserDTO>({ name: '', email: '', password: '' });
const [error, setError] = useState('');
```
Локальное состояние формы и ошибки.

```tsx
const mutation = useMutation({
  mutationFn: (data: CreateUserDTO) => userApi.register(data),
  onSuccess: () => {
    navigate('/login', { state: { from } });
  },
```
После успешной регистрации не логиним сразу пользователя, а отправляем его на страницу входа.

При этом сохраняем `from`.

```tsx
  onError: (err) => {
    setError(err.message || 'Ошибка регистрации');
  },
});
```
Если сервер вернул ошибку, показываем её.

```tsx
if (!form.name.trim()) {
  setError('Имя обязательно');
  return;
}
if (form.password.length < 8) {
  setError('Пароль должен быть минимум 8 символов');
  return;
}
```
Простая валидация до отправки:

- имя не должно быть пустым
- пароль должен быть не короче 8 символов

### Самая простая мысль

`RegisterForm` — это регистрация с базовой проверкой и последующим переходом на логин.

---

## `profile/ui/ProfileForm.tsx`

Файл: `frontend/src/features/profile/ui/ProfileForm.tsx`

### Что делает компонент

Это форма редактирования профиля.

Она позволяет:

- менять имя
- писать bio
- выбирать роль
- добавлять и удалять навыки
- включать или выключать статус "ищу команду"
- сохранять профиль на сервере

### Разбор логики

```tsx
const { user, setUser } = useAuthStore();
const queryClient = useQueryClient();
```
Берём текущего пользователя и функцию обновления store.

Также берём React Query client, чтобы потом обновить связанные данные.

```tsx
const [name, setName] = useState(user?.name || '');
const [bio, setBio] = useState(user?.bio || '');
const [teamRole, setTeamRole] = useState<TeamRole | ''>(user?.team_role || '');
const [skillInput, setSkillInput] = useState('');
const [skills, setSkills] = useState<string[]>(user?.skills || []);
const [lookingForTeam, setLookingForTeam] = useState(user?.looking_for_team ?? true);
```
Все поля формы хранятся отдельно.

Это удобно, потому что пользователь может менять значения до нажатия "Сохранить".

```tsx
const mutation = useMutation({
  mutationFn: (data: UpdateProfileDTO) => userApi.updateProfile(data),
  onSuccess: (updatedUser: User) => {
    setUser(updatedUser);
    queryClient.invalidateQueries({ queryKey: ['participants'] });
  },
});
```
После успешного сохранения:

- обновляем пользователя в store
- инвалидируем список участников

Зачем инвалидировать `participants`:
если пользователь поменял роль, навыки или флаг поиска команды, список участников должен обновиться.

```tsx
const addSkill = () => {
  const skill = skillInput.trim();
  if (skill && skills.length < 10 && !skills.includes(skill)) {
    setSkills([...skills, skill]);
    setSkillInput('');
  }
};
```
Логика добавления навыка:

- убираем лишние пробелы
- проверяем, что строка не пустая
- проверяем лимит до 10 навыков
- не даём добавить дубликат
- если всё ок, добавляем навык в массив и очищаем input

```tsx
const removeSkill = (skill: string) => {
  setSkills(skills.filter((s) => s !== skill));
};
```
Удаляем навык из списка.

```tsx
mutation.mutate({
  name,
  bio,
  team_role: teamRole || null,
  skills,
  looking_for_team: lookingForTeam,
});
```
При сохранении собираем объект профиля и отправляем на сервер.

Если роль пустая строка, превращаем её в `null`.

```tsx
if (!user) return null;
```
Если пользователя нет, форму вообще не показываем.

```tsx
onKeyDown={(e) => e.key === 'Enter' && (e.preventDefault(), addSkill())}
```
Если человек нажал Enter в поле навыка, навык добавляется без отправки всей формы.

```tsx
{skills.map((skill) => (
  <Badge key={skill} variant="primary">
```
Текущие навыки показываются как бейджи.

У каждого бейджа есть маленькая кнопка `×`, чтобы удалить навык.

### Самая простая мысль

`ProfileForm` — это редактор профиля пользователя с навыками, ролью и статусом поиска команды.

---

## `ideas/ui/CreateIdeaForm.tsx`

Файл: `frontend/src/features/ideas/ui/CreateIdeaForm.tsx`

### Что делает компонент

Это форма создания идеи.

Она:

- собирает название и описание
- создаёт идею
- сразу после создания переводит её в статус `voting`
- обновляет список идей

### Разбор логики

```tsx
const [form, setForm] = useState<CreateIdeaDTO>({ title: '', description: '' });
const [error, setError] = useState('');
```
Локальное состояние формы и ошибки.

```tsx
const mutation = useMutation({
  mutationFn: async (data: CreateIdeaDTO) => {
    const idea = await ideaApi.create(data);
    return ideaApi.changeStatus(idea.id, 'voting');
  },
```
Это важный момент.

При нажатии "Опубликовать" происходит не одно действие, а два:

1. создаётся идея
2. потом её статус сразу меняется на `voting`

То есть идея не остаётся черновиком, а сразу отправляется на голосование.

```tsx
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['ideas'] });
    setForm({ title: '', description: '' });
  },
```
После успеха:

- обновляем список идей
- очищаем форму

```tsx
if (!form.title.trim()) {
  setError('Название идеи обязательно');
  return;
}
```
Простая проверка: заголовок идеи не должен быть пустым.

### Самая простая мысль

`CreateIdeaForm` — это форма публикации идеи, которая сразу отправляет её в голосование.

---

## `teams/ui/CreateTeamForm.tsx`

Файл: `frontend/src/features/teams/ui/CreateTeamForm.tsx`

### Что делает компонент

Это форма создания команды.

Она:

- отправляет новую команду на сервер
- после успеха обновляет пользователя в store
- обновляет список команд и участников
- переводит пользователя на страницу созданной команды

### Разбор логики

```tsx
const navigate = useNavigate();
const queryClient = useQueryClient();
const updateUser = useAuthStore((s) => s.updateUser);
```
Берём:

- навигацию
- query client
- функцию частичного обновления пользователя

```tsx
const [form, setForm] = useState<CreateTeamDTO>({ name: '', description: '' });
const [error, setError] = useState('');
```
Локальное состояние формы.

```tsx
const mutation = useMutation({
  mutationFn: (data: CreateTeamDTO) => teamApi.create(data),
  onSuccess: (team: { id: string }) => {
    updateUser({ team_id: team.id, looking_for_team: false });
    queryClient.invalidateQueries({ queryKey: ['teams'] });
    queryClient.invalidateQueries({ queryKey: ['participants'] });
    navigate(`/teams/${team.id}`);
  },
```
После успешного создания команды:

- у пользователя появляется `team_id`
- флаг `looking_for_team` становится `false`
- список команд обновляется
- список участников обновляется
- человек автоматически переходит в созданную команду

```tsx
if (!form.name.trim()) {
  setError('Название команды обязательно');
  return;
}
```
Без названия команду создать нельзя.

### Самая простая мысль

`CreateTeamForm` — это форма создания команды с немедленным обновлением состояния пользователя.

---

## `teams/ui/InviteUserForm.tsx`

Файл: `frontend/src/features/teams/ui/InviteUserForm.tsx`

### Что делает компонент

Это форма выбора и приглашения людей в команду.

Она:

- загружает список участников
- позволяет искать по имени
- показывает роль, навыки и статус человека
- отправляет приглашение
- помечает уже приглашённых
- блокирует приглашение тем, кто уже в команде

### Разбор логики

```tsx
const currentUser = useAuthStore((s) => s.user);
const [search, setSearch] = useState('');
const [error, setError] = useState('');
const [success, setSuccess] = useState('');
const [invitedIds, setInvitedIds] = useState<string[]>([]);
```
Локальное состояние:

- текущий поиск
- ошибки
- успешное сообщение
- список id пользователей, которым уже отправили приглашение в этой сессии

```tsx
const { data: participants, isLoading } = useQuery({
  queryKey: ['participants', 'invite-picker'],
  queryFn: () => userApi.getParticipants(),
});
```
Загружаем участников.

```tsx
const mutation = useMutation({
  mutationFn: (uid: string) => teamApi.invite(teamId, uid),
```
Мутация отправляет приглашение конкретному пользователю.

```tsx
  onSuccess: (_, userId) => {
    queryClient.invalidateQueries({ queryKey: ['team', teamId] });
    queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
    setInvitedIds((current) => [...current, userId]);
    setSuccess('Приглашение отправлено');
    setTimeout(() => setSuccess(''), 3000);
  },
```
После успеха:

- обновляем команду
- обновляем исходящие приглашения
- помечаем пользователя как уже приглашённого
- показываем короткое сообщение об успехе

```tsx
onError: (err) => {
  setError(err.message || 'Ошибка отправки приглашения');
  setTimeout(() => setError(''), 3000);
},
```
При ошибке показываем сообщение и через 3 секунды убираем его.

```tsx
const filteredParticipants = useMemo(() => {
```
С помощью `useMemo` считаем отфильтрованный список участников.

```tsx
  return (participants ?? [])
    .filter((participant) => participant.id !== currentUser?.id)
```
Убираем из списка самого себя.

```tsx
    .filter((participant) => {
      if (!normalizedSearch) {
        return true;
      }
      return participant.name.toLowerCase().includes(normalizedSearch);
    });
```
Если есть строка поиска, оставляем только тех, чьё имя подходит.

```tsx
{participant.looking_for_team ? (
  <Badge variant="success">Ищет команду</Badge>
) : (
  <Badge variant="warning">Не ищет команду</Badge>
)}
```
Показываем, ищет ли человек команду.

```tsx
{participant.team_id && (
  <Badge variant="warning">Уже в команде</Badge>
)}
```
Если участник уже в команде, это явно отмечается.

```tsx
disabled={
  mutation.isPending ||
  Boolean(participant.team_id) ||
  invitedIds.includes(participant.id)
}
```
Кнопка приглашения блокируется, если:

- прямо сейчас идёт отправка
- человек уже в команде
- этому человеку уже отправили приглашение

### Самая простая мысль

`InviteUserForm` — это умный список участников, из которого капитан может пригласить нужного человека в команду.

---

## `teams/ui/IncomingInvites.tsx`

Файл: `frontend/src/features/teams/ui/IncomingInvites.tsx`

### Что делает компонент

Это блок входящих приглашений для текущего пользователя.

Он:

- загружает входящие приглашения
- оставляет только те, что уже одобрены
- позволяет принять или отклонить приглашение
- после принятия обновляет пользователя и связанные списки

### Разбор логики

```tsx
const { data: invites, isLoading } = useQuery({
  queryKey: ['invites', 'incoming'],
  queryFn: () => inviteApi.getIncoming(),
  refetchInterval: 5000,
  refetchOnWindowFocus: true,
});
```
Загружаем входящие приглашения.

Важно:

- `refetchInterval: 5000` — обновлять каждые 5 секунд
- `refetchOnWindowFocus: true` — обновлять при возвращении в окно

То есть список приглашений регулярно освежается.

```tsx
const pendingInvites = invites?.filter(
  (inv) => inv.status === 'approved'
);
```
Показываем только приглашения со статусом `approved`.

Это значит: приглашение уже прошло нужный этап и теперь пользователь реально может принять его.

```tsx
const acceptMutation = useMutation({
  mutationFn: (inviteId: string) => inviteApi.accept(inviteId),
  onSuccess: (result) => {
    updateUser({ team_id: result.team_id, looking_for_team: false });
    queryClient.invalidateQueries({ queryKey: ['invites', 'incoming'] });
    queryClient.invalidateQueries({ queryKey: ['teams'] });
    queryClient.invalidateQueries({ queryKey: ['participants'] });
  },
});
```
При принятии приглашения:

- у пользователя появляется `team_id`
- он перестаёт считаться ищущим команду
- обновляются приглашения
- обновляются команды
- обновляется список участников

```tsx
const declineMutation = useMutation({
  mutationFn: (inviteId: string) => inviteApi.decline(inviteId),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['invites', 'incoming'] });
  },
});
```
При отклонении просто обновляем список входящих приглашений.

```tsx
if (isLoading) {
  return <Spinner size="sm" />;
}
```
Пока данные грузятся, показываем маленький спиннер.

```tsx
if (!pendingInvites || pendingInvites.length === 0) {
  return null;
}
```
Если подходящих приглашений нет, вообще ничего не рисуем.

### Внутренний `InviteCard`

Внутри этого файла есть вспомогательный компонент `InviteCard`.

Он:

- получает одно приглашение
- по `team_id` дополнительно запрашивает команду
- показывает название команды
- рисует кнопки "Принять" и "Отклонить"

```tsx
const { data: team } = useQuery({
  queryKey: ['team', invite.team_id],
  queryFn: () => teamApi.getById(invite.team_id),
});
```
То есть приглашение само по себе знает только `team_id`, а для красивого интерфейса отдельно подтягивается название команды.

### Самая простая мысль

`IncomingInvites` — это блок, где пользователь видит одобренные приглашения и может вступить в команду.

---

## `teams/ui/PendingInvites.tsx`

Файл: `frontend/src/features/teams/ui/PendingInvites.tsx`

### Что делает компонент

Это блок приглашений, которые ждут решения капитана.

Он:

- загружает исходящие приглашения
- оставляет только приглашения по текущей команде
- показывает только статус `pending_captain`
- даёт кнопки "Одобрить" и "Отклонить"

### Разбор логики

```tsx
const { data: outgoing, isLoading } = useQuery({
  queryKey: ['invites', 'outgoing'],
  queryFn: () => inviteApi.getOutgoing(),
});
```
Загружаем все исходящие приглашения.

```tsx
const pendingInvites = outgoing?.filter(
  (inv) => inv.team_id === teamId && inv.status === 'pending_captain'
);
```
Оставляем только те приглашения:

- которые относятся к этой команде
- и которые ещё ждут решения капитана

```tsx
const approveMutation = useMutation({
  mutationFn: (inviteId: string) => inviteApi.approve(inviteId),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
    queryClient.invalidateQueries({ queryKey: ['team', teamId] });
  },
});
```
Если капитан одобрил приглашение:

- обновляем исходящие приглашения
- обновляем данные команды

```tsx
const rejectMutation = useMutation({
  mutationFn: (inviteId: string) => inviteApi.reject(inviteId),
  onSuccess: () => {
    queryClient.invalidateQueries({ queryKey: ['invites', 'outgoing'] });
    queryClient.invalidateQueries({ queryKey: ['team', teamId] });
  },
});
```
При отклонении — та же логика обновления.

```tsx
if (isLoading) {
  return <Spinner size="sm" />;
}
```
Пока загрузка идёт — маленький спиннер.

```tsx
if (!pendingInvites || pendingInvites.length === 0) {
  return null;
}
```
Если приглашений нет, ничего не показываем.

```tsx
<span className="block break-all font-medium text-[#10120f]">ID: {invite.invitee_id}</span>
```
Сейчас в карточке показывается только id приглашённого пользователя, а не имя.

То есть блок работает функционально, но визуально это пока довольно сырой вариант.

### Самая простая мысль

`PendingInvites` — это список приглашений, которые капитан должен подтвердить или отклонить.

---

## Как все `features` работают вместе

Если совсем просто:

1. Пользователь открывает страницу
2. Страница вставляет нужную feature
3. Feature:
   - хранит локальное состояние формы
   - вызывает API
   - обновляет store
   - инвалидирует нужные запросы React Query
   - показывает ошибки и успех

### Пример живого сценария: логин

1. Пользователь вводит email и пароль
2. `LoginForm` вызывает `userApi.login`
3. Получает токен
4. Сохраняет токен в `useAuthStore`
5. Запрашивает профиль
6. Сохраняет профиль в `useAuthStore`
7. Перенаправляет пользователя дальше

### Пример живого сценария: создание команды

1. Пользователь заполняет `CreateTeamForm`
2. Форма вызывает `teamApi.create`
3. После успеха обновляет текущего пользователя
4. Обновляет кэш списков
5. Переводит пользователя на страницу новой команды

### Пример живого сценария: приглашение в команду

1. Капитан открывает `InviteUserForm`
2. Видит список участников
3. Нажимает "Пригласить"
4. Запрос уходит через `teamApi.invite`
5. UI помечает человека как уже приглашённого
6. Списки команды и приглашений обновляются

---

## Самая короткая версия

- `LoginForm` — вход + загрузка профиля
- `RegisterForm` — регистрация + переход на логин
- `ProfileForm` — редактирование профиля
- `CreateIdeaForm` — создание идеи и сразу отправка на голосование
- `CreateTeamForm` — создание команды и обновление пользователя
- `InviteUserForm` — поиск и приглашение участников
- `IncomingInvites` — принятие и отклонение входящих приглашений
- `PendingInvites` — одобрение и отклонение приглашений капитаном
