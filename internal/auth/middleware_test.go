package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type fakeUserVerifier struct {
	users map[string]User
}

func (f fakeUserVerifier) FindAuthenticatedUserByID(ctx context.Context, userID string) (User, error) {
	user, ok := f.users[userID]
	if !ok {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func authTestRouter(m Middleware) *gin.Engine {
	r := testkit.NewTestRouter()
	r.GET("/protected", m.Require(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user_id": c.GetString(ContextUserID)})
	})
	return r
}

func TestMiddleware_ProtectedRouteUnauthenticated(t *testing.T) {
	tokens, err := NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	r := authTestRouter(Middleware{
		Tokens:     tokens,
		Users:      fakeUserVerifier{},
		CookieName: "session",
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMiddleware_ProtectedRouteAuthenticatedBearer(t *testing.T) {
	tokens, err := NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	token, _, err := tokens.Generate("user-123")
	require.NoError(t, err)
	r := authTestRouter(Middleware{
		Tokens: tokens,
		Users: fakeUserVerifier{users: map[string]User{
			"user-123": {UserID: "user-123", IsActive: true},
		}},
		CookieName: "session",
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]string](t, testkit.MustBytes(t, w))
	require.Equal(t, "user-123", resp["user_id"])
}

func TestMiddleware_ProtectedRouteAuthenticatedCookie(t *testing.T) {
	tokens, err := NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	token, _, err := tokens.Generate("user-123")
	require.NoError(t, err)
	r := authTestRouter(Middleware{
		Tokens: tokens,
		Users: fakeUserVerifier{users: map[string]User{
			"user-123": {UserID: "user-123", IsActive: true},
		}},
		CookieName: "session",
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: token})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestMiddleware_IgnoresDevHeaderUnlessEnabled(t *testing.T) {
	tokens, err := NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	r := authTestRouter(Middleware{
		Tokens: tokens,
		Users: fakeUserVerifier{users: map[string]User{
			"user-123": {UserID: "user-123", IsActive: true},
		}},
		CookieName: "session",
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-User-Id", "user-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestMiddleware_AllowsDevHeaderWhenEnabled(t *testing.T) {
	r := authTestRouter(Middleware{
		Users: fakeUserVerifier{users: map[string]User{
			"user-123": {UserID: "user-123", IsActive: true},
		}},
		DevAuthEnabled: true,
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("X-User-Id", "user-123")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func TestMiddleware_BlocksInactiveUser(t *testing.T) {
	tokens, err := NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	token, _, err := tokens.Generate("user-123")
	require.NoError(t, err)
	r := authTestRouter(Middleware{
		Tokens: tokens,
		Users: fakeUserVerifier{users: map[string]User{
			"user-123": {UserID: "user-123", IsActive: false},
		}},
		CookieName: "session",
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusUnauthorized, w.Code)
}
