package main

import (
	"log"
	"os"
	"shop/internal/db"
	"shop/internal/handler"
	"shop/internal/middleware"
	"shop/internal/repository"
	"shop/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
    jwtSecret := os.Getenv("JWT_SECRET")
    if jwtSecret == "" {
        log.Fatal("JWT_SECRET не задан")
    }

    database := db.New()

    userRepo := repository.NewUserRepository(database)
	productRepo := repository.NewProductRepository(database)
	orderRepo := repository.NewOrderRepository(database)


    authService := service.NewAuthService(userRepo, jwtSecret)
	productService := service.NewProductService(productRepo)
	userService := service.NewUserService(userRepo)
	orderService := service.NewOrderService(orderRepo)

    authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)
	adminHandler := handler.NewAdminHandler(userService, orderService)
	userHandler := handler.NewUserHandler(userService)

    r := gin.Default()

    r.POST("/api/auth/register", authHandler.Register)
    r.POST("/api/auth/login", authHandler.Login)
    r.GET("/api/products", productHandler.GetAll)
    r.GET("/api/products/:id", productHandler.GetByID)

	auth := r.Group("/api")
	orderHandler := handler.NewOrderHandler(orderService)
	auth.Use(middleware.AuthMiddleware(jwtSecret))
	auth.POST("/orders", orderHandler.Create)
	auth.GET("/orders", orderHandler.GetMyOrders)
	auth.GET("/orders/:id", orderHandler.GetByID)
	auth.GET("/me", userHandler.Me)



    admin := r.Group("/api/admin")
    admin.Use(middleware.AuthMiddleware(jwtSecret), middleware.AdminMiddleware())
    admin.GET("/users", adminHandler.GetUsers)
    admin.POST("/users/:id/balance", adminHandler.AddBalance)
    admin.GET("/orders", adminHandler.GetOrders)
    admin.PUT("/orders/:id/status", adminHandler.UpdateOrderStatus)
    admin.POST("/products", productHandler.Create)
    admin.PUT("/products/:id", productHandler.Update)
    admin.DELETE("/products/:id", productHandler.Delete)



    r.Run(":8080")
}