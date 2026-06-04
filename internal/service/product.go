package service

import (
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

func (s *ProductService) Create(product model.Product) (int64, error){
	return s.productRepo.Create(product)
}

func (s *ProductService) Update(product model.Product) error{
	return  s.productRepo.Update(product)
}

func (s *ProductService) Delete(id int64) error{
	return s.productRepo.Delete(id)
}