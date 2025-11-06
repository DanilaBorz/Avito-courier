# Сервис Courier (Avito Go Course)

Микросервис на Go для управления курьерами: HTTP‑сервер, роутинг, корректное завершение, PostgreSQL в Docker и миграции через **goose**. Включены примеры `curl` и smoke‑тесты.

---

## Содержание
- [Описание](#описание)
- [Структура проекта](#структура-проекта)
- [Требования](#требования)
- [Быстрый старт](#быстрый-старт)
- [Переменные окружения (.env)](#переменные-окружения-env)
- [Docker + PostgreSQL](#docker--postgresql)
- [Миграции (goose)](#миграции-goose)
- [Запуск приложения](#запуск-приложения)
- [API (CRUD примеры)](#api-crud-примеры)
- [Smoke‑тест](#smoke-тест)
- [Makefile команды](#makefile-команды)
- [Полезное](#полезное)

---

## Описание
Сервис поднимает HTTP‑сервер на Go и предоставляет CRUD‑эндпойнты для сущности **курьер**. База — PostgreSQL в Docker, схема управляется миграциями **pressly/goose**. Поддержаны:
- `GET /ping` — проверка живости,
- `HEAD /healthcheck` — health‑probe,
- `POST /courier` — создать курьера,
- `PUT /courier` — обновить курьера,
- `GET /courier/{id}` — получить по id,
- `GET /couriers` — список.

Корректное завершение по `SIGINT/SIGTERM`, конфиг через `.env` + флаги запуска (`--port`).

---

## Структура проекта

```
.
├── cmd/
│   └── service-courier/
│       └── main.go                 # входная точка: сервер, graceful shutdown
├── internal/
│   ├── httpapi/
│   │   ├── handlers.go             # ping/healthcheck
│   │   ├── couriers.go             # обработчики CRUD курьеров
│   │   └── router.go               # сборка маршрутов (ServeMux)
│   ├── storage/
│   │   └── postgres.go             # подключение к БД, репозиторий
│   └── domain/
│       └── courier.go              # модель (структура) курьера
├── pkg/
│   └── config/
│       └── config.go               # загрузка конфигурации и PGURL (DSN)
├── migrations/
│   └── 0001_init.sql               # начальная схема + триггер updated_at
├── scripts/
│   └── crud-smoke.sh               # smoke‑скрипт проверки CRUD
├── docker-compose.yml              # сервис с postgres:15
├── .env                            # переменные окружения (app + db)
├── Makefile                        # удобные команды для goose
└── README.md
```

---

## Требования
- Go **1.25+**
- Docker Engine + **docker compose**
- Установленная утилита миграций **goose**:
  ```bash
  go install github.com/pressly/goose/v3/cmd/goose@latest
  ```

---

## Быстрый старт

1) Скопируйте пример `.env`, при необходимости отредактируйте:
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

2) Поднимите PostgreSQL в Docker:
```bash
docker compose up -d
```

3) Примените миграции:
```bash
make migrate-up
# проверить статус
make migrate-status
```

4) Запустите сервис:
```bash
go run ./cmd/service-courier --port 9000
# или PORT из .env, флагом можно переопределить
```

---

## Docker + PostgreSQL

Файл `docker-compose.yml` читает учетные данные из `.env` и поднимает контейнер с проброшенным портом `5432`:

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

Полезные команды:
```bash
docker compose up -d
docker compose down            # остановить
docker ps                      # проверить статус
docker logs -f my-postgres     # логи
```

Проверка доступа к БД из контейнера:
```bash
docker exec -it my-postgres psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "\dt"
```

---

## Миграции (goose)

Миграции лежат в `./migrations`. База версионируется автоматически.

Команды (через Makefile):
```bash
make migrate-status    # статус применённых миграций
make migrate-up        # применить все новые
make migrate-down      # откатить на 1 версию
make migrate-create name=add_index_on_phone  # создать шаблон sql
```

Внутри используется DSN (PGURL), собираемый приложением из `.env`:
```
postgres://DB_USER:DB_PASSWORD@DB_HOST:DB_PORT/DB_NAME?sslmode=DB_SSLMODE
```

---

## Запуск приложения

```bash
# стандартно с портом из .env
go run ./cmd/service-courier

# переопределить порт флагом
go run ./cmd/service-courier --port 8080
```

Приложение выводит в stdout:
- `listening on :PORT` — сервер поднят,
- `Shutting down service-courier` — корректное завершение по сигналу.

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
curl -i -X POST "http://localhost:9000/courier" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Антон",
    "phone": "+79990000011",
    "status": "available"
  }'
# 201 Created, JSON включает выданный id
```

Ошибки:
- `400 Bad Request` — невалидный JSON/валидация,
- `409 Conflict` — телефон уже существует (уникальный индекс).

### Обновить курьера — `PUT /courier`
```bash
curl -i -X PUT "http://localhost:9000/courier" \
  -H "Content-Type: application/json" \
  -d '{
    "id": 31,
    "name": "Антоша абобус",
    "phone": "+79991230011",
    "status": "busy"
  }'
# 200 OK при успехе
```

Ошибки:
- `400 Bad Request` — валидация (пустые поля(все кроме id)/некорректный формат номера/айди неверный),
- `404 Not Found` — курьер не найден,
- `409 Conflict` — телефон занят другим курьером.

### Получить по id — `GET /courier/{id}`
```bash
curl -i "http://localhost:9000/courier/31"
# 200 OK + JSON или 404/400 для несуществующего/невалидного id
```

### Получить список — `GET /couriers`
```bash
curl -i "http://localhost:9000/couriers"
# 200 OK + JSON‑массив
```

---

## Smoke‑тест

✅ Запуск по умолчанию (порт 9000)
```bash
./scripts/crud-smoke.sh
```

Скрипт будет использовать значение:
```bash
BASE=${BASE:-http://localhost:9000}
```
---

Если переменная BASE не задана — берётся http://localhost:9000.

---

🔥 Запуск с другим портом

Если приложение запущено, например, на 8081:

можно указать BASE двумя способами:

Вариант 1: через переменную среды
```bash
BASE=http://localhost:8081 ./scripts/crud-smoke.sh
```
---
Вариант 2: через флаг -b
```bash
./scripts/crud-smoke.sh -b http://localhost:8081
```
🧪 Ожидаемый результат

Скрипт должен вывести:

успешные ответы 200, 201, 204

ошибки: 400 validation failed, 404 Not Found, 409 phone already exists

вывод созданных и обновлённых курьеров

---

## Makefile команды

```Makefile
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

## Полезное

- **Завершение**: сервер останавливается через `srv.Shutdown(ctx)` по `SIGINT/SIGTERM`, давая времени активным запросам завершиться.
- **Логи**: пишутся в `stdout` (`log.SetOutput(os.Stdout)`).
- **DSN / PGURL**: приложение собирает строку подключения (`PGURL`) из `.env` и передаёт её в `pgxpool`.

---