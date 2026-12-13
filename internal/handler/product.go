package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateProductRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	ImageURL    string  `json:"image_url"`
	Category    string  `json:"category"`
	Size        string  `json:"size"`
	Stock       int     `json:"stock" binding:"min=0"`
}

type ProductHandler struct {
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetAll(c *gin.Context) {
	filter := model.ProductFilter{
		Search:   c.Query("search"),
		Category: c.Query("category"),
		Sort:     c.Query("sort"),
	}
	if v := c.Query("min_price"); v != "" {
		filter.MinPrice, _ = strconv.ParseFloat(v, 64)
	}
	if v := c.Query("max_price"); v != "" {
		filter.MaxPrice, _ = strconv.ParseFloat(v, 64)
	}
	filter.Limit, _ = strconv.Atoi(c.DefaultQuery("limit", "20"))
	filter.Offset, _ = strconv.Atoi(c.DefaultQuery("offset", "0"))
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 20
	}
	if filter.Offset < 0 {
		filter.Offset = 0
	}
	products, err := h.productService.GetAll(filter)
	if err != nil {
		fail(c, http.StatusInternalServerError, "product.GetAll", err)
		return
	}
	c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "product.GetByID", "неверный id")
		return
	}
	product, err := h.productService.GetByID(c.Request.Context(), id)
	if err != nil {
		fail(c, http.StatusInternalServerError, "product.GetByID", err)
		return
	}
	if product == nil {
		reject(c, http.StatusNotFound, "product.GetByID", "товар не найден")
		return
	}
	c.JSON(http.StatusOK, product)
}

func (h *ProductHandler) Create(c *gin.Context) {
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "product.Create", "неверный формат запроса")
		return
	}
	product := model.Product{
		Name: req.Name, Description: req.Description, Price: req.Price,
		ImageURL: req.ImageURL, Category: req.Category, Size: req.Size, Stock: req.Stock,
	}
	p, err := h.productService.Create(product)
	if err != nil {
		fail(c, http.StatusBadRequest, "product.Create", err)
		return
	}
	c.JSON(http.StatusCreated, p)
}

func (h *ProductHandler) Update(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "product.Update", "неверный id")
		return
	}
	existing, err := h.productService.GetByID(c.Request.Context(), id)
	if err != nil {
		fail(c, http.StatusBadRequest, "product.Update", err)
		return
	}
	if existing == nil {
		reject(c, http.StatusNotFound, "product.Update", "товар не найден")
		return
	}
	var req CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "product.Update", "неверный формат запроса")
		return
	}
	p := model.Product{
		ID: id, Name: req.Name, Description: req.Description, Price: req.Price,
		ImageURL: req.ImageURL, Category: req.Category, Size: req.Size, Stock: req.Stock,
	}
	if err = h.productService.Update(c.Request.Context(), p); err != nil {
		fail(c, http.StatusInternalServerError, "product.Update", err)
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProductHandler) Delete(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		reject(c, http.StatusBadRequest, "product.Delete", "неверный id")
		return
	}
	if err = h.productService.Delete(c.Request.Context(), id); err != nil {
		fail(c, http.StatusBadRequest, "product.Delete", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "товар удалён"})
}
