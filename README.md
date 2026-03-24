# Room Booking Service

Сервис бронирования переговорок на Go с гексагональной архитектурой.

## Быстрый старт

```bash
docker compose up --build
```

Сервис доступен на `http://localhost:8080`.

---

## Переменные окружения

При клонировании репозитория скопируйте `.env.example` в `.env`:

```bash
cp .env.example .env
```

Отредактируйте `.env` при необходимости (по умолчанию значения подходят для локальной разработки):

| Переменная               | Описание                               | По умолчанию                                                                            |
|--------------------------|----------------------------------------|-----------------------------------------------------------------------------------------|
| `POSTGRES_USER`          | Пользователь PostgreSQL                | `booking`                                                                               |
| `POSTGRES_PASSWORD`      | Пароль PostgreSQL                      | `changeme`                                                                              |
| `POSTGRES_DB`            | Имя БД                                 | `booking`                                                                               |
| `DATABASE_URL`           | Connection string для приложения       | `host=postgres port=5432 user=booking password=changeme dbname=booking sslmode=disable` |
| `JWT_SECRET`             | Секретный ключ для подписи JWT токенов | `change-this-secret-before-deploy`                                                      |
| `CONFERENCE_SERVICE_URL` | (опционально) URL сервиса конференций  | не установлена — используется mock                                                      |

⚠️ **Внимание:** Перед **production** развертыванием обязательно измените `JWT_SECRET` и `POSTGRES_PASSWORD` на безопасные значения!

---

## Архитектура (Hexagonal / Ports & Adapters)

```
cmd/server/               ← точка входа, wire-up зависимостей
internal/
  domain/                 ← бизнес-сущности и доменные ошибки
  ports/
    in/                   ← входные порты (интерфейсы use-case)
    out/                  ← выходные порты (интерфейсы репозиториев)
  app/
    auth/                 ← сервис авторизации
    rooms/                ← use-case переговорок
    schedules/            ← use-case расписаний
    slots/                ← use-case слотов
    bookings/             ← use-case броней
  adapters/
    http/                 ← HTTP-адаптер (handlers + middleware)
    postgres/             ← адаптер PostgreSQL (репозитории)
migrations/               ← SQL-миграции (goose)
tests/
  mocks/                  ← mock-объекты для юнит-тестов
  integration/            ← интеграционные и E2E тесты
```

Ядро домена (`domain/`, `ports/`, `app/`) не зависит от фреймворков и БД.
Зависимости направлены внутрь: адаптеры → порты → домен.

---

## Стек

| Компонент | Технология                     |
|-----------|--------------------------------|
| Язык      | Go 1.25                        |
| БД        | PostgreSQL 16                  |
| HTTP      | `net/http`                     |
| JWT       | `github.com/golang-jwt/jwt/v5` |
| Миграции  | `github.com/pressly/goose/v3`  |
| Тесты     | `testify`                      |
| UUID      | `github.com/google/uuid`       |
| Деплой    | Docker Compose                 |

---

## Запуск тестов

### Юнит-тесты (без БД)
```bash
make test-unit
# или
go test ./internal/... -v -coverprofile=coverage.out
go tool cover -func=coverage.out
```

### Интеграционные / E2E тесты
```bash
make test-integration
```

Или вручную:
```bash
docker compose -f docker-compose.test.yml up -d
TEST_DATABASE_URL="host=localhost port=5433 user=booking_test password=booking_test dbname=booking_test sslmode=disable" \
  go test ./tests/integration/... -v
docker compose -f docker-compose.test.yml down -v
```

---

## API

| Метод | Путь                               | Роль        | Описание                              |
|-------|------------------------------------|-------------|---------------------------------------|
| GET   | `/_info`                           |      —      | Health check                          |
| POST  | `/dummyLogin`                      |      —      | Получить тестовый JWT по роли         |
| POST  | `/register`                        |      —      | Регистрация пользователя              |
| POST  | `/login`                           |      —      | Авторизация по email и паролю         |
| GET   | `/rooms/list`                      | admin, user | Список переговорок                    |
| POST  | `/rooms/create`                    | admin       | Создать переговорку                   |
| POST  | `/rooms/{roomId}/schedule/create`  | admin       | Создать расписание переговорки        |
| GET   | `/rooms/{roomId}/slots/list?date=` | admin, user | Доступные слоты на дату               |
| POST  | `/bookings/create`                 | user        | Создать бронь                         |
| GET   | `/bookings/list`                   | admin       | Список всех броней                    |
| GET   | `/bookings/my`                     | user        | Мои брони                             |
| POST  | `/bookings/{bookingId}/cancel`     | user        | Отменить бронь                        |

