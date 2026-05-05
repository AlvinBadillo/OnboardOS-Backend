package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"onboarding-backend/internal/auth"
	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStore struct {
	DB *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{DB: db}
}

func (s *UserStore) CanCreateClient(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1
    AND r.name IN ('admin','account_manager','onboarding_manager')
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("role check: %w", err)
	}
	return ok, nil
}

func (s *UserStore) CanViewClient(ctx context.Context, userID string, clientID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1::uuid
    AND r.name IN ('admin','account_manager')
)
OR EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  JOIN client c ON c.client_id = $2::uuid
  WHERE ur.user_id = $1::uuid
    AND r.name = 'onboarding_manager'
    AND (c.onboarding_manager_user_id IS NULL OR c.onboarding_manager_user_id = $1::uuid)
)
OR EXISTS (
  SELECT 1
  FROM app_user u
  WHERE u.user_id = $1::uuid
    AND u.client_id = $2::uuid
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID), strings.TrimSpace(clientID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("client view role check: %w", err)
	}
	return ok, nil
}

type UserListItem struct {
	UserID   string   `json:"user_id"`
	Name     string   `json:"name"`
	Email    string   `json:"email"`
	IsActive bool     `json:"is_active"`
	ClientID *string  `json:"client_id"`
	Roles    []string `json:"roles"`
}

type CreateUserParams struct {
	Name         string
	Email        string
	PasswordHash *string
	IsActive     bool
	ClientID     *string
	Roles        []string
}

func (s *UserStore) CanListUsers(ctx context.Context, userID string) (bool, error) {
	return s.CanCreateClient(ctx, userID)
}

func (s *UserStore) CanCreateUsers(ctx context.Context, userID string) (bool, error) {
	return s.CanCreateClient(ctx, userID)
}

func (s *UserStore) IsAdmin(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1
    AND r.name = 'admin'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("admin role check: %w", err)
	}
	return ok, nil
}

func (s *UserStore) ListUsers(ctx context.Context, search string, limit int, offset int) ([]UserListItem, error) {
	const q = `
SELECT
  u.user_id::text,
  u.name,
  u.email,
  u.is_active,
  u.client_id::text,
  COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}') AS roles
FROM app_user u
LEFT JOIN user_role ur ON ur.user_id = u.user_id
LEFT JOIN role r ON r.role_id = ur.role_id
WHERE (
  $1 = ''
  OR lower(u.name) LIKE '%' || lower($1) || '%'
  OR lower(u.email) LIKE '%' || lower($1) || '%'
)
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id
ORDER BY u.name ASC, u.email ASC
LIMIT $2 OFFSET $3;
`

	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(search), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	out := make([]UserListItem, 0)
	for rows.Next() {
		var item UserListItem
		if err := rows.Scan(&item.UserID, &item.Name, &item.Email, &item.IsActive, &item.ClientID, &item.Roles); err != nil {
			return nil, fmt.Errorf("scan user list row: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *UserStore) GetUserByID(ctx context.Context, userID string) (UserListItem, error) {
	const q = `
SELECT
  u.user_id::text,
  u.name,
  u.email,
  u.is_active,
  u.client_id::text,
  COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}') AS roles
FROM app_user u
LEFT JOIN user_role ur ON ur.user_id = u.user_id
LEFT JOIN role r ON r.role_id = ur.role_id
WHERE u.user_id = $1::uuid
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id;
`
	var out UserListItem
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(
		&out.UserID,
		&out.Name,
		&out.Email,
		&out.IsActive,
		&out.ClientID,
		&out.Roles,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserListItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("get user by id: %w", err)
	}
	return out, nil
}

func (s *UserStore) CreateUser(ctx context.Context, p CreateUserParams) (UserListItem, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return UserListItem{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const insertUserQ = `
INSERT INTO app_user (name, email, password_hash, is_active, client_id)
VALUES ($1, $2, $3, $4, $5::uuid)
RETURNING user_id::text, name, email, is_active, client_id::text;
`
	var out UserListItem
	if err := tx.QueryRow(ctx, insertUserQ, strings.TrimSpace(p.Name), strings.TrimSpace(p.Email), p.PasswordHash, p.IsActive, p.ClientID).Scan(
		&out.UserID,
		&out.Name,
		&out.Email,
		&out.IsActive,
		&out.ClientID,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return UserListItem{}, models.ErrConflict
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("insert app_user: %w", err)
	}

	out.Roles = make([]string, 0, len(p.Roles))
	const assignRoleQ = `
INSERT INTO user_role (user_id, role_id)
SELECT $1::uuid, role_id
FROM role
WHERE name = $2
RETURNING role_id::text;
`
	for _, role := range p.Roles {
		var insertedRoleID string
		if err := tx.QueryRow(ctx, assignRoleQ, out.UserID, role).Scan(&insertedRoleID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return UserListItem{}, models.ErrValidation
			}
			return UserListItem{}, fmt.Errorf("assign role %s: %w", role, err)
		}
		out.Roles = append(out.Roles, role)
	}

	if err := tx.Commit(ctx); err != nil {
		return UserListItem{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *UserStore) FindAuthenticatedUserByID(ctx context.Context, userID string) (auth.User, error) {
	const q = `
SELECT
  u.user_id::text,
  u.name,
  u.email,
  u.is_active,
  u.client_id::text,
  COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}') AS roles
FROM app_user u
LEFT JOIN user_role ur ON ur.user_id = u.user_id
LEFT JOIN role r ON r.role_id = ur.role_id
WHERE u.user_id = $1::uuid
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id;
`
	var out auth.User
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(
		&out.UserID,
		&out.Name,
		&out.Email,
		&out.IsActive,
		&out.ClientID,
		&out.Roles,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.User{}, auth.ErrUserNotFound
		}
		return auth.User{}, fmt.Errorf("find authenticated user by id: %w", err)
	}
	return out, nil
}

func (s *UserStore) FindUserByEmailForAuth(ctx context.Context, email string) (auth.UserWithPassword, error) {
	const q = `
SELECT
  u.user_id::text,
  u.name,
  u.email,
  u.password_hash,
  u.is_active,
  u.client_id::text,
  COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}') AS roles
FROM app_user u
LEFT JOIN user_role ur ON ur.user_id = u.user_id
LEFT JOIN role r ON r.role_id = ur.role_id
WHERE lower(u.email) = lower($1)
GROUP BY u.user_id, u.name, u.email, u.password_hash, u.is_active, u.client_id;
`
	var out auth.UserWithPassword
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(email)).Scan(
		&out.UserID,
		&out.Name,
		&out.Email,
		&out.PasswordHash,
		&out.IsActive,
		&out.ClientID,
		&out.Roles,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return auth.UserWithPassword{}, models.ErrUnauthorized
		}
		return auth.UserWithPassword{}, fmt.Errorf("find user by email for auth: %w", err)
	}
	return out, nil
}
