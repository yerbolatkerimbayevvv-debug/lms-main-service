# LMS Main Service

Основной сервис LMS-системы BITLAB ACADEMY (Sprint 1). Отвечает за курсы, главы и уроки.

## Стек

- Go, Gin
- GORM + PostgreSQL
- Goose (миграции, запускаются автоматически при старте)
- logrus
- Swagger (swaggo)
- Testify + Mockery
- Docker, Docker Compose

## Запуск

Нужен только Docker.

```bash
docker compose up -d
```

Compose скачает образ `yerbolatkerimbayev/lms-main-service` с Docker Hub, поднимет PostgreSQL,
применит миграции и заполнит базу данными (3 курса, 9 глав, 21 урок).

- API: http://localhost:8080/api/v1
- Swagger: http://localhost:8080/swagger/index.html
- Health check: http://localhost:8080/health

Собрать образ из исходников:

```bash
docker compose up -d --build
```

### Локально без Docker для сервиса

```bash
docker compose up -d postgres
go run ./cmd/app
```

Настройки берутся из переменных окружения, значения по умолчанию есть в `.env.example`.

## API

| Метод  | URL                           | Описание                |
|--------|-------------------------------|-------------------------|
| GET    | /api/v1/courses               | список курсов           |
| GET    | /api/v1/courses/{id}          | курс по id              |
| POST   | /api/v1/courses               | создать курс            |
| PUT    | /api/v1/courses/{id}          | изменить курс           |
| DELETE | /api/v1/courses/{id}          | удалить курс            |
| GET    | /api/v1/courses/{id}/chapters | главы курса             |
| GET    | /api/v1/chapters              | список глав             |
| GET    | /api/v1/chapters/{id}         | глава по id             |
| POST   | /api/v1/chapters              | создать главу           |
| PUT    | /api/v1/chapters/{id}         | изменить главу          |
| DELETE | /api/v1/chapters/{id}         | удалить главу           |
| GET    | /api/v1/chapters/{id}/lessons | уроки главы             |
| GET    | /api/v1/lessons               | список уроков           |
| GET    | /api/v1/lessons/{id}          | урок по id              |
| POST   | /api/v1/lessons               | создать урок            |
| PUT    | /api/v1/lessons/{id}          | изменить урок           |
| DELETE | /api/v1/lessons/{id}          | удалить урок            |

Все ошибки возвращаются в одном формате:

```json
{
  "status": 404,
  "error": "Not Found",
  "message": "course with id 15 not found",
  "path": "/api/v1/courses/15",
  "timestamp": "2026-11-26T09:41:12.512Z"
}
```

- `400` - неправильный id или тело запроса
- `404` - курс / глава / урок не найдены
- `500` - все остальные ошибки

## Структура проекта

```
cmd/app            - точка входа
internal/config    - конфиг из env
internal/database  - подключение к БД и запуск миграций
internal/model     - сущности GORM
internal/dto       - DTO запросов/ответов и маппинг Entity <-> DTO
internal/repository- работа с БД
internal/service   - бизнес-логика
internal/handler   - хендлеры Gin
internal/middleware- обработка ошибок, логирование запросов
internal/router    - роуты
migrations         - миграции Goose (схема + данные)
docs               - Swagger (генерируется)
```

Запрос проходит так: `Handler -> Service -> Repository -> DB` и обратно через DTO в JSON.

## Миграции

Миграции лежат в `migrations/` и встроены в бинарник через `embed`, при старте приложения выполняется `goose up`.
Вручную их можно запустить через CLI:

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir migrations postgres "host=localhost port=5432 user=postgres password=postgres dbname=lms_db sslmode=disable" up
```

Новая миграция:

```bash
goose -dir migrations -s create add_something sql
```

## Логирование

Используется logrus, уровень задается через `LOG_LEVEL`.

- `INFO` - общие действия ("Creating new lesson", "Updating course"), все POST/PUT/DELETE запросы
- `DEBUG` - детали созданного/измененного объекта
- `ERROR` - ошибки

## Тесты

```bash
go test ./... -cover
```

Сервисы тестируются с моками репозиториев, хендлеры - с моками сервисов. Моки генерируются Mockery (конфиг в `.mockery.yaml`):

```bash
go run github.com/vektra/mockery/v2@latest
```

## Swagger

После изменения аннотаций документацию нужно перегенерировать:

```bash
go run github.com/swaggo/swag/cmd/swag@latest init -g cmd/app/main.go -o docs --parseInternal
```
