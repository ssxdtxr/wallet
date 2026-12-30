# Wallet

Учебный сервис на Go: счета и переводы между ними.
Перевод выполняется в одной транзакции, а баланс не может стать отрицательным.

**Стек:** Go, Gin, PostgreSQL, pgx, goose, Docker Compose.

## Что нужно установить

- Go 1.27+
- Docker
- goose: `brew install goose`

## Запуск

```bash
cp .env.example .env   # настройки
make db-up             # запустить базу
make migrate-up        # создать таблицы
make run               # запустить сервер
```

Сервер откроется на http://localhost:8080.

## Тестовые данные

После миграции таблица пустая. Добавить два счёта:

```bash
docker compose exec db psql -U wallet -c "INSERT INTO accounts (owner, balance) VALUES ('Egor', 100), ('Liza', 60);"
```

## API

| Метод | Путь | Что делает |
|---|---|---|
| GET | `/health` | проверка, что сервер работает |
| GET | `/api/accounts/:id` | получить счёт |
| POST | `/api/transfers` | перевести деньги |

Пример перевода:

```bash
curl -i -X POST http://localhost:8080/api/transfers \
  -d '{"from_id": 1, "to_id": 2, "amount": 30}'
```

## Структура

```text
cmd/api               точка входа
internal/config       настройки
internal/domain       сущности и ошибки
internal/repository   работа с базой
internal/service      бизнес-логика
internal/handler      HTTP
migrations            миграции базы
```