# Menu Service - Парсер меню ресторана

Микросервис на Go для парсинга меню из Google Таблиц с сохранением в MongoDB и обработкой через RabbitMQ.

## 🏗️ Архитектура

Проект использует **Layered Architecture** (слоистую архитектуру):

```
┌─────────────────────────────────────┐
│   HTTP Handlers (API endpoints)     │
├─────────────────────────────────────┤
│   Services (Business Logic)          │
├─────────────────────────────────────┤
│   Repositories (Data Access)         │
├─────────────────────────────────────┤
│   Infrastructure (MongoDB, RabbitMQ)│
└─────────────────────────────────────┘
```

### Компоненты:

- **API** (`cmd/api`) - HTTP сервер с REST API
- **Worker** (`cmd/worker`) - Обработчик очередей RabbitMQ
- **Parser** (`internal/parser`) - Парсер Google Sheets
- **Queue** (`internal/queue`) - Работа с RabbitMQ (Producer/Consumer)
- **Repository** (`internal/repository`) - Доступ к данным MongoDB
- **Service** (`internal/service`) - Бизнес-логика

## 🚀 Быстрый старт

### 1. Клонируйте репозиторий

```bash
git clone <repository-url>
cd menu-service
```

### 2. Настройте переменные окружения

```bash
cp .env.example .env
# Отредактируйте .env при необходимости
```

### 3. Настройте Google Sheets API

1. Создайте Service Account в Google Cloud Console
2. Скачайте JSON файл с credentials
3. Укажите путь в `GOOGLE_SHEETS_CREDENTIALS` или используйте Application Default Credentials

### 4. Запустите через Docker Compose

```bash
docker-compose up -d
```

Сервисы будут доступны:
- **API**: http://localhost:8080
- **RabbitMQ Management**: http://localhost:15672 (admin/admin)
- **MongoDB**: localhost:27017

## 📝 API Endpoints

### Health Check
```bash
GET /api/v1/health
```

### Создать задачу парсинга
```bash
POST /api/v1/parse
Content-Type: application/json

{
  "spreadsheet_id": "1ABC...",
  "restaurant_name": "Burger King"
}
```

### Получить статус задачи
```bash
GET /api/v1/parse/{task_id}
```

### Получить меню
```bash
GET /api/v1/menu/{menu_id}
```

### Обновить статус продукта
```bash
PATCH /api/v1/products/{product_id}/status?menu_id={menu_id}
Content-Type: application/json

{
  "status": "not_available",
  "reason": "out_of_stock"
}
```

## 🔧 Разработка

### Установка зависимостей

```bash
go mod download
```

### Запуск локально

```bash
# API
go run cmd/api/main.go

# Worker
go run cmd/worker/main.go
```

### Сборка

```bash
# API
go build -o bin/api ./cmd/api

# Worker
go build -o bin/worker ./cmd/worker
```

## 📦 Структура проекта

```
menu-service/
├── cmd/              # Точки входа приложений
│   ├── api/         # HTTP API сервер
│   └── worker/      # Worker для очередей
├── internal/         # Внутренний код
│   ├── config/      # Конфигурация
│   ├── domain/      # Доменные модели
│   ├── handler/     # HTTP handlers
│   ├── parser/      # Парсер Google Sheets
│   ├── queue/       # Работа с RabbitMQ
│   ├── repository/  # Доступ к данным
│   └── service/     # Бизнес-логика
├── pkg/             # Публичные утилиты
│   └── errors/      # Обработка ошибок
├── docker-compose.yml
├── Dockerfile.api
├── Dockerfile.worker
└── go.mod
```

## 🎯 Ключевые особенности

- ✅ **Layered Architecture** - разделение ответственности
- ✅ **Dependency Injection** - легко тестировать
- ✅ **Graceful Shutdown** - корректное завершение работы
- ✅ **Connection Pooling** - эффективное использование ресурсов
- ✅ **Dead Letter Queue** - обработка проблемных сообщений
- ✅ **Health Checks** - мониторинг состояния
- ✅ **Structured Logging** - понятные логи
- ✅ **Multi-stage Docker builds** - минимальный размер образов

## 📚 Дополнительная документация

См. [ARCHITECTURE.md](ARCHITECTURE.md) для подробного описания архитектуры и паттернов.

## 🔒 Безопасность

- Использование не-root пользователя в Docker контейнерах
- Переменные окружения для секретов
- Валидация входных данных
- Обработка ошибок без утечки информации

## 📄 Лицензия

MIT

