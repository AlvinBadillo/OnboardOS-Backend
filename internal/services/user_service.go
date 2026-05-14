package services

import (
	"context"
	"errors"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type UserRepository interface {
	CanListUsers(ctx context.Context, userID string) (bool, error)
	CanCreateUsers(ctx context.Context, userID string) (bool, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	ListUsers(ctx context.Context, search string, clientID string, limit int, offset int) ([]data_access.UserListItem, error)
	GetUserByID(ctx context.Context, userID string) (data_access.UserListItem, error)
	CreateUser(ctx context.Context, p data_access.CreateUserParams) (data_access.UserListItem, error)
	UpdateUser(ctx context.Context, p data_access.UpdateUserParams) (data_access.UserListItem, error)
	UpdateUserRoles(ctx context.Context, p data_access.UpdateUserRolesParams) (data_access.UserListItem, error)
	SetUserActive(ctx context.Context, p data_access.SetUserActiveParams) (data_access.UserListItem, error)
	GetActiveWorkSummary(ctx context.Context, userID string) (data_access.UserActiveWorkSummary, error)
	TransferActiveWork(ctx context.Context, p data_access.TransferUserWorkParams) (data_access.TransferUserWorkResult, error)
	DeleteUser(ctx context.Context, p data_access.DeleteUserParams) error
}

type UserService struct {
	Users UserRepository
}

func NewUserService(users UserRepository) *UserService {
	return &UserService{Users: users}
}

type ListUsersInput struct {
	Search   string
	ClientID string
	Limit    int
	Offset   int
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

type UpdateUserRolesInput struct {
	UserID string
	Roles  []string
	Reason *string
}

type UpdateUserInput struct {
	UserID   string
	Name     string
	Email    string
	Password *string
	IsActive *bool
	ClientID *string
	Roles    []string
	Reason   *string
}

type UpdateUserResult struct {
	User data_access.UserListItem
}

type UpdateUserRolesResult struct {
	User data_access.UserListItem
}

type SetUserActiveInput struct {
	UserID   string
	IsActive bool
	Reason   *string
}

type SetUserActiveResult struct {
	User data_access.UserListItem
}

type TransferUserWorkInput struct {
	FromUserID string
	ToUserID   string
	Reason     *string
}

type TransferUserWorkResult struct {
	Transfer data_access.TransferUserWorkResult
}

type DeleteUserInput struct {
	UserID string
	Reason *string
}

type ActiveWorkConflictError struct {
	Summary data_access.UserActiveWorkSummary
}

func (e ActiveWorkConflictError) Error() string {
	return "user has active owned work"
}

func (e ActiveWorkConflictError) Unwrap() error {
	return models.ErrConflict
}

func (s *UserService) ListUsers(ctx context.Context, actorUserID string, in ListUsersInput) (ListUsersResult, error) {
	allowed, err := s.Users.CanListUsers(ctx, actorUserID)
	if err != nil {
		return ListUsersResult{}, err
	}
	if !allowed {
		actor, err := s.Users.GetUserByID(ctx, actorUserID)
		if err != nil {
			return ListUsersResult{}, err
		}
		if !hasUserRole(actor.Roles, "client_member") || actor.ClientID == nil || strings.TrimSpace(*actor.ClientID) == "" {
			return ListUsersResult{}, models.ErrForbidden
		}
		requestedClientID := strings.TrimSpace(in.ClientID)
		if requestedClientID == "" || requestedClientID != strings.TrimSpace(*actor.ClientID) {
			return ListUsersResult{}, models.ErrForbidden
		}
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

	users, err := s.Users.ListUsers(ctx, in.Search, in.ClientID, limit, offset)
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

	for _, role := range roles {
		if !isKnownUserRole(role) {
			return CreateUserResult{}, models.ErrValidation
		}
	}
	if hasClientLinkedUserRole(roles) && clientID == nil {
		return CreateUserResult{}, models.ErrValidation
	}

	actor, err := s.Users.GetUserByID(ctx, actorUserID)
	if err != nil {
		return CreateUserResult{}, err
	}
	if !canCreateUserRoles(actor.Roles, roles) {
		return CreateUserResult{}, models.ErrForbidden
	}
	if isClientAdminScopedActor(actor.Roles) {
		if !isClientMemberOnlyRoleSet(roles) {
			return CreateUserResult{}, models.ErrForbidden
		}
		if clientID == nil || actor.ClientID == nil || strings.TrimSpace(*actor.ClientID) != *clientID {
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

func (s *UserService) UpdateUserRoles(ctx context.Context, actorUserID string, in UpdateUserRolesInput) (UpdateUserRolesResult, error) {
	isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
	if err != nil {
		return UpdateUserRolesResult{}, err
	}
	if !isAdmin {
		return UpdateUserRolesResult{}, models.ErrForbidden
	}

	userID := strings.TrimSpace(in.UserID)
	if userID == "" {
		return UpdateUserRolesResult{}, models.ErrValidation
	}
	roles, err := normalizeUserRoles(in.Roles)
	if err != nil {
		return UpdateUserRolesResult{}, err
	}

	updated, err := s.Users.UpdateUserRoles(ctx, data_access.UpdateUserRolesParams{
		UserID:          userID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Roles:           roles,
		Reason:          in.Reason,
	})
	if err != nil {
		return UpdateUserRolesResult{}, err
	}
	return UpdateUserRolesResult{User: updated}, nil
}

func (s *UserService) UpdateUser(ctx context.Context, actorUserID string, in UpdateUserInput) (UpdateUserResult, error) {
	isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
	if err != nil {
		return UpdateUserResult{}, err
	}
	if !isAdmin {
		return UpdateUserResult{}, models.ErrForbidden
	}

	userID := strings.TrimSpace(in.UserID)
	name := strings.TrimSpace(in.Name)
	email := strings.TrimSpace(in.Email)
	if userID == "" || name == "" || email == "" {
		return UpdateUserResult{}, models.ErrValidation
	}

	roles, err := normalizeUserRoles(in.Roles)
	if err != nil {
		return UpdateUserResult{}, err
	}
	for _, role := range roles {
		if !isKnownUserRole(role) {
			return UpdateUserResult{}, models.ErrValidation
		}
	}

	var clientID *string
	if in.ClientID != nil {
		normalized := strings.TrimSpace(*in.ClientID)
		if normalized != "" {
			clientID = &normalized
		}
	}
	if hasClientLinkedUserRole(roles) && clientID == nil {
		return UpdateUserResult{}, models.ErrValidation
	}

	isActive := true
	if in.IsActive != nil {
		isActive = *in.IsActive
	}
	if !isActive && userID == strings.TrimSpace(actorUserID) {
		return UpdateUserResult{}, models.ErrValidation
	}
	if !isActive {
		summary, err := s.Users.GetActiveWorkSummary(ctx, userID)
		if err != nil {
			return UpdateUserResult{}, err
		}
		if summary.ActiveTaskCount > 0 || summary.PendingApprovalCount > 0 {
			return UpdateUserResult{}, ActiveWorkConflictError{Summary: summary}
		}
	}

	var passwordHash *string
	if in.Password != nil {
		password := strings.TrimSpace(*in.Password)
		if password != "" {
			if len(password) < 8 {
				return UpdateUserResult{}, models.ErrValidation
			}
			hash, err := HashPassword(password)
			if err != nil {
				return UpdateUserResult{}, err
			}
			passwordHash = &hash
		}
	}

	updated, err := s.Users.UpdateUser(ctx, data_access.UpdateUserParams{
		UserID:          userID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Name:            name,
		Email:           email,
		PasswordHash:    passwordHash,
		IsActive:        isActive,
		ClientID:        clientID,
		Roles:           roles,
		Reason:          in.Reason,
	})
	if err != nil {
		return UpdateUserResult{}, err
	}
	return UpdateUserResult{User: updated}, nil
}

func (s *UserService) SetUserActive(ctx context.Context, actorUserID string, in SetUserActiveInput) (SetUserActiveResult, error) {
	isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
	if err != nil {
		return SetUserActiveResult{}, err
	}
	if !isAdmin {
		return SetUserActiveResult{}, models.ErrForbidden
	}

	userID := strings.TrimSpace(in.UserID)
	if userID == "" || userID == strings.TrimSpace(actorUserID) {
		return SetUserActiveResult{}, models.ErrValidation
	}

	if !in.IsActive {
		summary, err := s.Users.GetActiveWorkSummary(ctx, userID)
		if err != nil {
			return SetUserActiveResult{}, err
		}
		if summary.ActiveTaskCount > 0 || summary.PendingApprovalCount > 0 {
			return SetUserActiveResult{}, ActiveWorkConflictError{Summary: summary}
		}
	}

	updated, err := s.Users.SetUserActive(ctx, data_access.SetUserActiveParams{
		UserID:          userID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		IsActive:        in.IsActive,
		Reason:          in.Reason,
	})
	if err != nil {
		return SetUserActiveResult{}, err
	}
	return SetUserActiveResult{User: updated}, nil
}

func (s *UserService) TransferActiveWork(ctx context.Context, actorUserID string, in TransferUserWorkInput) (TransferUserWorkResult, error) {
	isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
	if err != nil {
		return TransferUserWorkResult{}, err
	}
	if !isAdmin {
		return TransferUserWorkResult{}, models.ErrForbidden
	}

	fromUserID := strings.TrimSpace(in.FromUserID)
	toUserID := strings.TrimSpace(in.ToUserID)
	if fromUserID == "" || toUserID == "" || fromUserID == toUserID {
		return TransferUserWorkResult{}, models.ErrValidation
	}

	transfer, err := s.Users.TransferActiveWork(ctx, data_access.TransferUserWorkParams{
		FromUserID:      fromUserID,
		ToUserID:        toUserID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
	if err != nil {
		return TransferUserWorkResult{}, err
	}
	return TransferUserWorkResult{Transfer: transfer}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, actorUserID string, in DeleteUserInput) error {
	isAdmin, err := s.Users.IsAdmin(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !isAdmin {
		return models.ErrForbidden
	}

	userID := strings.TrimSpace(in.UserID)
	if userID == "" || userID == strings.TrimSpace(actorUserID) {
		return models.ErrValidation
	}

	summary, err := s.Users.GetActiveWorkSummary(ctx, userID)
	if err != nil {
		return err
	}
	if summary.ActiveTaskCount > 0 || summary.PendingApprovalCount > 0 {
		return ActiveWorkConflictError{Summary: summary}
	}

	return s.Users.DeleteUser(ctx, data_access.DeleteUserParams{
		UserID:          userID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
}

func hasPrivilegedUserRole(roles []string) bool {
	for _, role := range roles {
		if role != "client_member" {
			return true
		}
	}
	return false
}

func hasUserRole(roles []string, wanted string) bool {
	for _, role := range roles {
		if strings.TrimSpace(strings.ToLower(role)) == wanted {
			return true
		}
	}
	return false
}

func isKnownUserRole(role string) bool {
	switch role {
	case "medido_admin", "medido_onboarding_manager", "client_admin", "client_member":
		return true
	default:
		return false
	}
}

func canCreateUserRoles(actorRoles []string, targetRoles []string) bool {
	actorRoleSet := make(map[string]struct{}, len(actorRoles))
	for _, role := range actorRoles {
		actorRoleSet[strings.TrimSpace(strings.ToLower(role))] = struct{}{}
	}
	if _, ok := actorRoleSet["medido_admin"]; ok {
		return true
	}
	if _, ok := actorRoleSet["medido_onboarding_manager"]; ok {
		for _, role := range targetRoles {
			if role == "medido_admin" {
				return false
			}
		}
		return true
	}
	for _, role := range targetRoles {
		if role != "client_member" {
			return false
		}
	}
	return true
}

func isClientAdminScopedActor(actorRoles []string) bool {
	actorRoleSet := make(map[string]struct{}, len(actorRoles))
	for _, role := range actorRoles {
		actorRoleSet[strings.TrimSpace(strings.ToLower(role))] = struct{}{}
	}
	if _, ok := actorRoleSet["medido_admin"]; ok {
		return false
	}
	if _, ok := actorRoleSet["medido_onboarding_manager"]; ok {
		return false
	}
	_, ok := actorRoleSet["client_admin"]
	return ok
}

func isClientMemberOnlyRoleSet(roles []string) bool {
	if len(roles) != 1 {
		return false
	}
	return roles[0] == "client_member"
}

func hasClientLinkedUserRole(roles []string) bool {
	for _, role := range roles {
		if role == "client_admin" || role == "client_member" {
			return true
		}
	}
	return false
}

func normalizeUserRoles(rawRoles []string) ([]string, error) {
	if len(rawRoles) == 0 {
		return nil, models.ErrValidation
	}
	roles := make([]string, 0, len(rawRoles))
	seen := make(map[string]struct{}, len(rawRoles))
	for _, rawRole := range rawRoles {
		role := strings.TrimSpace(strings.ToLower(rawRole))
		if role == "" {
			return nil, models.ErrValidation
		}
		if _, ok := seen[role]; ok {
			return nil, models.ErrValidation
		}
		seen[role] = struct{}{}
		roles = append(roles, role)
	}
	return roles, nil
}

func IsActiveWorkConflict(err error) (data_access.UserActiveWorkSummary, bool) {
	var activeWorkErr ActiveWorkConflictError
	if errors.As(err, &activeWorkErr) {
		return activeWorkErr.Summary, true
	}
	return data_access.UserActiveWorkSummary{}, false
}
