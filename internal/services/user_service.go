package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type UserRepository interface {
	CanListUsers(ctx context.Context, userID string) (bool, error)
	CanCreateUsers(ctx context.Context, userID string) (bool, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	ListUsers(ctx context.Context, search string, limit int, offset int) ([]data_access.UserListItem, error)
	GetUserByID(ctx context.Context, userID string) (data_access.UserListItem, error)
	CreateUser(ctx context.Context, p data_access.CreateUserParams) (data_access.UserListItem, error)
}

type UserService struct {
	Users UserRepository
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{Users: users}
}

type ListUsersInput struct {
	Search string
	Limit  int
	Offset int
}

type ListUsersResult struct {
	Users []data_access.UserListItem
}

type GetUserByIDResult struct {
	User data_access.UserListItem
}

type CreateUserInput struct {
	Name     string
	Email    string
	Password *string
	IsActive *bool
	ClientID *string
	Roles    []string
}

type CreateUserResult struct {
	User data_access.UserListItem
}

func (s *UserService) ListUsers(ctx context.Context, actorUserID string, in ListUsersInput) (ListUsersResult, error) {
	allowed, err := s.Users.CanListUsers(ctx, actorUserID)
	if err != nil {
		return ListUsersResult{}, err
	}
	if !allowed {
		return ListUsersResult{}, models.ErrForbidden
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}

	users, err := s.Users.ListUsers(ctx, in.Search, limit, offset)
	if err != nil {
		return ListUsersResult{}, err
	}
	return ListUsersResult{Users: users}, nil
}

func (s *UserService) GetUserByID(ctx context.Context, actorUserID string, userID string) (GetUserByIDResult, error) {
	allowed, err := s.Users.CanListUsers(ctx, actorUserID)
	if err != nil {
		return GetUserByIDResult{}, err
	}
	if !allowed {
		return GetUserByIDResult{}, models.ErrForbidden
	}
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return GetUserByIDResult{}, models.ErrValidation
	}
	user, err := s.Users.GetUserByID(ctx, userID)
	if err != nil {
		return GetUserByIDResult{}, err
	}
	return GetUserByIDResult{User: user}, nil
}

func (s *UserService) CreateUser(ctx context.Context, actorUserID string, in CreateUserInput) (CreateUserResult, error) {
	allowed, err := s.Users.CanCreateUsers(ctx, actorUserID)
	if err != nil {
		return CreateUserResult{}, err
	}
	if !allowed {
		return CreateUserResult{}, models.ErrForbidden
	}

	name := strings.TrimSpace(in.Name)
	email := strings.TrimSpace(in.Email)
	if name == "" || email == "" {
		return CreateUserResult{}, models.ErrValidation
	}

	var passwordHash *string
	if in.Password != nil {
		password := strings.TrimSpace(*in.Password)
		if len(password) < 8 {
			return CreateUserResult{}, models.ErrValidation
		}
		hash, err := HashPassword(password)
		if err != nil {
			return CreateUserResult{}, err
		}
		passwordHash = &hash
	}

	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	var clientID *string
	if in.ClientID != nil {
		normalized := strings.TrimSpace(*in.ClientID)
		if normalized != "" {
			clientID = &normalized
		}
	}

	roles := make([]string, 0, len(in.Roles))
	seen := make(map[string]struct{}, len(in.Roles))
	for _, rawRole := range in.Roles {
		role := strings.TrimSpace(strings.ToLower(rawRole))
		if role == "" {
			return CreateUserResult{}, models.ErrValidation
		}
		if _, ok := seen[role]; ok {
			return CreateUserResult{}, models.ErrValidation
		}
		seen[role] = struct{}{}
		roles = append(roles, role)
	}

	if hasPrivilegedUserRole(roles) {
		isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
		if err != nil {
			return CreateUserResult{}, err
		}
		if !isAdmin {
			return CreateUserResult{}, models.ErrForbidden
		}
	}

	created, err := s.Users.CreateUser(ctx, data_access.CreateUserParams{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
		IsActive:     isActive,
		ClientID:     clientID,
		Roles:        roles,
	})
	if err != nil {
		return CreateUserResult{}, err
	}

	return CreateUserResult{User: created}, nil
}

func hasPrivilegedUserRole(roles []string) bool {
	for _, role := range roles {
		if role != "viewer" {
			return true
		}
	}
	return false
}
