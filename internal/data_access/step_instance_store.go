package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StepInstanceStore struct {
	DB *pgxpool.Pool
}

func NewStepInstanceStore(db *pgxpool.Pool) *StepInstanceStore {
	return &StepInstanceStore{DB: db}
}

func (s *StepInstanceStore) CanManageStepInstances(ctx context.Context, userID string) (bool, error) {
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
		return false, fmt.Errorf("step instance role check: %w", err)
	}
	return ok, nil
}

type CreateStepInstanceParams struct {
	PhaseInstanceID string
	StepTemplateID  string
	Status          string
	Responsibility  string
	OwnerUserID     *string
}

type CreateClientStepParams struct {
	PhaseInstanceID string
	Name            string
	StepOrder       *int
	Status          string
	Responsibility  string
	OwnerUserID     *string
}

type AssignStepOwnerParams struct {
	StepInstanceID  string
	NewOwnerUserID  string
	ChangedByUserID string
	Reason          *string
}

func (s *StepInstanceStore) CanAssignStepOwners(ctx context.Context, userID string) (bool, error) {
	return s.CanManageStepInstances(ctx, userID)
}

func (s *StepInstanceStore) IsAssignableStepOwner(ctx context.Context, stepInstanceID string, userID string) (bool, error) {
	stepInstanceID = strings.TrimSpace(stepInstanceID)
	userID = strings.TrimSpace(userID)

	const q = `
SELECT EXISTS (
  SELECT 1
  FROM step_instance si
  JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
  JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
  JOIN app_user u ON u.user_id = $2::uuid
  JOIN user_role ur ON ur.user_id = u.user_id
  JOIN role r ON r.role_id = ur.role_id
  WHERE si.step_instance_id = $1::uuid
    AND u.is_active = true
    AND r.name IN ('admin','account_manager','onboarding_manager')
    AND oi.client_id IS NOT NULL
);
`

	var ok bool
	if err := s.DB.QueryRow(ctx, q, stepInstanceID, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("step owner eligibility check: %w", err)
	}
	return ok, nil
}

func (s *StepInstanceStore) CreateStepInstance(ctx context.Context, p CreateStepInstanceParams) (models.StepInstance, error) {
	p.PhaseInstanceID = strings.TrimSpace(p.PhaseInstanceID)
	p.StepTemplateID = strings.TrimSpace(p.StepTemplateID)
	p.Status = strings.TrimSpace(p.Status)
	p.Responsibility = strings.TrimSpace(p.Responsibility)

	ownerUserID := ""
	if p.OwnerUserID != nil {
		ownerUserID = strings.TrimSpace(*p.OwnerUserID)
	}

	const insertQ = `
INSERT INTO step_instance (
  phase_instance_id,
  step_template_id,
  name,
  step_order,
  status,
  responsibility,
  owner_user_id,
  opened_at,
  closed_at
)
SELECT
  pi.phase_instance_id,
  st.step_template_id,
  st.name,
  st.step_order,
  $3,
  $4,
  NULLIF($5, '')::uuid,
  now(),
  NULL
FROM phase_instance pi
JOIN step_template st
  ON st.step_template_id = $2::uuid
 AND st.phase_template_id = pi.phase_template_id
WHERE pi.phase_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, step_order, status::text, responsibility, owner_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := s.DB.QueryRow(ctx, insertQ, p.PhaseInstanceID, p.StepTemplateID, p.Status, p.Responsibility, ownerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.StepOrder,
		&out.Status,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return models.StepInstance{}, models.ErrConflict
		}
		return models.StepInstance{}, fmt.Errorf("insert step_instance: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) CreateClientStep(ctx context.Context, p CreateClientStepParams) (models.StepInstance, error) {
	p.PhaseInstanceID = strings.TrimSpace(p.PhaseInstanceID)
	p.Name = strings.TrimSpace(p.Name)
	p.Status = strings.TrimSpace(p.Status)
	p.Responsibility = strings.TrimSpace(p.Responsibility)

	ownerUserID := ""
	if p.OwnerUserID != nil {
		ownerUserID = strings.TrimSpace(*p.OwnerUserID)
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const phaseQ = `
SELECT is_client_specific
FROM phase_instance
WHERE phase_instance_id = $1::uuid
  AND deleted_at IS NULL
FOR UPDATE;
`
	var isClientSpecific bool
	if err := tx.QueryRow(ctx, phaseQ, p.PhaseInstanceID).Scan(&isClientSpecific); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("select phase for client step: %w", err)
	}
	if !isClientSpecific {
		return models.StepInstance{}, models.ErrValidation
	}

	const maxOrderQ = `
SELECT COALESCE(MAX(step_order), 0)
FROM step_instance
WHERE phase_instance_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, p.PhaseInstanceID).Scan(&maxOrder); err != nil {
		return models.StepInstance{}, fmt.Errorf("select max client step order: %w", err)
	}

	targetOrder := maxOrder + 1
	if p.StepOrder != nil {
		targetOrder = *p.StepOrder
	}
	if targetOrder < 1 || targetOrder > maxOrder+1 {
		return models.StepInstance{}, models.ErrValidation
	}

	if targetOrder <= maxOrder {
		const shiftQ = `
UPDATE step_instance
SET step_order = step_order + 1
WHERE phase_instance_id = $1::uuid
  AND step_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftQ, p.PhaseInstanceID, targetOrder); err != nil {
			return models.StepInstance{}, fmt.Errorf("shift client step order: %w", err)
		}
	}

	const insertQ = `
INSERT INTO step_instance (
  phase_instance_id,
  step_template_id,
  name,
  step_order,
  status,
  responsibility,
  owner_user_id,
  opened_at,
  closed_at
)
VALUES (
  $1::uuid,
  NULL,
  $2,
  $3,
  $4,
  $5,
  NULLIF($6, '')::uuid,
  now(),
  NULL
)
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, step_order, status::text, responsibility, owner_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := tx.QueryRow(ctx, insertQ, p.PhaseInstanceID, p.Name, targetOrder, p.Status, p.Responsibility, ownerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.StepOrder,
		&out.Status,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert client step_instance: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) AssignStepOwner(ctx context.Context, p AssignStepOwnerParams) (models.StepInstance, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.NewOwnerUserID = strings.TrimSpace(p.NewOwnerUserID)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)

	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const prevOwnerQ = `
SELECT owner_user_id::text
FROM step_instance
WHERE step_instance_id = $1::uuid;
`

	var previousOwner *string
	if err := tx.QueryRow(ctx, prevOwnerQ, p.StepInstanceID).Scan(&previousOwner); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("select previous step owner: %w", err)
	}

const updateOwnerQ = `
UPDATE step_instance
SET owner_user_id = $2::uuid
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, step_order, status::text, responsibility, owner_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateOwnerQ, p.StepInstanceID, p.NewOwnerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.StepOrder,
		&out.Status,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("update step owner: %w", err)
	}

	const auditQ = `
INSERT INTO step_owner_assignment_audit (
  step_instance_id,
  previous_owner_user_id,
  new_owner_user_id,
  changed_by_user_id,
  reason
)
VALUES (
  $1::uuid,
  NULLIF($2,'')::uuid,
  $3::uuid,
  NULLIF($4,'')::uuid,
  NULLIF($5,'')
);
`

	prevOwner := ""
	if previousOwner != nil {
		prevOwner = *previousOwner
	}
	if _, err := tx.Exec(ctx, auditQ, p.StepInstanceID, prevOwner, p.NewOwnerUserID, p.ChangedByUserID, reason); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert step owner audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}
