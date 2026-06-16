package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
	"time"
)

type ProductService struct {
	productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
	return &ProductService{productRepo: productRepo}
}

func (s *ProductService) GetAll(filter model.ProductFilter) ([]model.Product, error) {
	return s.productRepo.GetAll(filter)
}

func (s *ProductService) GetByID(id int64) (*model.Product, error) {
	return s.productRepo.GetByID(id)
}

func (s *ProductService) Create(product model.Product) (*model.Product, error) {
	if product.Name == "" {
		return nil, fmt.Errorf("название не может быть пустым")
	}
	if product.Price <= 0 {
		return nil, fmt.Errorf("цена должна быть больше нуля")
	}
	if product.Stock < 0 {
		return nil, fmt.Errorf("количество не может быть отрицательным")
	}
	id, err := s.productRepo.Create(product)
	if err != nil {
		return nil, err
	}
	product.ID = id
	product.CreatedAt = time.Now().UTC()
	return &product, nil
}

func (s *ProductService) Update(product model.Product) error {
	if product.Name == "" {
		return fmt.Errorf("название не может быть пустым")
	}
	if product.Price <= 0 {
		return fmt.Errorf("цена должна быть больше нуля")
	}
	if product.Stock < 0 {
		return fmt.Errorf("количество не может быть отрицательным")
	}
	return s.productRepo.Update(product)
}

func (s *ProductService) Delete(id int64) error {
	return s.productRepo.Delete(id)
}
