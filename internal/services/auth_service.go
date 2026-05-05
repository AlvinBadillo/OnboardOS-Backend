package services

import (
	"context"
	"errors"
	"strings"
	"time"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"

	"golang.org/x/crypto/bcrypt"
)

type AuthRepository interface {
	FindUserByEmailForAuth(ctx context.Context, email string) (auth.UserWithPassword, error)
}

type AuthService struct {
	Users  AuthRepository
	Tokens *auth.TokenManager
}

func NewAuthService(users AuthRepository, tokens *auth.TokenManager) *AuthService {
	return &AuthService{Users: users, Tokens: tokens}
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginResult struct {
	User      auth.User `json:"user"`
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (s *AuthService) Login(ctx context.Context, in LoginInput) (LoginResult, error) {
	email := strings.TrimSpace(strings.ToLower(in.Email))
	if email == "" || in.Password == "" {
		return LoginResult{}, models.ErrUnauthorized
	}

	user, err := s.Users.FindUserByEmailForAuth(ctx, email)
	if err != nil {
		if errors.Is(err, models.ErrUnauthorized) {
			return LoginResult{}, models.ErrUnauthorized
		}
		return LoginResult{}, err
	}
	if !user.IsActive || user.PasswordHash == nil || strings.TrimSpace(*user.PasswordHash) == "" {
		return LoginResult{}, models.ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword([]byte(*user.PasswordHash), []byte(in.Password)); err != nil {
		return LoginResult{}, models.ErrUnauthorized
	}

	token, expiresAt, err := s.Tokens.Generate(user.UserID)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{User: user.User, Token: token, ExpiresAt: expiresAt}, nil
}

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
