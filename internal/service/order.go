package service

import (
	"context"
	"shop/internal/cache"
	"shop/internal/model"
	"shop/internal/repository"
)

type OrderService struct {
	orderRepo *repository.OrderRepository
	cache     *cache.Products
}

func NewOrderService(orderRepo *repository.OrderRepository, productCache *cache.Products) *OrderService {
	return &OrderService{orderRepo: orderRepo, cache: productCache}
}

func (s *OrderService) GetAll(limit, offset int) ([]model.Order, error) {
	return s.orderRepo.GetAll(limit, offset)
}

func (s *OrderService) GetByID(id int64) (*model.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderService) Create(ctx context.Context, userID int64, items []model.OrderItem) (*model.Order, error) {
	order, err := s.orderRepo.Create(userID, items)
	if err != nil {
		return nil, err
	}
	invalidateOrderItems(ctx, s.cache, order.Items)
	return order, nil
}

func (s *OrderService) GetByUserID(id int64, status model.OrderStatus, limit, offset int) ([]model.Order, error) {
	return s.orderRepo.GetByUserID(id, status, limit, offset)
}

func (s *OrderService) UpdateStatus(ctx context.Context, id int64, status model.OrderStatus) error {
	if status == model.StatusCancelled {
		return s.Cancel(ctx, id, 0)
	}
	return s.orderRepo.UpdateStatus(id, status)
}

func (s *OrderService) Cancel(ctx context.Context, id, userID int64) error {
	ids, err := s.orderRepo.CancelAndGetProducts(id, userID)
	if err != nil {
		return err
	}
	for _, id := range ids {
		s.cache.Invalidate(context.WithoutCancel(ctx), id)
	}
	return nil
}

func invalidateOrderItems(ctx context.Context, productCache *cache.Products, items []model.OrderItem) {
	seen := make(map[int64]bool, len(items))
	for _, item := range items {
		if !seen[item.ProductID] {
			productCache.Invalidate(context.WithoutCancel(ctx), item.ProductID)
		}
		seen[item.ProductID] = true
	}
}
