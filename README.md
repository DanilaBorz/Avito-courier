# Сервис Courier (Avito Go Course)

Микросервис на Go для управления курьерами: HTTP-сервер, роутинг, корректное завершение, PostgreSQL в Docker и миграции через **goose**. Есть `curl`-примеры и smoke-скрипт.

---

## Быстрый старт
   ```bash
   make generate
   make run   
   ``` 
- make generate - генерируем моки
- make run - запускаем наш сервис курьеров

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
Расчёт дедлайна доставки по типу транспорта через фабрику.  
Хранение связок **courier ↔ order** в отдельной таблице **delivery**. 
Поддержаны:
- `GET /ping` — проверка живости,
- `HEAD /healthcheck` — health-probe,
- `POST /courier` — создать курьера,
- `PUT /courier` — частичное обновление,
- `GET /courier/{id}` — получить по id,
- `GET /couriers` — список.
- `POST /delivery/assign` — назначить курьера на заказ,
- `POST /delivery/unassign` — снять курьера с заказа.

Корректное завершение по `SIGINT/SIGTERM`. Конфигурация через `.env` + флаг `--port`.

---

## Архитектура

```
cmd/service-courier/main.go
      ↓
httpapi (Handlers, DTO, Router)
      ↓
service (бизнес-логика, usecase: CouriersUsecase, DeliveryUsecase,
        фабрика DeliveryFactory)
      ↓
storage (courier repo, delivery repo) → PostgreSQL
      ↘
   apperr (единые ошибки), domain (чистые модели)
```

Ключевые принципы:
- **Handlers тонкие** — только парсинг, валидация DTO и маппинг ошибок.
- **Service** работает через интерфейс репозитория, оборачивает неожиданные ошибки контекстом.
- **DeliveryFactory** отвечает за расчёт deadline по типу транспорта.
- **Repository** переводит PG‑ошибки в `apperr` (`ErrNotFound`, `ErrConflict`).
- **domain** — без json‑тегов, не знает про БД/HTTP.
- **.env не обязателен** — если нет, сервис стартует с дефолтами/флагами.

## Структура проекта

```
internal/
  apperr/           # ErrValidation / ErrNotFound / ErrConflict
  domain/           # Courier, Delivery (чистые модели)
  httpapi/          # DTO, Handlers, Router
    dto.go
    couriers.go
    deliveries.go
  service/          # бизнес-логика, интерфейсы usecase + фабрика
    courier.go
    delivery.go
    delivery_factory.go
  storage/
    db/             # Open pool, ping retry
    courier/        # repo для couriers (pgx)
    delivery/       # repo для delivery (pgx + транзакции)
migrations/         # goose миграции
pkg/config/         # env + flags → Config
scripts/            # smoke-тест
cmd/service-courier/
  main.go           # запуск сервера
docker-compose.yml
```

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
make migrate-status
make migrate-up
make migrate-down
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
    "status": "available",
    "transport_type": "scooter"
  }'
# 201 Created (JSON включает id, created_at, updated_at)
```

### Частичный апдейт — `PUT /courier`
```bash
# можно отправлять только нужные поля
curl -i -X PUT "http://localhost:9000/courier"   -H "Content-Type: application/json"   -d '{
    "id": 31,
    "name": "Антоша абобус",
    "status": "busy",
    "transport_type": "on_foot"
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
### Назначить курьера на заказ — POST /delivery/assign
```bash
curl -i -X POST "http://localhost:9000/delivery/assign" \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c"
  }'
# 200 OK
# {
#   "courier_id": 5,
#   "order_id": "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c",
#   "transport_type": "scooter",
#   "delivery_deadline": "2025-08-06T13:15:00Z"
# }
```

### Снять курьера с заказа — POST /delivery/unassign
```bash
curl -i -X POST "http://localhost:9000/delivery/unassign" \
  -H "Content-Type: application/json" \
  -d '{
    "order_id": "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c"
  }'
# 200 OK
# {
#   "order_id": "8e6f9097-7c2e-4d84-ba28-0f3b5521a09c",
#   "status": "unassigned",
#   "courier_id": 5
# }
```

---

## Обработка ошибок и коды ответов

Сервис использует единый словарь ошибок `internal/apperr`:

| app-ошибка              | Где возникает                  | HTTP-код | Пример текста |
|-------------------------|--------------------------------|---------:|---------------|
| `ErrValidation`         | service/httpapi (валидация)    | 400      | `validation failed` / `invalid id` |
| `ErrNotFound`           | storage (pgx.ErrNoRows)        | 404      | `Not Found` |
| `ErrConflict`           | storage (unique violation)     | 409      | `phone already exists`/ `no available couriers` |
| любая другая ошибка     | любой слой                     | 500      | `create failed` / `update failed` / `assign failed` |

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
