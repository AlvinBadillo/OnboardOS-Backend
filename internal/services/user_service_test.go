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

func (m *mockUserRepository) ListUsers(ctx context.Context, search string, clientID string, limit int, offset int) ([]data_access.UserListItem, error) {
	args := m.Called(ctx, search, clientID, limit, offset)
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

func (m *mockUserRepository) UpdateUser(ctx context.Context, p data_access.UpdateUserParams) (data_access.UserListItem, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.UserListItem), args.Error(1)
}

func (m *mockUserRepository) UpdateUserRoles(ctx context.Context, p data_access.UpdateUserRolesParams) (data_access.UserListItem, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.UserListItem), args.Error(1)
}

func (m *mockUserRepository) SetUserActive(ctx context.Context, p data_access.SetUserActiveParams) (data_access.UserListItem, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.UserListItem), args.Error(1)
}

func (m *mockUserRepository) GetActiveWorkSummary(ctx context.Context, userID string) (data_access.UserActiveWorkSummary, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(data_access.UserActiveWorkSummary), args.Error(1)
}

func (m *mockUserRepository) TransferActiveWork(ctx context.Context, p data_access.TransferUserWorkParams) (data_access.TransferUserWorkResult, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.TransferUserWorkResult), args.Error(1)
}

func (m *mockUserRepository) DeleteUser(ctx context.Context, p data_access.DeleteUserParams) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func TestUserService_ListUsers(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(true, nil)
	repo.On("ListUsers", ctx, "john", "", 50, 0).Return([]data_access.UserListItem{
		{UserID: "u-1", Name: "John Doe", Email: "john@example.com", IsActive: true, Roles: []string{"medido_admin"}},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.ListUsers(ctx, actor, ListUsersInput{Search: "john"})
	require.NoError(t, err)
	require.Len(t, out.Users, 1)
	require.Equal(t, "u-1", out.Users[0].UserID)
	require.Equal(t, "john@example.com", out.Users[0].Email)
	require.Equal(t, []string{"medido_admin"}, out.Users[0].Roles)
}

func TestUserService_ListUsers_ClientFilter(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	clientID := "11111111-1111-1111-1111-111111111111"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(true, nil)
	repo.On("ListUsers", ctx, "", clientID, 200, 0).Return([]data_access.UserListItem{
		{UserID: "u-2", Name: "Client User", Email: "client@example.com", IsActive: true, ClientID: &clientID, Roles: []string{"client_member"}},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.ListUsers(ctx, actor, ListUsersInput{ClientID: clientID, Limit: 200})
	require.NoError(t, err)
	require.Len(t, out.Users, 1)
	require.Equal(t, clientID, *out.Users[0].ClientID)
}

func TestUserService_ListUsers_Forbidden(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(false, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{UserID: actor, IsActive: true}, nil)

	svc := NewUserService(repo)
	_, err := svc.ListUsers(ctx, actor, ListUsersInput{})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "ListUsers")
}

func TestUserService_ListUsers_ClientLinkedActorCanListOwnClient(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	clientID := "11111111-1111-1111-1111-111111111111"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(false, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID:   actor,
		Name:     "Client Member",
		Email:    "member@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}, nil)
	repo.On("ListUsers", ctx, "", clientID, 50, 0).Return([]data_access.UserListItem{
		{UserID: actor, Name: "Client Member", Email: "member@example.com", IsActive: true, ClientID: &clientID, Roles: []string{"client_member"}},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.ListUsers(ctx, actor, ListUsersInput{ClientID: clientID})
	require.NoError(t, err)
	require.Len(t, out.Users, 1)
	require.Equal(t, actor, out.Users[0].UserID)
}

func TestUserService_ListUsers_ClientLinkedActorCannotListOtherClient(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	clientID := "11111111-1111-1111-1111-111111111111"
	otherClientID := "22222222-2222-2222-2222-222222222222"
	repo := new(mockUserRepository)

	repo.On("CanListUsers", ctx, actor).Return(false, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID:   actor,
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.ListUsers(ctx, actor, ListUsersInput{ClientID: otherClientID})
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
		Roles:    []string{"medido_admin"},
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
	clientID := "11111111-1111-1111-1111-111111111111"
	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"medido_admin"},
	}, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: &active,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	})
	require.NoError(t, err)
	require.Equal(t, "u-1", out.User.UserID)
}

func TestUserService_CreateUser_RejectsClientRoleWithoutClientID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Roles: []string{"client_member"},
	})
	require.ErrorIs(t, err, models.ErrValidation)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_WithClientID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	rawClientID := " 11111111-1111-1111-1111-111111111111 "
	normalizedClientID := "11111111-1111-1111-1111-111111111111"
	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"medido_admin"},
	}, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &normalizedClientID,
		Roles:    []string{"client_member"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		ClientID: &normalizedClientID,
		Roles:    []string{"client_member"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		ClientID: &rawClientID,
		Roles:    []string{"client_member"},
	})
	require.NoError(t, err)
	require.Equal(t, normalizedClientID, *out.User.ClientID)
}

