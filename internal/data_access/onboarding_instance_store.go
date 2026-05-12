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

type OnboardingInstanceStore struct {
	DB *pgxpool.Pool
}

var liveOnboardingStatuses = []string{"active", "not_started"}

func NewOnboardingInstanceStore(db *pgxpool.Pool) *OnboardingInstanceStore {
	return &OnboardingInstanceStore{DB: db}
}

func (s *OnboardingInstanceStore) CanManageOnboardingInstances(ctx context.Context, userID string) (bool, error) {
	// Same idea as client creation; tweak as you want.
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
		return false, fmt.Errorf("onboarding instance role check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingInstanceStore) GetActorClientID(ctx context.Context, userID string) (*string, error) {
	const q = `
SELECT client_id::text
FROM app_user
WHERE user_id = $1::uuid
  AND is_active = true;
`
	var clientID *string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(userID)).Scan(&clientID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return nil, models.ErrValidation
		}
		return nil, fmt.Errorf("lookup actor client id: %w", err)
	}
	return clientID, nil
}

func completeOnboardingInstanceAndActivateDraftClientTx(ctx context.Context, tx pgx.Tx, instanceID string) error {
	const completeInstanceQ = `
UPDATE onboarding_instance
SET status = 'completed'
WHERE instance_id = $1::uuid
  AND status = 'active'
RETURNING client_id::text;
`
	var clientID string
	if err := tx.QueryRow(ctx, completeInstanceQ, instanceID).Scan(&clientID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		return err
	}

	const activateClientQ = `
UPDATE client
SET status = 'active',
    updated_at = now()
WHERE client_id = $1::uuid
  AND status = 'draft';
`
	if _, err := tx.Exec(ctx, activateClientQ, clientID); err != nil {
		return err
	}
	return nil
}

type CreateOnboardingInstanceParams struct {
	ClientID         string
	TemplateID       string
	Status           string // 'active'|'not_started' etc
	StartDate        time.Time
	Responsibility   string // required by step_instance
	AssignedByUserID string
	OverrideUsed     bool
	OverrideReason   string
}

type OnboardingInstanceListItem struct {
	InstanceID      string
	ClientID        string
	TemplateID      string
	OnboardingName  string
	Status          string
	StartDate       time.Time
	TotalTasks      int
	CompletedTasks  int
	TotalPhases     int
	CompletedPhases int
}

