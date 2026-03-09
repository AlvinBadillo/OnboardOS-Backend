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
  status,
  responsibility,
  owner_user_id,
  opened_at,
  closed_at
)
SELECT
  pi.phase_instance_id,
  st.step_template_id,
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
RETURNING step_instance_id::text, step_template_id::text, status::text, responsibility, owner_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := s.DB.QueryRow(ctx, insertQ, p.PhaseInstanceID, p.StepTemplateID, p.Status, p.Responsibility, ownerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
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

	const stepTemplateQ = `
SELECT name, step_order
FROM step_template
WHERE step_template_id = $1::uuid;
`
	if err := s.DB.QueryRow(ctx, stepTemplateQ, out.StepTemplateID).Scan(&out.Name, &out.StepOrder); err != nil {
		return models.StepInstance{}, fmt.Errorf("select step template: %w", err)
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
RETURNING step_instance_id::text, step_template_id::text, status::text, responsibility, owner_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateOwnerQ, p.StepInstanceID, p.NewOwnerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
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

	const stepTemplateQ = `
SELECT name, step_order
FROM step_template
WHERE step_template_id = $1::uuid;
`
	if err := tx.QueryRow(ctx, stepTemplateQ, out.StepTemplateID).Scan(&out.Name, &out.StepOrder); err != nil {
		return models.StepInstance{}, fmt.Errorf("select step template: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}
