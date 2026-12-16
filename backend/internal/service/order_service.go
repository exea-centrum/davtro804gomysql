package service

import (
	"context"
	"winpro-go-ts/backend/internal/models"
	"winpro-go-ts/backend/internal/repository"
)

type OrderService struct {
	orderRepo   *repository.OrderRepository
	articleRepo *repository.ArticleRepository
	clientRepo  *repository.ClientRepository
}

func NewOrderService(or *repository.OrderRepository, ar *repository.ArticleRepository, cr *repository.ClientRepository) *OrderService {
	return &OrderService{orderRepo: or, articleRepo: ar, clientRepo: cr}
}

func (s *OrderService) GetOrder(ctx context.Context, id int) (*models.Order, error) {
	return s.orderRepo.GetByID(ctx, id)
}

func (s *OrderService) ListOrders(ctx context.Context, limit int) ([]models.Order, error) {
	return s.orderRepo.List(ctx, limit)
}

func (s *OrderService) CreateOrder(ctx context.Context, o *models.Order) error {
	return s.orderRepo.Create(ctx, o)
}

func (s *OrderService) UpdateOrder(ctx context.Context, o *models.Order) error {
	return s.orderRepo.Update(ctx, o)
}