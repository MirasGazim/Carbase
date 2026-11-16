package service

import (
	"cardatabase/internal/auth"
	"cardatabase/internal/domain"
	"cardatabase/internal/repository"
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

var ErrInvalidCredentials = errors.New("invalid credentials")

type UserRepository interface {
	FindByUsername(username string) (*domain.User, error)
}

type AuthService struct {
	repo      UserRepository
	jwtSecret []byte
}

func NewauthService(repo UserRepository, jwtSecret []byte) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret}
}

func (s *AuthService) Login(username, password string) (string, error) {
	const op = "service/auth/Login"
	user, err := s.repo.FindByUsername(username)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
		}
		return "", fmt.Errorf("%s: %w", op, err)
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, ErrInvalidCredentials)
	}

	tokenstring, err := auth.GenerateToken(user, s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("%s: %w", op, err)
	}

	return tokenstring, nil
}
