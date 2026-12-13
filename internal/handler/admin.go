package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	userService  *service.UserService
	orderService *service.OrderService
}

type UpdateStatusRequest struct {
	Status model.OrderStatus `json:"status" binding:"required"`
}

func NewAdminHandler(userService *service.UserService, orderService *service.OrderService) *AdminHandler {
	return &AdminHandler{userService: userService, orderService: orderService}
}

func (h *AdminHandler) GetUsers(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	users, err := h.userService.GetAll(limit, offset)
	if err != nil {
		fail(c, http.StatusInternalServerError, "admin.GetUsers", err)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *AdminHandler) GetOrders(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	orders, err := h.orderService.GetAll(limit, offset)
	if err != nil {
		fail(c, http.StatusInternalServerError, "admin.GetOrders", err)
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *AdminHandler) UpdateOrderStatus(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "admin.UpdateOrderStatus", "неверный id")
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "admin.UpdateOrderStatus", "неверный формат запроса")
		return
	}
	if !req.Status.IsValid() {
		reject(c, http.StatusBadRequest, "admin.UpdateOrderStatus", "недопустимый статус")
		return
	}
	if err = h.orderService.UpdateStatus(c.Request.Context(), id, req.Status); err != nil {
		orderFailure(c, "admin.UpdateOrderStatus", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "статус обновлён"})
}
