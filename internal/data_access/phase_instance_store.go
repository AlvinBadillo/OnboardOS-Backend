package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PhaseInstanceStore struct {
	DB *pgxpool.Pool
}

func NewPhaseInstanceStore(db *pgxpool.Pool) *PhaseInstanceStore {
	return &PhaseInstanceStore{DB: db}
}

func (s *PhaseInstanceStore) CanManagePhaseInstances(ctx context.Context, userID string) (bool, error) {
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
		return false, fmt.Errorf("phase instance role check: %w", err)
	}
	return ok, nil
}

type CreatePhaseInstanceParams struct {
	InstanceID      string
	PhaseTemplateID string
	Status          string
}

type CreateClientPhaseParams struct {
	InstanceID         string
	Name               string
	Description        *string
	SequencePosition   int
	TargetDurationDays *int
	InternalNotes      *string
	ChangedByUserID    string
}

type UpdateClientPhaseParams struct {
	PhaseInstanceID    string
	Name               string
	Description        *string
	TargetDurationDays *int
	InternalNotes      *string
	ChangedByUserID    string
}

type DeleteClientPhaseParams struct {
	PhaseInstanceID string
	ChangedByUserID string
	Reason          *string
}

func (s *PhaseInstanceStore) CreatePhaseInstance(ctx context.Context, p CreatePhaseInstanceParams) (models.PhaseInstance, error) {
	p.InstanceID = strings.TrimSpace(p.InstanceID)
	p.PhaseTemplateID = strings.TrimSpace(p.PhaseTemplateID)
	p.Status = strings.TrimSpace(p.Status)

	const insertQ = `
INSERT INTO phase_instance (instance_id, phase_template_id, phase_order, name, status, is_client_specific)
SELECT oi.instance_id, pt.phase_template_id, pt.phase_order, pt.name, $3, false
FROM onboarding_instance oi
JOIN phase_template pt
  ON pt.phase_template_id = $2::uuid
 AND pt.template_id = oi.template_id
WHERE oi.instance_id = $1::uuid
RETURNING phase_instance_id::text, phase_template_id::text, phase_order, name, status::text, is_client_specific;
`

	var out models.PhaseInstance
	if err := s.DB.QueryRow(ctx, insertQ, p.InstanceID, p.PhaseTemplateID, p.Status).Scan(&out.PhaseInstanceID, &out.PhaseTemplateID, &out.PhaseOrder, &out.Name, &out.Status, &out.IsClientSpecific); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.PhaseInstance{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return models.PhaseInstance{}, models.ErrConflict
		}
		return models.PhaseInstance{}, fmt.Errorf("insert phase_instance: %w", err)
	}

	out.Steps = []models.StepInstance{}
	return out, nil
}

func (s *PhaseInstanceStore) CreateClientPhase(ctx context.Context, p CreateClientPhaseParams) (models.PhaseInstance, error) {
	p.InstanceID = strings.TrimSpace(p.InstanceID)
	p.Name = strings.TrimSpace(p.Name)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)
	if p.Name == "" {
		return models.PhaseInstance{}, models.ErrValidation
	}
	if p.TargetDurationDays != nil && *p.TargetDurationDays <= 0 {
		return models.PhaseInstance{}, models.ErrValidation
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.PhaseInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const instanceStatusQ = `
SELECT status::text
FROM onboarding_instance
WHERE instance_id = $1::uuid;
`
	var instanceStatus string
	if err := tx.QueryRow(ctx, instanceStatusQ, p.InstanceID).Scan(&instanceStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.PhaseInstance{}, models.ErrNotFound
		}
		return models.PhaseInstance{}, fmt.Errorf("select onboarding instance status: %w", err)
	}
	if instanceStatus != "active" && instanceStatus != "not_started" {
		return models.PhaseInstance{}, models.ErrValidation
	}

	const lockQ = `
SELECT phase_instance_id
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL
ORDER BY phase_order
FOR UPDATE;
`
	if _, err := tx.Exec(ctx, lockQ, p.InstanceID); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("lock phase rows: %w", err)
	}

	const countQ = `
SELECT coalesce(max(phase_order), 0)
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL;
`
	maxOrder := 0
	if err := tx.QueryRow(ctx, countQ, p.InstanceID).Scan(&maxOrder); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("select max phase order: %w", err)
	}

	position := p.SequencePosition
	if position <= 0 || position > maxOrder+1 {
		position = maxOrder + 1
	}

	const shiftQ = `
UPDATE phase_instance
SET phase_order = phase_order + 1
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL
  AND phase_order >= $2;
`
	if _, err := tx.Exec(ctx, shiftQ, p.InstanceID, position); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("shift phase order: %w", err)
	}

	description := ""
	if p.Description != nil {
		description = strings.TrimSpace(*p.Description)
	}
	notes := ""
	if p.InternalNotes != nil {
		notes = strings.TrimSpace(*p.InternalNotes)
	}

	const insertQ = `
INSERT INTO phase_instance (
  instance_id, phase_template_id, phase_order, name, description, target_duration_days, internal_notes, status, is_client_specific, deleted_at
)
VALUES (
  $1::uuid, NULL, $2, $3, NULLIF($4,''), $5, NULLIF($6,''), 'not_started', true, NULL
)
RETURNING phase_instance_id::text, phase_order, name, description, target_duration_days, internal_notes, status::text, is_client_specific;
`
	var out models.PhaseInstance
	if err := tx.QueryRow(ctx, insertQ, p.InstanceID, position, p.Name, description, p.TargetDurationDays, notes).Scan(
		&out.PhaseInstanceID,
		&out.PhaseOrder,
		&out.Name,
		&out.Description,
		&out.TargetDurationDays,
		&out.InternalNotes,
		&out.Status,
		&out.IsClientSpecific,
	); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("insert client phase: %w", err)
	}

	const auditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'created', NULLIF($3,'')::uuid, NULL);
