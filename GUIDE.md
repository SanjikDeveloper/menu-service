# 📚 Руководство по архитектуре и структуре кода

Этот документ объясняет, **почему** код структурирован именно так, и как правильно использовать эти паттерны в будущем.

## 🎯 Основные принципы

### 1. Layered Architecture (Слоистая архитектура)

**Что это?**
Разделение кода на слои, где каждый слой решает свою задачу.

**Почему так?**
- ✅ **Разделение ответственности**: каждый слой делает одно дело
- ✅ **Легко тестировать**: можно мокать зависимости
- ✅ **Легко менять**: можно заменить MongoDB на PostgreSQL без изменения бизнес-логики
- ✅ **Понятная структура**: новому разработчику легко разобраться

**Как работает?**

```
HTTP Request
    ↓
Handler (валидация, HTTP)
    ↓
Service (бизнес-логика)
    ↓
Repository (работа с БД)
    ↓
MongoDB
```

**Пример:**

```go
// Handler - только HTTP
func (h *ParseHandler) CreateParseTask(c *gin.Context) {
    // Валидация входных данных
    var req ParseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(400, gin.H{"error": err.Error()})
        return
    }
    
    // Вызываем сервис (бизнес-логика)
    task, err := h.parserService.CreateParseTask(ctx, req.SpreadsheetID, req.RestaurantName)
    // ...
}

// Service - бизнес-логика
func (s *parserService) CreateParseTask(ctx context.Context, spreadsheetID, restaurantName string) (*domain.ParsingTask, error) {
    // Создаём задачу
    task := domain.NewParsingTask(spreadsheetID, restaurantName)
    
    // Сохраняем в БД через репозиторий
    if err := s.taskRepo.Create(ctx, task); err != nil {
        return nil, err
    }
    
    // Отправляем в очередь
    if err := s.queueProd.PublishParseTask(ctx, msg); err != nil {
        return nil, err
    }
    
    return task, nil
}

// Repository - только работа с БД
func (r *taskRepository) Create(ctx context.Context, task *domain.ParsingTask) error {
    _, err := r.collection.InsertOne(ctx, task)
    return err
}
```

### 2. Dependency Injection (Внедрение зависимостей)

**Что это?**
Передача зависимостей через параметры конструктора, а не создание внутри функции.

**Почему так?**
- ✅ **Тестируемость**: можно подставить мок
- ✅ **Гибкость**: можно менять реализации
- ✅ **Явные зависимости**: видно, что нужно для работы

**❌ ПЛОХО:**
```go
func ParseMenu() {
    db := mongo.Connect() // нельзя протестировать
    // ...
}
```

**✅ ХОРОШО:**
```go
type ParserService struct {
    menuRepo repository.MenuRepository
    parser   parser.SheetsParser
}

func NewParserService(menuRepo repository.MenuRepository, parser parser.SheetsParser) ParserService {
    return &ParserService{
        menuRepo: menuRepo,
        parser:   parser,
    }
}

func (s *ParserService) ParseMenu(ctx context.Context, id string) error {
    // Используем переданные зависимости
    menu, err := s.parser.Parse(ctx, id)
    // ...
}
```

**Как тестировать?**
```go
// Создаём мок репозитория
mockRepo := &MockMenuRepository{}
mockParser := &MockSheetsParser{}

// Передаём моки в сервис
service := NewParserService(mockRepo, mockParser)

// Тестируем
err := service.ParseMenu(ctx, "test-id")
assert.NoError(t, err)
```

### 3. Interfaces (Интерфейсы)

**Что это?**
Определение контракта, что должен уметь делать объект, без указания реализации.

**Почему так?**
- ✅ **Абстракция**: не важно, как реализовано, важно что умеет
- ✅ **Тестируемость**: легко создать мок
- ✅ **Гибкость**: можно заменить реализацию

**Пример:**

```go
// Интерфейс - что умеет делать
type MenuRepository interface {
    Create(ctx context.Context, menu *domain.Menu) error
    GetByID(ctx context.Context, id string) (*domain.Menu, error)
}

// Реализация - как это делается
type menuRepository struct {
    collection *mongo.Collection
}

func (r *menuRepository) Create(ctx context.Context, menu *domain.Menu) error {
    _, err := r.collection.InsertOne(ctx, menu)
    return err
}
```

**Как использовать?**
```go
// В сервисе используем интерфейс, а не конкретную реализацию
type MenuService struct {
    menuRepo MenuRepository // интерфейс, не *menuRepository
}

// Можно передать любую реализацию
service := NewMenuService(mongoRepo)      // MongoDB
service := NewMenuService(postgresRepo)  // PostgreSQL
service := NewMenuService(mockRepo)       // Мок для тестов
```

### 4. Domain Models (Доменные модели)

**Что это?**
Структуры, которые описывают бизнес-сущности (Menu, Product, Task).

**Почему так?**
- ✅ **Типобезопасность**: компилятор проверит типы
- ✅ **Валидация**: можно добавить методы валидации
- ✅ **Понятность**: видно структуру данных

**Пример:**

```go
// ❌ ПЛОХО: map[string]interface{}
menu := map[string]interface{}{
    "name": "Burger King",
    "products": []interface{}{},
}
// Нет проверки типов, легко ошибиться

// ✅ ХОРОШО: структура
type Menu struct {
    ID       primitive.ObjectID `bson:"_id" json:"_id"`
    Name     string             `bson:"name" json:"name"`
    Products []Product          `bson:"products" json:"products"`
}
// Типобезопасно, понятно, валидируется
```

### 5. Error Handling (Обработка ошибок)

**Что это?**
Структурированная обработка ошибок с типами и контекстом.

