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
    AND r.name IN ('medido_admin','client_admin','medido_onboarding_manager')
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
SELECT oi.instance_id,
       tp.template_phase_id,
       tp.phase_order,
       COALESCE(tp.snapshot_name, pd.name),
       $3,
       false
FROM onboarding_instance oi
JOIN template_phase tp
  ON tp.template_phase_id = $2::uuid
 AND tp.template_id = oi.template_id
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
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

type CompletePhaseParams struct {
	PhaseInstanceID string
	ChangedByUserID string
	Reason          string
	Override        bool
}

type IncompleteTask struct {
	StepInstanceID string `json:"step_instance_id"`
	Name           string `json:"name"`
	Status         string `json:"status"`
}

type CompletePhaseStoreResult struct {
	PhaseInstance       models.PhaseInstance `json:"phase_instance"`
	NextPhaseActivated  bool                 `json:"next_phase_activated"`
	OnboardingCompleted bool                 `json:"onboarding_completed"`
	IncompleteTasks     []IncompleteTask     `json:"incomplete_tasks,omitempty"`
}

func (s *PhaseInstanceStore) IsAdmin(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1::uuid
    AND r.name = 'medido_admin'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("admin role check: %w", err)
	}
	return ok, nil
}

func (s *PhaseInstanceStore) CompletePhase(ctx context.Context, p CompletePhaseParams) (CompletePhaseStoreResult, error) {
	p.PhaseInstanceID = strings.TrimSpace(p.PhaseInstanceID)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)
	p.Reason = strings.TrimSpace(p.Reason)

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const fetchQ = `
SELECT status::text, instance_id::text, deleted_at
FROM phase_instance
WHERE phase_instance_id = $1::uuid
FOR UPDATE;
`
	var currentStatus, instanceID string
	var deletedAt *time.Time
	if err := tx.QueryRow(ctx, fetchQ, p.PhaseInstanceID).Scan(&currentStatus, &instanceID, &deletedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return CompletePhaseStoreResult{}, models.ErrNotFound
		}
		return CompletePhaseStoreResult{}, fmt.Errorf("select phase for completion: %w", err)
	}
	if deletedAt != nil {
		return CompletePhaseStoreResult{}, models.ErrNotFound
	}
	if currentStatus == "completed" {
		return CompletePhaseStoreResult{}, models.ErrConflict
	}
	if currentStatus == "blocked" && !p.Override {
		return CompletePhaseStoreResult{}, models.ErrValidation
	}

	const evalQ = `
SELECT
  COUNT(*)::int                                     AS total,
  COUNT(*) FILTER (WHERE status = 'completed')::int AS completed,
  COUNT(*) FILTER (WHERE status = 'skipped')::int   AS skipped
FROM step_instance
WHERE phase_instance_id = $1::uuid;
`
	var total, completed, skipped int
	if err := tx.QueryRow(ctx, evalQ, p.PhaseInstanceID).Scan(&total, &completed, &skipped); err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("evaluate task completion: %w", err)
	}

	countable := total - skipped
	allDone := countable > 0 && completed == countable

	if !allDone && !p.Override {
		return CompletePhaseStoreResult{}, models.ErrValidation
	}

	var incompleteTasks []IncompleteTask
	incompleteCount := 0
	if !allDone && p.Override {
		const incompleteQ = `
SELECT step_instance_id::text, name, status::text
FROM step_instance
WHERE phase_instance_id = $1::uuid
  AND status NOT IN ('completed', 'skipped')
ORDER BY step_order;
`
		rows, err := tx.Query(ctx, incompleteQ, p.PhaseInstanceID)
		if err != nil {
			return CompletePhaseStoreResult{}, fmt.Errorf("select incomplete tasks: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var t IncompleteTask
			if err := rows.Scan(&t.StepInstanceID, &t.Name, &t.Status); err != nil {
				return CompletePhaseStoreResult{}, fmt.Errorf("scan incomplete task: %w", err)
			}
			incompleteTasks = append(incompleteTasks, t)
		}
		if err := rows.Err(); err != nil {
			return CompletePhaseStoreResult{}, fmt.Errorf("incomplete tasks rows: %w", err)
		}
		incompleteCount = len(incompleteTasks)
	}

	const completeQ = `
UPDATE phase_instance
SET status = 'completed',
    completed_at = now(),
    completed_by_user_id = $2::uuid
WHERE phase_instance_id = $1::uuid
RETURNING
  phase_instance_id::text, phase_template_id::text, phase_order, name,
  description, target_duration_days, internal_notes,
  is_client_specific, status::text, completed_at, completed_by_user_id::text;
`
	var out models.PhaseInstance
	if err := tx.QueryRow(ctx, completeQ, p.PhaseInstanceID, p.ChangedByUserID).Scan(
		&out.PhaseInstanceID, &out.PhaseTemplateID, &out.PhaseOrder, &out.Name,
		&out.Description, &out.TargetDurationDays, &out.InternalNotes,
		&out.IsClientSpecific, &out.Status, &out.CompletedAt, &out.CompletedByUserID,
	); err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("complete phase: %w", err)
	}
	out.Steps = []models.StepInstance{}

	auditReason := p.Reason
	if p.Override {
		auditReason = "manual override: " + p.Reason
	}
	const auditQ = `
INSERT INTO phase_instance_audit
  (phase_instance_id, instance_id, action, changed_by_user_id, reason, override_used, incomplete_task_count)
VALUES ($1::uuid, $2::uuid, 'updated', $3::uuid, $4, $5, $6);
`
	if _, err := tx.Exec(ctx, auditQ, p.PhaseInstanceID, instanceID, p.ChangedByUserID, auditReason, p.Override, incompleteCount); err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("insert phase completion audit: %w", err)
	}

	result := CompletePhaseStoreResult{
		PhaseInstance:   out,
		IncompleteTasks: incompleteTasks,
	}

	// Activate next phase
	const nextPhaseQ = `
UPDATE phase_instance
SET status = 'in_progress'
WHERE instance_id = $1::uuid
  AND phase_order = (SELECT phase_order + 1 FROM phase_instance WHERE phase_instance_id = $2::uuid)
  AND deleted_at IS NULL
  AND status = 'not_started'
RETURNING phase_instance_id::text;
`
	var nextPhaseID string
	if err := tx.QueryRow(ctx, nextPhaseQ, instanceID, p.PhaseInstanceID).Scan(&nextPhaseID); err == nil {
		result.NextPhaseActivated = true

		const nextAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', $3::uuid, 'auto-activated: previous phase completed');
`
		if _, err := tx.Exec(ctx, nextAuditQ, nextPhaseID, instanceID, p.ChangedByUserID); err != nil {
			return CompletePhaseStoreResult{}, fmt.Errorf("insert next phase activation audit: %w", err)
		}
	}

	// Check if all phases completed → complete onboarding
	const allPhasesQ = `
SELECT
  COUNT(*)::int                                     AS total_phases,
  COUNT(*) FILTER (WHERE status = 'completed')::int AS completed_phases
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL;
`
	var totalPhases, completedPhases int
	if err := tx.QueryRow(ctx, allPhasesQ, instanceID).Scan(&totalPhases, &completedPhases); err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("evaluate onboarding completion: %w", err)
	}
	if totalPhases > 0 && completedPhases == totalPhases {
		const completeInstanceQ = `
UPDATE onboarding_instance SET status = 'completed' WHERE instance_id = $1::uuid AND status = 'active';
`
		if _, err := tx.Exec(ctx, completeInstanceQ, instanceID); err != nil {
			return CompletePhaseStoreResult{}, fmt.Errorf("auto-complete onboarding: %w", err)
		}
		result.OnboardingCompleted = true
	}

	if err := tx.Commit(ctx); err != nil {
		return CompletePhaseStoreResult{}, fmt.Errorf("commit tx: %w", err)
	}
	return result, nil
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
