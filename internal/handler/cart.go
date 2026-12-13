package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartService *service.CartService
}

func NewCartHandler(cartService *service.CartService) *CartHandler {
	return &CartHandler{cartService: cartService}
}

type AddToCartRequest struct {
	ProductID int64  `json:"product_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
	Size      string `json:"size"`
}

type UpdateCartRequest struct {
	Quantity int `json:"quantity" binding:"required,min=1"`
}

func (h *CartHandler) Get(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	items, err := h.cartService.Get(userID)
	if err != nil {
		fail(c, http.StatusInternalServerError, "cart.Get", err)
		return
	}
	if items == nil {
		items = []model.CartItem{}
	}
	c.JSON(http.StatusOK, items)
}

func (h *CartHandler) Add(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	var req AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "cart.Add", "неверный формат запроса")
		return
	}
	if err := h.cartService.Add(userID, req.ProductID, req.Quantity, req.Size); err != nil {
		fail(c, http.StatusInternalServerError, "cart.Add", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "добавлено в корзину"})
}

func (h *CartHandler) Update(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "cart.Update", "неверный id")
		return
	}
	var req UpdateCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "cart.Update", "неверный формат запроса")
		return
	}
	if err := h.cartService.Update(id, userID, req.Quantity); err != nil {
		fail(c, http.StatusInternalServerError, "cart.Update", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "обновлено"})
}

func (h *CartHandler) Remove(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "cart.Remove", "неверный id")
		return
	}
	if err := h.cartService.Remove(id, userID); err != nil {
		fail(c, http.StatusInternalServerError, "cart.Remove", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "удалено"})
}

func (h *CartHandler) Checkout(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	order, err := h.cartService.Checkout(c.Request.Context(), userID)
	if err != nil {
		orderFailure(c, "cart.Checkout", err)
		return
	}
	c.JSON(http.StatusCreated, order)
}
