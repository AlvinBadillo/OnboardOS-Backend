package handlers

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type rbacUserVerifier struct {
	users map[string]auth.User
}

func (v rbacUserVerifier) FindAuthenticatedUserByID(ctx context.Context, userID string) (auth.User, error) {
	user, ok := v.users[userID]
	if !ok {
		return auth.User{}, auth.ErrUserNotFound
	}
	return user, nil
}

func TestAuthenticatedRoute_RoleForbidden(t *testing.T) {
	tokens, err := auth.NewTokenManager("test-secret", "test", time.Hour)
	require.NoError(t, err)
	token, _, err := tokens.Generate("client-member-123")
	require.NoError(t, err)

	mockSvc := new(mockUserReader)
	mockSvc.On("ListUsers", mock.Anything, "client-member-123", services.ListUsersInput{
		Search: "",
		Limit:  50,
		Offset: 0,
	}).Return(services.ListUsersResult{}, models.ErrForbidden)

	h := &UserHTTP{Svc: mockSvc}
	r := testkit.NewTestRouter()
	r.GET("/users", auth.Middleware{
		Tokens: tokens,
		Users: rbacUserVerifier{users: map[string]auth.User{
			"client-member-123": {UserID: "client-member-123", IsActive: true, Roles: []string{"client_member"}},
		}},
		CookieName: "session",
	}.Require(), h.ListUsers)

	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusForbidden, w.Code)
	mockSvc.AssertExpectations(t)
}
