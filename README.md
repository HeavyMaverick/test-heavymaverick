# Room Booking Service

Сервис бронирования переговорок. Реализован на **Go** с использованием **Gin** и **PostgreSQL**.

## Запуск

```bash
docker-compose up --build
```

Сервис будет доступен на `http://localhost:8080`.

## API

Все эндпоинты доступны на `http://localhost:8080`.

| Метод | Путь | Описание | Роль |
|-------|------|----------|------|
| POST | `/dummyLogin` | Получить тестовый JWT | — |
| POST | `/register` | Регистрация (доп. задание) | — |
| POST | `/login` | Авторизация (доп. задание) | — |
| GET | `/rooms/list` | Список переговорок | admin, user |
| POST | `/rooms/create` | Создать переговорку | admin |
| POST | `/rooms/:roomId/schedule/create` | Создать расписание | admin |
| GET | `/rooms/:roomId/slots/list?date=YYYY-MM-DD` | Доступные слоты | admin, user |
| POST | `/bookings/create` | Создать бронь | user |
| GET | `/bookings/list?page=1&pageSize=20` | Все брони (пагинация) | admin |
| GET | `/bookings/my` | Мои брони | user |
| POST | `/bookings/:bookingId/cancel` | Отменить бронь | user |
| ANY | `/_info` | Health check (200) | — |

### Swagger документация

Интерактивная Swagger-документация доступна по адресу: `http://localhost:8080/swagger/index.html`

### Примеры

```bash
# Получить JWT
curl -X POST http://localhost:8080/dummyLogin \
  -H "Content-Type: application/json" \
  -d '{"role": "admin"}'

# Создать переговорку
curl -X POST http://localhost:8080/rooms/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"name": "Room 1", "capacity": 10}'

# Получить слоты на дату
curl "http://localhost:8080/rooms/<roomId>/slots/list?date=2026-12-15" \
  -H "Authorization: Bearer <token>"

# Создать бронь
curl -X POST http://localhost:8080/bookings/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"slotId": "<slotId>"}'

# Создать бронь с конференц-ссылкой
curl -X POST http://localhost:8080/bookings/create \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"slotId": "<slotId>", "createConferenceLink": true}'
```

## Тесты

```bash
# Юнит-тесты
go test ./... -v

# С покрытием
go test ./... -coverprofile=coverage.out -count=1
go tool cover -func=coverage.out
go tool cover -html=coverage.out -o coverage.html
```

Текущее покрытие: **~52%** (требование: > 40%)

## Архитектура

```
├── cmd/server/main.go          — точка входа
├── internal/
│   ├── config/                 — конфигурация
│   ├── handler/                — HTTP handlers
│   ├── middleware/             — JWT middleware
│   ├── model/                  — модели БД
│   ├── repository/             — слой работы с БД + моки
│   └── service/                — бизнес-логика + Conference мок
├── tests/e2e/                  — e2e тесты
├── docs/                       — Swagger документация
├── docker-compose.yaml
├── Dockerfile
├── Makefile
├── .golangci.yaml              — конфигурация линтера
├── LOAD_TEST.md                — результаты нагрузочного тестирования
└── api.yaml
```

## Принятые решения

### Генерация слотов

Слоты генерируются **лениво** при запросе `GET /rooms/:roomId/slots/list?date=YYYY-MM-DD` на указанную дату. Алгоритм:

1. Берётся расписание переговорки
2. Проверяется, что день недели входит в расписание
3. Генерируются 30-минутные слоты от `startTime` до `endTime`
4. Для каждого слота создаётся **детерминированный UUID** на основе `roomID + start` (SHA-1 хеш через UUID v5)
5. Слоты сохраняются в БД (если ещё не существуют) — это обеспечивает стабильные UUID для бронирования
6. Из результата исключаются слоты с активной бронью

**Почему так:**
- 99.9% запросов — ближайшие 7 дней, поэтому нет смысла хранить слоты на годы вперёд
- Детерминированный UUID гарантирует, что один и тот же слот всегда имеет одинаковый ID
- Ленивое создание экономит ресурсы БД и упрощает поддержку

### Авторизация

- `/dummyLogin` — выдаёт JWT с фиксированными UUID для ролей admin/user
- `/register` + `/login` — полноценная регистрация с bcrypt хешированием паролей
- JWT содержит `user_id` и `role`; `user_id` для брони берётся из токена, а не из тела запроса

### Conference Service (дополнительное задание)

Реализован мок Conference Service (`internal/service/conference_mock.go`).

**Параметр `createConferenceLink`:**
- При `createConferenceLink: true` в запросе `/bookings/create` сервис вызывает Conference Service
- При успешном ответе ссылка сохраняется в `conferenceLink` брони

**Обработка сбоев:**

| Сценарий | Поведение |
|----------|-----------|
| Conference Service недоступен | Бронь создаётся **без** conferenceLink. Ошибка логируется. |
| Таймаут ответа | Бронь создаётся без conferenceLink. Retry не выполняется (в production можно добавить). |
| Ошибка после успешного ответа | Не возникает — ссылка возвращается синхронно, повторный вызов не нужен. |

**Решение:** Бронь **не блокируется** при сбое Conference Service. Это обеспечивает доступность основной функциональности (бронирования) даже при недоступности дополнительного сервиса.

### Обработка ошибок при сбое Conference Service

- Неблокирующий вызов: если Conference Service падает, бронь всё равно создаётся
- В production рекомендуется добавить retry с экспоненциальной задержкой и circuit breaker
- ConferenceLink помечается как nullable в БД

## Дополнительные задания

| Задание | Статус |
|---------|--------|
| Регистрация и авторизация (`/register`, `/login`) | ✅ Реализовано |
| Conference Service мок | ✅ Реализовано с обработкой сбоев |
| Makefile (`make up`, `make seed`) | ✅ Реализовано |
| Swagger-документация | ✅ Реализовано через swaggo |
| Нагрузочное тестирование | ✅ Результаты в `LOAD_TEST.md` |
| Конфигурация линтера | ✅ `.golangci.yaml` |

## Переменные окружения

| Переменная | По умолчанию | Описание |
|-----------|-------------|----------|
| `PORT` | `8080` | Порт сервиса |
| `DB_DSN` | `host=db user=postgres password=postgres dbname=booking port=5432 sslmode=disable TimeZone=UTC` | DSN PostgreSQL |
| `JWT_SECRET` | `super-secret-jwt-key-for-test-task` | Секрет JWT |

## Makefile

| Команда | Описание |
|---------|----------|
| `make up` | Запуск всех сервисов (Docker Compose) |
| `make down` | Остановка и удаление volumes |
| `make test` | Запуск тестов с покрытием |
| `make build` | Пересборка Docker-образа |
| `make seed` | Наполнение БД тестовыми данными |
| `make swagger` | Перегенерация Swagger-документации |
| `make lint` | Запуск golangci-lint |
| `make run` | Локальный запуск |
