package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
)

type UserService struct{
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService{
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetAll()([]model.User,error){
	return s.userRepo.GetAll()
}

func (s *UserService) GetByID(id int64) (*model.User,error){
	return s.userRepo.GetByID(id)
}

func (s *UserService) AddBalance(id int64, amount float64) error {
    user, err := s.userRepo.GetByID(id)
    if err != nil {
        return err
    }
    if user == nil {
        return fmt.Errorf("пользователь не найден")
    }
    return s.userRepo.UpdateBalance(id, user.Balance+amount)
}