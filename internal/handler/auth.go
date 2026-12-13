package handler

import (
	"net/http"
	"shop/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type RegisterRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	Name     string `json:"name" binding:"required"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "auth.Register", "неверный формат запроса")
		return
	}
	user, err := h.authService.Register(req.Email, req.Password, req.Name)
	if err != nil {
		fail(c, http.StatusBadRequest, "auth.Register", err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "auth.Login", "неверный формат запроса")
		return
	}
	accessToken, refreshToken, err := h.authService.Login(req.Email, req.Password)
	if err != nil {
		fail(c, http.StatusBadRequest, "auth.Login", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "auth.Refresh", "неверный формат запроса")
		return
	}
	accessToken, refreshToken, err := h.authService.Refresh(req.RefreshToken)
	if err != nil {
		fail(c, http.StatusUnauthorized, "auth.Refresh", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}
