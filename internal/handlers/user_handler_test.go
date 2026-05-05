package handlers

import (
	"context"
	"net/http"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockUserReader struct {
	mock.Mock
}

func (m *mockUserReader) ListUsers(ctx context.Context, actorUserID string, in services.ListUsersInput) (services.ListUsersResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.ListUsersResult), args.Error(1)
}

func (m *mockUserReader) GetUserByID(ctx context.Context, actorUserID string, userID string) (services.GetUserByIDResult, error) {
	args := m.Called(ctx, actorUserID, userID)
	return args.Get(0).(services.GetUserByIDResult), args.Error(1)
}

func (m *mockUserReader) CreateUser(ctx context.Context, actorUserID string, in services.CreateUserInput) (services.CreateUserResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateUserResult), args.Error(1)
}

func setupUserRouter(h *UserHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/users", h.CreateUser)
	group.GET("/users", h.ListUsers)
	group.GET("/users/:user_id", h.GetUserByID)
	return r
}

func TestListUsers_Unauthorized(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "ListUsers")
}

func TestListUsers_OK(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)
	clientID := "11111111-1111-1111-1111-111111111111"

	mockSvc.On("ListUsers", mock.Anything, "user-123", services.ListUsersInput{
		Search: "john",
		Limit:  10,
		Offset: 0,
	}).Return(services.ListUsersResult{
		Users: []data_access.UserListItem{
			{UserID: "u-1", Name: "John Doe", Email: "john@example.com", IsActive: true, ClientID: &clientID, Roles: []string{"admin"}},
		},
	}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users?search=john&limit=10&offset=0", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "u-1", resp[0]["user_id"])
	require.Equal(t, "john@example.com", resp[0]["email"])
	require.Equal(t, clientID, resp[0]["client_id"])
}

func TestListUsers_Forbidden(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	mockSvc.On("ListUsers", mock.Anything, "user-123", services.ListUsersInput{
		Search: "",
		Limit:  50,
		Offset: 0,
	}).Return(services.ListUsersResult{}, models.ErrForbidden)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users", nil)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestGetUserByID_Unauthorized(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users/u-1", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "GetUserByID")
}

func TestGetUserByID_OK(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)
	clientID := "11111111-1111-1111-1111-111111111111"
	mockSvc.On("GetUserByID", mock.Anything, "user-123", "u-1").Return(services.GetUserByIDResult{
		User: data_access.UserListItem{
			UserID:   "u-1",
			Name:     "John Doe",
			Email:    "john@example.com",
			IsActive: true,
			ClientID: &clientID,
			Roles:    []string{"onboarding_manager"},
		},
	}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users/u-1", nil)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "u-1", resp["user_id"])
	require.Equal(t, "john@example.com", resp["email"])
}

func TestGetUserByID_NotFound(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	mockSvc.On("GetUserByID", mock.Anything, "user-123", "u-missing").Return(services.GetUserByIDResult{}, models.ErrNotFound)
	w := testkit.DoJSON(t, r, http.MethodGet, "/users/u-missing", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestCreateUser_Created(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	active := true
	clientID := "11111111-1111-1111-1111-111111111111"
	mockSvc.On("CreateUser", mock.Anything, "user-123", services.CreateUserInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: &active,
		ClientID: &clientID,
		Roles:    []string{"viewer"},
	}).Return(services.CreateUserResult{
		User: data_access.UserListItem{
			UserID:   "u-2",
			Name:     "Jane Doe",
			Email:    "jane@example.com",
			IsActive: true,
			ClientID: &clientID,
			Roles:    []string{"viewer"},
		},
	}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":      "Jane Doe",
		"email":     "jane@example.com",
		"is_active": true,
		"client_id": clientID,
		"roles":     []string{"viewer"},
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/users", body)
	require.Equal(t, http.StatusCreated, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "u-2", resp["user_id"])
	require.Equal(t, clientID, resp["client_id"])
}

func TestCreateUser_BadRequest_InvalidEmail(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{
		"name":  "Jane Doe",
		"email": "bad-email",
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/users", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "CreateUser")
}
