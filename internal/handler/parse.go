package handler

import (
	"net/http"

	"menu-service/internal/service"
	"menu-service/pkg/errors"

	"github.com/gin-gonic/gin"
)

// ParseHandler handles parsing requests
type ParseHandler struct {
	parserService service.ParserService
}

func NewParseHandler(parserService service.ParserService) *ParseHandler {
	return &ParseHandler{parserService: parserService}
}

// ParseRequest - запрос на парсинг
type ParseRequest struct {
	SpreadsheetID  string `json:"spreadsheet_id" binding:"required"`
	RestaurantName string `json:"restaurant_name" binding:"required"`
}

// CreateParseTask - POST /api/v1/parse
func (h *ParseHandler) CreateParseTask(c *gin.Context) {
	var req ParseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := errors.NewValidation(err.Error())
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	task, err := h.parserService.CreateParseTask(c.Request.Context(), req.SpreadsheetID, req.RestaurantName)
	if err != nil {
		appErr := handleError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"task_id": task.ID,
		"status":  task.Status,
	})
}

// GetTask - GET /api/v1/parse/:task_id
func (h *ParseHandler) GetTask(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "task_id is required"})
		return
	}

	task, err := h.parserService.GetTask(c.Request.Context(), taskID)
	if err != nil {
		appErr := handleError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	// Формируем ответ согласно ТЗ
	response := gin.H{
		"task_id":    task.ID,
		"status":     task.Status,
		"created_at": task.CreatedAt,
		"updated_at": task.UpdatedAt,
	}

	if task.MenuID != "" {
		response["menu_id"] = task.MenuID
	}
	if task.ErrorMessage != "" {
		response["error"] = task.ErrorMessage
	}

	c.JSON(http.StatusOK, response)
}
