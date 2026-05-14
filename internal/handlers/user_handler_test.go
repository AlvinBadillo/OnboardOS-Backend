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

func (m *mockUserReader) UpdateUser(ctx context.Context, actorUserID string, in services.UpdateUserInput) (services.UpdateUserResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateUserResult), args.Error(1)
}

func (m *mockUserReader) UpdateUserRoles(ctx context.Context, actorUserID string, in services.UpdateUserRolesInput) (services.UpdateUserRolesResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateUserRolesResult), args.Error(1)
}

func (m *mockUserReader) SetUserActive(ctx context.Context, actorUserID string, in services.SetUserActiveInput) (services.SetUserActiveResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.SetUserActiveResult), args.Error(1)
}

func (m *mockUserReader) TransferActiveWork(ctx context.Context, actorUserID string, in services.TransferUserWorkInput) (services.TransferUserWorkResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.TransferUserWorkResult), args.Error(1)
}

func (m *mockUserReader) DeleteUser(ctx context.Context, actorUserID string, in services.DeleteUserInput) error {
	args := m.Called(ctx, actorUserID, in)
	return args.Error(0)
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
	group.PATCH("/users/:user_id", h.UpdateUser)
	group.DELETE("/users/:user_id", h.DeleteUser)
	group.PATCH("/users/:user_id/roles", h.UpdateUserRoles)
	group.PATCH("/users/:user_id/lifecycle", h.SetUserActive)
	group.POST("/users/:user_id/transfer-work", h.TransferActiveWork)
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
		Search:   "john",
		ClientID: clientID,
		Limit:    10,
		Offset:   0,
	}).Return(services.ListUsersResult{
		Users: []data_access.UserListItem{
			{UserID: "u-1", Name: "John Doe", Email: "john@example.com", IsActive: true, ClientID: &clientID, Roles: []string{"medido_admin"}},
		},
	}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/users?search=john&client_id="+clientID+"&limit=10&offset=0", nil)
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
			Roles:    []string{"medido_onboarding_manager"},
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
		Roles:    []string{"client_member"},
	}).Return(services.CreateUserResult{
		User: data_access.UserListItem{
			UserID:   "u-2",
			Name:     "Jane Doe",
			Email:    "jane@example.com",
			IsActive: true,
			ClientID: &clientID,
			Roles:    []string{"client_member"},
		},
	}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":      "Jane Doe",
		"email":     "jane@example.com",
		"is_active": true,
		"client_id": clientID,
		"roles":     []string{"client_member"},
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

func TestUpdateUserRoles_OK(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)
	reason := "role rotation"

	mockSvc.On("UpdateUserRoles", mock.Anything, "user-123", services.UpdateUserRolesInput{
		UserID: "u-1",
		Roles:  []string{"client_member", "medido_onboarding_manager"},
		Reason: &reason,
	}).Return(services.UpdateUserRolesResult{
		User: data_access.UserListItem{UserID: "u-1", Roles: []string{"medido_onboarding_manager", "client_member"}, IsActive: true},
	}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"roles":  []string{"client_member", "medido_onboarding_manager"},
		"reason": reason,
	})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/users/u-1/roles", body)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "u-1", resp["user_id"])
	require.Equal(t, []any{"medido_onboarding_manager", "client_member"}, resp["roles"])
}

func TestUpdateUserRoles_Forbidden(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	mockSvc.On("UpdateUserRoles", mock.Anything, "user-123", services.UpdateUserRolesInput{
		UserID: "u-1",
		Roles:  []string{"medido_admin"},
	}).Return(services.UpdateUserRolesResult{}, models.ErrForbidden)

	body := testkit.MustJSON(t, map[string]any{"roles": []string{"medido_admin"}})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/users/u-1/roles", body)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestSetUserActive_DeactivateOK(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	mockSvc.On("SetUserActive", mock.Anything, "user-123", services.SetUserActiveInput{
		UserID:   "u-1",
		IsActive: false,
	}).Return(services.SetUserActiveResult{
		User: data_access.UserListItem{UserID: "u-1", IsActive: false},
	}, nil)

	body := testkit.MustJSON(t, map[string]any{"is_active": false})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/users/u-1/lifecycle", body)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, false, resp["is_active"])
}

func TestSetUserActive_ConflictWithActiveWork(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)

	mockSvc.On("SetUserActive", mock.Anything, "user-123", services.SetUserActiveInput{
		UserID:   "u-1",
		IsActive: false,
	}).Return(services.SetUserActiveResult{}, services.ActiveWorkConflictError{
		Summary: data_access.UserActiveWorkSummary{ActiveTaskCount: 2, PendingApprovalCount: 1},
	})

	body := testkit.MustJSON(t, map[string]any{"is_active": false})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/users/u-1/lifecycle", body)
	require.Equal(t, http.StatusConflict, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "user owns active work", resp["error"])
	activeWork := resp["active_work"].(map[string]any)
	require.Equal(t, float64(2), activeWork["active_task_count"])
	require.Equal(t, float64(1), activeWork["pending_approval_count"])
}

func TestTransferActiveWork_OK(t *testing.T) {
	mockSvc := new(mockUserReader)
	h := &UserHTTP{Svc: mockSvc}
	r := setupUserRouter(h, true)
	reason := "offboarding"

	mockSvc.On("TransferActiveWork", mock.Anything, "user-123", services.TransferUserWorkInput{
		FromUserID: "u-1",
		ToUserID:   "u-2",
		Reason:     &reason,
	}).Return(services.TransferUserWorkResult{
		Transfer: data_access.TransferUserWorkResult{
			FromUserID:                  "u-1",
			ToUserID:                    "u-2",
			ActiveTasksTransferred:      2,
			PendingApprovalsTransferred: 1,
		},
	}, nil)

	body := testkit.MustJSON(t, map[string]any{"to_user_id": "u-2", "reason": reason})
	w := testkit.DoJSON(t, r, http.MethodPost, "/users/u-1/transfer-work", body)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "u-2", resp["to_user_id"])
	require.Equal(t, float64(2), resp["active_tasks_transferred"])
	require.Equal(t, float64(1), resp["pending_approvals_transferred"])
}
