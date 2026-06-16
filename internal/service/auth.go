package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"shop/internal/model"
	"shop/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo  *repository.UserRepository
	tokenRepo *repository.TokenRepository
	jwtSecret string
}

func NewAuthService(userRepo *repository.UserRepository, tokenRepo *repository.TokenRepository, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, tokenRepo: tokenRepo, jwtSecret: jwtSecret}
}

func (s *AuthService) Register(email, password, name string) (*model.User, error) {
	existing, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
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
	}
	id, err := s.userRepo.Create(newUser)
	if err != nil {
		return nil, err
	}
	newUser.ID = id
	newUser.CreatedAt = time.Now().UTC()
	return &newUser, nil
}

func (s *AuthService) Login(email, password string) (accessToken, refreshToken string, err error) {
	user, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", "", err
	}
	if user == nil {
		return "", "", fmt.Errorf("неверный email или пароль")
	}
	if err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return "", "", fmt.Errorf("неверный email или пароль")
	}

	accessToken, err = s.GenerateToken(*user)
	if err != nil {
		return "", "", err
	}
	refreshToken, err = s.generateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func (s *AuthService) Refresh(refreshToken string) (newAccess, newRefresh string, err error) {
	rt, err := s.tokenRepo.GetByToken(refreshToken)
	if err != nil {
		return "", "", err
	}
	if rt == nil || rt.ExpiresAt.Before(time.Now().UTC()) {
		return "", "", fmt.Errorf("недействительный или просроченный токен")
	}

	user, err := s.userRepo.GetByID(rt.UserID)
	if err != nil {
		return "", "", err
	}
	if user == nil {
		return "", "", fmt.Errorf("пользователь не найден")
	}

	if err = s.tokenRepo.Delete(refreshToken); err != nil {
		return "", "", err
	}

	newAccess, err = s.GenerateToken(*user)
	if err != nil {
		return "", "", err
	}
	newRefresh, err = s.generateRefreshToken(user.ID)
	if err != nil {
		return "", "", err
	}
	return newAccess, newRefresh, nil
}

func (s *AuthService) GenerateToken(user model.User) (string, error) {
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

func (s *AuthService) generateRefreshToken(userID int64) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	expiresAt := time.Now().UTC().Add(30 * 24 * time.Hour)
	if err := s.tokenRepo.Create(userID, token, expiresAt); err != nil {
		return "", err
	}
	return token, nil
}
