package service

import (
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
    userRepo  *repository.UserRepository
    jwtSecret string
}

func NewAuthService(userRepo *repository.UserRepository, jwtSecret string) *AuthService {
    return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(email, password, name string) (*model.User, error){
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if user != nil {
		return nil, fmt.Errorf("пользователь с таким email уже существует")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	newUser := model.User{
		Email:        email,
		PasswordHash: string(hash),
		Name:         name,
		Role:         model.RoleClient,
		Balance:      0,
	}

	id, err := s.userRepo.Create(newUser)
	if err != nil {
		return nil, err
	}

	newUser.ID = id
	return &newUser, nil
}

func (s *AuthService) Login(email, password string) (string, error){
	user, err := s.userRepo.GetByEmail(email)
	if err != nil{
		return "", err
	}
	if user == nil{
		return  "", fmt.Errorf("неверный email или пароль")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "",fmt.Errorf("неверный email или пароль")
	}
	token, err := s.GenerateToken(*user)
	if err != nil {
		return "", err
	}
	return token, nil
}

func (s *AuthService) GenerateToken(user model.User) (string, error){
	claims := model.Claims{
		UserID: user.ID,
		Email:  user.Email,
		Role:   user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(s.jwtSecret))
}
