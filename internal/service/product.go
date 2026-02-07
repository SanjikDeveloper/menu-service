package service

import (
	"context"
	"fmt"

	"menu-service/internal/domain"
	"menu-service/internal/queue"
	"menu-service/internal/repository"
)

// ProductService - сервис для работы с продуктами
type ProductService interface {
	UpdateProductStatus(ctx context.Context, menuID, productID string, req *domain.StatusUpdateRequest, userID string) error
	ProcessProductStatusEvent(ctx context.Context, msg *queue.ProductStatusMessage) error
}

type productService struct {
	productRepo repository.ProductRepository
	menuRepo    repository.MenuRepository
	queueProd   queue.Producer
}

func NewProductService(
	productRepo repository.ProductRepository,
	menuRepo repository.MenuRepository,
	queueProd queue.Producer,
) ProductService {
	return &productService{
		productRepo: productRepo,
		menuRepo:    menuRepo,
		queueProd:   queueProd,
	}
}

func (s *productService) UpdateProductStatus(ctx context.Context, menuID, productID string, req *domain.StatusUpdateRequest, userID string) error {
	// Получаем текущий статус продукта
	product, err := s.productRepo.GetProductByExtID(ctx, menuID, productID)
	if err != nil {
		return fmt.Errorf("failed to get product: %w", err)
	}
	if product == nil {
		return fmt.Errorf("product not found")
	}

	oldStatus := product.Status
	newStatus := string(req.Status)

	// Отправляем событие в очередь
	msg := &queue.ProductStatusMessage{
		EventType: string(domain.EventTypeProductStatusChanged),
		ProductID: productID,
		MenuID:    menuID,
		OldStatus: oldStatus,
		NewStatus: newStatus,
		Reason:    req.Reason,
		Timestamp: domain.ProductStatusEvent{}.Timestamp, // Будет установлено в worker
		UserID:    userID,
	}

	if err := s.queueProd.PublishProductStatus(ctx, msg); err != nil {
		return fmt.Errorf("failed to publish status event: %w", err)
	}

	return nil
}

func (s *productService) ProcessProductStatusEvent(ctx context.Context, msg *queue.ProductStatusMessage) error {
	// Обновляем статус продукта в БД
	status := domain.ProductStatus(msg.NewStatus)
	if err := s.productRepo.UpdateProductStatus(ctx, msg.MenuID, msg.ProductID, status); err != nil {
		return fmt.Errorf("failed to update product status: %w", err)
	}

	// Создаём запись в аудите
	event := &domain.ProductStatusEvent{
		ProductID: msg.ProductID,
		EventType: domain.EventType(msg.EventType),
		OldStatus: msg.OldStatus,
		NewStatus: msg.NewStatus,
		Reason:    msg.Reason,
		UserID:    msg.UserID,
	}

	if err := s.productRepo.CreateAuditEvent(ctx, event); err != nil {
		return fmt.Errorf("failed to create audit event: %w", err)
	}

	return nil
}
