package main

import (
	"log"
	"davtrogomysql/internal/config"
	"davtrogomysql/internal/database"
	"davtrogomysql/internal/handler"
	"davtrogomysql/internal/repository"
	"davtrogomysql/internal/service"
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
		TLS_CA:   cfg.MySQL.TLS_CA,
	})
	if err != nil {
		log.Fatalf("database connect error: %v", err)
	}
	defer db.Close()

	orderRepo := repository.NewOrderRepository(db.DB)
	articleRepo := repository.NewArticleRepository(db.DB)
	clientRepo := repository.NewClientRepository(db.DB)
	userRepo := repository.NewUserRepository(db.DB)

	orderService := service.NewOrderService(orderRepo, articleRepo, clientRepo)
	optimizationService := service.NewOptimizationService(orderRepo)

	h := handler.NewHandler(orderService, optimizationService, userRepo)

	if err := h.Run(cfg.Server.Address); err != nil {
		log.Fatalf("server error: %v", err)
	}
}