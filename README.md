# Сервис Courier (Avito Go Course)

Микросервис на Go для управления курьерами: HTTP-сервер, роутинг, корректное завершение, PostgreSQL в Docker и миграции через **goose**. Есть `curl`-примеры и smoke-скрипт.

---

## Содержание
- [Описание](#описание)
- [Архитектура](#архитектура)
- [Структура проекта](#структура-проекта)
- [Требования](#требования)
- [Быстрый старт](#быстрый-старт)
- [Переменные окружения](#переменные-окружения)
- [Docker + PostgreSQL](#docker--postgresql)
- [Миграции (goose)](#миграции-goose)
- [Запуск приложения](#запуск-приложения)
- [API (CRUD примеры)](#api-crud-примеры)
- [Обработка ошибок и коды ответов](#обработка-ошибок-и-коды-ответов)
- [Smoke-тест](#smoke-тест)
- [Makefile команды](#makefile-команды)

---

## Описание
Сервис поднимает HTTP-сервер на Go и предоставляет CRUD-эндпоинты для сущности **курьер**.  
База — PostgreSQL (Docker), схема — миграции **goose**.  
Поддержаны:
- `GET /ping` — проверка живости,
- `HEAD /healthcheck` — health-probe,
- `POST /courier` — создать курьера,
- `PUT /courier` — частичное обновление,
- `GET /courier/{id}` — получить по id,
- `GET /couriers` — список.

Корректное завершение по `SIGINT/SIGTERM`. Конфигурация через `.env` + флаг `--port`.

---

## Архитектура

Слои и зависимости выстроены по принципам **Low Coupling / High Cohesion** и **SOLID**.

```
          +-------------------+
          |    cmd/main.go    |  ← точка входа (DI: repo → service → http)
          +---------+---------+
                    |
   +----------------+----------------+
   |                                 |
+--v-----+                     +-----v--+
| httpapi|                     | storage|  ← инфраструктура (PostgreSQL/pgx)
+--+-----+                     +-----+--+
   |                                 |
   |       +----------------+        |
   +------->    service     <--------+
           +--------+-------+
                    |
                 +--v--+
                 |domain|    ← бизнес-модель
                 +--+---+
                    |
                 +--v--+
                 |apperr|    ← единый словарь ошибок (ErrValidation/ErrNotFound/ErrConflict)
                 +-----+
```

- `httpapi` знает только про интерфейс сервиса и про `apperr` (маппит на HTTP-коды).
- `service` содержит бизнес-правила, валидирует вход и работает **через интерфейс** репозитория.
- `storage` — реализация репозитория для PostgreSQL; маппит ошибки БД в `apperr`.
- `domain` — чистая модель.
- `apperr` — общий пакет ошибок, одинаковый для всех слоёв.

---

## Структура проекта

```
.
├── cmd/
│   └── service-courier/
│       └── main.go                 # входная точка: DI, сервер, graceful shutdown
├── internal/
│   ├── apperr/
│   │   └── apperr.go               # ErrValidation / ErrNotFound / ErrConflict
│   ├── domain/
│   │   └── courier.go              # модель курьера
│   ├── httpapi/
│   │   ├── handlers.go             # ping/healthcheck
│   │   ├── couriers.go             # обработчики CRUD (тонкие)
│   │   └── router.go               # сборка маршрутов (ServeMux)
│   ├── service/
│   │   └── courier.go              # интерфейсы + бизнес-логика
│   └── storage/
│       └── postgres.go             # подключение к БД, реализация репозитория (pgx)
├── migrations/
│   └── 0001_init.sql               # схема + unique(phone) + CHECK(status) + updated_at
├── pkg/
│   └── config/
│       └── config.go               # .env + сборка DSN (PGURL)
├── scripts/
│   └── crud-smoke.sh               # smoke-скрипт
├── docker-compose.yml
├── .env
├── Makefile
└── README.md
```

**Контракты на стыках:**

```go
type CourierRepository interface {
    GetCourier(ctx context.Context, id int64) (domain.Courier, error)
    ListCouriers(ctx context.Context) ([]domain.Courier, error)
    CreateCourier(ctx context.Context, c *domain.Courier) error
    UpdateCourierPartial(ctx context.Context, id int64, name, phone, status *string) (*domain.Courier, error)
}
```

- `service` возвращает только `apperr.Err*` для бизнес-валидации; ошибки БД приходят уже переведёнными в `apperr` слоем `storage`.
- `httpapi` маппит `apperr → HTTP-коды` и не импортирует `storage`.

---

## Требования
- Go **1.25+**
- Docker Engine + **docker compose**
- **goose** (миграции):
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

---

## Быстрый старт

1) `.env` (пример):

```env
# Приложение
PORT=9000

# База данных
POSTGRES_USER=myuser
POSTGRES_PASSWORD=mypassword
POSTGRES_HOST=localhost
POSTGRES_DB=test_db
POSTGRES_PORT=5432

# Для Go-приложения
DB_HOST=localhost
DB_PORT=5432
DB_NAME=test_db
DB_USER=myuser
DB_PASSWORD=mypassword
DB_SSLMODE=disable
```

2) Поднять Postgres:
```bash
docker compose up -d
```

3) Применить миграции:
```bash
make migrate-up
make migrate-status
```

4) Запустить сервис:
```bash
go run ./cmd/service-courier --port 9000
# или оставить порт из .env
```

---

## Docker + PostgreSQL

```yaml
services:
  postgres:
    image: postgres:15
    container_name: my-postgres
    environment:
      POSTGRES_USER: ${POSTGRES_USER}
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD}
      POSTGRES_DB: ${POSTGRES_DB}
    volumes:
      - pgdata:/var/lib/postgresql/data
    ports:
      - "${POSTGRES_PORT}:5432"
volumes:
  pgdata:
```

Полезное:
```bash
docker compose up -d
docker compose down
docker ps
docker logs -f my-postgres
docker exec -it my-postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "\dt"
```

---

## Миграции (goose)

```bash
make migrate-status
make migrate-up
make migrate-down
make migrate-create name=add_index_on_phone
```

DSN (PGURL) собирается из `.env`:
```
postgres://DB_USER:DB_PASSWORD@DB_HOST:DB_PORT/DB_NAME?sslmode=DB_SSLMODE
```

---

## Запуск приложения

```bash
go run ./cmd/service-courier              # порт из .env
go run ./cmd/service-courier --port 8080  # переопределить порт флагом
```

Логи:
- `listening on :PORT` — сервер поднят,
- `Shutting down service-courier` — корректное завершение.

---

## API (CRUD примеры)

Базовый URL: `http://localhost:PORT` (по умолчанию `9000`).

### Liveness / Health
```bash
curl -i http://localhost:9000/ping          # 200 OK + {"message":"pong"}
curl -I http://localhost:9000/healthcheck   # 204 No Content
```

### Создать курьера — `POST /courier`
```bash
curl -i -X POST "http://localhost:9000/courier"   -H "Content-Type: application/json"   -d '{
    "name": "Антон",
    "phone": "+79990000011",
    "status": "available"
  }'
# 201 Created (JSON включает id, created_at, updated_at)
```

### Частичный апдейт — `PUT /courier`
```bash
# можно отправлять только нужные поля
curl -i -X PUT "http://localhost:9000/courier"   -H "Content-Type: application/json"   -d '{
    "id": 31,
    "name": "Антоша абобус",
    "status": "busy"
  }'
# 200 OK
```

### Получить по id — `GET /courier/{id}`
```bash
curl -i "http://localhost:9000/courier/31"
# 200 OK + JSON
```

### Список — `GET /couriers`
```bash
curl -i "http://localhost:9000/couriers"
# 200 OK + JSON-массив
```

---

## Обработка ошибок и коды ответов

Сервис использует единый словарь ошибок `internal/apperr`:

| app-ошибка              | Где возникает                  | HTTP-код | Пример текста |
|-------------------------|--------------------------------|---------:|---------------|
| `ErrValidation`         | сервис (валидация входа)       | 400      | `validation failed` / `invalid id` |
| `ErrNotFound`           | storage (pgx.ErrNoRows)        | 404      | `Not Found` |
| `ErrConflict`           | storage (unique violation)     | 409      | `phone already exists` |
| любая другая ошибка     | любой слой                     | 500      | `create failed` / `update failed` |

**Валидация (service):**
- `name`: RU/EN буквы, пробел/дефис, 2–50 символов,
- `phone`: `+7XXXXXXXXXX` или `8XXXXXXXXXX`,
- `status`: `available | busy | paused`,
- `PUT`: хотя бы одно из полей (`name/phone/status`) должно быть передано, иначе 400.

---

## Smoke-тест

Запуск по умолчанию (порт 9000):
```bash
./scripts/crud-smoke.sh
```

Сменить базовый URL:
```bash
BASE=http://localhost:8081 ./scripts/crud-smoke.sh
# или
./scripts/crud-smoke.sh -b http://localhost:8081
```

**Ожидается:**
- успешные ответы `200/201/204`,
- ошибки: `400 validation failed`, `404 Not Found`, `409 phone already exists`,
- вывод созданных/обновлённых курьеров.

---

## Makefile команды

```makefile
include .env

DBURL=postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable

migrate-up:
	@goose -dir ./migrations postgres "$(DBURL)" up

migrate-down:
	@goose -dir ./migrations postgres "$(DBURL)" down

migrate-status:
	@goose -dir ./migrations postgres "$(DBURL)" status

migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=add_table"; exit 1; fi
	@goose -dir ./migrations create "$(name)" sql
```

---
