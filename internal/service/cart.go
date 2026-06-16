package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
)

type CartService struct {
	cartRepo  *repository.CartRepository
	orderRepo *repository.OrderRepository
}

func NewCartService(cartRepo *repository.CartRepository, orderRepo *repository.OrderRepository) *CartService {
	return &CartService{cartRepo: cartRepo, orderRepo: orderRepo}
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

func (s *CartService) Checkout(userID int64) (*model.Order, error) {
	items, err := s.cartRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("корзина пуста")
	}

	orderItems := make([]model.OrderItem, len(items))
	for i, item := range items {
		orderItems[i] = model.OrderItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
		}
	}

	order, err := s.orderRepo.Create(userID, orderItems)
	if err != nil {
		return nil, err
	}

	_ = s.cartRepo.Clear(userID)
	return order, nil
}
