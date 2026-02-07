package handler

import (
	"net/http"

	"menu-service/internal/service"

	"github.com/gin-gonic/gin"
)

// MenuHandler - обработчик запросов меню
type MenuHandler struct {
	menuService service.MenuService
}

func NewMenuHandler(menuService service.MenuService) *MenuHandler {
	return &MenuHandler{menuService: menuService}
}

// GetMenu - GET /api/v1/menu/:menu_id
func (h *MenuHandler) GetMenu(c *gin.Context) {
	menuID := c.Param("menu_id")
	if menuID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "menu_id is required"})
		return
	}

	menu, err := h.menuService.GetMenu(c.Request.Context(), menuID)
	if err != nil {
		appErr := handleError(err)
		c.JSON(appErr.Code, gin.H{"error": appErr.Message})
		return
	}

	c.JSON(http.StatusOK, menu)
}
