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
