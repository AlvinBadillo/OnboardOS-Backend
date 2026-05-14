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
    AND r.name IN ('medido_admin','client_admin','medido_onboarding_manager')
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("step instance role check: %w", err)
	}
	return ok, nil
}

func (s *StepInstanceStore) CanUpdateAssignedStepStatus(ctx context.Context, userID string, stepInstanceID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM step_instance si
  JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
  JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
  JOIN app_user u ON u.user_id = $1::uuid
  JOIN user_role ur ON ur.user_id = u.user_id
  JOIN role r ON r.role_id = ur.role_id
  WHERE si.step_instance_id = $2::uuid
    AND si.owner_user_id = u.user_id
    AND u.is_active = true
    AND u.client_id = oi.client_id
    AND r.name = 'client_member'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID), strings.TrimSpace(stepInstanceID)).Scan(&ok); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("assigned step status check: %w", err)
	}
	return ok, nil
}

type CreateStepInstanceParams struct {
	PhaseInstanceID string
	StepTemplateID  string
	Status          string
	Responsibility  string
	OwnerUserID     *string
	Notes           *string
}

type CreateClientStepParams struct {
	PhaseInstanceID string
	Name            string
	Description     *string
	StepOrder       *int
	Status          string
	Responsibility  string
	OwnerUserID     *string
	Notes           *string
}

type CreateStepBlockerParams struct {
	StepInstanceID  string
	Title           string
	Description     *string
	CreatedByUserID string
}

type UpdateStepBlockerStatusParams struct {
	BlockerID       string
	NewStatus       string
	ResolutionNotes *string
	Reason          *string
	ChangedByUserID string
}
type AssignStepOwnerParams struct {
	StepInstanceID  string
	NewOwnerUserID  string
	ChangedByUserID string
	Reason          *string
}

type UpdateStepStatusParams struct {
	StepInstanceID   string
	NewStatus        string
	ChangedByUserID  string
	CompletionMethod string
}

type UpdateStepNotesParams struct {
	StepInstanceID  string
	Notes           *string
	ChangedByUserID string
}

type UpdateStepStatusStoreResult struct {
	StepInstance       models.StepInstance
	PhaseAutoCompleted bool
	PhaseReopened      bool
	NextPhaseActivated bool
}

type AssignStepApproverParams struct {
	StepInstanceID  string
	ApproverUserID  string
	ChangedByUserID string
	Reason          *string
}

type SubmitStepForApprovalParams struct {
	StepInstanceID    string
	SubmittedByUserID string
}

type DecideStepApprovalParams struct {
	StepInstanceID  string
	ChangedByUserID string
	Approve         bool
	Reason          *string
}

type CreateStepAttachmentParams struct {
	StepInstanceID string
	UploaderUserID string
	FileName       string
	ContentType    string
	FileSizeBytes  int64
	StoragePath    string
}

func (s *StepInstanceStore) CanAssignStepOwners(ctx context.Context, userID string) (bool, error) {
	return s.CanManageStepInstances(ctx, userID)
}

func (s *StepInstanceStore) CanManageStepBlockers(ctx context.Context, userID string) (bool, error) {
	return s.CanManageStepInstances(ctx, userID)
}

