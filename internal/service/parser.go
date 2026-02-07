package service

import (
	"context"
	"fmt"

	"menu-service/internal/domain"
	"menu-service/internal/parser"
	"menu-service/internal/queue"
	"menu-service/internal/repository"
)

// ParserService - service for menu parsing
type ParserService interface {
	CreateParseTask(ctx context.Context, spreadsheetID, restaurantName string) (*domain.ParsingTask, error)
	ProcessParseTask(ctx context.Context, msg *queue.ParseMenuMessage) error
	GetTask(ctx context.Context, taskID string) (*domain.ParsingTask, error)
}

type parserService struct {
	taskRepo     repository.TaskRepository
	menuRepo     repository.MenuRepository
	queueProd    queue.Producer
	sheetsParser parser.SheetsParser
}

// NewParserService creates a new parsing service
func NewParserService(
	taskRepo repository.TaskRepository,
	menuRepo repository.MenuRepository,
	queueProd queue.Producer,
	sheetsParser parser.SheetsParser,
) ParserService {
	return &parserService{
		taskRepo:     taskRepo,
		menuRepo:     menuRepo,
		queueProd:    queueProd,
		sheetsParser: sheetsParser,
	}
}

func (s *parserService) CreateParseTask(ctx context.Context, spreadsheetID, restaurantName string) (*domain.ParsingTask, error) {
	// Создаём задачу
	task := domain.NewParsingTask(spreadsheetID, restaurantName)

	// Сохраняем в БД
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Отправляем в очередь
	msg := &queue.ParseMenuMessage{
		TaskID:         task.ID,
		SpreadsheetID:  spreadsheetID,
		RestaurantName: restaurantName,
		CreatedAt:      task.CreatedAt,
		RetryCount:     0,
	}

	if err := s.queueProd.PublishParseTask(ctx, msg); err != nil {
		// Если не удалось отправить в очередь, помечаем задачу как failed
		_ = s.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusFailed, "", "failed to queue task")
		return nil, fmt.Errorf("failed to publish task: %w", err)
	}

	return task, nil
}

func (s *parserService) ProcessParseTask(ctx context.Context, msg *queue.ParseMenuMessage) error {
	// Обновляем статус на processing
	if err := s.taskRepo.UpdateStatus(ctx, msg.TaskID, domain.TaskStatusProcessing, "", ""); err != nil {
		return fmt.Errorf("failed to update task status: %w", err)
	}

	// Парсим Google Sheets
	menu, err := s.sheetsParser.ParseMenu(ctx, msg.SpreadsheetID)
	if err != nil {
		// Увеличиваем счётчик попыток
		_ = s.taskRepo.IncrementRetry(ctx, msg.TaskID)

		// Если попыток меньше 3, можно requeue (но мы используем DLQ)
		// Обновляем статус на failed
		_ = s.taskRepo.UpdateStatus(ctx, msg.TaskID, domain.TaskStatusFailed, "", err.Error())
		return fmt.Errorf("failed to parse menu: %w", err)
	}

	// Сохраняем меню в БД
	menu.Name = msg.RestaurantName
	if err := s.menuRepo.Create(ctx, menu); err != nil {
		_ = s.taskRepo.UpdateStatus(ctx, msg.TaskID, domain.TaskStatusFailed, "", err.Error())
		return fmt.Errorf("failed to save menu: %w", err)
	}

	// Обновляем задачу - статус completed, сохраняем menu_id
	menuID := menu.ID.Hex()
	if err := s.taskRepo.UpdateStatus(ctx, msg.TaskID, domain.TaskStatusCompleted, menuID, ""); err != nil {
		return fmt.Errorf("failed to update task: %w", err)
	}

	return nil
}

func (s *parserService) GetTask(ctx context.Context, taskID string) (*domain.ParsingTask, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	if task == nil {
		return nil, fmt.Errorf("task not found: %s", taskID)
	}
	return task, nil
}
