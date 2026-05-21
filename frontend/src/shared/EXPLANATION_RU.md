# Объяснение кода в `frontend/src/shared`

Ниже разобран весь код из папки `frontend/src/shared` простыми словами.

Если коротко, `shared` — это общее место для кода, который может использоваться в разных частях приложения.

В этой папке сейчас есть:

- `api/client.ts` — общий клиент для запросов к серверу
- `ui/Button.tsx` — кнопка
- `ui/Input.tsx` — поле ввода
- `ui/Select.tsx` — выпадающий список
- `ui/Spinner.tsx` — индикатор загрузки
- `ui/Card.tsx` — карточка-контейнер
- `ui/Badge.tsx` — маленький бейдж
- `ui/index.ts` — единая точка экспорта UI-компонентов

---

## Как читать эту папку

Самая простая логика такая:

- `api` — всё, что связано с серверными запросами
- `ui` — маленькие универсальные визуальные компоненты

---

## `api/client.ts`

Файл: `frontend/src/shared/api/client.ts`

### Что делает файл в целом

Это общий клиент для запросов к серверу.

Он нужен, чтобы не писать в каждом месте вручную:

- `fetch(...)`
- заголовки
- токен
- обработку ошибок
- обновление токена при `401`

Вместо этого всё приложение пользуется одним общим объектом `api`.

### Код и объяснение

```ts
import { useAuthStore } from '@/entities/user/model/store';
```
Подключаем auth-store.

Отсюда код берёт:

- токен
- текущего пользователя
- функции `setToken` и `logout`

```ts
const BASE_URL = import.meta.env.VITE_API_URL ?? '/api';
```
Определяем базовый адрес API.

Если в настройках есть `VITE_API_URL`, берём его.
Если нет, используем `/api`.

```ts
type ApiErrorPayload = {
  error?: {
    code?: string;
    message?: string;
  };
  message?: string;
};
```
Описываем возможную форму ошибки от сервера.

Сервер может вернуть:

- `error.message`
- или просто `message`

```ts
async function request<T>(
  method: string,
  path: string,
  body?: unknown,
  retry = true
): Promise<T> {
```
Это главная функция для всех запросов.

Она принимает:

- HTTP-метод
- путь
- тело запроса
- флаг, можно ли повторить запрос после обновления токена

`<T>` означает: функция умеет возвращать данные любого нужного типа.

```ts
  const options: RequestInit = {
    method,
    credentials: 'include',
    headers: {
      'Content-Type': 'application/json',
    },
  };
```
Собираем настройки для `fetch`.

Что важно:

- `credentials: 'include'` — отправлять cookie
- `Content-Type: 'application/json'` — тело запроса будет в формате JSON

```ts
  const { token, user, setToken, logout } = useAuthStore.getState();
```
Берём текущее состояние авторизации напрямую из store.

```ts
  if (token) {
    (options.headers as Record<string, string>).Authorization = `Bearer ${token}`;
  }
```
Если токен есть, добавляем его в заголовок `Authorization`.

Это нужно, чтобы сервер понял, кто отправляет запрос.

```ts
  if (user?.id) {
    (options.headers as Record<string, string>)['X-User-ID'] = user.id;
  }
```
Если у текущего пользователя есть id, отправляем ещё и его в заголовке `X-User-ID`.

```ts
  if (body) {
    options.body = JSON.stringify(body);
  }
```
Если есть тело запроса, превращаем его в JSON-строку.

```ts
  const response = await fetch(BASE_URL + path, options);
```
Отправляем запрос на сервер.

```ts
  if (response.status === 401 && retry && path !== '/auth/login' && path !== '/auth/refresh' && path !== '/auth/register') {
```
Если сервер ответил `401`, значит авторизация не прошла.

Тогда код пытается автоматически обновить токен.

Но это не делается для:

- логина
- refresh
- регистрации

иначе можно было бы попасть в неправильный цикл.

```ts
    const refreshResponse = await fetch(BASE_URL + '/auth/refresh', {
      method: 'POST',
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({}),
    });
```
Отправляем отдельный запрос на обновление токена.