func (s *OnboardingInstanceStore) IsTemplatePublished(ctx context.Context, templateID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_template
  WHERE template_id = $1::uuid
    AND status = 'published'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(templateID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("template published check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingInstanceStore) ClientExists(ctx context.Context, clientID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM client
  WHERE client_id = $1::uuid
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(clientID)).Scan(&ok); err != nil {
		return false, fmt.Errorf("client existence check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingInstanceStore) HasActiveOnboarding(ctx context.Context, clientID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_instance
  WHERE client_id = $1::uuid
    AND status = ANY($2::text[])
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(clientID), liveOnboardingStatuses).Scan(&ok); err != nil {
		return false, fmt.Errorf("active onboarding check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingInstanceStore) IsAdmin(ctx context.Context, userID string) (bool, error) {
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

func (s *OnboardingInstanceStore) CancelActiveOnboardingForClient(ctx context.Context, clientID string) error {
	const q = `
UPDATE onboarding_instance
SET status = 'cancelled'
WHERE client_id = $1::uuid
  AND status = ANY($2::text[]);
`
	if _, err := s.DB.Exec(ctx, q, strings.TrimSpace(clientID), liveOnboardingStatuses); err != nil {
		return fmt.Errorf("cancel active onboarding: %w", err)
	}
	return nil
}

func (s *OnboardingInstanceStore) CreateFromTemplate(ctx context.Context, p CreateOnboardingInstanceParams) (models.OnboardingInstance, error) {
	p.ClientID = strings.TrimSpace(p.ClientID)
	p.TemplateID = strings.TrimSpace(p.TemplateID)
	p.Status = strings.TrimSpace(p.Status)
	p.Responsibility = strings.TrimSpace(p.Responsibility)
	p.AssignedByUserID = strings.TrimSpace(p.AssignedByUserID)
	p.OverrideReason = strings.TrimSpace(p.OverrideReason)

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const isOnboardingManagerQ = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = NULLIF($1,'')::uuid
    AND r.name = 'medido_onboarding_manager'
);
`
	var actorIsOnboardingManager bool
	if err := tx.QueryRow(ctx, isOnboardingManagerQ, p.AssignedByUserID).Scan(&actorIsOnboardingManager); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("check medido_onboarding_manager role: %w", err)
	}

	if actorIsOnboardingManager {
		const lockClientQ = `
SELECT onboarding_manager_user_id::text
FROM client
WHERE client_id = $1::uuid
FOR UPDATE;
`
		var currentManagerUserID *string
		if err := tx.QueryRow(ctx, lockClientQ, p.ClientID).Scan(&currentManagerUserID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return models.OnboardingInstance{}, models.ErrValidation
			}
			return models.OnboardingInstance{}, fmt.Errorf("lock client assignment: %w", err)
		}

		if currentManagerUserID != nil && strings.TrimSpace(*currentManagerUserID) != p.AssignedByUserID {
			return models.OnboardingInstance{}, models.ErrForbidden
		}

		if currentManagerUserID == nil {
			const claimClientQ = `
UPDATE client
SET onboarding_manager_user_id = $2::uuid,
    updated_at = now()
WHERE client_id = $1::uuid;
`
			if _, err := tx.Exec(ctx, claimClientQ, p.ClientID, p.AssignedByUserID); err != nil {
				return models.OnboardingInstance{}, fmt.Errorf("claim client manager assignment: %w", err)
			}
		}
	}

	// 1) create onboarding_instance
	const insertInstanceQ = `
INSERT INTO onboarding_instance (client_id, template_id, status, start_date)
VALUES ($1::uuid, $2::uuid, $3, $4)
RETURNING instance_id::text, client_id::text, template_id::text, status::text, start_date;
`
	var inst models.OnboardingInstance
	if err := tx.QueryRow(ctx, insertInstanceQ, p.ClientID, p.TemplateID, p.Status, p.StartDate).Scan(
		&inst.InstanceID, &inst.ClientID, &inst.TemplateID, &inst.Status, &inst.StartDate,
	); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("insert onboarding_instance: %w", err)
	}

	cancelledInstanceIDs := []string{}
	if p.OverrideUsed {
		const cancelExistingQ = `
UPDATE onboarding_instance
SET status = 'cancelled'
WHERE client_id = $1::uuid
  AND instance_id <> $2::uuid
  AND status = ANY($3::text[])
RETURNING instance_id::text;
`
		rows, err := tx.Query(ctx, cancelExistingQ, p.ClientID, inst.InstanceID, liveOnboardingStatuses)
		if err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("cancel overridden onboarding instances: %w", err)
		}
		for rows.Next() {
			var instanceID string
			if err := rows.Scan(&instanceID); err != nil {
				rows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("scan cancelled onboarding instance id: %w", err)
			}
			cancelledInstanceIDs = append(cancelledInstanceIDs, instanceID)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return models.OnboardingInstance{}, fmt.Errorf("cancel overridden onboarding instance rows: %w", err)
		}
		rows.Close()
	}

	// 2) fetch frozen published template placements and snapshots
	const phaseQ = `
SELECT
  tp.template_phase_id::text,
  tp.phase_order,
  COALESCE(tp.snapshot_name, pd.name),
  COALESCE(tp.snapshot_description, pd.description)
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_id = $1::uuid
ORDER BY tp.phase_order ASC;
`
	phaseRows, err := tx.Query(ctx, phaseQ, p.TemplateID)
	if err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("select phase_template: %w", err)
	}
	defer phaseRows.Close()

	type phaseT struct {
		id          string
		order       int
		name        string
		description *string
	}
	phases := []phaseT{}
	for phaseRows.Next() {
		var ph phaseT
		if err := phaseRows.Scan(&ph.id, &ph.order, &ph.name, &ph.description); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("scan phase_template: %w", err)
		}
		phases = append(phases, ph)
	}
	if err := phaseRows.Err(); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("phase_template rows: %w", err)
	}
	if len(phases) == 0 {
		return models.OnboardingInstance{}, models.ErrValidation
	}

	// 3) create phase_instances and step_instances
	const insertPhaseInstanceQ = `
INSERT INTO phase_instance (instance_id, phase_template_id, phase_order, name, description, status, is_client_specific)
VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, false)
RETURNING phase_instance_id::text, phase_order, name, description, status::text, phase_template_id::text;
`
	const stepQ = `
SELECT
  src.phase_step_id,
  src.step_order,
  src.name,
  src.description,
  src.requires_approval,
  src.requires_attachment
FROM (
  SELECT
    COALESCE(snap.phase_step_id::text, snap.template_phase_step_snapshot_id::text) AS phase_step_id,
    snap.step_order,
    snap.name,
    snap.description,
    snap.requires_approval,
    snap.requires_attachment
  FROM template_phase tp
  JOIN onboarding_template ot ON ot.template_id = tp.template_id
  JOIN template_phase_step_snapshot snap ON snap.template_phase_id = tp.template_phase_id
  WHERE tp.template_phase_id = $1::uuid
    AND ot.status = 'published'
  UNION ALL
  SELECT
    ps.phase_step_id::text,
    ps.step_order,
    sd.name,
    sd.description,
    sd.requires_approval,
    sd.requires_attachment
  FROM template_phase tp
  JOIN onboarding_template ot ON ot.template_id = tp.template_id
  JOIN phase_step ps ON ps.phase_definition_id = tp.phase_definition_id
  JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
  WHERE tp.template_phase_id = $1::uuid
    AND ot.status <> 'published'
) src
ORDER BY src.step_order ASC;
`
	const insertStepInstanceQ = `
INSERT INTO step_instance (
  phase_instance_id, step_template_id, name, description, notes, step_order, status, responsibility, requires_approval, requires_attachment, approver_user_id, owner_user_id, opened_at, closed_at
)
VALUES (
  $1::uuid,
  $2::uuid,
  $3,
  $4,
  $5,
  $6,
  $7,
  $8,
  $9,
  $10,
  CASE
    WHEN $9 THEN (
      SELECT c.onboarding_manager_user_id
      FROM phase_instance pi
      JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
      JOIN client c ON c.client_id = oi.client_id
      WHERE pi.phase_instance_id = $1::uuid
    )
    ELSE NULL
  END,
  NULL,
  now(),
  NULL
)
RETURNING step_instance_id::text, opened_at;
`

	inst.Phases = make([]models.PhaseInstance, 0, len(phases))
	firstPhaseStatus := "not_started"
	if p.Status == "active" {
		firstPhaseStatus = "in_progress"
	}

	for _, ph := range phases {
		var phaseInstanceID string
		var phaseOrder int
		var phaseName string
		var phaseDescription *string
		var phaseStatus string
		var phaseTemplateID *string
		phaseInitialStatus := "not_started"
		if ph.order == 1 {
			phaseInitialStatus = firstPhaseStatus
		}
		if err := tx.QueryRow(ctx, insertPhaseInstanceQ, inst.InstanceID, ph.id, ph.order, ph.name, ph.description, phaseInitialStatus).Scan(&phaseInstanceID, &phaseOrder, &phaseName, &phaseDescription, &phaseStatus, &phaseTemplateID); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("insert phase_instance: %w", err)
		}

		phaseOut := models.PhaseInstance{
			PhaseInstanceID:  phaseInstanceID,
			PhaseTemplateID:  phaseTemplateID,
			Name:             phaseName,
			Description:      phaseDescription,
			PhaseOrder:       phaseOrder,
			Status:           phaseStatus,
			IsClientSpecific: false,
			Steps:            []models.StepInstance{},
		}

		type stepT struct {
			id                 string
			order              int
			name               string
			description        *string
			requiresApproval   bool
			requiresAttachment bool
		}

		steps := []stepT{}

		stepRows, err := tx.Query(ctx, stepQ, ph.id)
		if err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("select step_template: %w", err)
		}

		for stepRows.Next() {
			var st stepT
			if err := stepRows.Scan(&st.id, &st.order, &st.name, &st.description, &st.requiresApproval, &st.requiresAttachment); err != nil {
				stepRows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("scan step_template: %w", err)
			}
			steps = append(steps, st)
		}

		if err := stepRows.Err(); err != nil {
			stepRows.Close()
			return models.OnboardingInstance{}, fmt.Errorf("step_template rows: %w", err)
		}

		stepRows.Close()

		if len(steps) == 0 {
			return models.OnboardingInstance{}, models.ErrValidation
		}

		for _, st := range steps {

			var stepInstanceID string
			var openedAt time.Time

			if err := tx.QueryRow(
				ctx,
				insertStepInstanceQ,
				phaseInstanceID,
				st.id,
				st.name,
				st.description,
				nil,
				st.order,
				"not_started",
				p.Responsibility,
				st.requiresApproval,
				st.requiresAttachment,
			).Scan(&stepInstanceID, &openedAt); err != nil {

				return models.OnboardingInstance{}, fmt.Errorf("insert step_instance: %w", err)
			}

			phaseOut.Steps = append(phaseOut.Steps, models.StepInstance{
				StepInstanceID:     stepInstanceID,
				StepTemplateID:     st.id,
				Name:               st.name,
				Description:        st.description,
				Notes:              nil,
				StepOrder:          st.order,
				Status:             "not_started",
				RequiresApproval:   st.requiresApproval,
				RequiresAttachment: st.requiresAttachment,
				Responsibility:     p.Responsibility,
				OwnerUserID:        nil,
				OpenedAt:           openedAt,
				ClosedAt:           nil,
			})
		}
		if err := stepRows.Err(); err != nil {
			stepRows.Close()
			return models.OnboardingInstance{}, fmt.Errorf("step_template rows: %w", err)
		}
		stepRows.Close()

		if len(phaseOut.Steps) == 0 {
			return models.OnboardingInstance{}, models.ErrValidation
		}

		inst.Phases = append(inst.Phases, phaseOut)
	}

	const assignmentAuditQ = `
INSERT INTO onboarding_template_assignment_audit (
  client_id,
  template_id,
  instance_id,
  assigned_by_user_id,
  override_used,
  action,
  override_reason,
  replaced_instance_id
)
VALUES ($1::uuid, $2::uuid, $3::uuid, NULLIF($4,'')::uuid, $5, $6, NULLIF($7,''), $8::uuid);
`
	if _, err := tx.Exec(
		ctx,
		assignmentAuditQ,
		p.ClientID,
		p.TemplateID,
		inst.InstanceID,
		p.AssignedByUserID,
		p.OverrideUsed,
		"onboarding_created",
		p.OverrideReason,
		nil,
	); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("insert assignment audit: %w", err)
	}
	for _, cancelledInstanceID := range cancelledInstanceIDs {
		if _, err := tx.Exec(
			ctx,
			assignmentAuditQ,
			p.ClientID,
			p.TemplateID,
			cancelledInstanceID,
			p.AssignedByUserID,
			true,
			"onboarding_override_cancelled",
			p.OverrideReason,
			inst.InstanceID,
		); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("insert override cancellation audit: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("commit tx: %w", err)
	}

	return inst, nil
}

func (s *OnboardingInstanceStore) GetInstance(ctx context.Context, actorUserID string, instanceID string) (models.OnboardingInstance, error) {
	const instanceQ = `
SELECT oi.instance_id::text, oi.client_id::text, oi.template_id::text, oi.status::text, oi.start_date
FROM onboarding_instance oi
JOIN client c ON c.client_id = oi.client_id
WHERE oi.instance_id = $1::uuid
AND (
  EXISTS (
    SELECT 1
    FROM user_role ur
    JOIN role r ON r.role_id = ur.role_id
    WHERE ur.user_id = NULLIF($2,'')::uuid
      AND r.name IN ('medido_admin', 'client_admin')
  )
  OR
  NOT EXISTS (
    SELECT 1
    FROM user_role ur
    JOIN role r ON r.role_id = ur.role_id
    WHERE ur.user_id = NULLIF($2,'')::uuid
      AND r.name = 'medido_onboarding_manager'
  )
  OR c.onboarding_manager_user_id IS NULL
  OR c.onboarding_manager_user_id = NULLIF($2,'')::uuid
);
`
	var inst models.OnboardingInstance
	if err := s.DB.QueryRow(ctx, instanceQ, strings.TrimSpace(instanceID), strings.TrimSpace(actorUserID)).Scan(
		&inst.InstanceID,
		&inst.ClientID,
		&inst.TemplateID,
		&inst.Status,
		&inst.StartDate,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnboardingInstance{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingInstance{}, models.ErrValidation
		}
		return models.OnboardingInstance{}, fmt.Errorf("get instance: %w", err)
	}

	const phaseQ = `
SELECT
  phase_instance_id::text,
  phase_template_id::text,
  phase_order,
  name,
  description,
  target_duration_days,
  internal_notes,
  is_client_specific,
  status::text,
  completed_at,
  completed_by_user_id::text
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL
ORDER BY phase_order ASC;
`
	phaseRows, err := s.DB.Query(ctx, phaseQ, inst.InstanceID)
	if err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("select phase instances: %w", err)
	}
	defer phaseRows.Close()

	inst.Phases = []models.PhaseInstance{}
	for phaseRows.Next() {
		var ph models.PhaseInstance
		if err := phaseRows.Scan(
			&ph.PhaseInstanceID,
			&ph.PhaseTemplateID,
			&ph.PhaseOrder,
			&ph.Name,
			&ph.Description,
			&ph.TargetDurationDays,
			&ph.InternalNotes,
			&ph.IsClientSpecific,
			&ph.Status,
			&ph.CompletedAt,
			&ph.CompletedByUserID,
		); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("scan phase instance: %w", err)
		}

		const stepQ = `
SELECT
  si.step_instance_id::text,
  COALESCE(si.step_template_id::text, ''),
  si.name,
  si.description,
  si.notes,
  si.step_order,
  si.status::text,
  si.requires_approval,
  si.requires_attachment,
  si.responsibility,
  si.owner_user_id::text,
  si.approver_user_id::text,
  si.opened_at,
  si.closed_at
FROM step_instance si
WHERE si.phase_instance_id = $1::uuid
ORDER BY si.step_order ASC;
`
		stepRows, err := s.DB.Query(ctx, stepQ, ph.PhaseInstanceID)
		if err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("select step instances: %w", err)
		}

		ph.Steps = []models.StepInstance{}
		for stepRows.Next() {
			var st models.StepInstance
			if err := stepRows.Scan(
				&st.StepInstanceID,
				&st.StepTemplateID,
				&st.Name,
				&st.Description,
				&st.Notes,
				&st.StepOrder,
				&st.Status,
				&st.RequiresApproval,
				&st.RequiresAttachment,
				&st.Responsibility,
				&st.OwnerUserID,
				&st.ApproverUserID,
				&st.OpenedAt,
				&st.ClosedAt,
			); err != nil {
				stepRows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("scan step instance: %w", err)
			}

			const blockerQ = `
SELECT
  blocker_id::text,
  step_instance_id::text,
  title,
  description,
  status::text,
  resolution_notes,
  created_by_user_id::text,
  created_at,
  resolved_at,
  EXTRACT(EPOCH FROM (COALESCE(resolved_at, now()) - created_at))::bigint AS age_seconds
FROM step_blocker
WHERE step_instance_id = $1::uuid
ORDER BY created_at ASC;
`
			blockerRows, err := s.DB.Query(ctx, blockerQ, st.StepInstanceID)
			if err != nil {
				stepRows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("select step blockers: %w", err)
			}

			st.Blockers = []models.StepBlocker{}
			for blockerRows.Next() {
				var bl models.StepBlocker
				if err := blockerRows.Scan(
					&bl.BlockerID,
					&bl.StepInstanceID,
					&bl.Title,
					&bl.Description,
					&bl.Status,
					&bl.ResolutionNotes,
					&bl.CreatedByUserID,
					&bl.CreatedAt,
					&bl.ResolvedAt,
					&bl.AgeSeconds,
				); err != nil {
					blockerRows.Close()
					stepRows.Close()
					return models.OnboardingInstance{}, fmt.Errorf("scan step blocker: %w", err)
				}
				st.Blockers = append(st.Blockers, bl)
			}
			if err := blockerRows.Err(); err != nil {
				blockerRows.Close()
				stepRows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("step blocker rows: %w", err)
			}
			blockerRows.Close()

			ph.Steps = append(ph.Steps, st)
		}
		if err := stepRows.Err(); err != nil {
			stepRows.Close()
			return models.OnboardingInstance{}, fmt.Errorf("step instance rows: %w", err)
		}
		stepRows.Close()

		inst.Phases = append(inst.Phases, ph)
	}
	if err := phaseRows.Err(); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("phase instance rows: %w", err)
	}

	return inst, nil
}

func (s *OnboardingInstanceStore) ListInstances(ctx context.Context, actorUserID string, limit, offset int) ([]OnboardingInstanceListItem, error) {
	const q = `
WITH phase_stats AS (
  SELECT
    pi.instance_id,
    pi.phase_instance_id,
    pi.status::text AS phase_status,
    COUNT(si.step_instance_id)::int AS total_steps,
    COUNT(*) FILTER (WHERE si.status = 'completed')::int AS completed_steps
  FROM phase_instance pi
  LEFT JOIN step_instance si ON si.phase_instance_id = pi.phase_instance_id
  WHERE pi.deleted_at IS NULL
  GROUP BY pi.instance_id, pi.phase_instance_id, pi.status
),
instance_stats AS (
  SELECT
    ps.instance_id,
    COUNT(ps.phase_instance_id)::int AS total_phases,
    COALESCE(SUM(ps.total_steps), 0)::int AS total_tasks,
    COALESCE(SUM(ps.completed_steps), 0)::int AS completed_tasks,
    COUNT(*) FILTER (
      WHERE (ps.total_steps > 0 AND ps.completed_steps = ps.total_steps)
         OR (ps.total_steps = 0 AND ps.phase_status = 'completed')
    )::int AS completed_phases
  FROM phase_stats ps
  GROUP BY ps.instance_id
)
SELECT
  oi.instance_id::text,
  oi.client_id::text,
  oi.template_id::text,
  ot.name,
  oi.status::text,
  oi.start_date,
  COALESCE(s.total_tasks, 0)::int,
  COALESCE(s.completed_tasks, 0)::int,
  COALESCE(s.total_phases, 0)::int,
  COALESCE(s.completed_phases, 0)::int
FROM onboarding_instance oi
JOIN onboarding_template ot ON ot.template_id = oi.template_id
JOIN client c ON c.client_id = oi.client_id
LEFT JOIN instance_stats s ON s.instance_id = oi.instance_id
WHERE (
  EXISTS (
    SELECT 1
    FROM user_role ur
    JOIN role r ON r.role_id = ur.role_id
    WHERE ur.user_id = NULLIF($1,'')::uuid
      AND r.name IN ('medido_admin', 'client_admin')
  )
  OR
  NOT EXISTS (
    SELECT 1
    FROM user_role ur
    JOIN role r ON r.role_id = ur.role_id
    WHERE ur.user_id = NULLIF($1,'')::uuid
      AND r.name = 'medido_onboarding_manager'
  )
  OR c.onboarding_manager_user_id IS NULL
  OR c.onboarding_manager_user_id = NULLIF($1,'')::uuid
)
ORDER BY oi.start_date DESC, oi.instance_id DESC
LIMIT $2 OFFSET $3;
`

	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(actorUserID), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list onboarding instances: %w", err)
	}
	defer rows.Close()

	out := make([]OnboardingInstanceListItem, 0)
	for rows.Next() {
		var item OnboardingInstanceListItem
		if err := rows.Scan(
			&item.InstanceID,
			&item.ClientID,
			&item.TemplateID,
			&item.OnboardingName,
			&item.Status,
			&item.StartDate,
			&item.TotalTasks,
			&item.CompletedTasks,
			&item.TotalPhases,
			&item.CompletedPhases,
		); err != nil {
			return nil, fmt.Errorf("scan onboarding instance list row: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *OnboardingInstanceStore) ListInstancesByClient(ctx context.Context, clientID string, limit, offset int) ([]OnboardingInstanceListItem, error) {
	const q = `
WITH phase_stats AS (
  SELECT
    pi.instance_id,
    pi.phase_instance_id,
    pi.status::text AS phase_status,
    COUNT(si.step_instance_id)::int AS total_steps,
    COUNT(*) FILTER (WHERE si.status = 'completed')::int AS completed_steps
  FROM phase_instance pi
  LEFT JOIN step_instance si ON si.phase_instance_id = pi.phase_instance_id
  WHERE pi.deleted_at IS NULL
  GROUP BY pi.instance_id, pi.phase_instance_id, pi.status
),
instance_stats AS (
  SELECT
    ps.instance_id,
    COUNT(ps.phase_instance_id)::int AS total_phases,
    COALESCE(SUM(ps.total_steps), 0)::int AS total_tasks,
    COALESCE(SUM(ps.completed_steps), 0)::int AS completed_tasks,
    COUNT(*) FILTER (
      WHERE (ps.total_steps > 0 AND ps.completed_steps = ps.total_steps)
         OR (ps.total_steps = 0 AND ps.phase_status = 'completed')
    )::int AS completed_phases
  FROM phase_stats ps
  GROUP BY ps.instance_id
)
SELECT
  oi.instance_id::text,
  oi.client_id::text,
  oi.template_id::text,
  ot.name,
  oi.status::text,
  oi.start_date,
  COALESCE(s.total_tasks, 0)::int,
  COALESCE(s.completed_tasks, 0)::int,
  COALESCE(s.total_phases, 0)::int,
  COALESCE(s.completed_phases, 0)::int
FROM onboarding_instance oi
JOIN onboarding_template ot ON ot.template_id = oi.template_id
LEFT JOIN instance_stats s ON s.instance_id = oi.instance_id
WHERE oi.client_id = $1::uuid
ORDER BY oi.start_date DESC, oi.instance_id DESC
LIMIT $2 OFFSET $3;
`

	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(clientID), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list onboarding instances by client: %w", err)
	}
	defer rows.Close()

	out := make([]OnboardingInstanceListItem, 0)
	for rows.Next() {
		var item OnboardingInstanceListItem
		if err := rows.Scan(
			&item.InstanceID,
			&item.ClientID,
			&item.TemplateID,
			&item.OnboardingName,
			&item.Status,
			&item.StartDate,
			&item.TotalTasks,
			&item.CompletedTasks,
			&item.TotalPhases,
			&item.CompletedPhases,
		); err != nil {
			return nil, fmt.Errorf("scan onboarding instance list by client row: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *OnboardingInstanceStore) DeleteInstance(ctx context.Context, instanceID string) error {
	const q = `
DELETE FROM onboarding_instance
WHERE instance_id = $1::uuid;
`
	tag, err := s.DB.Exec(ctx, q, strings.TrimSpace(instanceID))
	if err != nil {
		return fmt.Errorf("delete onboarding instance: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return models.ErrNotFound
	}
	return nil
}