func (s *StepInstanceStore) IsAssignableStepOwner(ctx context.Context, stepInstanceID string, userID string, actorUserID string) (bool, error) {
	stepInstanceID = strings.TrimSpace(stepInstanceID)
	userID = strings.TrimSpace(userID)
	actorUserID = strings.TrimSpace(actorUserID)

	const q = `
SELECT EXISTS (
  SELECT 1
  FROM step_instance si
  JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
  JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
  JOIN app_user u ON u.user_id = $2::uuid
  WHERE si.step_instance_id = $1::uuid
    AND u.is_active = true
    AND EXISTS (
      SELECT 1
      FROM user_role ur
      WHERE ur.user_id = u.user_id
    )
    AND oi.client_id IS NOT NULL
    AND (
      (
        u.client_id = oi.client_id
        AND EXISTS (
          SELECT 1
          FROM user_role ur
          JOIN role r ON r.role_id = ur.role_id
          WHERE ur.user_id = u.user_id
            AND r.name IN ('client_admin', 'client_member')
        )
      )
      OR (
        EXISTS (
          SELECT 1
          FROM user_role actor_ur
          JOIN role actor_r ON actor_r.role_id = actor_ur.role_id
          WHERE actor_ur.user_id = $3::uuid
            AND actor_r.name IN ('medido_admin', 'medido_onboarding_manager')
        )
        AND EXISTS (
          SELECT 1
          FROM user_role ur
          JOIN role r ON r.role_id = ur.role_id
          WHERE ur.user_id = u.user_id
            AND r.name = 'medido_onboarding_manager'
        )
      )
    )
);
`

	var ok bool
	if err := s.DB.QueryRow(ctx, q, stepInstanceID, userID, actorUserID).Scan(&ok); err != nil {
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
	var notes *string
	if p.Notes != nil {
		trimmed := strings.TrimSpace(*p.Notes)
		if trimmed != "" {
			notes = &trimmed
		}
	}

	const insertQ = `
INSERT INTO step_instance (
  phase_instance_id,
  step_template_id,
  name,
  description,
  notes,
  step_order,
  status,
  responsibility,
  requires_approval,
  requires_attachment,
  owner_user_id,
  approver_user_id,
  opened_at,
  closed_at
)
SELECT
  pi.phase_instance_id,
  ps.phase_step_id,
  sd.name,
  sd.description,
  $6,
  ps.step_order,
  $3,
  $4,
  sd.requires_approval,
  sd.requires_attachment,
  NULLIF($5, '')::uuid,
  CASE WHEN sd.requires_approval THEN c.onboarding_manager_user_id ELSE NULL END,
  now(),
  NULL
FROM phase_instance pi
JOIN template_phase tp ON tp.template_phase_id = pi.phase_template_id
JOIN phase_step ps
  ON ps.phase_step_id = $2::uuid
 AND ps.phase_definition_id = tp.phase_definition_id
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE pi.phase_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := s.DB.QueryRow(ctx, insertQ, p.PhaseInstanceID, p.StepTemplateID, p.Status, p.Responsibility, ownerUserID, notes).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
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
	var description *string
	if p.Description != nil {
		trimmed := strings.TrimSpace(*p.Description)
		if trimmed != "" {
			description = &trimmed
		}
	}
	var notes *string
	if p.Notes != nil {
		trimmed := strings.TrimSpace(*p.Notes)
		if trimmed != "" {
			notes = &trimmed
		}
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
  description,
  notes,
  step_order,
  status,
  responsibility,
  requires_approval,
  requires_attachment,
  owner_user_id,
  approver_user_id,
  opened_at,
  closed_at
)
VALUES (
  $1::uuid,
  NULL,
  $2,
  $7,
  $8,
  $3,
  $4,
  $5,
  false,
  false,
  NULLIF($6, '')::uuid,
  NULL,
  now(),
  NULL
)
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := tx.QueryRow(ctx, insertQ, p.PhaseInstanceID, p.Name, targetOrder, p.Status, p.Responsibility, ownerUserID, description, notes).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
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

func (s *StepInstanceStore) CreateStepBlocker(ctx context.Context, p CreateStepBlockerParams) (models.StepBlocker, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.Title = strings.TrimSpace(p.Title)
	p.CreatedByUserID = strings.TrimSpace(p.CreatedByUserID)

	description := ""
	if p.Description != nil {
		description = strings.TrimSpace(*p.Description)
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepBlocker{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const sourceStepQ = `
SELECT step_instance_id::text, status::text
FROM step_instance
WHERE step_instance_id = $1::uuid
FOR UPDATE;
`
	var sourceStepID, sourceStatus string
	if err := tx.QueryRow(ctx, sourceStepQ, p.StepInstanceID).Scan(&sourceStepID, &sourceStatus); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepBlocker{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.StepBlocker{}, models.ErrValidation
		}
		return models.StepBlocker{}, fmt.Errorf("select source step for blocker: %w", err)
	}

	const insertQ = `
INSERT INTO step_blocker (
  step_instance_id,
  title,
  description,
  status,
  resolution_notes,
  created_by_user_id,
  created_at,
  resolved_at
)
VALUES (
  $1::uuid,
  $2,
  NULLIF($3, ''),
  'open',
  NULL,
  NULLIF($4, '')::uuid,
  now(),
  NULL
)
RETURNING blocker_id::text, step_instance_id::text, title, description, status::text, resolution_notes, created_by_user_id::text, created_at, resolved_at,
EXTRACT(EPOCH FROM (COALESCE(resolved_at, now()) - created_at))::bigint;
`

	var out models.StepBlocker
	if err := tx.QueryRow(ctx, insertQ, p.StepInstanceID, p.Title, description, p.CreatedByUserID).Scan(
		&out.BlockerID,
		&out.StepInstanceID,
		&out.Title,
		&out.Description,
		&out.Status,
		&out.ResolutionNotes,
		&out.CreatedByUserID,
		&out.CreatedAt,
		&out.ResolvedAt,
		&out.AgeSeconds,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			switch pgErr.Code {
			case "22P02", "23514", "22001", "23502":
				return models.StepBlocker{}, models.ErrValidation
			}
		}
		return models.StepBlocker{}, fmt.Errorf("insert step blocker: %w", err)
	}

	const blockerAuditQ = `
INSERT INTO step_blocker_audit (
  blocker_id,
  step_instance_id,
  action,
  changed_by_user_id,
  reason
)
VALUES (
  $1::uuid,
  $2::uuid,
  'created',
  NULLIF($3,'')::uuid,
  NULL
);
`
	if _, err := tx.Exec(ctx, blockerAuditQ, out.BlockerID, out.StepInstanceID, p.CreatedByUserID); err != nil {
		return models.StepBlocker{}, fmt.Errorf("insert step blocker audit: %w", err)
	}

	if sourceStatus != "completed" && sourceStatus != "skipped" && sourceStatus != "blocked" {
		const blockSourceQ = `
UPDATE step_instance
SET status = 'blocked'
WHERE step_instance_id = $1::uuid
RETURNING status::text;
`
		var newStatus string
		if err := tx.QueryRow(ctx, blockSourceQ, sourceStepID).Scan(&newStatus); err != nil {
			return models.StepBlocker{}, fmt.Errorf("block source step: %w", err)
		}

		const sourceStatusAuditQ = `
INSERT INTO step_status_change_audit (
  step_instance_id,
  previous_status,
  new_status,
  changed_by_user_id,
  completion_method
)
VALUES ($1::uuid, $2, 'blocked', NULLIF($3,'')::uuid, 'system');
`
		if _, err := tx.Exec(ctx, sourceStatusAuditQ, sourceStepID, sourceStatus, p.CreatedByUserID); err != nil {
			return models.StepBlocker{}, fmt.Errorf("insert source step blocked audit: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepBlocker{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) UpdateStepBlockerStatus(ctx context.Context, p UpdateStepBlockerStatusParams) (models.StepBlocker, error) {
	p.BlockerID = strings.TrimSpace(p.BlockerID)
	p.NewStatus = strings.TrimSpace(p.NewStatus)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)

	resolutionNotes := ""
	if p.ResolutionNotes != nil {
		resolutionNotes = strings.TrimSpace(*p.ResolutionNotes)
	}
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepBlocker{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const fetchQ = `
SELECT
  sb.blocker_id::text,
  sb.step_instance_id::text,
  sb.status::text,
  si.status::text
FROM step_blocker sb
JOIN step_instance si ON si.step_instance_id = sb.step_instance_id
WHERE sb.blocker_id = $1::uuid
FOR UPDATE;
`
	var blockerID, stepInstanceID, currentStatus, sourceStepStatus string
	if err := tx.QueryRow(ctx, fetchQ, p.BlockerID).Scan(
		&blockerID,
		&stepInstanceID,
		&currentStatus,
		&sourceStepStatus,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepBlocker{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.StepBlocker{}, models.ErrValidation
		}
		return models.StepBlocker{}, fmt.Errorf("select blocker for status update: %w", err)
	}

	switch p.NewStatus {
	case "open", "in_progress", "resolved":
	default:
		return models.StepBlocker{}, models.ErrValidation
	}
	if currentStatus == p.NewStatus {
		return models.StepBlocker{}, models.ErrValidation
	}
	if p.NewStatus == "resolved" && resolutionNotes == "" {
		return models.StepBlocker{}, models.ErrValidation
	}

	const updateQ = `
UPDATE step_blocker
SET status = $2,
    resolved_at = CASE WHEN $2 = 'resolved' THEN now() ELSE NULL END,
    resolution_notes = CASE WHEN $2 = 'resolved' THEN NULLIF($3,'') ELSE NULL END
WHERE blocker_id = $1::uuid
RETURNING blocker_id::text, step_instance_id::text, title, description, status::text, resolution_notes, created_by_user_id::text, created_at, resolved_at,
EXTRACT(EPOCH FROM (COALESCE(resolved_at, now()) - created_at))::bigint;
`
	var out models.StepBlocker
	if err := tx.QueryRow(ctx, updateQ, blockerID, p.NewStatus, resolutionNotes).Scan(
		&out.BlockerID,
		&out.StepInstanceID,
		&out.Title,
		&out.Description,
		&out.Status,
		&out.ResolutionNotes,
		&out.CreatedByUserID,
		&out.CreatedAt,
		&out.ResolvedAt,
		&out.AgeSeconds,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			switch pgErr.Code {
			case "22P02", "23514", "22001", "23502":
				return models.StepBlocker{}, models.ErrValidation
			}
		}
		return models.StepBlocker{}, fmt.Errorf("update blocker status: %w", err)
	}

	action := "updated"
	if p.NewStatus == "resolved" {
		action = "closed"
	} else if currentStatus == "resolved" && p.NewStatus != "resolved" {
		action = "reopened"
	}
	if action == "closed" && reason == "" {
		reason = resolutionNotes
	}

	const blockerAuditQ = `
INSERT INTO step_blocker_audit (
  blocker_id,
  step_instance_id,
  action,
  changed_by_user_id,
  reason
)
VALUES (
  $1::uuid,
  $2::uuid,
  $3,
  NULLIF($4,'')::uuid,
  NULLIF($5,'')
);
`
	if _, err := tx.Exec(ctx, blockerAuditQ, blockerID, stepInstanceID, action, p.ChangedByUserID, reason); err != nil {
		return models.StepBlocker{}, fmt.Errorf("insert blocker status audit: %w", err)
	}

	if p.NewStatus == "resolved" {
		const activeSourceBlockersQ = `
SELECT COUNT(*)::int
FROM step_blocker
WHERE step_instance_id = $1::uuid
  AND status IN ('open','in_progress');
`
		var activeSourceBlockers int
		if err := tx.QueryRow(ctx, activeSourceBlockersQ, stepInstanceID).Scan(&activeSourceBlockers); err != nil {
			return models.StepBlocker{}, fmt.Errorf("count source active blockers: %w", err)
		}

		if activeSourceBlockers == 0 && sourceStepStatus == "blocked" {
			const unblockSourceQ = `
UPDATE step_instance
SET status = 'not_started'
WHERE step_instance_id = $1::uuid
  AND status = 'blocked';
`
			if _, err := tx.Exec(ctx, unblockSourceQ, stepInstanceID); err != nil {
				return models.StepBlocker{}, fmt.Errorf("unblock source step: %w", err)
			}

			const sourceStatusAuditQ = `
INSERT INTO step_status_change_audit (
  step_instance_id,
  previous_status,
  new_status,
  changed_by_user_id,
  completion_method
)
VALUES ($1::uuid, 'blocked', 'not_started', NULLIF($2,'')::uuid, 'system');
`
			if _, err := tx.Exec(ctx, sourceStatusAuditQ, stepInstanceID, p.ChangedByUserID); err != nil {
				return models.StepBlocker{}, fmt.Errorf("insert source step unblocked audit: %w", err)
			}
		}

	} else {
		if sourceStepStatus != "completed" && sourceStepStatus != "skipped" && sourceStepStatus != "blocked" {
			const blockSourceQ = `
UPDATE step_instance
SET status = 'blocked'
WHERE step_instance_id = $1::uuid
  AND status NOT IN ('completed','skipped','blocked');
`
			if _, err := tx.Exec(ctx, blockSourceQ, stepInstanceID); err != nil {
				return models.StepBlocker{}, fmt.Errorf("re-block source step: %w", err)
			}

			const sourceStatusAuditQ = `
INSERT INTO step_status_change_audit (
  step_instance_id,
  previous_status,
  new_status,
  changed_by_user_id,
  completion_method
)
VALUES ($1::uuid, $2, 'blocked', NULLIF($3,'')::uuid, 'system');
`
			if _, err := tx.Exec(ctx, sourceStatusAuditQ, stepInstanceID, sourceStepStatus, p.ChangedByUserID); err != nil {
				return models.StepBlocker{}, fmt.Errorf("insert source step re-blocked audit: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepBlocker{}, fmt.Errorf("commit tx: %w", err)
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
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`

	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateOwnerQ, p.StepInstanceID, p.NewOwnerUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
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

func (s *StepInstanceStore) UpdateStepNotes(ctx context.Context, p UpdateStepNotesParams) (models.StepInstance, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)

	var notes *string
	if p.Notes != nil {
		trimmed := strings.TrimSpace(*p.Notes)
		if trimmed != "" {
			notes = &trimmed
		}
	}

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const currentQ = `
SELECT notes
FROM step_instance
WHERE step_instance_id = $1::uuid
FOR UPDATE;
`
	var previousNotes *string
	if err := tx.QueryRow(ctx, currentQ, p.StepInstanceID).Scan(&previousNotes); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.StepInstance{}, models.ErrValidation
		}
		return models.StepInstance{}, fmt.Errorf("select step notes: %w", err)
	}

	const updateQ = `
UPDATE step_instance
SET notes = $2
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`
	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateQ, p.StepInstanceID, notes).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		return models.StepInstance{}, fmt.Errorf("update step notes: %w", err)
	}

	const auditQ = `
INSERT INTO step_instance_notes_audit (
  step_instance_id,
  previous_notes,
  new_notes,
  changed_by_user_id
)
VALUES ($1::uuid, $2, $3, NULLIF($4,'')::uuid);
`
	if _, err := tx.Exec(ctx, auditQ, p.StepInstanceID, previousNotes, notes, p.ChangedByUserID); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert step notes audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) UpdateStepStatus(ctx context.Context, p UpdateStepStatusParams) (UpdateStepStatusStoreResult, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.NewStatus = strings.TrimSpace(p.NewStatus)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)
	p.CompletionMethod = strings.TrimSpace(p.CompletionMethod)

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const fetchQ = `
SELECT status::text, phase_instance_id::text, requires_approval, requires_attachment
FROM step_instance
WHERE step_instance_id = $1::uuid
FOR UPDATE;
`
	var currentStatus, phaseInstanceID string
	var requiresApproval, requiresAttachment bool
	if err := tx.QueryRow(ctx, fetchQ, p.StepInstanceID).Scan(&currentStatus, &phaseInstanceID, &requiresApproval, &requiresAttachment); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return UpdateStepStatusStoreResult{}, models.ErrNotFound
		}
		return UpdateStepStatusStoreResult{}, fmt.Errorf("select step for status update: %w", err)
	}

	if currentStatus == "blocked" && p.NewStatus != "blocked" {
		return UpdateStepStatusStoreResult{}, models.ErrValidation
	}
	if currentStatus == p.NewStatus {
		return UpdateStepStatusStoreResult{}, models.ErrValidation
	}
	if requiresApproval && p.NewStatus == "completed" {
		return UpdateStepStatusStoreResult{}, models.ErrValidation
	}
	if requiresAttachment && (p.NewStatus == "completed" || p.NewStatus == "submitted") {
		var attachmentCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM step_attachment WHERE step_instance_id = $1::uuid`, p.StepInstanceID).Scan(&attachmentCount); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("count step attachments: %w", err)
		}
		if attachmentCount == 0 {
			return UpdateStepStatusStoreResult{}, models.ErrAttachmentRequired
		}
	}

	if p.NewStatus == "in_progress" || p.NewStatus == "completed" {
		const depsQ = `
SELECT EXISTS (
  SELECT 1
  FROM step_blocker sb
  WHERE sb.step_instance_id = $1::uuid
    AND sb.status IN ('open','in_progress')
);
`
		var hasActiveBlockers bool
		if err := tx.QueryRow(ctx, depsQ, p.StepInstanceID).Scan(&hasActiveBlockers); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("evaluate step blockers: %w", err)
		}
		if hasActiveBlockers {
			return UpdateStepStatusStoreResult{}, models.ErrValidation
		}
	}

	const updateQ = `
UPDATE step_instance
SET status = $2,
    closed_at = CASE
        WHEN $2 = 'completed' THEN now()
        WHEN $3 = 'completed' AND $2 != 'completed' THEN NULL
        ELSE closed_at
    END
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order,
          status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`
	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateQ, p.StepInstanceID, p.NewStatus, currentStatus).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("update step status: %w", err)
	}

	const statusAuditQ = `
INSERT INTO step_status_change_audit (
  step_instance_id, previous_status, new_status,
  changed_by_user_id, completion_method
)
VALUES ($1::uuid, $2, $3, NULLIF($4,'')::uuid, NULLIF($5,''));
`
	if _, err := tx.Exec(ctx, statusAuditQ, p.StepInstanceID, currentStatus, p.NewStatus, p.ChangedByUserID, p.CompletionMethod); err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("insert step status audit: %w", err)
	}

	result := UpdateStepStatusStoreResult{StepInstance: out}

	// --- Phase auto-evaluation ---

	const evalQ = `
SELECT
  COUNT(*)::int                                     AS total,
  COUNT(*) FILTER (WHERE status = 'completed')::int AS completed,
  COUNT(*) FILTER (WHERE status = 'skipped')::int   AS skipped
FROM step_instance
WHERE phase_instance_id = $1::uuid;
`
	var total, completed, skipped int
	if err := tx.QueryRow(ctx, evalQ, phaseInstanceID).Scan(&total, &completed, &skipped); err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("evaluate phase completion: %w", err)
	}

	countable := total - skipped
	allDone := countable > 0 && completed == countable

	const phaseInfoQ = `
SELECT status::text, instance_id::text
FROM phase_instance
WHERE phase_instance_id = $1::uuid;
`
	var phaseStatus, instanceID string
	if err := tx.QueryRow(ctx, phaseInfoQ, phaseInstanceID).Scan(&phaseStatus, &instanceID); err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("select phase status: %w", err)
	}

	if allDone && phaseStatus != "completed" {
		const completePhaseQ = `
UPDATE phase_instance
SET status = 'completed', completed_at = now(), completed_by_user_id = NULLIF($2,'')::uuid
WHERE phase_instance_id = $1::uuid;
`
		if _, err := tx.Exec(ctx, completePhaseQ, phaseInstanceID, p.ChangedByUserID); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("auto-complete phase: %w", err)
		}
		result.PhaseAutoCompleted = true

		const phaseAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, 'auto-completed: all tasks done');
`
		if _, err := tx.Exec(ctx, phaseAuditQ, phaseInstanceID, instanceID, p.ChangedByUserID); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("insert phase auto-complete audit: %w", err)
		}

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
		if err := tx.QueryRow(ctx, nextPhaseQ, instanceID, phaseInstanceID).Scan(&nextPhaseID); err == nil {
			result.NextPhaseActivated = true

			const nextAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, 'auto-activated: previous phase completed');
