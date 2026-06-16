package service

import (
	"shop/internal/model"
	"shop/internal/repository"
)

type OrderService struct {
	orderRepo *repository.OrderRepository
}

func NewOrderService(orderRepo *repository.OrderRepository) *OrderService {
	return &OrderService{orderRepo: orderRepo}
}

func (s *OrderService) GetAll(limit, offset int) ([]model.Order, error) {
	return s.orderRepo.GetAll(limit, offset)
}

func (s *OrderService) GetByID(id int64) (*model.Order, error) {
	return s.orderRepo.GetByID(id)
}

func (s *OrderService) Create(userID int64, items []model.OrderItem) (*model.Order, error) {
	return s.orderRepo.Create(userID, items)
}

func (s *OrderService) GetByUserID(id int64, status model.OrderStatus, limit, offset int) ([]model.Order, error) {
	return s.orderRepo.GetByUserID(id, status, limit, offset)
}

func (s *OrderService) UpdateStatus(id int64, status model.OrderStatus) error {
	return s.orderRepo.UpdateStatus(id, status)
}

func (s *OrderService) Cancel(id, userID int64) error {
	return s.orderRepo.Cancel(id, userID)
}
