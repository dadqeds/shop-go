package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"shop/internal/db"
	"shop/internal/handler"
	"shop/internal/middleware"
	"shop/internal/repository"
	"shop/internal/service"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		slog.Error("JWT_SECRET не задан")
		os.Exit(1)
	}

	database := db.New()

	userRepo := repository.NewUserRepository(database)
	productRepo := repository.NewProductRepository(database)
	orderRepo := repository.NewOrderRepository(database)
	tokenRepo := repository.NewTokenRepository(database)
	cartRepo := repository.NewCartRepository(database)

	authService := service.NewAuthService(userRepo, tokenRepo, jwtSecret)
	productService := service.NewProductService(productRepo)
	userService := service.NewUserService(userRepo)
	orderService := service.NewOrderService(orderRepo)
	cartService := service.NewCartService(cartRepo, orderRepo)

	authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)
	adminHandler := handler.NewAdminHandler(userService, orderService)
	userHandler := handler.NewUserHandler(userService)
	orderHandler := handler.NewOrderHandler(orderService)
	cartHandler := handler.NewCartHandler(cartService)

	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.CORSMiddleware())
	r.Use(gin.Recovery())

	r.POST("/api/auth/register", middleware.RateLimitMiddleware(), authHandler.Register)
	r.POST("/api/auth/login", middleware.RateLimitMiddleware(), authHandler.Login)
	r.POST("/api/auth/refresh", authHandler.Refresh)
	r.GET("/api/products", productHandler.GetAll)
	r.GET("/api/products/:id", productHandler.GetByID)

	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware(jwtSecret))
	auth.POST("/orders", orderHandler.Create)
	auth.GET("/orders", orderHandler.GetMyOrders)
	auth.GET("/orders/:id", orderHandler.GetByID)
	auth.POST("/orders/:id/cancel", orderHandler.Cancel)
	auth.GET("/cart", cartHandler.Get)
	auth.POST("/cart", cartHandler.Add)
	auth.PUT("/cart/:id", cartHandler.Update)
	auth.DELETE("/cart/:id", cartHandler.Remove)
	auth.POST("/cart/checkout", cartHandler.Checkout)
	auth.GET("/me", userHandler.Me)
	auth.PUT("/me", userHandler.UpdateMe)

	admin := r.Group("/api/admin")
	admin.Use(middleware.AuthMiddleware(jwtSecret), middleware.AdminMiddleware())
	admin.GET("/users", adminHandler.GetUsers)
	admin.POST("/users/:id/balance", adminHandler.AddBalance)
	admin.GET("/orders", adminHandler.GetOrders)
	admin.PUT("/orders/:id/status", adminHandler.UpdateOrderStatus)
	admin.POST("/products", productHandler.Create)
	admin.PUT("/products/:id", productHandler.Update)
	admin.DELETE("/products/:id", productHandler.Delete)

	srv := &http.Server{Addr: ":8080", Handler: r}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("ошибка сервера", "error", err)
			os.Exit(1)
		}
	}()
	slog.Info("сервер запущен", "addr", ":8080")

	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := tokenRepo.DeleteExpired(); err != nil {
				slog.Error("очистка токенов", "error", err)
			}
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("завершение работы сервера...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("принудительное завершение", "error", err)
	}
	slog.Info("сервер остановлен")
}
