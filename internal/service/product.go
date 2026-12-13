package service

import (
	"context"
	"fmt"
	"shop/internal/cache"
	"shop/internal/model"
	"shop/internal/repository"
	"time"
)

type ProductService struct {
	productRepo *repository.ProductRepository
	cache       *cache.Products
}

func NewProductService(productRepo *repository.ProductRepository, productCache *cache.Products) *ProductService {
	return &ProductService{productRepo: productRepo, cache: productCache}
}

func (s *ProductService) GetAll(filter model.ProductFilter) ([]model.Product, error) {
	return s.productRepo.GetAll(filter)
}

func (s *ProductService) GetByID(ctx context.Context, id int64) (*model.Product, error) {
	return s.cache.Get(ctx, id, func() (*model.Product, error) { return s.productRepo.GetByID(id) })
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

func (s *ProductService) Update(ctx context.Context, product model.Product) error {
	if product.Name == "" {
		return fmt.Errorf("название не может быть пустым")
	}
	if product.Price <= 0 {
		return fmt.Errorf("цена должна быть больше нуля")
	}
	if product.Stock < 0 {
		return fmt.Errorf("количество не может быть отрицательным")
	}
	if err := s.productRepo.Update(product); err != nil {
		return err
	}
	s.cache.Invalidate(context.WithoutCancel(ctx), product.ID)
	return nil
}

func (s *ProductService) Delete(ctx context.Context, id int64) error {
	if err := s.productRepo.Delete(id); err != nil {
		return err
	}
	s.cache.Invalidate(context.WithoutCancel(ctx), id)
	return nil
}
