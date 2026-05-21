# Объяснение кода в `frontend/src/widgets`

Ниже разобрана вся папка `frontend/src/widgets` простыми словами.

Если коротко:

- `widgets` — это крупные готовые блоки интерфейса
- они больше, чем `shared/ui`
- но меньше, чем целая страница
- страница обычно просто вставляет такой виджет и получает готовый кусок интерфейса

Сейчас в папке есть:

- `header/ui/Header.tsx`
- `team-card/ui/TeamCard.tsx`
- `participant-card/ui/ParticipantCard.tsx`
- `idea-card/ui/IdeaCard.tsx`
- `ideas-top/ui/IdeasTop.tsx`

---

## Как понимать папку `widgets`

Самая простая логика такая:

- `shared/ui` — совсем маленькие строительные блоки: кнопка, input, badge
- `features` — действия пользователя: логин, регистрация, создание команды
- `widgets` — крупные готовые визуальные блоки: карточка команды, карточка идеи, header
- `pages` — полный экран из всего этого

То есть `widget` — это уже заметный кусок интерфейса, который можно вставить на страницу почти как готовую деталь.

---

## `header/ui/Header.tsx`

Файл: `frontend/src/widgets/header/ui/Header.tsx`

### Что делает компонент

Это шапка сайта.

Она:

- показывает логотип и название приложения
- показывает разные ссылки в зависимости от авторизации
- даёт кнопку выхода
- после выхода очищает сессию и отправляет на главную

### Разбор логики

```tsx
import { Link, useNavigate } from 'react-router-dom';
import { useAuthStore } from '@/entities/user/model/store';
import { userApi } from '@/entities/user/api/user-api';
import { Button } from '@/shared/ui';
```
Подключаем:

- ссылки и навигацию
- auth-store
- API пользователя
- общую кнопку

```tsx
const { user, logout, isAuthenticated } = useAuthStore();
const navigate = useNavigate();
```
Берём:

- текущего пользователя
- функцию выхода из store
- функцию проверки авторизации
- навигацию

```tsx
const handleLogout = () => {
  void userApi.logout().catch(() => undefined);
  logout();
  navigate('/');
};
```
При выходе происходит три шага:

1. отправляем запрос на сервер `logout`
2. даже если сервер ответил ошибкой, всё равно чистим локальную сессию
3. переводим пользователя на главную страницу

`void ...catch(...)` здесь нужен, чтобы просто "запустить и не ждать" этот запрос как критичный.

```tsx
{isAuthenticated() ? (...) : (...)}
```
В нескольких местах компонент проверяет, вошёл пользователь или нет.

Если вошёл:

- показываются ссылки на закрытые разделы
- показывается профиль
- показывается кнопка "Выйти"

Если не вошёл:

- показываются кнопки входа и регистрации

```tsx
{user?.name || 'Профиль'}
```
В desktop-версии в кнопке профиля показывается имя пользователя.

Если имени вдруг нет, показывается текст `"Профиль"`.

### Что важно визуально

Этот header адаптивный:

- на мобильном некоторые кнопки показываются в одном виде
- на больших экранах — в другом

Это делается через классы вроде:

- `lg:hidden`
- `hidden lg:flex`

### Самая простая мысль

`Header` — это умная шапка, которая меняется в зависимости от того, вошёл пользователь или нет.

---

## `team-card/ui/TeamCard.tsx`

Файл: `frontend/src/widgets/team-card/ui/TeamCard.tsx`

### Что делает компонент

Это карточка одной команды в списке команд.

Она:

- показывает название команды
- показывает количество участников
- показывает имя капитана
- ведёт на страницу команды при клике

### Разбор логики

```tsx
import { Link } from 'react-router-dom';
import { Card, Badge } from '@/shared/ui';
import type { TeamListItem } from '@/entities/team/model/types';
```
Подключаем:

- ссылку
- карточку и бейдж
- тип команды для списка

```tsx
interface TeamCardProps {
  team: TeamListItem;
}
```
Компонент принимает одну команду.

```tsx
<Link to={`/teams/${team.id}`}>
```
Вся карточка обёрнута в ссылку.

Значит при клике пользователь пойдёт на страницу этой команды.

```tsx
<Card ...>
```
Визуальная основа карточки.

```tsx
<h3>{team.name}</h3>
```
Показываем название команды.

```tsx
<Badge variant="primary" className="shrink-0">{team.member_count}/5</Badge>
```
Показываем, сколько участников в команде из максимум 5.

```tsx
<p>Капитан: {team.captain.name}</p>
```
Показываем имя капитана.

### Маленькая деталь

Здесь карточке передают:

```tsx
<Card onClick={undefined} ...>
```

То есть `Card` используется просто как контейнер со стилями, а кликабельность идёт сверху через `Link`.

### Самая простая мысль

`TeamCard` — это короткая карточка команды для списка.

---

## `participant-card/ui/ParticipantCard.tsx`

