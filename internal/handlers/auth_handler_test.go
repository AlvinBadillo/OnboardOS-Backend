package handlers

import (
	"context"
	"net/http"
	"testing"
	"time"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockAuthenticator struct {
	mock.Mock
}

func (m *mockAuthenticator) Login(ctx context.Context, in services.LoginInput) (services.LoginResult, error) {
	args := m.Called(ctx, in)
	return args.Get(0).(services.LoginResult), args.Error(1)
}

func TestAuthHTTP_LoginSuccessSetsSessionCookie(t *testing.T) {
	mockSvc := new(mockAuthenticator)
	h := &AuthHTTP{Svc: mockSvc, CookieName: "session", TokenTTL: time.Hour}
	r := testkit.NewTestRouter()
	r.POST("/auth/login", h.Login)

	expiresAt := time.Now().Add(time.Hour).UTC()
	mockSvc.On("Login", mock.Anything, services.LoginInput{
		Email:    "admin@example.com",
		Password: "password123",
	}).Return(services.LoginResult{
		User:      auth.User{UserID: "user-123", Email: "admin@example.com", IsActive: true},
		Token:     "jwt-token",
		ExpiresAt: expiresAt,
	}, nil)

	body := testkit.MustJSON(t, map[string]any{"email": "admin@example.com", "password": "password123"})
	w := testkit.DoJSON(t, r, http.MethodPost, "/auth/login", body)

	require.Equal(t, http.StatusOK, w.Code)
	cookies := w.Result().Cookies()
	require.Len(t, cookies, 1)
	require.Equal(t, "session", cookies[0].Name)
	require.Equal(t, "jwt-token", cookies[0].Value)
	require.True(t, cookies[0].HttpOnly)
}

func TestAuthHTTP_LoginFailure(t *testing.T) {
	mockSvc := new(mockAuthenticator)
	h := &AuthHTTP{Svc: mockSvc, CookieName: "session", TokenTTL: time.Hour}
	r := testkit.NewTestRouter()
	r.POST("/auth/login", h.Login)

	mockSvc.On("Login", mock.Anything, services.LoginInput{
		Email:    "admin@example.com",
		Password: "wrong-password",
	}).Return(services.LoginResult{}, models.ErrUnauthorized)

	body := testkit.MustJSON(t, map[string]any{"email": "admin@example.com", "password": "wrong-password"})
	w := testkit.DoJSON(t, r, http.MethodPost, "/auth/login", body)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAuthHTTP_MeReturnsAuthenticatedUser(t *testing.T) {
	h := &AuthHTTP{}
	r := testkit.NewTestRouter()
	r.GET("/auth/me", func(c *gin.Context) {
		c.Set(auth.ContextUser, auth.User{UserID: "user-123", Email: "admin@example.com", IsActive: true})
		h.Me(c)
	})

	w := testkit.DoJSON(t, r, http.MethodGet, "/auth/me", nil)

	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "user-123", resp["user_id"])
}