func TestUserService_CreateUser_ForbiddenWhenNonAdminAssignsPrivilegedRole(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"client_admin"},
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Roles: []string{"medido_onboarding_manager"},
	})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_ClientAdminCanCreateClientMemberForOwnClient(t *testing.T) {
	ctx := context.Background()
	actor := "client-admin-123"
	repo := new(mockUserRepository)
	clientID := "11111111-1111-1111-1111-111111111111"

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID:   actor,
		ClientID: &clientID,
		Roles:    []string{"client_admin"},
	}, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Client Member",
		Email:    "member@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}).Return(data_access.UserListItem{
		UserID:   "member-123",
		Name:     "Client Member",
		Email:    "member@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Client Member",
		Email:    "member@example.com",
		ClientID: &clientID,
		Roles:    []string{"client_member"},
	})
	require.NoError(t, err)
	require.Equal(t, "member-123", out.User.UserID)
	require.Equal(t, clientID, *out.User.ClientID)
}

func TestUserService_CreateUser_ClientAdminCannotCreateClientMemberForDifferentClient(t *testing.T) {
	ctx := context.Background()
	actor := "client-admin-123"
	repo := new(mockUserRepository)
	actorClientID := "11111111-1111-1111-1111-111111111111"
	targetClientID := "22222222-2222-2222-2222-222222222222"

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID:   actor,
		ClientID: &actorClientID,
		Roles:    []string{"client_admin"},
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Wrong Client",
		Email:    "wrong-client@example.com",
		ClientID: &targetClientID,
		Roles:    []string{"client_member"},
	})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_ClientAdminCannotCreateUserWithoutClientMemberRole(t *testing.T) {
	ctx := context.Background()
	actor := "client-admin-123"
	repo := new(mockUserRepository)
	clientID := "11111111-1111-1111-1111-111111111111"

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID:   actor,
		ClientID: &clientID,
		Roles:    []string{"client_admin"},
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "No Role",
		Email:    "no-role@example.com",
		ClientID: &clientID,
		Roles:    []string{},
	})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_AdminCanAssignPrivilegedRole(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"medido_admin"},
	}, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"medido_onboarding_manager"},
	}).Return(data_access.UserListItem{
		UserID:   "u-1",
		Name:     "Jane Doe",
		Email:    "jane@example.com",
		IsActive: true,
		Roles:    []string{"medido_onboarding_manager"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Roles: []string{"medido_onboarding_manager"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"medido_onboarding_manager"}, out.User.Roles)
}

func TestUserService_CreateUser_OnboardingManagerCanAssignNonAdminRoles(t *testing.T) {
	ctx := context.Background()
	actor := "manager-123"
	repo := new(mockUserRepository)
	clientID := "22222222-2222-2222-2222-222222222222"

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"medido_onboarding_manager"},
	}, nil)
	repo.On("CreateUser", ctx, data_access.CreateUserParams{
		Name:     "Manager Created",
		Email:    "manager-created@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_admin"},
	}).Return(data_access.UserListItem{
		UserID:   "u-2",
		Name:     "Manager Created",
		Email:    "manager-created@example.com",
		IsActive: true,
		ClientID: &clientID,
		Roles:    []string{"client_admin"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:     "Manager Created",
		Email:    "manager-created@example.com",
		ClientID: &clientID,
		Roles:    []string{"client_admin"},
	})
	require.NoError(t, err)
	require.Equal(t, []string{"client_admin"}, out.User.Roles)
}