`
	if _, err := tx.Exec(ctx, auditQ, out.PhaseInstanceID, p.InstanceID, p.ChangedByUserID); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("insert phase create audit: %w", err)
	}

	out.Steps = []models.StepInstance{}
	if err := tx.Commit(ctx); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *PhaseInstanceStore) UpdateClientPhase(ctx context.Context, p UpdateClientPhaseParams) (models.PhaseInstance, error) {
	p.PhaseInstanceID = strings.TrimSpace(p.PhaseInstanceID)
	p.Name = strings.TrimSpace(p.Name)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)
	if p.Name == "" {
		return models.PhaseInstance{}, models.ErrValidation
	}
	if p.TargetDurationDays != nil && *p.TargetDurationDays <= 0 {
		return models.PhaseInstance{}, models.ErrValidation
	}

	description := ""
	if p.Description != nil {
		description = strings.TrimSpace(*p.Description)
	}
	notes := ""
	if p.InternalNotes != nil {
		notes = strings.TrimSpace(*p.InternalNotes)
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.PhaseInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const statusQ = `
SELECT status::text, instance_id::text, is_client_specific, deleted_at
FROM phase_instance
WHERE phase_instance_id = $1::uuid;
`
	var status string
	var instanceID string
	var isClientSpecific bool
	var deletedAt *time.Time
	if err := tx.QueryRow(ctx, statusQ, p.PhaseInstanceID).Scan(&status, &instanceID, &isClientSpecific, &deletedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.PhaseInstance{}, models.ErrNotFound
		}
		return models.PhaseInstance{}, fmt.Errorf("select phase for update: %w", err)
	}
	if !isClientSpecific || deletedAt != nil {
		return models.PhaseInstance{}, models.ErrValidation
	}
	if status == "completed" {
		return models.PhaseInstance{}, models.ErrConflict
	}

	const updateQ = `
UPDATE phase_instance
SET name = $2,
    description = NULLIF($3,''),
    target_duration_days = $4,
    internal_notes = NULLIF($5,'')
WHERE phase_instance_id = $1::uuid
RETURNING phase_instance_id::text, phase_template_id::text, phase_order, name, description, target_duration_days, internal_notes, status::text, is_client_specific;
`
	var out models.PhaseInstance
	if err := tx.QueryRow(ctx, updateQ, p.PhaseInstanceID, p.Name, description, p.TargetDurationDays, notes).Scan(
		&out.PhaseInstanceID,
		&out.PhaseTemplateID,
		&out.PhaseOrder,
		&out.Name,
		&out.Description,
		&out.TargetDurationDays,
		&out.InternalNotes,
		&out.Status,
		&out.IsClientSpecific,
	); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("update client phase: %w", err)
	}

	const auditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, NULL);
`
	if _, err := tx.Exec(ctx, auditQ, out.PhaseInstanceID, instanceID, p.ChangedByUserID); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("insert phase update audit: %w", err)
	}

	out.Steps = []models.StepInstance{}
	if err := tx.Commit(ctx); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *PhaseInstanceStore) DeleteClientPhase(ctx context.Context, p DeleteClientPhaseParams) error {
	p.PhaseInstanceID = strings.TrimSpace(p.PhaseInstanceID)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const getQ = `
SELECT instance_id::text, status::text, phase_order, is_client_specific, deleted_at
FROM phase_instance
WHERE phase_instance_id = $1::uuid
FOR UPDATE;
`
	var instanceID string
	var status string
	var phaseOrder int
	var isClientSpecific bool
	var deletedAt *time.Time
	if err := tx.QueryRow(ctx, getQ, p.PhaseInstanceID).Scan(&instanceID, &status, &phaseOrder, &isClientSpecific, &deletedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.ErrNotFound
		}
		return fmt.Errorf("select phase for delete: %w", err)
	}
	if !isClientSpecific || deletedAt != nil {
		return models.ErrValidation
	}
	if status == "completed" {
		return models.ErrConflict
	}

	const delQ = `
UPDATE phase_instance
SET deleted_at = now()
WHERE phase_instance_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, delQ, p.PhaseInstanceID); err != nil {
		return fmt.Errorf("soft delete phase: %w", err)
	}

	const reorderQ = `
UPDATE phase_instance
SET phase_order = phase_order - 1
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL
  AND phase_order > $2;
`
	if _, err := tx.Exec(ctx, reorderQ, instanceID, phaseOrder); err != nil {
		return fmt.Errorf("reorder phases after delete: %w", err)
	}

	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}
	const auditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'deleted', NULLIF($3,'')::uuid, NULLIF($4,''));
`
	if _, err := tx.Exec(ctx, auditQ, p.PhaseInstanceID, instanceID, p.ChangedByUserID, reason); err != nil {
		return fmt.Errorf("insert phase delete audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
