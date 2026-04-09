# URL Shortener

Сервис сокращения ссылок на Go.

- создание короткой ссылки длиной 10 символов;
- хранение одной сокращенной ссылки на один оригинальный URL;
- HTTP API для создания и использования коротких ссылок;
- две реализации хранилища:
  - `memory`
  - `postgres`

## Что уже реализовано

- HTTP API на Go
- `POST /links` для создания короткой ссылки
- `GET /{code}` для перехода по оригинальной ссылке
- генерация short code длиной 10 символов из алфавита:
  - `a-z`
  - `A-Z`
  - `0-9`
  - `_`
- in-memory storage как встроенный пакет приложения
- PostgreSQL storage
- выбор типа хранилища через параметр запуска
- Dockerfile
- `docker-compose.yml` для запуска приложения вместе с PostgreSQL
- SQL-миграция для таблицы `links`
- дамп `memory`-хранилища по таймеру

## Архитектура

Основные слои:

- `internal/domain` — доменные сущности и ошибки
- `internal/usecase` — бизнес-логика
- `internal/repository/memory` — хранение в памяти
- `internal/repository/postgres` — хранение в PostgreSQL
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
- `MEMORY_DUMP_PATH` — путь к dump-файлу для `memory` storage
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

Перед запуском в режиме `postgres` нужно создать таблицу из файла:

- 001_create_links.sql

## Запуск через Docker

```bash
docker compose up --build
```

Это поднимет:

- приложение
- PostgreSQL

Миграция таблицы применяется при инициализации контейнера PostgreSQL.

## Dump для memory storage

Для локального `memory`-хранилища реализована простая политика:

- при старте:
  - если дамп файл существует, хранилище восстанавливается из него
  - если файла нет, сервис стартует с пустым хранилищем
  - если поврежден, сервис логирует ошибку и стартует с пустым хранилищем
- во время работы:
  - выполняется автодамп по таймеру
- при завершении:
  - выполняется финальный дамп

Формат: JSON

Сохраняется список ссылок, после чего внутренние индексы `byCode` и `byURL` пересобираются при восстановлении.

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

## Что осталось доделать

- unit-тесты
- более строгая валидация URL