```ts
    if (refreshResponse.ok) {
      const refreshed = (await refreshResponse.json()) as { token?: string; access_token?: string };
      const nextToken = refreshed.access_token ?? refreshed.token;
      if (nextToken) {
        setToken(nextToken);
        return request<T>(method, path, body, false);
      }
    }
```
Если новый токен успешно пришёл:

- сохраняем его
- повторяем исходный запрос ещё раз

`false` означает: больше повторять через refresh уже нельзя.

```ts
    logout();
```
Если обновить токен не удалось, выходим из аккаунта.

```ts
  if (!response.ok) {
```
Если запрос завершился ошибкой, начинаем собирать нормальное сообщение об ошибке.

```ts
    const errorText = await response.text();
    let message = errorText || `HTTP ${response.status}`;
```
Сначала читаем ответ сервера как текст.

Если текста нет, используем что-то вроде `HTTP 500`.

```ts
    try {
      const parsed = JSON.parse(errorText) as ApiErrorPayload;
      message = parsed.error?.message || parsed.message || message;
    } catch {
      message = errorText || `HTTP ${response.status}`;
    }
```
Пробуем распарсить текст как JSON.

Если это JSON с полем `message`, показываем более понятную ошибку.
Если не получилось, оставляем обычный текст.

```ts
    throw new Error(message);
```
Выбрасываем ошибку.

```ts
  if (response.status === 204) {
    return undefined as T;
  }
```
Если сервер вернул `204 No Content`, значит всё прошло успешно, но данных в ответе нет.

```ts
  return response.json();
```
Во всех остальных успешных случаях возвращаем JSON.

```ts
export const api = {
  get: <T>(path: string) => request<T>('GET', path),
  post: <T>(path: string, body?: unknown) => request<T>('POST', path, body),
  put: <T>(path: string, body?: unknown) => request<T>('PUT', path, body),
  patch: <T>(path: string, body?: unknown) => request<T>('PATCH', path, body),
  delete: <T>(path: string) => request<T>('DELETE', path),
};
```
В конце создаётся удобный объект `api`.

Теперь в проекте можно писать коротко:

```ts
api.get('/teams')
api.post('/ideas', data)
api.patch('/profile/me', data)
```

### Главная мысль

Этот файл — единая обёртка над `fetch` для всего приложения.

---

## `ui/Input.tsx`

Файл: `frontend/src/shared/ui/Input.tsx`

### Что делает файл

Это переиспользуемое поле ввода.

Оно умеет:

- показывать label
- показывать ошибку
- принимать обычные HTML-свойства input

### Код и разбор

```tsx
import type { InputHTMLAttributes } from 'react';
```
Подключаем тип стандартных HTML-свойств для `<input>`.

```tsx
interface InputProps extends InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
}
```
Создаём тип пропсов для компонента.

Он умеет принимать:

- все обычные свойства input
- `label`
- `error`

```tsx
export function Input({ label, error, className = '', id, ...props }: InputProps) {
```
Создаём компонент `Input`.

Из пропсов отдельно вытаскиваем:

- `label`
- `error`
- `className`
- `id`

Остальное складываем в `props`.

```tsx
  const inputId = id || label?.toLowerCase().replace(/\s+/g, '-');
```
Создаём id для input.

Логика:

- если `id` уже передали, используем его
- если нет, пробуем сделать id из label

Например:

`"User Name"` -> `"user-name"`

```tsx
  return (
    <div className="flex flex-col gap-1">
```
Оборачиваем всё в контейнер, где элементы идут столбиком.

```tsx
      {label && (
        <label htmlFor={inputId} className="text-sm font-semibold text-[#2f362d]">
          {label}
        </label>
      )}
```
Если `label` передан, показываем подпись над полем.

`htmlFor={inputId}` связывает label с input.

```tsx
      <input
        id={inputId}
```
Само поле ввода.

