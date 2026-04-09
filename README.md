# URL Shortener

Сервис сокращения ссылок на Go.

Проект реализует тестовое задание:

- создает короткую ссылку длиной 10 символов;
- хранит только одну короткую ссылку для одного исходного URL;
- поддерживает два варианта хранилища:
  - `memory`
  - `postgres`
- позволяет дополнительно включить Redis как кэш поверх PostgreSQL;
- запускается в контейнере Docker;
- покрыт модульными и интеграционными тестами.

## Что реализовано

- `POST /links` для создания короткой ссылки;
- `GET /{code}` для перехода по исходной ссылке;
- генерация кода длиной 10 символов из алфавита:
  - `a-z`
  - `A-Z`
  - `0-9`
  - `_`
- встроенное хранилище в памяти приложения;
- хранилище на PostgreSQL;
- кэш на Redis поверх PostgreSQL;
- выбор хранилища при запуске сервиса;
- дампы для локального хранилища в памяти;
- модульные тесты;
- интеграционные тесты для PostgreSQL и Redis.

## Архитектура

Основные слои:

- `internal/domain` — сущности и ошибки предметной области;
- `internal/usecase` — бизнес-логика;
- `internal/repository/memory` — хранение в памяти;
- `internal/repository/postgres` — хранение в PostgreSQL;
- `internal/repository/cached` — обертка над основным хранилищем с использованием Redis;
- `internal/cache/redis` — работа с Redis;
- `internal/delivery/http` — HTTP-обработчики и маршруты;
- `internal/config` — конфигурация;
- `pkg/shortcode` — генерация коротких кодов.

## HTTP API

### POST /links

Создает короткую ссылку для исходного URL.

Пример запроса:

```json
{
  "url": "https://example.com"
}
```

Пример ответа:

```json
{
  "short_code": "Ab3_defG12"
}
```

### GET /{code}

По короткому коду выполняет перенаправление на исходный URL.

Пример:

```text
GET /Ab3_defG12
```

Ответ:

- `302 Found`
- заголовок `Location: <исходный_url>`

Примечание:

В формулировке задания сказано, что `GET` должен возвращать исходный URL. В данной реализации выбран вариант с перенаправлением, потому что он ближе к поведению реального сервиса сокращения ссылок.

## Параметры запуска

Поддерживаются переменные окружения:

- `HTTP_ADDR` — адрес HTTP-сервера, по умолчанию `:8080`;
- `STORAGE_TYPE` — тип хранилища:
  - `memory`
  - `postgres`
- `POSTGRES_DSN` — строка подключения к PostgreSQL;
- `REDIS_ENABLED` — включает Redis поверх PostgreSQL;
- `REDIS_ADDR` — адрес Redis, по умолчанию `localhost:6379`;
- `REDIS_PASSWORD` — пароль Redis;
- `REDIS_DB` — номер базы Redis;
- `REDIS_TTL` — время жизни записи в Redis, по умолчанию `1h`;
- `MEMORY_DUMP_PATH` — путь к файлу дампа для хранилища в памяти;
- `MEMORY_DUMP_INTERVAL` — интервал автоматического сохранения дампа, по умолчанию `30s`.

## Запуск без Docker

### Хранилище в памяти

```bash
STORAGE_TYPE=memory \
MEMORY_DUMP_PATH=./data/memory-dump.json \
MEMORY_DUMP_INTERVAL=30s \
go run ./cmd/urlshortener
```

### PostgreSQL

```bash
STORAGE_TYPE=postgres \
POSTGRES_DSN='postgres://postgres:postgres@localhost:5432/urlshorter?sslmode=disable' \
go run ./cmd/urlshortener
```

### PostgreSQL с Redis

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

Будут подняты:

- приложение;
- PostgreSQL;
- Redis.

Миграция таблицы применяется при первом запуске PostgreSQL.

## Как используется Redis

Redis работает как кэш поверх PostgreSQL:

- при получении ссылки по короткому коду:
  - сначала поиск идет в Redis;
  - если запись найдена, результат возвращается сразу;
  - если запись не найдена, чтение идет из PostgreSQL;
  - после этого запись сохраняется в Redis;
- при создании ссылки:
  - запись сначала сохраняется в PostgreSQL;
  - затем в Redis кладется пара `short_code -> original_url`.

PostgreSQL остается основным хранилищем.

## Дампы для хранилища в памяти

Для локального хранилища в памяти реализована следующая политика:

- при старте:
  - если файл дампа существует, данные восстанавливаются из него;
  - если файла нет, сервис стартует с пустым хранилищем;
  - если файл поврежден, сервис пишет сообщение в журнал и стартует с пустым хранилищем;
- во время работы:
  - выполняется автоматическое сохранение по таймеру;
- при завершении:
  - выполняется финальное сохранение.

Дамп хранится в формате JSON.

В файл сохраняется список ссылок, а внутренние индексы `byCode` и `byURL` пересобираются при восстановлении.

## Ручная проверка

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

Модульные тесты:

```bash
go test ./...
```

Интеграционные тесты:

Сначала нужно поднять зависимости:

```bash
docker compose up -d
```

Затем выполнить:

```bash
go test ./... -tags=integration
```

Если на компьютере запущен локальный PostgreSQL на порту `5432`, его лучше остановить перед запуском интеграционных тестов, чтобы тесты подключались именно к контейнеру Docker.
