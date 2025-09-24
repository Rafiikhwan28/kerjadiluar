package service

import (
	"errors"
	"time"

	"kerjadiluar/auth-service/internal/repository"

	"github.com/golang-jwt/jwt/v4"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo      *repository.UserRepo
	jwtSecret string
}

func NewAuthService(repo *repository.UserRepo, cfg *configs.Config) *AuthService {
	return &AuthService{repo: repo, jwtSecret: cfg.JWTSecret}
}

func (s *AuthService) Register(email, password, fullName string, roleID int) (*repository.User, error) {
	if _, err := s.repo.GetByEmail(email); err == nil {
		return nil, errors.New("email already exists")
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	u := &repository.User{
		Email:        email,
		PasswordHash: string(hash),
		FullName:     fullName,
		RoleID:       roleID,
	}
	if err := s.repo.Create(u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *AuthService) Login(email, password string) (string, error) {
	u, err := s.repo.GetByEmail(email)
	if err != nil {
		return "", err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   u.ID,
		"exp":   time.Now().Add(72 * time.Hour).Unix(),
		"email": u.Email,
	})
	t, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return "", err
	}
	return t, nil
}
