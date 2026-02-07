# Архитектура микросервиса Menu Parser

## 🏗️ Принципы архитектуры

### 1. **Layered Architecture (Слоистая архитектура)**

Почему слои? Это позволяет:
- **Разделить ответственность**: каждый слой решает свою задачу
- **Упростить тестирование**: можно мокать зависимости
- **Легко менять реализации**: например, заменить MongoDB на PostgreSQL
- **Понятная структура**: новому разработчику легко разобраться

```
┌─────────────────────────────────────┐
│   API Layer (HTTP Handlers)         │  ← Принимает HTTP запросы
├─────────────────────────────────────┤
│   Service Layer (Business Logic)     │  ← Вся бизнес-логика
├─────────────────────────────────────┤
│   Repository Layer (Data Access)    │  ← Работа с БД
├─────────────────────────────────────┤
│   Infrastructure (DB, Queue, etc)     │  ← Внешние зависимости
└─────────────────────────────────────┘
```

### 2. **Dependency Injection (Внедрение зависимостей)**

**Почему?**
- Тестируемость: легко подставить моки
- Гибкость: можно менять реализации
- Явные зависимости: видно, что нужно для работы

**Как:**
```go
// ❌ ПЛОХО: зависимости создаются внутри функции
func ParseMenu() {
    db := mongo.Connect() // нельзя протестировать
}

// ✅ ХОРОШО: зависимости передаются извне
func ParseMenu(repo MenuRepository, parser SheetsParser) {
    // можно передать мок для тестов
}
```

### 3. **Separation of Concerns (Разделение ответственности)**

Каждый компонент делает ОДНУ вещь:
- **Handler** - только HTTP (валидация, ответ)
- **Service** - только бизнес-логика
- **Repository** - только работа с БД
- **Parser** - только парсинг данных

### 4. **Error Handling (Обработка ошибок)**

**Почему важно:**
- Пользователь должен получить понятную ошибку
- Нужно логировать для отладки
- Нужно различать типы ошибок (retryable vs fatal)

**Стратегия:**
```go
// Определяем типы ошибок
type ErrorType string
const (
    ErrNotFound ErrorType = "not_found"
    ErrValidation ErrorType = "validation"
    ErrInternal ErrorType = "internal"
)

// Обёртка для ошибок
type AppError struct {
    Type    ErrorType
    Message string
    Err     error
}
```

## 📁 Структура проекта

```
menu-service/
├── cmd/
│   ├── api/              # Точка входа для API сервера
│   │   └── main.go
│   └── worker/           # Точка входа для Worker
│       └── main.go
│
├── internal/             # Внутренний код (не импортируется извне)
│   ├── config/           # Конфигурация
│   │   └── config.go
│   │
│   ├── domain/           # Доменные модели (entities)
│   │   ├── menu.go
│   │   ├── task.go
│   │   └── product.go
│   │
│   ├── repository/       # Слой доступа к данным
│   │   ├── menu.go
│   │   ├── task.go
│   │   └── product.go
│   │
│   ├── service/          # Бизнес-логика
│   │   ├── parser.go
│   │   ├── menu.go
│   │   └── product.go
│   │
│   ├── handler/          # HTTP handlers
│   │   ├── parse.go
│   │   ├── menu.go
│   │   ├── product.go
│   │   └── health.go
│   │
│   ├── queue/            # Работа с очередями
│   │   ├── producer.go
│   │   ├── consumer.go
│   │   └── messages.go
│   │
│   └── parser/           # Парсинг Google Sheets
│       └── sheets.go
│
├── pkg/                  # Публичные утилиты (можно использовать в других проектах)
│   └── errors/
│       └── errors.go
│
├── docker-compose.yml
├── .env.example
└── go.mod
```

## 🔄 Поток данных

### Парсинг меню:
```
Client → API Handler → Service → Repository (создать task)
                    ↓
              Queue Producer → RabbitMQ
                    ↓
              Worker Consumer → Service → Parser → Repository (сохранить menu)
```

### Изменение статуса продукта:
```
Client → API Handler → Service → Queue Producer → RabbitMQ
                                              ↓
                                    Worker Consumer → Service → Repository
                                                              ↓
                                                         Audit Log
```

## 🎯 Ключевые паттерны

### 1. **Repository Pattern**
Инкапсулирует работу с БД. Можно заменить MongoDB на другую БД без изменения бизнес-логики.

### 2. **Service Pattern**
Содержит всю бизнес-логику. Не знает про HTTP или БД напрямую.

### 3. **Factory Pattern**
Создание подключений (MongoDB, RabbitMQ) вынесено в отдельные функции.

### 4. **Observer Pattern (через Queue)**
События отправляются в очередь, worker'ы подписываются и обрабатывают.

## 🚀 Почему именно так?

1. **internal/** - код не экспортируется наружу, защита от неправильного использования
2. **cmd/** - точки входа отдельно от логики, можно легко добавить новые (например, migration tool)
3. **pkg/** - переиспользуемый код, который может быть полезен в других проектах
4. **Разделение на слои** - легко тестировать, легко менять, легко понимать

## 📝 Best Practices

1. **Context везде** - для таймаутов и отмены операций
2. **Graceful shutdown** - корректное завершение работы
3. **Connection pooling** - эффективное использование ресурсов
4. **Retry с exponential backoff** - устойчивость к временным сбоям
5. **Structured logging** - понятные логи для отладки
6. **Health checks** - мониторинг состояния сервиса
7. **Environment variables** - конфигурация через env, не хардкод

