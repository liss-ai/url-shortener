# URL Shortener

Сервис сокращения ссылок на Go.

- создание короткой ссылки длиной 10 символов;
- хранение одной сокращенной ссылки на один оригинальный URL;
- HTTP API для создания и использования коротких ссылок;
- две реализации хранилища:
  - `memory`
  - `postgres`
- возможность подключения Redis поверх PostgreSQL
- выбор типа хранилища через параметр запуска
- unit-тесты


## Архитектура

Основные слои:

- `internal/domain` — доменные сущности и ошибки
- `internal/usecase` — бизнес-логика
- `internal/repository/memory` — хранение в памяти
- `internal/repository/postgres` — хранение в PostgreSQL
- `internal/repository/cached` — обертка `PostgreSQL + Redis cache`
- `internal/cache/redis` — адаптер к Redis
- `internal/delivery/http` — HTTP ручки и маршруты
- `internal/config` — конфигурация приложения
- `pkg/shortcode` — генерация коротких кодов

## API

### POST /links

Создает короткую ссылку для оригинального URL.

Request:

```json
{
  "url": "https://example.com"
}
```

Response:

```json
{
  "short_code": "Ab3_defG12"
}
```

### GET /{code}

По short code делает HTTP redirect на оригинальный URL.

Пример:

```text
GET /Ab3_defG12
```

Ответ:

- `302 Found`
- заголовок `Location: <original_url>`

## Конфигурация

Поддерживаются переменные окружения:

- `HTTP_ADDR` — адрес HTTP-сервера, по умолчанию `:8080`
- `STORAGE_TYPE` — тип хранилища:
  - `memory`
  - `postgres`
- `POSTGRES_DSN` — DSN для PostgreSQL
- `REDIS_ENABLED` — включает Redis поверх PostgreSQL
- `REDIS_ADDR` — адрес Redis, по умолчанию `localhost:6379`
- `REDIS_PASSWORD` — пароль Redis
- `REDIS_DB` — номер Redis бд
- `REDIS_TTL` — TTL для кэш-записей, по умолчанию `1h`
- `MEMORY_DUMP_PATH` — путь к дамп-файлу для `memory` storage
- `MEMORY_DUMP_INTERVAL` — интервал автодампа для `memory`, по умолчанию `30s`

## Запуск без Docker

### Memory

```bash
STORAGE_TYPE=memory \
MEMORY_DUMP_PATH=./data/memory-dump.json \
MEMORY_DUMP_INTERVAL=30s \
go run ./cmd/urlshortener
```

### Postgres

```bash
STORAGE_TYPE=postgres \
POSTGRES_DSN='postgres://postgres:postgres@localhost:5432/urlshorter?sslmode=disable' \
go run ./cmd/urlshortener
```

### Postgres + Redis cache

```bash
STORAGE_TYPE=postgres \
POSTGRES_DSN='postgres://postgres:postgres@localhost:5432/urlshorter?sslmode=disable' \
REDIS_ENABLED=true \
REDIS_ADDR=localhost:6379 \
go run ./cmd/urlshortener
```

Перед запуском в режиме `postgres` нужно создать таблицу из файла `migrations/001_create_links.sql`.

## Запуск через Docker

```bash
docker compose up --build
```

Это поднимет:

- приложение
- PostgreSQL
- Redis

Миграция таблицы применяется при инициализации контейнера PostgreSQL.

## Как используется Redis

Redis работает как кэш поверх PostgreSQL:

- при `GET /{code}`:
  - сначала ищем запись в Redis
  - если нашли, сразу возвращаем результат
  - если не нашли, идем в PostgreSQL
  - после чтения прогреваем Redis
- при записи:
  - сначала пишем в PostgreSQL
  - затем кладем в Redis только пару `short_code -> original_url`

PostgreSQL остается `source of truth`.

## Dump для memory storage

Для локального `memory`-хранилища реализована простая политика:

- при старте:
  - если дамп-файл существует, хранилище восстанавливается из него
  - если файла нет, сервис стартует с пустым хранилищем
  - если дамп поврежден, сервис логирует ошибку и стартует с пустым хранилищем
- во время работы:
  - выполняется автодамп по таймеру
- при завершении:
  - выполняется финальный дамп

Формат: JSON

В дамп сохраняется список ссылок, после чего внутренние индексы `byCode` и `byURL` пересобираются при восстановлении.

## Пример проверки

Создание короткой ссылки:

```bash
curl -X POST http://localhost:8080/links \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com"}'
```

Переход по короткой ссылке:

```bash
curl -i http://localhost:8080/<short_code>
```

## Проверка тестов

```bash
go test ./...
```
