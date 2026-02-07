`# 🚀 Быстрый старт

## Что было сделано?

Я создал **production-ready** микросервис согласно вашему ТЗ с правильной архитектурой:

### ✅ Реализовано:

1. **Layered Architecture** - разделение на слои (Handler → Service → Repository)
2. **Все API endpoints** из ТЗ:
   - `POST /api/v1/parse` - создание задачи парсинга
   - `GET /api/v1/parse/{task_id}` - статус задачи
   - `GET /api/v1/menu/{menu_id}` - получение меню
   - `PATCH /api/v1/products/{product_id}/status` - обновление статуса продукта
   - `GET /api/v1/health` - health check

3. **RabbitMQ** с Dead Letter Queue (DLQ)
4. **MongoDB** с индексами и connection pooling
5. **Google Sheets Parser** (базовая реализация)
6. **Worker** с обработкой двух очередей
7. **Graceful Shutdown** для всех сервисов
8. **Docker & Docker Compose** с healthchecks
9. **Обработка ошибок** с типами
10. **Retry механизм** (3 попытки)

## 📁 Структура проекта

```
menu-service/
├── cmd/                    # Точки входа
│   ├── api/main.go        # HTTP API сервер
│   └── worker/main.go     # Worker для очередей
│
├── internal/              # Внутренний код
│   ├── config/           # Конфигурация из env
│   ├── domain/           # Доменные модели (Menu, Task, Product)
│   ├── handler/          # HTTP handlers (endpoints)
│   ├── parser/           # Парсер Google Sheets
│   ├── queue/            # RabbitMQ (Producer/Consumer)
│   ├── repository/       # Работа с MongoDB
│   └── service/          # Бизнес-логика
│
├── pkg/                   # Публичные утилиты
│   └── errors/           # Обработка ошибок
│
├── docker-compose.yml     # Оркестрация сервисов
├── Dockerfile.api        # Образ для API
├── Dockerfile.worker     # Образ для Worker
└── go.mod                # Зависимости
```

## 🔧 Следующие шаги

### 1. Установите зависимости

```bash
go mod tidy
```

### 2. Настройте Google Sheets API

1. Создайте Service Account в [Google Cloud Console](https://console.cloud.google.com/)
2. Скачайте JSON файл с credentials
3. Положите его в проект или укажите путь в `.env`

### 3. Запустите через Docker

```bash
# Создайте .env файл (скопируйте из .env.example)
cp .env.example .env

# Запустите все сервисы
docker-compose up -d

# Проверьте логи
docker-compose logs -f api
docker-compose logs -f worker
```

### 4. Проверьте работу

```bash
# Health check
curl http://localhost:8080/api/v1/health

# Создайте задачу парсинга
curl -X POST http://localhost:8080/api/v1/parse \
  -H "Content-Type: application/json" \
  -d '{
    "spreadsheet_id": "YOUR_SPREADSHEET_ID",
    "restaurant_name": "Burger King"
  }'
```

## 📚 Документация

- **[ARCHITECTURE.md](ARCHITECTURE.md)** - подробное описание архитектуры
- **[GUIDE.md](GUIDE.md)** - руководство по паттернам и best practices
- **[README.md](README.md)** - общая информация о проекте

## 🎓 Что изучить дальше?

1. **Прочитайте GUIDE.md** - там объяснено, почему код структурирован именно так
2. **Изучите ARCHITECTURE.md** - понимание архитектурных решений
3. **Посмотрите код** - начните с `cmd/api/main.go`, проследите поток данных
4. **Попробуйте изменить** - добавьте новый endpoint, измените бизнес-логику

## 🔍 Как понять код?

### Начните с точки входа:

1. Откройте `cmd/api/main.go`
2. Проследите, как создаются компоненты:
   - Репозитории → Сервисы → Handlers
3. Посмотрите на один endpoint, например `POST /api/v1/parse`:
   - `handler/parse.go` → `service/parser.go` → `repository/task.go`

### Поток данных:

```
HTTP Request
    ↓
Handler (валидация)
    ↓
Service (бизнес-логика)
    ↓
Repository (БД) или Queue (RabbitMQ)
```

## ⚠️ Важные моменты

1. **Не вызывайте repository из handler** - всегда через service
2. **Используйте интерфейсы** - для тестируемости и гибкости
3. **Context везде** - для таймаутов и отмены операций
4. **Обрабатывайте ошибки** - возвращайте структурированные ошибки
5. **Graceful shutdown** - корректно завершайте работу

## 🐛 Если что-то не работает

1. Проверьте логи: `docker-compose logs`
2. Проверьте health checks: `curl http://localhost:8080/api/v1/health`
3. Проверьте RabbitMQ: http://localhost:15672 (admin/admin)
4. Проверьте MongoDB: подключитесь через mongosh

## 💡 Советы

- Используйте IDE с поддержкой Go (VS Code, GoLand)
- Включите `goimports` для автоматического форматирования
- Используйте `go vet` и `golangci-lint` для проверки кода
- Читайте комментарии в коде - там объяснения "почему так"

Удачи! 🚀

