# Notification Stack

Событийный сервис уведомлений на Go. Получает бизнес-события из Apache Kafka и отправляет уведомления с учётом пользовательских предпочтений и приоритетов каналов доставки.

## Возможности

- Маршрутизация по типу события и пользователю с **fallback** на следующий канал при ошибке.
- Каналы доставки: Email через Resend, Telegram Bot API и запись в файл.
- Генерация сообщений с помощью Go `text/template`; шаблоны встроены через `embed.FS`.
- PostgreSQL для хранения маршрутов, приоритетов и адресов получателей.
- Unit-тесты бизнес-логики с ручными моками.

## Архитектура

Сервис следует принципам **Ports & Adapters**: сценарий обработки событий отделён от Kafka, PostgreSQL, шаблонизаторов и реализаций отправителей.

```mermaid
flowchart LR
    K[Apache Kafka] --> C[Consumer]
    C --> U[Process Event]
    U --> DB[(PostgreSQL)]
    U --> R[Renderer Registry]
    U --> S[Sender Registry]
    S --> E[Email]
    S --> T[Telegram]
    S --> F[File]
```

Consumer считывает `event_type` и `user_id` из заголовков Kafka и JSON из тела сообщения. Затем use case получает из PostgreSQL доступные маршруты (`channels`, `event_routes`, `preferences`) и перебирает их по приоритету до первой успешной отправки.

## Пример события

Топик Kafka: `events`.

Заголовки:
- `event_type: user_signup`
- `user_id: 1`

Тело сообщения:

```json
{
  "name": "John",
  "confirm_url": "https://example.com/confirm",
  "expires_in": "24 hours"
}
```

Для `user_signup` предусмотрены маршруты File → Email → Telegram. Учитываются только каналы, настроенные для пользователя в `preferences`.

## Запуск

Требуются Docker, Docker Compose, API-ключ Resend и токен Telegram-бота.

```bash
git clone https://github.com/akhmy/notification-stack.git
cd notification-stack
cp .env.example .env
mkdir -p secrets filesender
```

Настройте `RESEND_FROM` в `.env` и создайте файлы секретов:

- `secrets/notifications_admin_password` — пароль PostgreSQL;
- `secrets/resend_api_key` — API-ключ Resend;
- `secrets/telegram_token` — токен Telegram-бота.

Секреты должны быть без завершающего перевода строки. Каталог `filesender` должен быть доступен для записи пользователю контейнера (UID 65532).

```bash
docker compose up -d notification-service-db kafka kafka-ui
docker compose run --rm notification-service-db-migrate
docker compose up -d --build notification-service
```

Kafka UI: http://localhost:8081 · Kafka: `localhost:9092` · PostgreSQL: `localhost:15432`.

Для проверки создайте топик `events`, если его нет, настройте адрес получателя в таблице `preferences` и отправьте тестовое событие через Kafka UI.

## Тестирование

```bash
cd notification-service
go test ./...
```

Для генерации слоя доступа к данным используется `sqlc generate`.

## Ограничения

Offsets Kafka коммитятся после обработки пакета даже при ошибках отдельных событий. Retry/DLQ и идемпотентность отправки пока не реализованы; тема уведомления задаётся статически.

**Стек:** Go, Apache Kafka (franz-go), PostgreSQL (pgx, sqlc), Resend, Telegram Bot API, Testify, Docker Compose, golang-migrate.
