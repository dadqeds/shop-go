package handler

import (
	"net/http"
	"shop/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

type UpdateProfileRequest struct {
	Name            string `json:"name"`
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password" binding:"omitempty,min=6"`
}

func (h *UserHandler) Me(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	user, err := h.userService.GetByID(userID)
	if err != nil {
		fail(c, http.StatusInternalServerError, "user.Me", err)
		return
	}
	if user == nil {
		reject(c, http.StatusNotFound, "user.Me", "не найден")
		return
	}
	c.JSON(http.StatusOK, user)
}

func (h *UserHandler) UpdateMe(c *gin.Context) {
	userID := c.MustGet("userID").(int64)
	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		reject(c, http.StatusBadRequest, "user.UpdateMe", "неверный формат запроса")
		return
	}
	if err := h.userService.UpdateProfile(userID, req.Name, req.CurrentPassword, req.NewPassword); err != nil {
		fail(c, http.StatusBadRequest, "user.UpdateMe", err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "профиль обновлён"})
}
