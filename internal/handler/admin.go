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

type AddBalanceRequest struct {
    Amount float64 `json:"amount"`
}

type UpdateStatusRequest struct {
    Status model.OrderStatus `json:"status"`
}


func NewAdminHandler(userService *service.UserService, orderService *service.OrderService) *AdminHandler {
    return &AdminHandler{userService: userService, orderService: orderService}
}

func (h *AdminHandler) GetUsers(c *gin.Context){
	users, err := h.userService.GetAll()
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,users)
}

func (h *AdminHandler) GetOrders(c *gin.Context){
	orders, err := h.orderService.GetAll()
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,orders)
}

func (h *AdminHandler) AddBalance(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	var req AddBalanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат запроса"})
		return
	}
	err = h.userService.AddBalance(id, req.Amount)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "баланс пополнен"})
}

func (h *AdminHandler) UpdateOrderStatus(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	var req UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат запроса"})
		return
	}
	err = h.orderService.UpdateStatus(id,req.Status)
	if err != nil {
		c.JSON(http.StatusBadRequest,gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK,gin.H{"message":"статус обновлён"})
}