# Git

Я работаю так:

- В `main` напрямую не пушу.
- Под каждую задачу создаю отдельную ветку.
- Названия веток: `feature/...`, `fix/...`, `docs/...`, `refactor/...`
- В один commit кладу одно нормальное законченное изменение.
- Перед commit и push всегда смотрю `git status` и `git diff`.
- Мусор вроде `.DS_Store`, локальных настроек и временных файлов не коммичу.

## Как начинаю задачу

```bash
git checkout main
git pull origin main
git checkout -b feature/<name>
```

## Как пишу commit

Формат такой:

```text
<type>: <short description>
```

Использую:

- `feat`
- `fix`
- `docs`
- `refactor`
- `test`
- `chore`

Примеры:

```text
feat: add user registration endpoint
fix: handle empty phone number
docs: add git workflow
```

Сообщения вроде `update`, `fix`, `misc` не использую.

## Как пушу

Первый раз:

```bash
git push -u origin feature/<name>
```

Потом просто:

```bash
git push
```

## Как делаю merge

Перед merge сначала подтягиваю свежий `main`:

```bash
git checkout main
git pull origin main
git checkout feature/<name>
git rebase main
```

Потом делаю merge через PR.  
Напрямую в `main` не пушу.
