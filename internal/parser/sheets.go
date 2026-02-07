package parser

import (
	"context"
	"fmt"
	"strings"

	"menu-service/internal/domain"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"
)

// SheetsParser - парсер Google Sheets
// Почему интерфейс? Можно мокать для тестов, можно заменить на другой источник данных
type SheetsParser interface {
	ParseMenu(ctx context.Context, spreadsheetID string) (*domain.Menu, error)
}

type sheetsParser struct {
	service *sheets.Service
}

// NewSheetsParser - создаёт новый парсер Google Sheets
// credentialsPath - путь к JSON файлу с credentials Service Account
func NewSheetsParser(ctx context.Context, credentialsPath string) (SheetsParser, error) {
	// Если путь не указан, используем Application Default Credentials
	var opts []option.ClientOption
	if credentialsPath != "" {
		opts = append(opts, option.WithCredentialsFile(credentialsPath))
	}

	service, err := sheets.NewService(ctx, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to create sheets service: %w", err)
	}

	return &sheetsParser{service: service}, nil
}

func (p *sheetsParser) ParseMenu(ctx context.Context, spreadsheetID string) (*domain.Menu, error) {
	// Читаем все листы из таблицы
	// Почему все? По ТЗ нужно прочитать все строки и сгруппировать данные

	// Получаем метаданные таблицы
	spreadsheet, err := p.service.Spreadsheets.Get(spreadsheetID).Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get spreadsheet: %w", err)
	}

	menu := &domain.Menu{
		Name:             spreadsheet.Properties.Title,
		RestaurantID:     spreadsheetID, // Используем spreadsheet_id как restaurant_id
		Products:         []domain.Product{},
		Attributes:       []domain.Attribute{},
		AttributesGroups: []domain.AttributesGroup{},
	}

	// Парсим каждый лист
	for _, sheet := range spreadsheet.Sheets {
		sheetData, err := p.service.Spreadsheets.Values.Get(spreadsheetID, sheet.Properties.Title).Context(ctx).Do()
		if err != nil {
			return nil, fmt.Errorf("failed to get sheet %s: %w", sheet.Properties.Title, err)
		}

		// Парсим данные листа
		if err := p.parseSheet(sheet.Properties.Title, sheetData.Values, menu); err != nil {
			return nil, fmt.Errorf("failed to parse sheet %s: %w", sheet.Properties.Title, err)
		}
	}

	return menu, nil
}

// parseSheet - парсит один лист таблицы
// Это упрощённая версия - в реальности нужно адаптировать под конкретный формат таблицы
func (p *sheetsParser) parseSheet(sheetName string, rows [][]interface{}, menu *domain.Menu) error {
	if len(rows) == 0 {
		return nil
	}

	// Предполагаем, что первая строка - заголовки
	headers := p.rowToStrings(rows[0])

	// Парсим продукты (начиная со второй строки)
	for i := 1; i < len(rows); i++ {
		row := p.rowToStrings(rows[i])
		if len(row) == 0 {
			continue
		}

		product := domain.Product{
			ExtID:    p.getValue(row, headers, "id"),
			Name:     p.getValue(row, headers, "name"),
			Category: p.getValue(row, headers, "category"),
			Status:   "available", // По умолчанию
			Data:     make(map[string]interface{}),
		}

		// Парсим цену
		if priceStr := p.getValue(row, headers, "price"); priceStr != "" {
			var price float64
			fmt.Sscanf(priceStr, "%f", &price)
			product.Price = price
		}

		// Все остальные колонки идём в Data
		for j, header := range headers {
			if j < len(row) {
				key := strings.ToLower(strings.TrimSpace(header))
				if key != "id" && key != "name" && key != "price" && key != "category" {
					product.Data[key] = row[j]
				}
			}
		}

		menu.Products = append(menu.Products, product)
	}

	return nil
}

// rowToStrings - конвертирует строку в массив строк
func (p *sheetsParser) rowToStrings(row []interface{}) []string {
	result := make([]string, len(row))
	for i, cell := range row {
		if cell != nil {
			result[i] = fmt.Sprintf("%v", cell)
		}
	}
	return result
}

// getValue - получает значение из строки по имени колонки
func (p *sheetsParser) getValue(row []string, headers []string, columnName string) string {
	columnName = strings.ToLower(strings.TrimSpace(columnName))
	for i, header := range headers {
		if strings.ToLower(strings.TrimSpace(header)) == columnName && i < len(row) {
			return row[i]
		}
	}
	return ""
}
