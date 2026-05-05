package services

import (
	"context"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockUserRepository struct {
	mock.Mock
}

func (m *mockUserRepository) CanListUsers(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockUserRepository) CanCreateUsers(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockUserRepository) IsAdmin(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockUserRepository) ListUsers(ctx context.Context, search string, limit int, offset int) ([]data_access.UserListItem, error) {
	args := m.Called(ctx, search, limit, offset)
	return args.Get(0).([]data_access.UserListItem), args.Error(1)
}

func (m *mockUserRepository) GetUserByID(ctx context.Context, userID string) (data_access.UserListItem, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(data_access.UserListItem), args.Error(1)
}

func (m *mockUserRepository) CreateUser(ctx context.Context, p data_access.CreateUserParams) (data_access.UserListItem, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.UserListItem), args.Error(1)
}

func TestUserService_ListUsers(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(true, nil)
	repo.On("ListUsers", ctx, "john", 50, 0).Return([]data_access.UserListItem{
		{UserID: "u-1", Name: "John Doe", Email: "john@example.com", IsActive: true, Roles: []string{"admin"}},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.ListUsers(ctx, actor, ListUsersInput{Search: "john"})
	require.NoError(t, err)
	require.Len(t, out.Users, 1)
	require.Equal(t, "u-1", out.Users[0].UserID)
	require.Equal(t, "john@example.com", out.Users[0].Email)
	require.Equal(t, []string{"admin"}, out.Users[0].Roles)
}

func TestUserService_ListUsers_Forbidden(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(false, nil)

	svc := NewUserService(repo)
	_, err := svc.ListUsers(ctx, actor, ListUsersInput{})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "ListUsers")
}

func TestUserService_GetUserByID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, "u-1").Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "John Doe",
		Email:    "john@example.com",
		IsActive: true,
		Roles:    []string{"admin"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.GetUserByID(ctx, actor, "u-1")
	require.NoError(t, err)
	require.Equal(t, "u-1", out.User.UserID)
}

func TestUserService_CreateUser(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	active := true
	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"viewer"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"viewer"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: &active,
		Roles:    []string{"viewer"},
	})
	require.NoError(t, err)
	require.Equal(t, "u-1", out.User.UserID)
}

func TestUserService_CreateUser_WithClientID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	rawClientID := " 11111111-1111-1111-1111-111111111111 "
	normalizedClientID := "11111111-1111-1111-1111-111111111111"
	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &normalizedClientID,
		Roles:    []string{"viewer"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &normalizedClientID,
		Roles:    []string{"viewer"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		ClientID: &rawClientID,
		Roles:    []string{"viewer"},
	})
	require.NoError(t, err)
	require.Equal(t, normalizedClientID, *out.User.ClientID)
}

func TestUserService_CreateUser_ForbiddenWhenNonAdminAssignsPrivilegedRole(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("IsAdmin", ctx, actor).Return(false, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Roles: []string{"onboarding_manager"},
	})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_AdminCanAssignPrivilegedRole(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("IsAdmin", ctx, actor).Return(true, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"onboarding_manager"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"onboarding_manager"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Roles: []string{"onboarding_manager"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"onboarding_manager"}, out.User.Roles)
}