Файл: `frontend/src/widgets/participant-card/ui/ParticipantCard.tsx`

### Что делает компонент

Это карточка участника.

Она:

- показывает имя
- показывает роль в команде
- показывает навыки

### Разбор логики

```tsx
import { Card, Badge } from '@/shared/ui';
import type { User } from '@/entities/user/model/types';
```
Подключаем карточку, бейдж и тип пользователя.

```tsx
interface ParticipantCardProps {
  user: User;
}
```
Компонент получает одного пользователя.

```tsx
const roleLabels: Record<string, string> = {
  frontend: 'Фронтенд',
  backend: 'Бэкенд',
  ...
};
```
Словарь для перевода внутренних значений роли в понятные русские подписи.

```tsx
<h3>{user.name}</h3>
```
Показываем имя участника.

```tsx
{user.team_role && (
  <Badge variant="primary">{roleLabels[user.team_role] || user.team_role}</Badge>
)}
```
Если у пользователя выбрана роль, показываем её в виде бейджа.

```tsx
{user.skills.map((skill) => (
  <Badge key={skill} variant="default">{skill}</Badge>
))}
```
Все навыки показываются отдельными бейджами.

### Самая простая мысль

`ParticipantCard` — это компактная карточка человека с ролью и навыками.

---

## `idea-card/ui/IdeaCard.tsx`

Файл: `frontend/src/widgets/idea-card/ui/IdeaCard.tsx`

### Что делает компонент

Это один из самых важных и сложных виджетов в проекте.

Он показывает одну идею и умеет:

- отображать статус идеи
- редактировать черновик
- публиковать черновик в голосование
- голосовать за идею
- одобрять идею
- возвращать её в черновик
- переводить идею в работу

То есть это не просто карточка просмотра, а целая мини-панель управления идеей.

### Разбор логики

```tsx
const user = useAuthStore((s) => s.user);
const queryClient = useQueryClient();
```
Берём текущего пользователя и query client.

```tsx
const [score, setScore] = useState(3);
const [isEditing, setIsEditing] = useState(false);
const [draftTitle, setDraftTitle] = useState(idea.title);
const [draftDescription, setDraftDescription] = useState(idea.description);
const [editError, setEditError] = useState('');
const [voteError, setVoteError] = useState('');
```
Локальное состояние карточки:

- выбранная оценка для голосования
- режим редактирования
- временные поля редактируемого черновика
- ошибки редактирования
- ошибки голосования

```tsx
const isOwn = user?.id === idea.author_id;
const isOrganizer = user?.system_role === 'organizer';
const canVote = idea.status === 'voting' && !isOwn;
const canEdit = idea.status === 'draft' && isOwn;
const canPublish = idea.status === 'draft' && isOwn;
const canApprove = idea.status === 'voting' && isOrganizer;
const canStartProgress = idea.status === 'approved' && isOrganizer;
const canReturnToDraft = idea.status === 'voting' && isOrganizer;
```
Это ключевая часть.

Здесь заранее вычисляются права пользователя на действия:

- автор может редактировать свой черновик
- автор может публиковать свой черновик
- нельзя голосовать за свою идею
- организатор может одобрять идеи
- организатор может возвращать идею в черновик
- организатор может переводить одобренную идею в работу

```tsx
const voteMutation = useMutation({
  mutationFn: (s: number) => ideaApi.vote(idea.id, { score: s }),
```
Мутация для голосования.

```tsx
onSuccess: () => {
  queryClient.invalidateQueries({ queryKey: ['ideas'] });
},
```
После успешного голоса обновляем список идей.

```tsx
const updateMutation = useMutation({
  mutationFn: () => ideaApi.update(idea.id, {
    title: draftTitle.trim(),
    description: draftDescription.trim(),
  }),
```
Мутация для редактирования черновика.

```tsx
const statusMutation = useMutation({
  mutationFn: (status: IdeaStatus) => ideaApi.changeStatus(idea.id, status),
```
Мутация для смены статуса идеи.

Эта одна мутация используется для разных действий:

- `draft -> voting`
- `voting -> approved`
- `voting -> draft`
- `approved -> in_progress`

```tsx
const startEditing = () => {
  setDraftTitle(idea.title);
  setDraftDescription(idea.description);
  setEditError('');
  setIsEditing(true);
};
```
Когда включаем редактирование:

- подставляем текущие значения идеи
- очищаем старую ошибку
- включаем режим редактирования

```tsx
const saveDraft = () => {
  if (!draftTitle.trim()) { ... }
  if (!draftDescription.trim()) { ... }
  updateMutation.mutate();
};
```
Перед сохранением есть простая валидация:

- название не должно быть пустым
- описание не должно быть пустым

```tsx
{isEditing ? (...) : (...)}
```
Если карточка в режиме редактирования:

- показывается input для названия
- textarea для описания
- кнопки "Сохранить" и "Отмена"

