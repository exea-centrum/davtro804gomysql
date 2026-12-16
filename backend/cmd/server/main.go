package main

import (
	"log"
	"winpro-go-ts/backend/internal/config"
	"winpro-go-ts/backend/internal/database"
	"winpro-go-ts/backend/internal/handler"
	"winpro-go-ts/backend/internal/repository"
	"winpro-go-ts/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config load error: %v", err)
	}

	db, err := database.New(database.MySQLConfig{
		Host:     cfg.MySQL.Host,
		Port:     cfg.MySQL.Port,
		User:     cfg.MySQL.User,
		Password: cfg.MySQL.Password,
		DBName:   cfg.MySQL.DBName,
		SSLMode:  cfg.MySQL.SSLMode,
	})
	if err != nil {
		log.Fatalf("database connect error: %v", err)
	}
	defer db.Close()

	// Repositories
	orderRepo := repository.NewOrderRepository(db.DB)
	articleRepo := repository.NewArticleRepository(db.DB)
	clientRepo := repository.NewClientRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)

	// Services
	orderService := service.NewOrderService(orderRepo, articleRepo, clientRepo)
	optimizationService := service.NewOptimizationService(orderRepo)

	// Handlers
	h := handler.NewHandler(orderService, optimizationService, userRepo)

	// Start HTTP server
	if err := h.Run(cfg.Server.Address); err != nil {
		log.Fatalf("server error: %v", err)
	}
}