package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

type OrderRequest struct {
	Items []OrderItemRequest `json:"items"`
}

type OrderItemRequest struct {
	ProductID int64 `json:"product_id"`
	Quantity  int   `json:"quantity"`
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "order.Create", "неверный формат запроса")
		return
	}
	items := make([]model.OrderItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = model.OrderItem{ProductID: item.ProductID, Quantity: item.Quantity}
	}
	order, err := h.orderService.Create(c.Request.Context(), userID, items)
	if err != nil {
		orderFailure(c, "order.Create", err)
		return
	}
	c.JSON(http.StatusCreated, order)
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	status := model.OrderStatus(c.Query("status"))
	if status != "" && !status.IsValid() {
		reject(c, http.StatusBadRequest, "order.GetMyOrders", "недопустимый статус")
		return
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	orders, err := h.orderService.GetByUserID(userID, status, limit, offset)
	if err != nil {
		fail(c, http.StatusInternalServerError, "order.GetMyOrders", err)
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) GetByID(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	role := c.MustGet("role").(model.Role)
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "order.GetByID", "неверный id")
		return
	}
	order, err := h.orderService.GetByID(id)
	if err != nil {
		fail(c, http.StatusInternalServerError, "order.GetByID", err)
		return
	}
	if order == nil {
		reject(c, http.StatusNotFound, "order.GetByID", "заказ не найден")
		return
	}
	if order.UserID != userID && role != model.RoleAdmin {
		reject(c, http.StatusForbidden, "order.GetByID", "доступ запрещён")
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) Cancel(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "order.Cancel", "неверный id")
		return
	}
	if err := h.orderService.Cancel(c.Request.Context(), id, userID); err != nil {
		orderFailure(c, "order.Cancel", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "заказ отменён"})
}