`
			if _, err := tx.Exec(ctx, nextAuditQ, nextPhaseID, instanceID, p.ChangedByUserID); err != nil {
				return UpdateStepStatusStoreResult{}, fmt.Errorf("insert next phase activation audit: %w", err)
			}
		}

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
			return UpdateStepStatusStoreResult{}, fmt.Errorf("evaluate onboarding completion: %w", err)
		}
		if totalPhases > 0 && completedPhases == totalPhases {
			if err := completeOnboardingInstanceAndActivateDraftClientTx(ctx, tx, instanceID); err != nil {
				return UpdateStepStatusStoreResult{}, fmt.Errorf("auto-complete onboarding: %w", err)
			}
		}
	} else if !allDone && phaseStatus == "completed" {
		const reopenPhaseQ = `
UPDATE phase_instance
SET status = 'in_progress', completed_at = NULL, completed_by_user_id = NULL
WHERE phase_instance_id = $1::uuid;
`
		if _, err := tx.Exec(ctx, reopenPhaseQ, phaseInstanceID); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("reopen phase: %w", err)
		}
		result.PhaseReopened = true

		const reopenAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, 'auto-reopened: task status reverted');
`
		if _, err := tx.Exec(ctx, reopenAuditQ, phaseInstanceID, instanceID, p.ChangedByUserID); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("insert phase reopen audit: %w", err)
		}

		const reopenInstanceQ = `
UPDATE onboarding_instance SET status = 'active' WHERE instance_id = $1::uuid AND status = 'completed';
`
		if _, err := tx.Exec(ctx, reopenInstanceQ, instanceID); err != nil {
			return UpdateStepStatusStoreResult{}, fmt.Errorf("reopen onboarding instance: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return UpdateStepStatusStoreResult{}, fmt.Errorf("commit tx: %w", err)
	}
	return result, nil
}

