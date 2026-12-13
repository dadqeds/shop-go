package main

import (
	"context"
	"gopkg.in/natefinch/lumberjack.v2"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"shop/internal/cache"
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
	logPath := os.Getenv("LOG_FILE")
	if logPath == "" {
		logPath = "logs/shop.jsonl"
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0700); err != nil {
		slog.Error("не удалось создать каталог логов", "error", err)
		os.Exit(1)
	}
	logFile := &lumberjack.Logger{Filename: logPath, MaxSize: 10, MaxAge: 14, MaxBackups: 0, Compress: true}
	defer logFile.Close()
	slog.SetDefault(slog.New(slog.NewJSONHandler(io.MultiWriter(os.Stdout, logFile), nil)))

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		slog.Error("JWT_SECRET не задан")
		os.Exit(1)
	}

	database, err := db.New(os.Getenv("DATABASE_URL"))
	if err != nil {
		slog.Error("postgres не запущен", "error", middleware.SafeError(err))
		os.Exit(1)
	}
	defer database.Close()
	productCache, err := cache.NewProducts(os.Getenv("REDIS_URL"))
	if err != nil {
		slog.Error("неверный REDIS_URL")
		os.Exit(1)
	}
	defer productCache.Close()

	userRepo := repository.NewUserRepository(database)
	productRepo := repository.NewProductRepository(database)
	orderRepo := repository.NewOrderRepository(database)
	tokenRepo := repository.NewTokenRepository(database)
	cartRepo := repository.NewCartRepository(database)

	authService := service.NewAuthService(userRepo, tokenRepo, jwtSecret)
	productService := service.NewProductService(productRepo, productCache)
	userService := service.NewUserService(userRepo)
	orderService := service.NewOrderService(orderRepo, productCache)
	cartService := service.NewCartService(cartRepo, orderRepo, productCache)

	authHandler := handler.NewAuthHandler(authService)
	productHandler := handler.NewProductHandler(productService)
	adminHandler := handler.NewAdminHandler(userService, orderService)
	userHandler := handler.NewUserHandler(userService)
	orderHandler := handler.NewOrderHandler(orderService)
	cartHandler := handler.NewCartHandler(cartService)

	r := gin.New()
	r.Use(middleware.LoggerMiddleware())
	r.Use(middleware.Recovery())
	r.Use(middleware.CORSMiddleware())

	r.POST("/api/auth/register", middleware.RateLimitMiddleware(), authHandler.Register)
	r.POST("/api/auth/login", middleware.RateLimitMiddleware(), authHandler.Login)
	r.POST("/api/auth/refresh", authHandler.Refresh)
	r.GET("/api/products", productHandler.GetAll)
	r.GET("/api/products/:id", productHandler.GetByID)

	auth := r.Group("/api")
	auth.Use(middleware.AuthMiddleware(jwtSecret, userService.GetByID))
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
	admin.Use(middleware.AuthMiddleware(jwtSecret, userService.GetByID), middleware.AdminMiddleware())
	admin.GET("/users", adminHandler.GetUsers)
	admin.GET("/orders", adminHandler.GetOrders)
	admin.PUT("/orders/:id/status", adminHandler.UpdateOrderStatus)
	admin.POST("/products", productHandler.Create)
	admin.PUT("/products/:id", productHandler.Update)
	admin.DELETE("/products/:id", productHandler.Delete)

	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{Addr: addr, Handler: r, ReadHeaderTimeout: 5 * time.Second}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("ошибка сервера", "error", err)
			os.Exit(1)
		}
	}()
	slog.Info("сервер запущен", "addr", addr)

	go func() {
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		for range ticker.C {
			if err := logFile.Rotate(); err != nil {
				slog.Error("ротация логов", "error", err)
			}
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
