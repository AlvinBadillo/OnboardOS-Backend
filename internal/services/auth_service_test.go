package services

import (
	"context"
	"testing"
	"time"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/require"
)

type fakeAuthRepo struct {
	user auth.UserWithPassword
	err  error
}

func (f fakeAuthRepo) FindUserByEmailForAuth(ctx context.Context, email string) (auth.UserWithPassword, error) {
	return f.user, f.err
}

func TestAuthService_LoginSuccess(t *testing.T) {
	hash, err := HashPassword("correct-password")
	require.NoError(t, err)
	tokens, err := auth.NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	svc := NewAuthService(fakeAuthRepo{
		user: auth.UserWithPassword{
			User: auth.User{
				UserID:   "11111111-1111-1111-1111-111111111111",
				Name:     "Admin",
				Email:    "admin@example.com",
				IsActive: true,
				Roles:    []string{"medido_admin"},
			},
			PasswordHash: &hash,
		},
	}, tokens)

	out, err := svc.Login(context.Background(), LoginInput{
		Email:    "ADMIN@example.com",
		Password: "correct-password",
	})

	require.NoError(t, err)
	require.Equal(t, "11111111-1111-1111-1111-111111111111", out.User.UserID)
	require.NotEmpty(t, out.Token)
	claims, err := tokens.Validate(out.Token)
	require.NoError(t, err)
	require.Equal(t, out.User.UserID, claims.Subject)
}

func TestAuthService_LoginFailure(t *testing.T) {
	hash, err := HashPassword("correct-password")
	require.NoError(t, err)
	tokens, err := auth.NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	svc := NewAuthService(fakeAuthRepo{
		user: auth.UserWithPassword{
			User:         auth.User{UserID: "u-1", IsActive: true},
			PasswordHash: &hash,
		},
	}, tokens)

	_, err = svc.Login(context.Background(), LoginInput{
		Email:    "admin@example.com",
		Password: "wrong-password",
	})

	require.ErrorIs(t, err, models.ErrUnauthorized)
}

func TestAuthService_BlocksInactiveUser(t *testing.T) {
	hash, err := HashPassword("correct-password")
	require.NoError(t, err)
	tokens, err := auth.NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	svc := NewAuthService(fakeAuthRepo{
		user: auth.UserWithPassword{
			User:         auth.User{UserID: "u-1", IsActive: false},
			PasswordHash: &hash,
		},
	}, tokens)

	_, err = svc.Login(context.Background(), LoginInput{
		Email:    "admin@example.com",
		Password: "correct-password",
	})

	require.ErrorIs(t, err, models.ErrUnauthorized)
}