---

## Ответы на вопросы по заданию

### 1. Стратегия генерации слотов: on-demand с детерминированными UUID

**Проблема**: задание требует «стабильные UUID-идентификаторы, сохранённые в базе данных», но при этом не объясняет, когда именно слоты должны создаваться.

**Два основных подхода:**
- *Скользящее окно (background job)*: фоновая задача периодически предгенерирует слоты на N дней вперёд.
- *On-demand при запросе*: слоты генерируются во время запроса `GET /rooms/{roomId}/slots/list`.

**Выбранный подход — on-demand:**

При каждом запросе `GET /rooms/{roomId}/slots/list?date=...` система:
1. Вычисляет слоты для данного дня по расписанию.
2. Выполняет `INSERT ... ON CONFLICT (id) DO NOTHING` (идемпотентно).
3. Возвращает слоты, не занятые активной бронью.

UUID слота вычисляется детерминированно через **UUID v5 (SHA-1)** от `roomID + unix timestamp start`:

```go
func deterministicSlotID(roomID uuid.UUID, start time.Time) uuid.UUID {
    name := fmt.Sprintf("%s-%d", roomID.String(), start.Unix())
    return uuid.NewSHA1(namespace, []byte(name))
}
```

**Почему on-demand:**
- Нет фоновых задач → меньше инфраструктурной сложности.
- В задании указано: «99.9% запросов — ближайшие 7 дней», on-demand хорошо покрывает этот сценарий.
- Детерминированный UUID гарантирует, что повторные запросы на один день не создают дублей (защита через `ON CONFLICT DO NOTHING` и `UNIQUE(room_id, start_time)`).
- Слоты хранятся в БД после первого запроса — бронирование по `slotId` всегда возможно.

**Потенциальный минус:** первый запрос на новую дату немного медленнее из-за upsert. При необходимости можно добавить фоновую предгенерацию как дополнение.

### 2. Дата и время

Все datetime хранятся в UTC (`TIMESTAMPTZ`). Время в расписании (`startTime`/`endTime`) — строки HH:MM, интерпретируются как UTC.

### 3. Уникальность активной брони на слот

В PostgreSQL используется **частичный уникальный индекс**:
```sql
CREATE UNIQUE INDEX idx_bookings_active_slot ON bookings(slot_id) WHERE status = 'active';
```
Это гарантирует, что один слот может иметь только одну активную бронь, даже при конкурентных запросах — на уровне БД.

### 4. Отмена брони — идемпотентность

Если бронь уже `cancelled`, сервис возвращает `200` с текущим состоянием, не вызывая `UPDATE`. Проверка происходит на уровне use-case до обращения к репозиторию.

### 5. Список `/bookings/my` — только будущие брони

Фильтрация по `slots.start_time >= NOW()` выполняется в SQL-запросе через JOIN с таблицей `slots`.

### 6. Производительность эндпоинта `GET /rooms/{roomId}/slots/list`

- Индекс `idx_slots_room_date ON slots(room_id, start_time)` — быстрый lookup по комнате и дате.
- Частичный индекс `idx_bookings_active_slot` — быстрая проверка EXISTS на активные брони.
- Upsert через `ON CONFLICT DO NOTHING` выполняется в одном батч-запросе.
- При SLI 200 мс данный подход должен укладываться в норму при объёме до 1k слотов/день и 100 RPS.

### 7. `/dummyLogin` — фиксированные UUID

Admin UUID: `00000000-0000-0000-0000-000000000001`  
User UUID: `00000000-0000-0000-0000-000000000002`

Это позволяет стабильно тестировать проверку владельца брони.

### 8. Покрытие тестами

- Юнит-тесты: все use-case сервисы (rooms, schedules, slots, bookings) с mock-репозиториями.
- E2E/интеграционные тесты: 5 сценариев против реальной PostgreSQL.
- Покрытие > 40% (`make test-unit` для отчёта).

---

## Сервис конференций (Conference Service)

### Настройка

По умолчанию используется встроенный мок. Для подключения реального сервиса укажите переменную окружения:

```bash
CONFERENCE_SERVICE_URL=https://conference.internal
```

Если переменная не задана — используется `MockClient` с 10% вероятностью случайного сбоя (для видимости fault-tolerance в разработке).

### Принятые решения по обработке сбоев

**Общий принцип**: получение ссылки на конференцию — это **best-effort операция**. Сбой внешнего сервиса не должен мешать пользователю забронировать переговорку.

| Сценарий                                        | Поведение                                                            |
|-------------------------------------------------|----------------------------------------------------------------------|
| `createConferenceLink: false`                   | Внешний сервис не вызывается, `conferenceLink: null`                 |
| Сервис недоступен (таймаут, connection refused) | Бронь создана, `conferenceLink: null`, ошибка залогирована           |
| Сервис вернул HTTP 4xx/5xx                      | Бронь создана, `conferenceLink: null`, ошибка залогирована           |
| Сервис вернул пустую или невалидную ссылку      | Бронь создана, `conferenceLink: null`, ошибка залогирована           |
| Ссылка получена, но запись в БД упала           | Бронь создана (активна), `conferenceLink: null`, ошибка залогирована |
| Всё успешно                                     | Бронь создана, `conferenceLink: "https://..."`                       |

**Порядок операций** намеренно такой:
1. Бронь сохраняется в БД
2. Только после этого вызывается конференц-сервис
3. Если шаг 2 падает — бронь уже в БД и не откатывается

Это гарантирует, что деградация внешнего сервиса не приводит к потере броней.

**Таймаут** на запрос к конференц-сервису — 2 секунды (отдельный контекст поверх основного). Это меньше типичного HTTP timeout браузера и позволяет вернуть ответ клиенту в разумное время даже при медленном внешнем сервисе.

---

## Swagger-документация

### Быстрый старт

```bash
# 1. Установить кодогенератор (один раз)
go install github.com/swaggo/swag/cmd/swag@latest

# 2. Сгенерировать документацию из аннотаций
make swag

# 3. Запустить сервис
make up

# 4. Открыть Swagger UI
open http://localhost:8080/swagger/
```

### Как пользоваться Swagger UI

1. Открыть `http://localhost:8080/swagger/`
2. Нажать **POST /dummyLogin** → **Try it out** → указать нужную роль `{"role": "user"}` → **Execute**
3. Скопировать значение поля `token` из ответа (только сам токен, без кавычек)
4. Нажать кнопку **Authorize** (замок вверху страницы)
5. В поле `BearerAuth (apiKey)` ввести: `Bearer eyJ...` (слово Bearer, пробел, затем токен)
6. Нажать **Authorize** → **Close**
7. Теперь все защищённые эндпоинты доступны для тестирования

> **Важно**: поле `BearerAuth` — тип `apiKey`, значение передаётся напрямую в заголовок `Authorization`.
> Поэтому нужно вводить токен **с префиксом** `Bearer ` — именно так: `Bearer eyJhbGci...`
> Если ввести только токен без `Bearer ` — сервер вернёт 401.

### Структура аннотаций

Главная аннотация API находится в `cmd/server/main.go`:
```go
// @title           Room Booking API
// @version         1.0
// @host            localhost:8080
// @securityDefinitions.apikey  BearerAuth
```

Аннотации к каждому эндпоинту — в файлах `internal/adapters/http/*_handler.go`:
```go
// @Summary      Создать бронь
// @Tags         Bookings
// @Security     BearerAuth
// @Param        body  body  dto.CreateBookingRequest  true  "Данные"
// @Success      201   {object}  dto.CreateBookingResponse
// @Router       /bookings/create [post]
```

Схемы берутся из `internal/dto/*.go` — поля с тегами `example:` отображаются как примеры в UI.

### Регенерация после изменений

При добавлении нового эндпоинта или изменении DTO достаточно запустить:
```bash
make swag
```

Файлы `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml` будут обновлены автоматически.
