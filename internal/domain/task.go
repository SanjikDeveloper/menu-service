package domain

import (
	"time"

	"github.com/google/uuid"
)

// ParsingTask - menu parsing task
type ParsingTask struct {
	ID             string     `bson:"_id" json:"task_id"`
	Status         TaskStatus `bson:"status" json:"status"`
	SpreadsheetID  string     `bson:"spreadsheet_id" json:"spreadsheet_id"`
	RestaurantName string     `bson:"restaurant_name" json:"restaurant_name"`
	MenuID         string     `bson:"menu_id,omitempty" json:"menu_id,omitempty"`
	ErrorMessage   string     `bson:"error_message,omitempty" json:"error,omitempty"`
	RetryCount     int        `bson:"retry_count" json:"retry_count"`
	CreatedAt      time.Time  `bson:"created_at" json:"created_at"`
	UpdatedAt      time.Time  `bson:"updated_at" json:"updated_at"`
}

// TaskStatus - статус задачи
type TaskStatus string

const (
	TaskStatusQueued     TaskStatus = "queued"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
)

// NewParsingTask creates a new parsing task
func NewParsingTask(spreadsheetID, restaurantName string) *ParsingTask {
	now := time.Now().UTC()
	return &ParsingTask{
		ID:             uuid.New().String(),
		Status:         TaskStatusQueued,
		SpreadsheetID:  spreadsheetID,
		RestaurantName: restaurantName,
		RetryCount:     0,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}
