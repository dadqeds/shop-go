package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) GetAll(limit, offset int) ([]model.User, error) {
	return s.userRepo.GetAll(limit, offset)
}

func (s *UserService) GetByID(id int64) (*model.User, error) {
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
	return s.userRepo.AddBalance(id, amount)
}

func (s *UserService) UpdateProfile(id int64, name, currentPassword, newPassword string) error {
	user, err := s.userRepo.GetByID(id)
	if err != nil {
		return err
	}
	if user == nil {
		return fmt.Errorf("пользователь не найден")
	}

	passwordHash := user.PasswordHash
	if newPassword != "" {
		if currentPassword == "" {
			return fmt.Errorf("укажите текущий пароль для его смены")
		}
		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(currentPassword)); err != nil {
			return fmt.Errorf("неверный текущий пароль")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
		if err != nil {
			return err
		}
		passwordHash = string(hash)
	}

	if name == "" {
		name = user.Name
	}
	return s.userRepo.UpdateProfile(id, name, passwordHash)
}
