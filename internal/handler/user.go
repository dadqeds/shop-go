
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

func (h *UserHandler) Me(c *gin.Context) {
    userID := c.MustGet("userID").(int64)
    user, err := h.userService.GetByID(userID)
    if err != nil || user == nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "не найден"})
        return
    }
    c.JSON(http.StatusOK, user)
}