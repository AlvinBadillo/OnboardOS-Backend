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
    AND r.name IN ('medido_admin','client_admin','medido_onboarding_manager')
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
    AND r.name IN ('medido_admin','client_admin')
)
OR EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  JOIN client c ON c.client_id = $2::uuid
  WHERE ur.user_id = $1::uuid
    AND r.name = 'medido_onboarding_manager'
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

type UpdateUserParams struct {
	UserID          string
	ChangedByUserID string
	Name            string
	Email           string
	PasswordHash    *string
	IsActive        bool
	ClientID        *string
	Roles           []string
	Reason          *string
}

type UpdateUserRolesParams struct {
	UserID          string
	ChangedByUserID string
	Roles           []string
	Reason          *string
}

type SetUserActiveParams struct {
	UserID          string
	ChangedByUserID string
	IsActive        bool
	Reason          *string
}

type UserActiveWorkSummary struct {
	ActiveTaskCount      int `json:"active_task_count"`
	PendingApprovalCount int `json:"pending_approval_count"`
}

type TransferUserWorkParams struct {
	FromUserID      string
	ToUserID        string
	ChangedByUserID string
	Reason          *string
}

type TransferUserWorkResult struct {
	FromUserID                  string `json:"from_user_id"`
	ToUserID                    string `json:"to_user_id"`
	ActiveTasksTransferred      int    `json:"active_tasks_transferred"`
	PendingApprovalsTransferred int    `json:"pending_approvals_transferred"`
}

type DeleteUserParams struct {
	UserID          string
	ChangedByUserID string
	Reason          *string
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
    AND r.name = 'medido_admin'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("admin role check: %w", err)
	}
	return ok, nil
}

