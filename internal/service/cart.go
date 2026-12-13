package service

import (
	"context"
	"shop/internal/cache"
	"shop/internal/model"
	"shop/internal/repository"
)

type CartService struct {
	cartRepo  *repository.CartRepository
	orderRepo *repository.OrderRepository
	cache     *cache.Products
}

func NewCartService(cartRepo *repository.CartRepository, orderRepo *repository.OrderRepository, productCache *cache.Products) *CartService {
	return &CartService{cartRepo: cartRepo, orderRepo: orderRepo, cache: productCache}
}

func (s *CartService) Get(userID int64) ([]model.CartItem, error) {
	return s.cartRepo.GetByUserID(userID)
}

func (s *CartService) Add(userID, productID int64, quantity int, size string) error {
	return s.cartRepo.Upsert(userID, productID, quantity, size)
}

func (s *CartService) Update(id, userID int64, quantity int) error {
	return s.cartRepo.UpdateQuantity(id, userID, quantity)
}

func (s *CartService) Remove(id, userID int64) error {
	return s.cartRepo.Delete(id, userID)
}

func (s *CartService) Checkout(ctx context.Context, userID int64) (*model.Order, error) {
	order, err := s.orderRepo.Checkout(userID)
	if err != nil {
		return nil, err
	}
	invalidateOrderItems(ctx, s.cache, order.Items)
	return order, nil
}