func TestUserService_CreateUser_OnboardingManagerCannotAssignAdminRole(t *testing.T) {
	ctx := context.Background()
	actor := "manager-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)
	repo.On("GetUserByID", ctx, actor).Return(data_access.UserListItem{
		UserID: actor,
		Roles:  []string{"medido_onboarding_manager"},
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Blocked Admin",
		Email: "blocked-admin@example.com",
		Roles: []string{"medido_admin"},
	})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_CreateUser_RejectsUnknownRole(t *testing.T) {
	ctx := context.Background()
	actor := "admin-123"
	repo := new(mockUserRepository)

	repo.On("CanCreateUsers", ctx, actor).Return(true, nil)

	svc := NewUserService(repo)
	_, err := svc.CreateUser(ctx, actor, CreateUserInput{
		Name:  "Broken User",
		Email: "broken@example.com",
		Roles: []string{"not_a_real_role"},
	})
	require.ErrorIs(t, err, models.ErrValidation)
	repo.AssertNotCalled(t, "CreateUser")
}

func TestUserService_UpdateUserRoles_AdminSuccess(t *testing.T) {
	ctx := context.Background()
	actor := "admin-123"
	repo := new(mockUserRepository)
	reason := "coverage rotation"

	repo.On("IsAdmin", ctx, actor).Return(true, nil)
	repo.On("UpdateUserRoles", ctx, data_access.UpdateUserRolesParams{
		UserID:          "u-1",
		ChangedByUserID: actor,
		Roles:           []string{"client_member", "medido_onboarding_manager"},
		Reason:          &reason,
	}).Return(data_access.UserListItem{
		UserID: "u-1",
		Roles:  []string{"medido_onboarding_manager", "client_member"},
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.UpdateUserRoles(ctx, actor, UpdateUserRolesInput{
		UserID: " u-1 ",
		Roles:  []string{" client_member ", "medido_onboarding_manager"},
		Reason: &reason,
	})
	require.NoError(t, err)
	require.Equal(t, []string{"medido_onboarding_manager", "client_member"}, out.User.Roles)
}

func TestUserService_UpdateUserRoles_ForbiddenForNonAdmin(t *testing.T) {
	ctx := context.Background()
	actor := "manager-123"
	repo := new(mockUserRepository)

	repo.On("IsAdmin", ctx, actor).Return(false, nil)

	svc := NewUserService(repo)
	_, err := svc.UpdateUserRoles(ctx, actor, UpdateUserRolesInput{UserID: "u-1", Roles: []string{"client_member"}})
	require.ErrorIs(t, err, models.ErrForbidden)
	repo.AssertNotCalled(t, "UpdateUserRoles")
}

func TestUserService_SetUserActive_DeactivateAndReactivate(t *testing.T) {
	ctx := context.Background()
	actor := "admin-123"
	repo := new(mockUserRepository)

	repo.On("IsAdmin", ctx, actor).Return(true, nil).Twice()
	repo.On("GetActiveWorkSummary", ctx, "u-1").Return(data_access.UserActiveWorkSummary{}, nil)
	repo.On("SetUserActive", ctx, data_access.SetUserActiveParams{
		UserID:          "u-1",
		ChangedByUserID: actor,
		IsActive:        false,
	}).Return(data_access.UserListItem{UserID: "u-1", IsActive: false}, nil)
	repo.On("SetUserActive", ctx, data_access.SetUserActiveParams{
		UserID:          "u-1",
		ChangedByUserID: actor,
		IsActive:        true,
	}).Return(data_access.UserListItem{UserID: "u-1", IsActive: true}, nil)

	svc := NewUserService(repo)
	deactivated, err := svc.SetUserActive(ctx, actor, SetUserActiveInput{UserID: "u-1", IsActive: false})
	require.NoError(t, err)
	require.False(t, deactivated.User.IsActive)

	reactivated, err := svc.SetUserActive(ctx, actor, SetUserActiveInput{UserID: "u-1", IsActive: true})
	require.NoError(t, err)
	require.True(t, reactivated.User.IsActive)
}

func TestUserService_SetUserActive_BlocksDeactivateWithActiveOwnership(t *testing.T) {
	ctx := context.Background()
	actor := "admin-123"
	repo := new(mockUserRepository)

	repo.On("IsAdmin", ctx, actor).Return(true, nil)
	repo.On("GetActiveWorkSummary", ctx, "u-1").Return(data_access.UserActiveWorkSummary{
		ActiveTaskCount:      2,
		PendingApprovalCount: 1,
	}, nil)

	svc := NewUserService(repo)
	_, err := svc.SetUserActive(ctx, actor, SetUserActiveInput{UserID: "u-1", IsActive: false})
	require.ErrorIs(t, err, models.ErrConflict)
	summary, ok := IsActiveWorkConflict(err)
	require.True(t, ok)
	require.Equal(t, 2, summary.ActiveTaskCount)
	require.Equal(t, 1, summary.PendingApprovalCount)
	repo.AssertNotCalled(t, "SetUserActive")
}

func TestUserService_TransferActiveWork(t *testing.T) {
	ctx := context.Background()
	actor := "admin-123"
	repo := new(mockUserRepository)
	reason := "offboarding"

	repo.On("IsAdmin", ctx, actor).Return(true, nil)
	repo.On("TransferActiveWork", ctx, data_access.TransferUserWorkParams{
		FromUserID:      "u-1",
		ToUserID:        "u-2",
		ChangedByUserID: actor,
		Reason:          &reason,
	}).Return(data_access.TransferUserWorkResult{
		FromUserID:                  "u-1",
		ToUserID:                    "u-2",
		ActiveTasksTransferred:      3,
		PendingApprovalsTransferred: 1,
	}, nil)

	svc := NewUserService(repo)
	out, err := svc.TransferActiveWork(ctx, actor, TransferUserWorkInput{
		FromUserID: " u-1 ",
		ToUserID:   " u-2 ",
		Reason:     &reason,
	})
	require.NoError(t, err)
	require.Equal(t, 3, out.Transfer.ActiveTasksTransferred)
	require.Equal(t, 1, out.Transfer.PendingApprovalsTransferred)
}
