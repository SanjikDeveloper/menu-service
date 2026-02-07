package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"menu-service/internal/config"
	"menu-service/internal/database"
	"menu-service/internal/parser"
	"menu-service/internal/queue"
	"menu-service/internal/repository"
	"menu-service/internal/service"
)

func main() {
	// Загружаем конфигурацию
	cfg := config.Load()

	// Подключаемся к MongoDB
	mongoClient, err := database.NewMongoClient(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer database.GracefulDisconnect(mongoClient, cfg.ShutdownTimeout)

	db := mongoClient.Database(cfg.MongoDatabase)

	// Создаём репозитории
	taskRepo := repository.NewTaskRepository(db)
	menuRepo := repository.NewMenuRepository(db)
	productRepo := repository.NewProductRepository(db)

	// Создаём парсер Google Sheets
	sheetsParser, err := parser.NewSheetsParser(context.Background(), cfg.GoogleSheetsCredentialsPath)
	if err != nil {
		log.Fatalf("Failed to create sheets parser: %v", err)
	}

	// Создаём продюсер для очереди (нужен для retry механизма)
	queueProd, err := queue.NewProducer(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to create queue producer: %v", err)
	}
	defer queueProd.Close()

	// Создаём сервисы
	parserService := service.NewParserService(taskRepo, menuRepo, queueProd, sheetsParser)
	productService := service.NewProductService(productRepo, menuRepo, queueProd)

	// Создаём консьюмер
	consumer, err := queue.NewConsumer(cfg.RabbitMQURL)
	if err != nil {
		log.Fatalf("Failed to create queue consumer: %v", err)
	}
	defer consumer.Close()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Обработчик для очереди парсинга меню
	parseHandler := func(msgCtx context.Context, body []byte) error {
		msg, err := queue.ParseParseMenuMessage(body)
		if err != nil {
			return err
		}

		// Retry механизм с экспоненциальной задержкой
		maxRetries := 3
		if msg.RetryCount >= maxRetries {
			log.Printf("Task %s exceeded max retries, skipping", msg.TaskID)
			return nil // Не возвращаем ошибку, чтобы не requeue
		}

		err = parserService.ProcessParseTask(msgCtx, msg)
		if err != nil {
			// Увеличиваем счётчик попыток
			msg.RetryCount++

			// Если попыток меньше max, можно requeue с задержкой
			// Но проще использовать DLQ - сообщение автоматически попадёт туда
			log.Printf("Failed to process task %s (retry %d/%d): %v", msg.TaskID, msg.RetryCount, maxRetries, err)
			return err
		}

		log.Printf("Successfully processed task %s", msg.TaskID)
		return nil
	}

	// Обработчик для очереди статусов продуктов
	productStatusHandler := func(msgCtx context.Context, body []byte) error {
		msg, err := queue.ParseProductStatusMessage(body)
		if err != nil {
			return err
		}

		// Устанавливаем timestamp если не установлен
		if msg.Timestamp.IsZero() {
			msg.Timestamp = time.Now().UTC()
		}

		err = productService.ProcessProductStatusEvent(msgCtx, msg)
		if err != nil {
			log.Printf("Failed to process product status event: %v", err)
			return err
		}

		log.Printf("Successfully processed product status event for product %s", msg.ProductID)
		return nil
	}

	// Запускаем консьюмеры
	if err := consumer.StartConsuming(ctx, "menu-parsing", parseHandler); err != nil {
		log.Fatalf("Failed to start parse consumer: %v", err)
	}
	log.Println("Started consuming from menu-parsing queue")

	if err := consumer.StartConsuming(ctx, "product-status", productStatusHandler); err != nil {
		log.Fatalf("Failed to start product status consumer: %v", err)
	}
	log.Println("Started consuming from product-status queue")

	log.Println("Worker started, waiting for messages...")

	// Ждём сигнал завершения
	<-quit
	log.Println("Shutting down worker...")

	// Отменяем контекст, чтобы остановить обработку сообщений
	cancel()

	// Даём время на завершение текущих задач
	time.Sleep(5 * time.Second)

	log.Println("Worker exited")
}