func (s *StepInstanceStore) IsAdmin(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1::uuid
    AND r.name = 'medido_admin'
);`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("admin role check: %w", err)
	}
	return ok, nil
}

func (s *StepInstanceStore) IsAssignedApprover(ctx context.Context, stepInstanceID string, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM step_instance
  WHERE step_instance_id = $1::uuid
    AND approver_user_id = $2::uuid
);`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(stepInstanceID), strings.TrimSpace(userID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("assigned approver check: %w", err)
	}
	return ok, nil
}

func (s *StepInstanceStore) AssignStepApprover(ctx context.Context, p AssignStepApproverParams) (models.StepInstance, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.ApproverUserID = strings.TrimSpace(p.ApproverUserID)
	p.ChangedByUserID = strings.TrimSpace(p.ChangedByUserID)
	reason := ""
	if p.Reason != nil {
		reason = strings.TrimSpace(*p.Reason)
	}

	const managerQ = `
SELECT c.onboarding_manager_user_id::text
FROM step_instance si
JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE si.step_instance_id = $1::uuid;
`
	var assignedManager *string
	if err := s.DB.QueryRow(ctx, managerQ, p.StepInstanceID).Scan(&assignedManager); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("lookup assigned onboarding manager: %w", err)
	}
	if assignedManager == nil || strings.TrimSpace(*assignedManager) == "" {
		return models.StepInstance{}, models.ErrValidation
	}
	if strings.TrimSpace(*assignedManager) != p.ApproverUserID {
		return models.StepInstance{}, models.ErrValidation
	}

	const q = `
UPDATE step_instance
SET approver_user_id = $2::uuid
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`
	var out models.StepInstance
	if err := s.DB.QueryRow(ctx, q, p.StepInstanceID, p.ApproverUserID).Scan(
		&out.StepInstanceID,
		&out.StepTemplateID,
		&out.Name,
		&out.Description,
		&out.Notes,
		&out.StepOrder,
		&out.Status,
		&out.RequiresApproval,
		&out.RequiresAttachment,
		&out.Responsibility,
		&out.OwnerUserID,
		&out.ApproverUserID,
		&out.OpenedAt,
		&out.ClosedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("assign step approver: %w", err)
	}

	const auditQ = `
INSERT INTO step_approval_audit (step_instance_id, action, changed_by_user_id, approver_user_id, reason)
VALUES ($1::uuid, 'approver_changed', NULLIF($2,'')::uuid, $3::uuid, NULLIF($4,''));
`
	if _, err := s.DB.Exec(ctx, auditQ, p.StepInstanceID, p.ChangedByUserID, p.ApproverUserID, reason); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert approver audit: %w", err)
	}

	return out, nil
}

