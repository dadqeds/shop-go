package handler

import (
	"net/http"
	"shop/internal/model"
	"shop/internal/service"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CreateProductRequest struct {
    Name        string  `json:"name"`
    Description string  `json:"description"`
    Price       float64 `json:"price"`
    ImageURL    string  `json:"image_url"`
    Category    string  `json:"category"`
    Size        string  `json:"size"`
    Stock       int     `json:"stock"`
}

type ProductHandler struct{
	productService *service.ProductService
}

func NewProductHandler(productService *service.ProductService) *ProductHandler{
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetAll(c *gin.Context){
    products, err := h.productService.GetAll()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, products)
}

func (h *ProductHandler) GetByID(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	product, err := h.productService.GetByID(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":err.Error()})
		return
	}
	if product == nil {
    c.JSON(http.StatusNotFound, gin.H{"error": "товар не найден"})
    return
	}
	c.JSON(http.StatusOK,product)
}

func (h *ProductHandler) Create(c *gin.Context){
    var req CreateProductRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат запроса"})
        return
    }
	product := model.Product{
        Name:        req.Name,
        Description: req.Description,
        Price:       req.Price,
        ImageURL:    req.ImageURL,
        Category:    req.Category,
        Size:        req.Size,
        Stock:       req.Stock,
    }

	p,err := h.productService.Create(product)
	if err != nil{
		c.JSON(http.StatusInternalServerError,gin.H{"error": err.Error()})
	return
	}
	c.JSON(http.StatusCreated,p)
}

func (h *ProductHandler) Update(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	product, err := h.productService.GetByID(id)
	if err != nil{
		c.JSON(http.StatusInternalServerError, gin.H{"error":err.Error()})
		return
	}
	if product == nil {
    c.JSON(http.StatusNotFound, gin.H{"error": "товар не найден"})
    return
	}
	 var req CreateProductRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": "неверный формат запроса"})
        return
    }
	p := model.Product{
		ID:          id,
        Name:        req.Name,
     	Description: req.Description,
        Price:       req.Price,
        ImageURL:    req.ImageURL,
        Category:    req.Category,
        Size:        req.Size,
        Stock:       req.Stock,
    }
	err = h.productService.Update(p)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, p)
}

func (h *ProductHandler) Delete(c *gin.Context){
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err!= nil{
		c.JSON(http.StatusBadRequest, gin.H{"error": "неверный id"})
		return
	}
	err = h.productService.Delete(id)
	if err !=nil{
		c.JSON(http.StatusBadRequest, gin.H{"error":err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "товар удалён"})
}