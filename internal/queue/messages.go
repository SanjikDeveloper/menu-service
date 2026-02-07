package queue

import (
	"time"
)

// ParseMenuMessage - сообщение для парсинга меню
// Почему отдельная структура? Типобезопасность, валидация, версионирование
type ParseMenuMessage struct {
	TaskID         string    `json:"task_id"`
	SpreadsheetID  string    `json:"spreadsheet_id"`
	RestaurantName string    `json:"restaurant_name"`
	CreatedAt      time.Time `json:"created_at"`
	RetryCount     int       `json:"retry_count"`
}

// ProductStatusMessage - сообщение об изменении статуса продукта
type ProductStatusMessage struct {
	EventType string    `json:"event_type"`
	ProductID string    `json:"product_id"`
	MenuID    string    `json:"menu_id"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	Reason    string    `json:"reason"`
	Timestamp time.Time `json:"timestamp"`
	UserID    string    `json:"user_id"`
}