func (s *UserStore) ListUsers(ctx context.Context, search string, clientID string, limit int, offset int) ([]UserListItem, error) {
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
WHERE u.deleted_at IS NULL
AND (
  $1 = ''
  OR lower(u.name) LIKE '%' || lower($1) || '%'
  OR lower(u.email) LIKE '%' || lower($1) || '%'
)
AND (
  $2 = ''
  OR u.client_id = $2::uuid
)
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id
ORDER BY u.name ASC, u.email ASC
LIMIT $3 OFFSET $4;
`

	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(search), strings.TrimSpace(clientID), limit, offset)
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
  AND u.deleted_at IS NULL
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

func (s *UserStore) UpdateUserRoles(ctx context.Context, p UpdateUserRolesParams) (UserListItem, error) {
	userID := strings.TrimSpace(p.UserID)
	changedBy := strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return UserListItem{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var previousRoles []string
	const previousRolesQ = `
SELECT COALESCE(array_agg(r.name ORDER BY r.name) FILTER (WHERE r.name IS NOT NULL), '{}')
FROM app_user u
LEFT JOIN user_role ur ON ur.user_id = u.user_id
LEFT JOIN role r ON r.role_id = ur.role_id
WHERE u.user_id = $1::uuid
  AND u.deleted_at IS NULL
GROUP BY u.user_id;
`
	if err := tx.QueryRow(ctx, previousRolesQ, userID).Scan(&previousRoles); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserListItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("select previous roles: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_role WHERE user_id = $1::uuid;`, userID); err != nil {
		return UserListItem{}, fmt.Errorf("delete user roles: %w", err)
	}

	const assignRoleQ = `
INSERT INTO user_role (user_id, role_id, assigned_by_user_id)
SELECT $1::uuid, role_id, NULLIF($3,'')::uuid
FROM role
WHERE name = $2
RETURNING role_id::text;
`
	for _, role := range p.Roles {
		var insertedRoleID string
		if err := tx.QueryRow(ctx, assignRoleQ, userID, role, changedBy).Scan(&insertedRoleID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return UserListItem{}, models.ErrValidation
			}
			return UserListItem{}, fmt.Errorf("assign role %s: %w", role, err)
		}
	}

	const auditQ = `
INSERT INTO user_admin_audit (
  target_user_id,
  changed_by_user_id,
  action,
  previous_roles,
  new_roles,
  reason
)
VALUES ($1::uuid, NULLIF($2,'')::uuid, 'roles_updated', $3, $4, NULLIF($5,''));
`
	if _, err := tx.Exec(ctx, auditQ, userID, changedBy, previousRoles, p.Roles, reason); err != nil {
		return UserListItem{}, fmt.Errorf("insert user role audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return UserListItem{}, fmt.Errorf("commit tx: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *UserStore) UpdateUser(ctx context.Context, p UpdateUserParams) (UserListItem, error) {
	userID := strings.TrimSpace(p.UserID)
	changedBy := strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return UserListItem{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var previous UserListItem
	const previousQ = `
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
  AND u.deleted_at IS NULL
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id;
`
	if err := tx.QueryRow(ctx, previousQ, userID).Scan(
		&previous.UserID,
		&previous.Name,
		&previous.Email,
		&previous.IsActive,
		&previous.ClientID,
		&previous.Roles,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserListItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("select previous user: %w", err)
	}

	if p.PasswordHash != nil {
		_, err = tx.Exec(ctx, `
UPDATE app_user
SET name = $2, email = $3, password_hash = $4, is_active = $5, client_id = $6::uuid
WHERE user_id = $1::uuid
  AND deleted_at IS NULL;
`, userID, strings.TrimSpace(p.Name), strings.TrimSpace(p.Email), *p.PasswordHash, p.IsActive, p.ClientID)
	} else {
		_, err = tx.Exec(ctx, `
UPDATE app_user
SET name = $2, email = $3, is_active = $4, client_id = $5::uuid
WHERE user_id = $1::uuid
  AND deleted_at IS NULL;
`, userID, strings.TrimSpace(p.Name), strings.TrimSpace(p.Email), p.IsActive, p.ClientID)
	}
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return UserListItem{}, models.ErrConflict
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("update user: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_role WHERE user_id = $1::uuid;`, userID); err != nil {
		return UserListItem{}, fmt.Errorf("delete user roles: %w", err)
	}

	const assignRoleQ = `
INSERT INTO user_role (user_id, role_id, assigned_by_user_id)
SELECT $1::uuid, role_id, NULLIF($3,'')::uuid
FROM role
WHERE name = $2
RETURNING role_id::text;
`
	for _, role := range p.Roles {
		var insertedRoleID string
		if err := tx.QueryRow(ctx, assignRoleQ, userID, role, changedBy).Scan(&insertedRoleID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return UserListItem{}, models.ErrValidation
			}
			return UserListItem{}, fmt.Errorf("assign role %s: %w", role, err)
		}
	}

	const auditQ = `
INSERT INTO user_admin_audit (
  target_user_id,
  changed_by_user_id,
  action,
  previous_roles,
  new_roles,
  previous_is_active,
  new_is_active,
  reason
)
VALUES ($1::uuid, NULLIF($2,'')::uuid, 'roles_updated', $3, $4, $5, $6, NULLIF($7,''));
`
	if _, err := tx.Exec(ctx, auditQ, userID, changedBy, previous.Roles, p.Roles, previous.IsActive, p.IsActive, reason); err != nil {
		return UserListItem{}, fmt.Errorf("insert user update audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return UserListItem{}, fmt.Errorf("commit tx: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *UserStore) SetUserActive(ctx context.Context, p SetUserActiveParams) (UserListItem, error) {
	userID := strings.TrimSpace(p.UserID)
	changedBy := strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return UserListItem{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var previousActive bool
	if err := tx.QueryRow(ctx, `SELECT is_active FROM app_user WHERE user_id = $1::uuid AND deleted_at IS NULL;`, userID).Scan(&previousActive); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UserListItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return UserListItem{}, models.ErrValidation
		}
		return UserListItem{}, fmt.Errorf("select user active: %w", err)
	}

	const updateQ = `
UPDATE app_user
SET is_active = $2
WHERE user_id = $1::uuid
  AND deleted_at IS NULL;
`
	if _, err := tx.Exec(ctx, updateQ, userID, p.IsActive); err != nil {
		return UserListItem{}, fmt.Errorf("set user active: %w", err)
	}

	action := "user_deactivated"
	if p.IsActive {
		action = "user_reactivated"
	}
	const auditQ = `
INSERT INTO user_admin_audit (
  target_user_id,
  changed_by_user_id,
  action,
  previous_is_active,
  new_is_active,
  reason
)
VALUES ($1::uuid, NULLIF($2,'')::uuid, $3, $4, $5, NULLIF($6,''));
`
	if _, err := tx.Exec(ctx, auditQ, userID, changedBy, action, previousActive, p.IsActive, reason); err != nil {
		return UserListItem{}, fmt.Errorf("insert user lifecycle audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return UserListItem{}, fmt.Errorf("commit tx: %w", err)
	}
	return s.GetUserByID(ctx, userID)
}

func (s *UserStore) GetActiveWorkSummary(ctx context.Context, userID string) (UserActiveWorkSummary, error) {
	const q = `
SELECT
  (
    SELECT count(*)
    FROM step_instance si
    WHERE si.owner_user_id = $1::uuid
      AND si.status IN ('not_started', 'in_progress', 'submitted', 'blocked')
  )::int AS active_task_count,
  (
    SELECT count(*)
    FROM step_approval_request sar
    WHERE sar.approver_user_id = $1::uuid
      AND sar.status = 'pending'
  )::int AS pending_approval_count;
`
	var out UserActiveWorkSummary
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(&out.ActiveTaskCount, &out.PendingApprovalCount); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return UserActiveWorkSummary{}, models.ErrValidation
		}
		return UserActiveWorkSummary{}, fmt.Errorf("get active work summary: %w", err)
	}
	return out, nil
}

func (s *UserStore) TransferActiveWork(ctx context.Context, p TransferUserWorkParams) (TransferUserWorkResult, error) {
	fromUserID := strings.TrimSpace(p.FromUserID)
	toUserID := strings.TrimSpace(p.ToUserID)
	changedBy := strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return TransferUserWorkResult{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var fromExists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_user WHERE user_id = $1::uuid);`, fromUserID).Scan(&fromExists); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return TransferUserWorkResult{}, models.ErrValidation
		}
		return TransferUserWorkResult{}, fmt.Errorf("check source user: %w", err)
	}
	if !fromExists {
		return TransferUserWorkResult{}, models.ErrNotFound
	}

	var targetAssignable bool
	const targetQ = `
SELECT EXISTS (
  SELECT 1
  FROM app_user u
  WHERE u.user_id = $1::uuid
    AND u.is_active = true
    AND EXISTS (SELECT 1 FROM user_role ur WHERE ur.user_id = u.user_id)
);
`
	if err := tx.QueryRow(ctx, targetQ, toUserID).Scan(&targetAssignable); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return TransferUserWorkResult{}, models.ErrValidation
		}
		return TransferUserWorkResult{}, fmt.Errorf("check transfer target: %w", err)
	}
	if !targetAssignable {
		return TransferUserWorkResult{}, models.ErrValidation
	}

	const transferOwnersQ = `
WITH moved AS (
  UPDATE step_instance
  SET owner_user_id = $2::uuid
  WHERE owner_user_id = $1::uuid
    AND status IN ('not_started', 'in_progress', 'submitted', 'blocked')
  RETURNING step_instance_id
),
audited AS (
  INSERT INTO step_owner_assignment_audit (
    step_instance_id,
    previous_owner_user_id,
    new_owner_user_id,
    changed_by_user_id,
    reason
  )
  SELECT step_instance_id, $1::uuid, $2::uuid, NULLIF($3,'')::uuid, NULLIF($4,'')
  FROM moved
  RETURNING audit_id
)
SELECT count(*)::int FROM audited;
`
	var activeTasksTransferred int
	if err := tx.QueryRow(ctx, transferOwnersQ, fromUserID, toUserID, changedBy, reason).Scan(&activeTasksTransferred); err != nil {
		return TransferUserWorkResult{}, fmt.Errorf("transfer active step ownership: %w", err)
	}

	const transferApprovalsQ = `
WITH moved AS (
  UPDATE step_approval_request
  SET approver_user_id = $2::uuid
  WHERE approver_user_id = $1::uuid
    AND status = 'pending'
  RETURNING step_instance_id, request_id
),
synced_steps AS (
  UPDATE step_instance si
  SET approver_user_id = $2::uuid
  WHERE si.approver_user_id = $1::uuid
    AND EXISTS (
      SELECT 1
      FROM moved m
      WHERE m.step_instance_id = si.step_instance_id
    )
  RETURNING si.step_instance_id
),
audited AS (
  INSERT INTO step_approval_audit (
    step_instance_id,
    request_id,
    action,
    changed_by_user_id,
    approver_user_id,
    reason
  )
  SELECT step_instance_id, request_id, 'approver_changed', NULLIF($3,'')::uuid, $2::uuid, NULLIF($4,'')
  FROM moved
  RETURNING approval_audit_id
)
SELECT count(*)::int FROM audited;
`
	var pendingApprovalsTransferred int
	if err := tx.QueryRow(ctx, transferApprovalsQ, fromUserID, toUserID, changedBy, reason).Scan(&pendingApprovalsTransferred); err != nil {
		return TransferUserWorkResult{}, fmt.Errorf("transfer pending approvals: %w", err)
	}

	const auditQ = `
INSERT INTO user_admin_audit (
  target_user_id,
  changed_by_user_id,
  action,
  transfer_to_user_id,
  active_tasks_transferred,
  pending_approvals_transferred,
  reason
)
VALUES ($1::uuid, NULLIF($2,'')::uuid, 'work_transferred', $3::uuid, $4, $5, NULLIF($6,''));
`
	if _, err := tx.Exec(ctx, auditQ, fromUserID, changedBy, toUserID, activeTasksTransferred, pendingApprovalsTransferred, reason); err != nil {
		return TransferUserWorkResult{}, fmt.Errorf("insert transfer audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return TransferUserWorkResult{}, fmt.Errorf("commit tx: %w", err)
	}
	return TransferUserWorkResult{
		FromUserID:                  fromUserID,
		ToUserID:                    toUserID,
		ActiveTasksTransferred:      activeTasksTransferred,
		PendingApprovalsTransferred: pendingApprovalsTransferred,
	}, nil
}

func (s *UserStore) DeleteUser(ctx context.Context, p DeleteUserParams) error {
	userID := strings.TrimSpace(p.UserID)
	changedBy := strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	var previous UserListItem
	const previousQ = `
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
  AND u.deleted_at IS NULL
GROUP BY u.user_id, u.name, u.email, u.is_active, u.client_id;
`
	if err := tx.QueryRow(ctx, previousQ, userID).Scan(
		&previous.UserID,
		&previous.Name,
		&previous.Email,
		&previous.IsActive,
		&previous.ClientID,
		&previous.Roles,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("select user before delete: %w", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM user_role WHERE user_id = $1::uuid;`, userID); err != nil {
		return fmt.Errorf("delete user roles: %w", err)
	}

	const softDeleteQ = `
UPDATE app_user
SET
  name = 'Deleted User',
  email = 'deleted-' || user_id::text || '@deleted.local',
  password_hash = NULL,
  is_active = false,
  client_id = NULL,
  deleted_at = now()
WHERE user_id = $1::uuid
  AND deleted_at IS NULL;
`
	tag, err := tx.Exec(ctx, softDeleteQ, userID)
	if err != nil {
		return fmt.Errorf("soft delete user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}

	const auditQ = `
INSERT INTO user_admin_audit (
  target_user_id,
  changed_by_user_id,
  action,
  previous_roles,
  new_roles,
  previous_is_active,
  new_is_active,
  reason
)
VALUES ($1::uuid, NULLIF($2,'')::uuid, 'user_deactivated', $3, '{}', $4, false, NULLIF($5,''));
`
	if _, err := tx.Exec(ctx, auditQ, userID, changedBy, previous.Roles, previous.IsActive, reason); err != nil {
		return fmt.Errorf("insert user delete audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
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
  AND u.deleted_at IS NULL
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
  AND u.deleted_at IS NULL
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
