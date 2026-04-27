# Weather Users API

REST API на Go + PostgreSQL с поддержкой soft delete, восстановления аккаунта и корректной уникальности email для активных пользователей.

## Что реализовано по задаче auth

- soft delete через `deleted_at = NOW()`
- во всех обычных выборках используются только активные пользователи (`deleted_at IS NULL`)
- partial unique index на email только для активных записей
- регистрация удалённого email не создаёт нового пользователя, а возвращает ошибку для restore-флоу
- login и refresh запрещены для soft-deleted пользователей
- restore пользователя доступен 15 минут после удаления
- restore для admin доступен без ограничения по времени

## Технологии

- Go 1.22
- PostgreSQL (pgx/v5)
- Chi v5
- Zap
- Docker Compose

## Архитектура

Проект построен в стиле hexagonal architecture.

- `internal/domain` — модели и контракты (интерфейсы)
- `internal/repository/postgres` — SQL-реализация репозиториев
- `internal/service` — бизнес-правила
- `internal/handler` — HTTP слой
- `migrations` — SQL-миграции

Основные auth-контракты:

- `UserRepository`
  - `GetByEmail`
  - `GetByEmailWithDeleted`
  - `Delete`
  - `Restore`
- `AuthService`
  - `Register`
  - `Login`
  - `Refresh`
  - `RestoreUser(ctx context.Context, userID string, isAdmin bool) error`

## Миграции для email uniqueness

Ключевая миграция: `migrations/002_auth_soft_delete_restore.sql`.

Она:

- добавляет `password_hash` и `role`
- удаляет старый глобальный `UNIQUE(email)`
- создаёт partial unique index:

```sql
CREATE UNIQUE INDEX IF NOT EXISTS users_email_unique_active
    ON users (email)
    WHERE deleted_at IS NULL;
```

## SQL паттерны

Soft delete:

```sql
UPDATE users
SET deleted_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;
```

Restore:

```sql
UPDATE users
SET deleted_at = NULL, updated_at = NOW()
WHERE id = $1 AND deleted_at IS NOT NULL;
```

Выборка активного пользователя:

```sql
SELECT id, name, email, password_hash, role, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL;
```

## Поведение auth

`Register`:

- если email не найден, создаётся новый пользователь
- если email уже существует и пользователь активен, возвращается `ErrAlreadyExists`
- если email существует у удалённого пользователя, возвращается `ErrAccountRestoreRequired`

`Login`:

- если пользователь удалён, возвращается `ErrAccountDeleted`
- если пароль неверный, `ErrInvalidCredentials`
- иначе выдаётся пара токенов

`Refresh`:

- при валидном refresh token выполняется повторная проверка пользователя в БД
- если пользователь удалён, refresh запрещается с `ErrAccountDeleted`

`RestoreUser`:

- для обычного пользователя лимит восстановления 15 минут
- для admin восстановление возможно в любое время

HTTP auth endpoints:

- `POST /auth/register`
- `POST /auth/login`
- `POST /auth/refresh`
- `POST /auth/restore`

Доступ к маршрутам `/users/*` требует `Authorization: Bearer <access_token>`.
Обычный пользователь может работать только со своим `user_id` в пути, роль `admin` может работать с любым.

## Edge cases

- race condition при `Register` закрывается на уровне БД partial unique index
- двойное удаление даёт `RowsAffected = 0`, возвращается not found
- логин удалённого пользователя всегда блокируется
- повторное использование email технически разрешено БД, но бизнес-логика ведёт в restore-флоу

## Swagger и документация API

OpenAPI:

- `docs/openapi.yaml`

Swagger UI:

- `http://localhost:8080/swagger`
- `http://localhost:8080/swagger/openapi.yaml`

## Быстрый старт

```bash
cp .env.example .env
make migrate-up
make run
```

Проверка:

```bash
curl http://localhost:8080/health
```

## Основные команды

```bash
make run
make build
make test
make lint
make migrate-up
make docker-up
make docker-down
```
