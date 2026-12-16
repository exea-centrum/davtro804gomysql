package service

import (
	"davtrogomysql/internal/models"
	"davtrogomysql/internal/optimizer"
	"davtrogomysql/internal/repository"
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
	return eng.Run(nil, pieces)
}