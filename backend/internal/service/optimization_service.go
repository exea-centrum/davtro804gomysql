package service

import (
	"winpro-go-ts/backend/internal/models"
	"winpro-go-ts/backend/internal/optimizer"
	"winpro-go-ts/backend/internal/repository"
)

type OptimizationService struct {
	orderRepo *repository.OrderRepository
	engine    *optimizer.Engine
}

func NewOptimizationService(or *repository.OrderRepository) *OptimizationService {
	return &OptimizationService{orderRepo: or, engine: nil}
}

func (s *OptimizationService) RunOptimization(params *models.OptimizationParams, pieces []models.OptimizationPiece) ([]models.OptimizationOutput, error) {
	eng := optimizer.NewEngine(params)
	if err := eng.ValidateParams(); err != nil {
		return nil, err
	}

	// In WinPro, orders come from commande table; here we accept pieces directly.
	return eng.Run(nil, pieces)
}