func (s *StepInstanceStore) SubmitStepForApproval(ctx context.Context, p SubmitStepForApprovalParams) (models.StepInstance, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.SubmittedByUserID = strings.TrimSpace(p.SubmittedByUserID)

	tx, err := s.DB.Begin(ctx)
	if err != nil {
		return models.StepInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const fetchQ = `
SELECT
  si.status::text,
  si.requires_approval,
  si.requires_attachment,
  c.onboarding_manager_user_id::text
FROM step_instance si
JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE si.step_instance_id = $1::uuid
FOR UPDATE;
`
	var currentStatus, approverUserID string
	var requiresApproval, requiresAttachment bool
	if err := tx.QueryRow(ctx, fetchQ, p.StepInstanceID).Scan(&currentStatus, &requiresApproval, &requiresAttachment, &approverUserID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("select step for submit: %w", err)
	}
	if !requiresApproval || strings.TrimSpace(approverUserID) == "" {
		return models.StepInstance{}, models.ErrValidation
	}
	if requiresAttachment {
		var attachmentCount int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM step_attachment WHERE step_instance_id = $1::uuid`, p.StepInstanceID).Scan(&attachmentCount); err != nil {
			return models.StepInstance{}, fmt.Errorf("count step attachments for submit: %w", err)
		}
		if attachmentCount == 0 {
			return models.StepInstance{}, models.ErrAttachmentRequired
		}
	}
	if currentStatus != "in_progress" && currentStatus != "not_started" {
		return models.StepInstance{}, models.ErrValidation
	}

	const depsQ = `
SELECT EXISTS (
  SELECT 1
  FROM step_blocker sb
  WHERE sb.step_instance_id = $1::uuid
    AND sb.status IN ('open','in_progress')
);`
	var blocked bool
	if err := tx.QueryRow(ctx, depsQ, p.StepInstanceID).Scan(&blocked); err != nil {
		return models.StepInstance{}, fmt.Errorf("evaluate submit blockers: %w", err)
	}
	if blocked {
		return models.StepInstance{}, models.ErrValidation
	}

	const syncApproverQ = `
UPDATE step_instance
SET approver_user_id = $2::uuid
WHERE step_instance_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, syncApproverQ, p.StepInstanceID, approverUserID); err != nil {
		return models.StepInstance{}, fmt.Errorf("sync step approver from client manager: %w", err)
	}

	const reqQ = `
INSERT INTO step_approval_request (step_instance_id, approver_user_id, submitted_by_user_id, status)
VALUES ($1::uuid, $2::uuid, NULLIF($3,'')::uuid, 'pending')
RETURNING request_id::text;
`
	var requestID string
	if err := tx.QueryRow(ctx, reqQ, p.StepInstanceID, approverUserID, p.SubmittedByUserID).Scan(&requestID); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert approval request: %w", err)
	}

	const updateQ = `
UPDATE step_instance
SET status = 'submitted',
    closed_at = NULL
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;
`
	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateQ, p.StepInstanceID).Scan(
		&out.StepInstanceID, &out.StepTemplateID, &out.Name, &out.Description, &out.Notes, &out.StepOrder, &out.Status, &out.RequiresApproval, &out.RequiresAttachment, &out.Responsibility, &out.OwnerUserID, &out.ApproverUserID, &out.OpenedAt, &out.ClosedAt,
	); err != nil {
		return models.StepInstance{}, fmt.Errorf("update submitted status: %w", err)
	}

	const statusAuditQ = `
INSERT INTO step_status_change_audit (step_instance_id, previous_status, new_status, changed_by_user_id, completion_method)
VALUES ($1::uuid, $2, 'submitted', NULLIF($3,'')::uuid, 'manual');
`
	if _, err := tx.Exec(ctx, statusAuditQ, p.StepInstanceID, currentStatus, p.SubmittedByUserID); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert submitted status audit: %w", err)
	}

	const auditQ = `
INSERT INTO step_approval_audit (step_instance_id, request_id, action, changed_by_user_id, approver_user_id)
VALUES ($1::uuid, $2::uuid, 'step_submitted', NULLIF($3,'')::uuid, $4::uuid);
`
	if _, err := tx.Exec(ctx, auditQ, p.StepInstanceID, requestID, p.SubmittedByUserID, approverUserID); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert submit approval audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) DecideStepApproval(ctx context.Context, p DecideStepApprovalParams) (models.StepInstance, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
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

	const fetchQ = `
SELECT status::text, requires_approval, approver_user_id::text, phase_instance_id::text
FROM step_instance
WHERE step_instance_id = $1::uuid
FOR UPDATE;`
	var currentStatus, approverUserID, phaseInstanceID string
	var requiresApproval bool
	if err := tx.QueryRow(ctx, fetchQ, p.StepInstanceID).Scan(&currentStatus, &requiresApproval, &approverUserID, &phaseInstanceID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrNotFound
		}
		return models.StepInstance{}, fmt.Errorf("select step for decision: %w", err)
	}
	if !requiresApproval || currentStatus != "submitted" {
		return models.StepInstance{}, models.ErrValidation
	}

	const pendingQ = `
SELECT request_id::text
FROM step_approval_request
WHERE step_instance_id = $1::uuid
  AND status = 'pending'
ORDER BY submitted_at DESC
LIMIT 1
FOR UPDATE;`
	var requestID string
	if err := tx.QueryRow(ctx, pendingQ, p.StepInstanceID).Scan(&requestID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepInstance{}, models.ErrValidation
		}
		return models.StepInstance{}, fmt.Errorf("select pending approval request: %w", err)
	}

	newReqStatus := "rejected"
	newStepStatus := "in_progress"
	auditAction := "step_rejected"
	if p.Approve {
		newReqStatus = "approved"
		newStepStatus = "completed"
		auditAction = "step_approved"
	}

	const reqUpdateQ = `
UPDATE step_approval_request
SET status = $2,
    decided_by_user_id = NULLIF($3,'')::uuid,
    decided_at = now(),
    rejection_reason = CASE WHEN $2 = 'rejected' THEN NULLIF($4,'') ELSE NULL END
WHERE request_id = $1::uuid;`
	if _, err := tx.Exec(ctx, reqUpdateQ, requestID, newReqStatus, p.ChangedByUserID, reason); err != nil {
		return models.StepInstance{}, fmt.Errorf("update approval request: %w", err)
	}

	const updateQ = `
UPDATE step_instance
SET status = $2,
    closed_at = CASE WHEN $2 = 'completed' THEN now() ELSE NULL END
WHERE step_instance_id = $1::uuid
RETURNING step_instance_id::text, COALESCE(step_template_id::text, ''), name, description, notes, step_order, status::text, requires_approval, requires_attachment, responsibility, owner_user_id::text, approver_user_id::text, opened_at, closed_at;`
	var out models.StepInstance
	if err := tx.QueryRow(ctx, updateQ, p.StepInstanceID, newStepStatus).Scan(
		&out.StepInstanceID, &out.StepTemplateID, &out.Name, &out.Description, &out.Notes, &out.StepOrder, &out.Status, &out.RequiresApproval, &out.RequiresAttachment, &out.Responsibility, &out.OwnerUserID, &out.ApproverUserID, &out.OpenedAt, &out.ClosedAt,
	); err != nil {
		return models.StepInstance{}, fmt.Errorf("update step decision status: %w", err)
	}

	const statusAuditQ = `
INSERT INTO step_status_change_audit (step_instance_id, previous_status, new_status, changed_by_user_id, completion_method)
VALUES ($1::uuid, 'submitted', $2, NULLIF($3,'')::uuid, 'manual');`
	if _, err := tx.Exec(ctx, statusAuditQ, p.StepInstanceID, newStepStatus, p.ChangedByUserID); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert decision status audit: %w", err)
	}

	const auditQ = `
INSERT INTO step_approval_audit (step_instance_id, request_id, action, changed_by_user_id, approver_user_id, reason)
VALUES ($1::uuid, $2::uuid, $3, NULLIF($4,'')::uuid, NULLIF($5,'')::uuid, NULLIF($6,''));`
	if _, err := tx.Exec(ctx, auditQ, p.StepInstanceID, requestID, auditAction, p.ChangedByUserID, approverUserID, reason); err != nil {
		return models.StepInstance{}, fmt.Errorf("insert decision audit: %w", err)
	}

	if p.Approve {
		const evalQ = `
SELECT
  COUNT(*)::int                                      AS total,
  COUNT(*) FILTER (WHERE status = 'completed')::int AS completed,
  COUNT(*) FILTER (WHERE status = 'skipped')::int   AS skipped
FROM step_instance
WHERE phase_instance_id = $1::uuid;`
		var total, completed, skipped int
		if err := tx.QueryRow(ctx, evalQ, phaseInstanceID).Scan(&total, &completed, &skipped); err != nil {
			return models.StepInstance{}, fmt.Errorf("evaluate phase completion after approval: %w", err)
		}

		countable := total - skipped
		allDone := countable > 0 && completed == countable
		if allDone {
			const phaseInfoQ = `
SELECT status::text, instance_id::text
FROM phase_instance
WHERE phase_instance_id = $1::uuid;`
			var phaseStatus, instanceID string
			if err := tx.QueryRow(ctx, phaseInfoQ, phaseInstanceID).Scan(&phaseStatus, &instanceID); err != nil {
				return models.StepInstance{}, fmt.Errorf("select phase after approval: %w", err)
			}

			if phaseStatus != "completed" {
				const completePhaseQ = `
UPDATE phase_instance
SET status = 'completed', completed_at = now(), completed_by_user_id = NULLIF($2,'')::uuid
WHERE phase_instance_id = $1::uuid;`
				if _, err := tx.Exec(ctx, completePhaseQ, phaseInstanceID, p.ChangedByUserID); err != nil {
					return models.StepInstance{}, fmt.Errorf("auto-complete phase after approval: %w", err)
				}

				const phaseAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, 'auto-completed: all tasks done after approval');`
				if _, err := tx.Exec(ctx, phaseAuditQ, phaseInstanceID, instanceID, p.ChangedByUserID); err != nil {
					return models.StepInstance{}, fmt.Errorf("insert phase approval auto-complete audit: %w", err)
				}

				const nextPhaseQ = `
UPDATE phase_instance
SET status = 'in_progress'
WHERE instance_id = $1::uuid
  AND phase_order = (SELECT phase_order + 1 FROM phase_instance WHERE phase_instance_id = $2::uuid)
  AND deleted_at IS NULL
  AND status = 'not_started'
RETURNING phase_instance_id::text;`
				var nextPhaseID string
				if err := tx.QueryRow(ctx, nextPhaseQ, instanceID, phaseInstanceID).Scan(&nextPhaseID); err == nil {
					const nextAuditQ = `
INSERT INTO phase_instance_audit (phase_instance_id, instance_id, action, changed_by_user_id, reason)
VALUES ($1::uuid, $2::uuid, 'updated', NULLIF($3,'')::uuid, 'auto-activated: previous phase completed after approval');`
					if _, err := tx.Exec(ctx, nextAuditQ, nextPhaseID, instanceID, p.ChangedByUserID); err != nil {
						return models.StepInstance{}, fmt.Errorf("insert next phase approval activation audit: %w", err)
					}
				}

				const allPhasesQ = `
SELECT
  COUNT(*)::int                                      AS total_phases,
  COUNT(*) FILTER (WHERE status = 'completed')::int AS completed_phases
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL;`
				var totalPhases, completedPhases int
				if err := tx.QueryRow(ctx, allPhasesQ, instanceID).Scan(&totalPhases, &completedPhases); err != nil {
					return models.StepInstance{}, fmt.Errorf("evaluate onboarding completion after approval: %w", err)
				}
				if totalPhases > 0 && completedPhases == totalPhases {
					if err := completeOnboardingInstanceAndActivateDraftClientTx(ctx, tx, instanceID); err != nil {
						return models.StepInstance{}, fmt.Errorf("auto-complete onboarding after approval: %w", err)
					}
				}
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.StepInstance{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) CreateStepAttachment(ctx context.Context, p CreateStepAttachmentParams) (models.StepAttachment, error) {
	p.StepInstanceID = strings.TrimSpace(p.StepInstanceID)
	p.UploaderUserID = strings.TrimSpace(p.UploaderUserID)
	p.FileName = strings.TrimSpace(p.FileName)
	p.ContentType = strings.TrimSpace(p.ContentType)
	p.StoragePath = strings.TrimSpace(p.StoragePath)
	const q = `
INSERT INTO step_attachment (step_instance_id, uploader_user_id, file_name, content_type, file_size_bytes, storage_path)
VALUES ($1::uuid, NULLIF($2,'')::uuid, $3, $4, $5, $6)
RETURNING attachment_id::text, step_instance_id::text, uploader_user_id::text, file_name, content_type, file_size_bytes, created_at, storage_path;`
	var out models.StepAttachment
	if err := s.DB.QueryRow(ctx, q, p.StepInstanceID, p.UploaderUserID, p.FileName, p.ContentType, p.FileSizeBytes, p.StoragePath).Scan(
		&out.AttachmentID, &out.StepInstanceID, &out.UploaderUserID, &out.FileName, &out.ContentType, &out.FileSizeBytes, &out.CreatedAt, &out.StoragePath,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23503" {
			return models.StepAttachment{}, models.ErrNotFound
		}
		return models.StepAttachment{}, fmt.Errorf("insert step attachment: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) CanAccessStepAttachments(ctx context.Context, userID string, stepInstanceID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM step_instance si
  JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
  JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
  WHERE si.step_instance_id = $2::uuid
    AND (
      EXISTS (
        SELECT 1
        FROM user_role ur
        JOIN role r ON r.role_id = ur.role_id
        WHERE ur.user_id = $1::uuid
          AND r.name IN ('medido_admin', 'client_admin')
      )
      OR EXISTS (
        SELECT 1
        FROM user_role ur
        JOIN role r ON r.role_id = ur.role_id
        JOIN client c ON c.client_id = oi.client_id
        WHERE ur.user_id = $1::uuid
          AND r.name = 'medido_onboarding_manager'
          AND (c.onboarding_manager_user_id IS NULL OR c.onboarding_manager_user_id = $1::uuid)
      )
      OR EXISTS (
        SELECT 1
        FROM app_user u
        WHERE u.user_id = $1::uuid
          AND u.client_id = oi.client_id
      )
    )
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID), strings.TrimSpace(stepInstanceID)).Scan(&ok); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("step attachment access check: %w", err)
	}
	return ok, nil
}

func (s *StepInstanceStore) CanAccessStepAttachment(ctx context.Context, userID string, attachmentID string) (bool, error) {
	const q = `
SELECT si.step_instance_id::text
FROM step_attachment sa
JOIN step_instance si ON si.step_instance_id = sa.step_instance_id
WHERE sa.attachment_id = $1::uuid;
`
	var stepInstanceID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(attachmentID)).Scan(&stepInstanceID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("resolve attachment step access: %w", err)
	}
	return s.CanAccessStepAttachments(ctx, userID, stepInstanceID)
}

func (s *StepInstanceStore) StepRequiresAttachment(ctx context.Context, stepInstanceID string) (bool, error) {
	const q = `
SELECT requires_attachment
FROM step_instance
WHERE step_instance_id = $1::uuid;
`
	var requiresAttachment bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(stepInstanceID)).Scan(&requiresAttachment); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("step requires attachment check: %w", err)
	}
	return requiresAttachment, nil
}

func (s *StepInstanceStore) ListStepAttachments(ctx context.Context, stepInstanceID string) ([]models.StepAttachment, error) {
	stepInstanceID = strings.TrimSpace(stepInstanceID)
	const q = `
SELECT attachment_id::text, step_instance_id::text, uploader_user_id::text, file_name, content_type, file_size_bytes, created_at, storage_path
FROM step_attachment
WHERE step_instance_id = $1::uuid
ORDER BY created_at ASC;`
	rows, err := s.DB.Query(ctx, q, stepInstanceID)
	if err != nil {
		return nil, fmt.Errorf("list step attachments: %w", err)
	}
	defer rows.Close()
	out := []models.StepAttachment{}
	for rows.Next() {
		var a models.StepAttachment
		if err := rows.Scan(&a.AttachmentID, &a.StepInstanceID, &a.UploaderUserID, &a.FileName, &a.ContentType, &a.FileSizeBytes, &a.CreatedAt, &a.StoragePath); err != nil {
			return nil, fmt.Errorf("scan step attachment: %w", err)
		}
		out = append(out, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("step attachment rows: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) GetStepAttachment(ctx context.Context, attachmentID string) (models.StepAttachment, error) {
	attachmentID = strings.TrimSpace(attachmentID)
	const q = `
SELECT attachment_id::text, step_instance_id::text, uploader_user_id::text, file_name, content_type, file_size_bytes, created_at, storage_path
FROM step_attachment
WHERE attachment_id = $1::uuid;`
	var out models.StepAttachment
	if err := s.DB.QueryRow(ctx, q, attachmentID).Scan(&out.AttachmentID, &out.StepInstanceID, &out.UploaderUserID, &out.FileName, &out.ContentType, &out.FileSizeBytes, &out.CreatedAt, &out.StoragePath); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.StepAttachment{}, models.ErrNotFound
		}
		return models.StepAttachment{}, fmt.Errorf("get step attachment: %w", err)
	}
	return out, nil
}

func (s *StepInstanceStore) DeleteStepAttachment(ctx context.Context, attachmentID string) error {
	attachmentID = strings.TrimSpace(attachmentID)
	const q = `
DELETE FROM step_attachment
WHERE attachment_id = $1::uuid;`
	tag, err := s.DB.Exec(ctx, q, attachmentID)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("delete step attachment: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
