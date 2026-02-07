package service

import (
	"context"
	"fmt"

	"menu-service/internal/domain"
	"menu-service/internal/repository"
)

// MenuService - сервис для работы с меню
type MenuService interface {
	GetMenu(ctx context.Context, menuID string) (*domain.Menu, error)
}

type menuService struct {
	menuRepo repository.MenuRepository
}

func NewMenuService(menuRepo repository.MenuRepository) MenuService {
	return &menuService{menuRepo: menuRepo}
}

func (s *menuService) GetMenu(ctx context.Context, menuID string) (*domain.Menu, error) {
	menu, err := s.menuRepo.GetByID(ctx, menuID)
	if err != nil {
		return nil, fmt.Errorf("failed to get menu: %w", err)
	}
	if menu == nil {
		return nil, fmt.Errorf("menu not found: %s", menuID)
	}
	return menu, nil
}