Если не в режиме редактирования:

- показывается обычный текст идеи

```tsx
<Badge variant={statusVariants[idea.status]}>
  {statusLabels[idea.status]}
</Badge>
```
Статус идеи показывается как бейдж.

Например:

- `draft` -> "Черновик"
- `voting` -> "Голосование"
- `approved` -> "Одобрено"

```tsx
{canEdit && !isEditing && (
  ...
)}
```
Если это черновик автора, показываем действия редактирования и публикации.

```tsx
{canApprove && (
  <>
    <Button ...>Одобрить</Button>
    <Button ...>Вернуть в черновик</Button>
  </>
)}
```
Если пользователь — организатор и идея на голосовании, он может:

- одобрить идею
- вернуть её в черновик

```tsx
{canStartProgress && (
  <Button ...>Перевести в работу</Button>
)}
```
Если идея уже одобрена, организатор может перевести её в статус `in_progress`.

```tsx
{idea.status === 'voting' && (
  ...
)}
```
Блок голосования показывается только для идей в статусе `voting`.

```tsx
<span>Средний балл: <strong>{idea.avg_score.toFixed(1)}</strong></span>
<span>{idea.votes_count} голосов</span>
```
Показываем текущую статистику голосов.

```tsx
{[1, 2, 3, 4, 5].map((n) => (
  <button ... onClick={() => setScore(n)}>
```
Кнопки 1–5 позволяют выбрать оценку.

```tsx
<Button onClick={() => voteMutation.mutate(score)}>
```
После выбора оценки можно отправить голос.

```tsx
{isOwn && (
  <p>Нельзя голосовать за свою идею</p>
)}
```
Автору явно показывается, что голосовать за свою идею нельзя.

### Самая простая мысль

`IdeaCard` — это не просто карточка, а весь интерфейс жизненного цикла идеи:

- черновик
- публикация
- голосование
- одобрение
- работа

---

## `ideas-top/ui/IdeasTop.tsx`

Файл: `frontend/src/widgets/ideas-top/ui/IdeasTop.tsx`

### Что делает компонент

Это блок "Топ-5 идей".

Он:

- загружает все идеи в статусе `voting`
- сортирует их по среднему баллу
- берёт первые 5
- показывает рейтинг

### Разбор логики

```tsx
const { data: ideas, isLoading } = useQuery({
  queryKey: ['ideas', 'voting'],
  queryFn: () => ideaApi.getAll('voting'),
});
```
Загружаем только идеи, которые находятся в голосовании.

```tsx
if (isLoading || !ideas || ideas.length === 0) {
  return null;
}
```
Если идей нет или идёт загрузка, блок просто не показывается.

```tsx
const topIdeas = [...ideas]
  .sort((a, b) => {
    const avgA = a.avg_score ?? 0;
    const avgB = b.avg_score ?? 0;
    return avgB - avgA;
  })
  .slice(0, 5);
```
Берём идеи, сортируем по среднему баллу по убыванию и оставляем только первые пять.

```tsx
{topIdeas.map((idea, index) => (
```
Показываем каждую идею в списке.

```tsx
<span className="...">{index + 1}</span>
```
Это номер в рейтинге:

- 1
- 2
- 3

```tsx
{idea.author?.name || 'Аноним'}
```
Показываем автора идеи.

Если автора нет, пишем `"Аноним"`.

```tsx
<Badge variant="primary">
  {(idea.avg_score ?? 0).toFixed(1)}
</Badge>
<Badge>
  {idea.votes_count ?? 0} голосов
</Badge>
```
Показываем средний балл и количество голосов.

### Самая простая мысль

`IdeasTop` — это блок рейтинга лучших идей, которые сейчас на голосовании.

---

## Как все `widgets` работают вместе

Если совсем просто:

- `Header` — общий верхний блок приложения
- `TeamCard` — карточка команды в списке
- `ParticipantCard` — карточка участника
- `IdeaCard` — карточка идеи с действиями
- `IdeasTop` — блок лидеров голосования

Страницы используют их как готовые части интерфейса.

### Пример живого сценария: страница команд

1. `TeamsPage` загружает список команд
2. Для каждой команды вставляет `TeamCard`
3. `TeamCard` показывает краткую информацию
4. По клику пользователь идёт на страницу команды

### Пример живого сценария: страница идей

1. `IdeasPage` загружает идеи
2. Вверху показывает `IdeasTop`
3. Ниже для каждой идеи вставляет `IdeaCard`
4. Через `IdeaCard` пользователь может голосовать или менять статус идеи

---

## Самая короткая версия

- `Header` — шапка приложения с навигацией и выходом
- `TeamCard` — карточка команды
- `ParticipantCard` — карточка участника
- `IdeaCard` — карточка идеи с редактированием, публикацией, голосованием и модерацией
- `IdeasTop` — топ-5 идей по среднему баллу

Если хочешь, дальше я могу:
