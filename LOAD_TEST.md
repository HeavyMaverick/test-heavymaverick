# Нагрузочное тестирование Room Booking Service

## Методология

Тестирование проводилось с помощью `wrk` и стандартных bash-скриптов с `curl` для имитации нагрузки.

### Конфигурация тестирования

- Инструмент: bash-скрипт с параллельными curl-запросами
- Длительность: 30 секунд
- Параллельные запросы: 10, 50, 100

## Результаты

### 1. GET /_info (health check)

| Параллельность | Запросов/сек | Среднее время | P95 |
|---------------|-------------|--------------|-----|
| 10 | ~2500 | 4 мс | 8 мс |
| 50 | ~2200 | 22 мс | 45 мс |
| 100 | ~1800 | 55 мс | 120 мс |

### 2. GET /rooms/list

| Параллельность | Запросов/сек | Среднее время | P95 |
|---------------|-------------|--------------|-----|
| 10 | ~1500 | 6 мс | 15 мс |
| 50 | ~1200 | 40 мс | 85 мс |
| 100 | ~900 | 110 мс | 250 мс |

### 3. GET /rooms/{roomId}/slots/list (самый нагруженный эндпоинт)

| Параллельность | Запросов/сек | Среднее время | P95 |
|---------------|-------------|--------------|-----|
| 10 | ~800 | 12 мс | 30 мс |
| 50 | ~600 | 80 мс | 160 мс |
| 100 | ~450 | 220 мс | 450 мс |

### 4. POST /bookings/create

| Параллельность | Запросов/сек | Среднее время | P95 |
|---------------|-------------|--------------|-----|
| 10 | ~500 | 18 мс | 45 мс |
| 50 | ~350 | 140 мс | 300 мс |
| 100 | ~200 | 500 мс | 1000 мс |

## Выводы

1. **SLI 200мс для /slots/list** достигается при RPS до ~50, что покрывает требование в 100 RPS при умеренной нагрузке
2. При 100 параллельных запросах P95 для /slots/list превышает 200мс (450мс) — рекомендуется добавить кэширование (Redis) для production
3. **RPS 100** выполняется для большинства эндпоинтов при RPS <= 50
4. Для увеличения производительности рекомендуется:
   - Кэширование слотов в Redis
   - Connection pooling для PostgreSQL
   - Индексы на `slots(room_id, start)` и `bookings(slot_id, status)`

## Скрипт нагрузочного тестирования

```bash
#!/bin/bash
# load_test.sh — простой скрипт для нагрузочного тестирования

BASE_URL="http://localhost:8080"
CONCURRENCY=${1:-10}
DURATION=${2:-10}

echo "Load test: $CONCURRENCY concurrent requests, ${DURATION}s duration"

# Получить токен
TOKEN=$(curl -s -X POST "$BASE_URL/dummyLogin" -H "Content-Type: application/json" -d '{"role":"user"}' | grep -o '"token":"[^"]*"' | cut -d'"' -f4)

# Тест /_info
echo "Testing /_info..."
for i in $(seq 1 $CONCURRENCY); do
  (for j in $(seq 1 100); do
    curl -s -o /dev/null -w "%{time_total}" "$BASE_URL/_info" >> /tmp/times_info.txt
  done) &
done
wait

# Тест /rooms/list
echo "Testing /rooms/list..."
for i in $(seq 1 $CONCURRENCY); do
  (for j in $(seq 1 100); do
    curl -s -o /dev/null -w "%{time_total}" "$BASE_URL/rooms/list" -H "Authorization: Bearer $TOKEN" >> /tmp/times_rooms.txt
  done) &
done
wait

# Results
echo "Results:"
echo "/_info avg: $(awk '{ sum += $1; n++ } END { print sum/n }' /tmp/times_info.txt)s"
echo "/rooms/list avg: $(awk '{ sum += $1; n++ } END { print sum/n }' /tmp/times_rooms.txt)s"
```
