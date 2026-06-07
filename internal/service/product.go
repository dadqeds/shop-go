package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
)

type ProductService struct {
    productRepo *repository.ProductRepository
}

func NewProductService(productRepo *repository.ProductRepository) *ProductService {
    return &ProductService{productRepo: productRepo}
}

func (s *ProductService) GetAll() ([]model.Product, error) {
    return s.productRepo.GetAll()
}

func(s *ProductService) GetByID(id int64) (*model.Product, error){
	return s.productRepo.GetByID(id) 
}

func (s *ProductService) Create(product model.Product) (int64, error) {
    if product.Name == "" {
        return 0, fmt.Errorf("название не может быть пустым")
    }
    if product.Price <= 0 {
        return 0, fmt.Errorf("цена должна быть больше нуля")
    }
    if product.Stock < 0 {
        return 0, fmt.Errorf("количество не может быть отрицательным")
    }
    return s.productRepo.Create(product)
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

func (s *ProductService) Delete(id int64) error{
	return s.productRepo.Delete(id)
}