**Почему так?**
- ✅ **Понятность**: видно тип ошибки
- ✅ **Обработка**: можно по-разному обрабатывать разные типы
- ✅ **Логирование**: можно добавить метаданные

**Пример:**

```go
// Определяем типы ошибок
type ErrorType string
const (
    ErrorTypeNotFound   ErrorType = "not_found"
    ErrorTypeValidation ErrorType = "validation"
    ErrorTypeInternal   ErrorType = "internal"
)

// Структурированная ошибка
type AppError struct {
    Type    ErrorType
    Message string
    Err     error
    Code    int // HTTP код
}

// Использование
func GetMenu(id string) (*Menu, error) {
    menu, err := repo.GetByID(id)
    if err == mongo.ErrNoDocuments {
        return nil, errors.NewNotFound("menu")
    }
    if err != nil {
        return nil, errors.NewInternal("failed to get menu", err)
    }
    return menu, nil
}

// В handler
menu, err := service.GetMenu(id)
if err != nil {
    appErr := handleError(err)
    c.JSON(appErr.Code, gin.H{"error": appErr.Message})
    return
}
```

## 📁 Структура проекта

### Почему `internal/`?

Код в `internal/` **не может** быть импортирован из других модулей. Это защита от неправильного использования.

```go
// ❌ Нельзя импортировать из другого проекта
import "github.com/user/menu-service/internal/service"

// ✅ Можно импортировать из pkg/
import "github.com/user/menu-service/pkg/errors"
```

### Почему `cmd/`?

Точки входа отдельно от логики. Можно легко добавить новые команды (migration tool, CLI и т.д.).

```
cmd/
├── api/      # HTTP сервер
├── worker/   # Worker для очередей
└── migrate/  # Миграции БД (можно добавить)
```

### Почему `pkg/`?

Переиспользуемый код, который может быть полезен в других проектах.

```
pkg/
└── errors/   # Обработка ошибок (можно использовать в других проектах)
```

## 🔄 Потоки данных

### Парсинг меню:

```
1. Client → POST /api/v1/parse
2. Handler → валидация запроса
3. Service → создание задачи, отправка в очередь
4. Repository → сохранение задачи в MongoDB
5. Queue → отправка сообщения в RabbitMQ
6. Worker → получение сообщения
7. Service → парсинг Google Sheets
8. Parser → чтение данных из Google Sheets
9. Repository → сохранение меню в MongoDB
10. Response → обновление статуса задачи
```

### Изменение статуса продукта:

```
1. Client → PATCH /api/v1/products/{id}/status
2. Handler → валидация
3. Service → отправка события в очередь
4. Worker → получение события
5. Service → обновление статуса в БД
6. Repository → сохранение в аудит-лог
```

## 🎓 Best Practices

### 1. Context везде

```go
// ✅ ХОРОШО: передаём context
func GetMenu(ctx context.Context, id string) (*Menu, error) {
    // Context позволяет:
    // - Установить таймаут
    // - Отменить операцию
    // - Передать метаданные (trace ID, user ID)
    ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
    defer cancel()
    
    return repo.GetByID(ctx, id)
}
```

### 2. Graceful Shutdown

```go
// Обрабатываем сигналы завершения
quit := make(chan os.Signal, 1)
signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

// Запускаем сервер в горутине
go func() {
    srv.ListenAndServe()
}()

// Ждём сигнал
<-quit

// Корректно завершаем работу
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()
srv.Shutdown(ctx)
```

### 3. Connection Pooling

```go
// Настройка пула соединений
clientOpts := options.Client().
    SetMaxPoolSize(100).  // Максимум соединений
    SetMinPoolSize(10).   // Минимум соединений
    SetMaxConnIdleTime(30 * time.Second)
```

### 4. Retry с Exponential Backoff

```go
maxRetries := 3
for i := 0; i < maxRetries; i++ {
    err := doSomething()
    if err == nil {
        return nil
    }
    
    // Экспоненциальная задержка: 1s, 2s, 4s
    delay := time.Duration(1<<uint(i)) * time.Second
    time.Sleep(delay)
}
```

### 5. Structured Logging

```go
// ✅ ХОРОШО: структурированные логи
log.Printf("Processing task %s, retry %d/%d", taskID, retry, maxRetries)

// В продакшене используйте zap, logrus и т.д.
logger.Info("Processing task",
    zap.String("task_id", taskID),
    zap.Int("retry", retry),
)
```

## 🚀 Как применять в будущем?

1. **Начните с доменных моделей** - определите, какие сущности есть в системе
2. **Создайте интерфейсы репозиториев** - что нужно уметь делать с данными
3. **Реализуйте репозитории** - как работать с БД
4. **Создайте сервисы** - бизнес-логика, используя интерфейсы
5. **Добавьте handlers** - HTTP endpoints, вызывающие сервисы
6. **Настройте зависимости** - в main.go создайте все компоненты и передайте зависимости

## ❓ Частые вопросы

**Q: Можно ли использовать map вместо структур?**
A: Нет, для доменных моделей используйте структуры. map только для временных данных.

**Q: Нужны ли интерфейсы везде?**
A: Нет, только там, где может быть несколько реализаций или нужны моки для тестов.

**Q: Где должна быть валидация?**
A: В handlers - валидация входных данных. В domain - валидация бизнес-правил.

**Q: Как обрабатывать ошибки?**
A: Возвращайте структурированные ошибки (AppError), обрабатывайте в handlers.

**Q: Можно ли вызывать repository из handler?**
A: Нет! Handler → Service → Repository. Handler не должен знать про БД.

## 📖 Дополнительные ресурсы

- [Go Best Practices](https://golang.org/doc/effective_go)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)
- [Domain-Driven Design](https://martinfowler.com/bliki/DomainDrivenDesign.html)

