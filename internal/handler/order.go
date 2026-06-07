package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct{
	orderService *service.OrderService
}

type OrderRequest struct {
    Items []OrderItemRequest `json:"items"`
}

type OrderItemRequest struct {
    ProductID int64 `json:"product_id"`
    Quantity  int   `json:"quantity"`
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler{
	return &OrderHandler{orderService: orderService}
}

func (h *OrderHandler) Create(c *gin.Context){
	userID := c.MustGet("userID").(int64)
	var req OrderRequest
	if err := c.ShouldBindJSON(&req); err != nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат запроса"})
    	return
	}
	items := make([]model.OrderItem, len(req.Items))
	for i, item := range req.Items {
		items[i] = model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	} 
	order, err := h.orderService.Create(userID, items)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

func (h *OrderHandler) GetMyOrders(c *gin.Context) {
    userID := c.MustGet("userID").(int64)
    orders, err := h.orderService.GetByUserID(userID)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, orders)
}

func (h *OrderHandler) GetByID(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	order, err := h.orderService.GetByID(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,order)
}