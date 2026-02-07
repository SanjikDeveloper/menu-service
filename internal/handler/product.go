package handler

import (
	"net/http"

	"menu-service/internal/domain"
	"menu-service/internal/service"
	"menu-service/pkg/errors"

	"github.com/gin-gonic/gin"
)

// ProductHandler - обработчик запросов продуктов
type ProductHandler struct {
	productService service.ProductService
}

func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

// UpdateProductStatus - PATCH /api/v1/products/:product_id/status
func (h *ProductHandler) UpdateProductStatus(c *gin.Context) {
	productID := c.Param("product_id")
	if productID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "product_id is required"})
		return
	}

	menuID := c.Query("menu_id")
	if menuID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "menu_id query parameter is required"})
		return
	}

	var req domain.StatusUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := errors.NewValidation(err.Error())
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	// Валидация статуса
	if req.Status != domain.ProductStatusAvailable &&
		req.Status != domain.ProductStatusNotAvailable &&
		req.Status != domain.ProductStatusDeleted {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	// Получаем user_id из заголовка (в реальности из JWT токена)
	userID := c.GetHeader("X-User-ID")
	if userID == "" {
		userID = "system" // По умолчанию
	}

	err := h.productService.UpdateProductStatus(c.Request.Context(), menuID, productID, &req, userID)
	if err != nil {
		appErr := handleError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"success": true,
		"message": "Status update queued",
	})
}