```tsx
        className={`
          rounded-lg border bg-white px-3 py-2 text-sm text-[#10120f]
          transition-colors
          placeholder:text-[#7b8577]
          focus:outline-none focus:ring-2 focus:ring-[#b6ff2e] focus:border-[#10120f]
          ${error ? 'border-red-500' : 'border-[#cfd8c6]'}
          ${className}
        `}
```
Здесь задаются стили:

- скругления
- цвет
- отступы
- стили при фокусе
- красная рамка, если есть ошибка
- плюс любые дополнительные классы из `className`

```tsx
        {...props}
      />
```
Передаём внутрь все остальные свойства, например:

- `value`
- `onChange`
- `placeholder`
- `type`
- `disabled`

```tsx
      {error && <span className="text-xs text-red-600">{error}</span>}
```
Если есть ошибка, показываем её под полем.

### Главная мысль

Это обычный `<input>`, но с готовым красивым оформлением и поддержкой ошибок.

---

## `ui/Select.tsx`

Файл: `frontend/src/shared/ui/Select.tsx`

### Что делает файл

Это переиспользуемый `<select>`.

Очень похож на `Input`, только вместо текста пользователь выбирает один из вариантов.

### Код и разбор

```tsx
import type { SelectHTMLAttributes } from 'react';
```
Подключаем тип стандартных HTML-свойств для `<select>`.

```tsx
interface SelectProps extends SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  error?: string;
  options: { value: string; label: string }[];
}
```
Тип пропсов:

- обычные свойства select
- `label`
- `error`
- `options` — список вариантов

```tsx
export function Select({ label, error, options, className = '', id, ...props }: SelectProps) {
```
Создаём компонент `Select`.

```tsx
  const selectId = id || label?.toLowerCase().replace(/\s+/g, '-');
```
Создаём id так же, как в `Input`.

```tsx
  return (
    <div className="flex flex-col gap-1">
```
Общий контейнер.

```tsx
      {label && (
        <label htmlFor={selectId} className="text-sm font-semibold text-[#2f362d]">
          {label}
        </label>
      )}
```
Если есть label, показываем его.

```tsx
      <select
        id={selectId}
```
Сам выпадающий список.

```tsx
        className={`
          rounded-lg border bg-white px-3 py-2 text-sm text-[#10120f]
          transition-colors
          focus:outline-none focus:ring-2 focus:ring-[#b6ff2e] focus:border-[#10120f]
          ${error ? 'border-red-500' : 'border-[#cfd8c6]'}
          ${className}
        `}
```
Стили очень похожи на `Input`.

Если есть ошибка, рамка красная.

```tsx
        {...props}
      >
```
Передаём остальные свойства и открываем `<select>`.

```tsx
        {options.map((opt) => (
          <option key={opt.value} value={opt.value}>
            {opt.label}
          </option>
        ))}
```
Для каждого варианта из массива `options` создаём `<option>`.

Например, если options такие:

```ts
[
  { value: 'frontend', label: 'Frontend' },
  { value: 'backend', label: 'Backend' }
]
```

то пользователь увидит два варианта.

```tsx
      {error && <span className="text-xs text-red-600">{error}</span>}
```
Если есть ошибка, показываем её под select.

### Главная мысль

Это удобный общий компонент для выпадающих списков с одинаковым стилем во всём проекте.

---

## `ui/Spinner.tsx`

Файл: `frontend/src/shared/ui/Spinner.tsx`

### Что делает файл

Показывает индикатор загрузки.

### Код и разбор

```tsx
interface SpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}
```
Компонент принимает:

- размер
- дополнительные CSS-классы

```tsx
const sizeStyles: Record<string, string> = {
  sm: 'h-4 w-4',
  md: 'h-6 w-6',
  lg: 'h-8 w-8',
};
```
Словарь размеров.

То есть:

- `sm` -> маленький
- `md` -> средний
- `lg` -> большой

```tsx
export function Spinner({ size = 'md', className = '' }: SpinnerProps) {
```
Создаём компонент.

По умолчанию размер средний.

```tsx
  return (
    <div
      className={`animate-spin rounded-full border-2 border-[#dce3d5] border-t-[#10120f] ${sizeStyles[size]} ${className}`}
    />
  );
```
Рисуем `div`, который:

- круглый
- имеет рамку
- верхняя часть рамки другого цвета
- крутится через `animate-spin`

Так и получается спиннер.

### Главная мысль

Это просто маленький вращающийся круг для состояний загрузки.

---

## `ui/Button.tsx`

Файл: `frontend/src/shared/ui/Button.tsx`

### Что делает файл

Это универсальная кнопка с вариантами внешнего вида и размерами.

### Код и разбор

```tsx
import type { ButtonHTMLAttributes, ReactNode } from 'react';
```
Подключаем:

- стандартные свойства кнопки
- тип `ReactNode` для содержимого кнопки

```tsx
interface ButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'danger' | 'ghost';
  size?: 'sm' | 'md' | 'lg';
  children: ReactNode;
}
```
Тип пропсов кнопки.

Она принимает:

- обычные HTML-свойства `<button>`
- вариант внешнего вида
- размер
- содержимое внутри

```tsx
const variantStyles: Record<string, string> = {
  primary: 'bg-[#10120f] text-[#b6ff2e] border border-[#10120f] hover:bg-[#242820] focus:ring-[#b6ff2e]',
  secondary: 'bg-white text-[#10120f] border border-[#cfd8c6] hover:border-[#10120f] hover:bg-[#f6faef] focus:ring-[#b6ff2e]',
  danger: 'bg-[#d92d20] text-white border border-[#d92d20] hover:bg-[#b42318] focus:ring-[#f97066]',
  ghost: 'bg-transparent text-[#10120f] border border-transparent hover:bg-[#e9f0e1] focus:ring-[#b6ff2e]',
};
```
Словарь стилей по вариантам:

- `primary` — основная кнопка
- `secondary` — вторичная
- `danger` — опасное действие
- `ghost` — почти прозрачная кнопка

```tsx
const sizeStyles: Record<string, string> = {
  sm: 'px-3 py-1.5 text-sm',
  md: 'px-4 py-2 text-base',
  lg: 'px-6 py-3 text-lg',
};
```
Словарь размеров кнопки.

```tsx
export function Button({
  variant = 'primary',
  size = 'md',
  children,
  className = '',
  disabled,
  ...props
}: ButtonProps) {
```
Создаём кнопку.

По умолчанию:

- вариант `primary`
- размер `md`

```tsx
  return (
    <button
```
Возвращаем обычный HTML `<button>`.

```tsx
      className={`
        inline-flex items-center justify-center rounded-lg text-center font-semibold
        transition-colors focus:outline-none focus:ring-2 focus:ring-offset-2
        disabled:opacity-50 disabled:cursor-not-allowed
        ${variantStyles[variant]}
        ${sizeStyles[size]}
        ${className}
      `}
```
Собираем итоговые стили:

- базовые стили кнопки
- стили варианта
- стили размера
- дополнительные классы

Если кнопка `disabled`, она станет полупрозрачной и курсор изменится.

```tsx
      disabled={disabled}
      {...props}
    >
      {children}
    </button>
  );
```
Передаём флаг `disabled`, остальные свойства и содержимое кнопки.

### Главная мысль

Это одна общая кнопка на весь проект с разными режимами отображения.

---

## `ui/Badge.tsx`

Файл: `frontend/src/shared/ui/Badge.tsx`

### Что делает файл

Это маленький бейдж для статусов, меток и коротких подписей.

### Код и разбор

```tsx
import type { ReactNode } from 'react';
```
Подключаем тип содержимого.

```tsx
interface BadgeProps {
  children: ReactNode;
  variant?: 'default' | 'primary' | 'success' | 'warning';
  className?: string;
}
```
Бейдж принимает:

- текст или другой контент внутри
- вариант цвета
- дополнительные классы

```tsx
const variantStyles: Record<string, string> = {
  default: 'bg-[#eef3e8] text-[#3f493b] border border-[#dce3d5]',
  primary: 'bg-[#10120f] text-[#b6ff2e] border border-[#10120f]',
  success: 'bg-[#e6ffd0] text-[#245900] border border-[#b6ff2e]',
  warning: 'bg-[#fff4cc] text-[#6a4a00] border border-[#f2c94c]',
};
```
Словарь цветов для разных видов бейджа.

```tsx
export function Badge({ children, variant = 'default', className = '' }: BadgeProps) {
```
Создаём компонент.

```tsx
  return (
    <span className={`inline-flex items-center rounded-full px-2.5 py-0.5 text-xs font-medium ${variantStyles[variant]} ${className}`}>
      {children}
    </span>
  );
```
Рисуем `<span>` с круглыми краями и нужными цветами.

### Главная мысль

Это компактная цветная метка, например для статуса или роли.

---

## `ui/Card.tsx`

Файл: `frontend/src/shared/ui/Card.tsx`

### Что делает файл

Это контейнер-карточка для визуального группирования контента.

### Код и разбор

```tsx
import type { ReactNode } from 'react';
```
Подключаем тип содержимого.

```tsx
interface CardProps {
  children: ReactNode;
  className?: string;
  onClick?: () => void;
}
```
Карточка принимает:

- внутреннее содержимое
- дополнительные классы
- необязательный обработчик клика

```tsx
export function Card({ children, className = '', onClick }: CardProps) {
```
Создаём компонент карточки.

```tsx
  return (
    <div
```
Основа карточки — обычный `<div>`.

```tsx
      className={`field-surface rounded-lg p-4 ${onClick ? 'cursor-pointer hover:border-[#10120f] hover:shadow-[0_10px_30px_rgba(16,18,15,0.10)] transition-all' : ''} ${className}`}
```
Здесь задаются:

- базовые стили карточки
- скругление
- внутренние отступы
- если есть `onClick`, карточка становится "кликабельной" визуально

То есть:

- появляется `cursor-pointer`
- ховер-эффект
- тень

```tsx
      onClick={onClick}
    >
      {children}
    </div>
  );
```
Передаём обработчик клика и показываем содержимое внутри.

### Главная мысль

Это универсальный визуальный блок для контента.

---

## `ui/index.ts`

Файл: `frontend/src/shared/ui/index.ts`

### Код

```ts
export { Button } from './Button';
export { Input } from './Input';
export { Select } from './Select';
export { Card } from './Card';
export { Badge } from './Badge';
export { Spinner } from './Spinner';
```

### Что делает файл

Это "точка входа" для UI-компонентов.

Она позволяет импортировать компоненты удобнее.

Вместо:

```ts
import { Button } from '@/shared/ui/Button';
import { Input } from '@/shared/ui/Input';
```

можно в некоторых местах импортировать из одного места.

### Главная мысль

Этот файл ничего не рисует и ничего не считает.
Он просто переэкспортирует компоненты.

---

## Как всё в `shared` работает вместе

Если совсем просто:

1. `api/client.ts` помогает всей программе общаться с сервером
2. `ui/*.tsx` дают одинаковые готовые визуальные элементы
3. `ui/index.ts` делает импорты удобнее

### Пример живого сценария

Допустим, есть форма логина.

Она может использовать:

- `Input` для email
- `Input` для пароля
- `Button` для кнопки входа
- `Spinner` во время загрузки

А когда пользователь нажимает кнопку:

- код вызывает `userApi.login(...)`
- `userApi` внутри использует `shared/api/client.ts`

То есть:

- `shared/ui` отвечает за внешний вид
- `shared/api` отвечает за запросы к серверу

---

## Самая короткая версия

- `shared/api/client.ts` — единый клиент для всех запросов к серверу
- `shared/ui/*` — набор общих маленьких UI-компонентов
- `shared/ui/index.ts` — файл для удобного экспорта этих компонентов

Если хочешь, следующим шагом я могу сделать такой же файл для `frontend/src/pages`. 
