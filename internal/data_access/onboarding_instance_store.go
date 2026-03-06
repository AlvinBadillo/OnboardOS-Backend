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
    AND r.name IN ('admin','account_manager','onboarding_manager')
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("onboarding instance role check: %w", err)
	}
	return ok, nil
}

type CreateOnboardingInstanceParams struct {
	ClientID         string
	TemplateID       string
	Status           string // 'active'|'not_started' etc
	StartDate        time.Time
	Responsibility   string // required by step_instance
	AssignedByUserID string
	OverrideUsed     bool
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

func (s *OnboardingInstanceStore) IsClientDraft(ctx context.Context, clientID string) (bool, error) {
	const q = `
SELECT status::text
FROM client
WHERE client_id = $1::uuid;
`
	var status string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(clientID)).Scan(&status); err != nil {
		return false, fmt.Errorf("client status check: %w", err)
	}
	return status == "draft", nil
}

func (s *OnboardingInstanceStore) HasActiveOnboarding(ctx context.Context, clientID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_instance
  WHERE client_id = $1::uuid
    AND status = 'active'
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(clientID)).Scan(&ok); err != nil {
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
    AND r.name = 'admin'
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
  AND status = 'active';
`
	if _, err := s.DB.Exec(ctx, q, strings.TrimSpace(clientID)); err != nil {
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

	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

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

	// 2) fetch phase_templates + step_templates for template
	const phaseQ = `
SELECT phase_template_id::text, phase_order, name
FROM phase_template
WHERE template_id = $1::uuid
ORDER BY phase_order ASC;
`
	phaseRows, err := tx.Query(ctx, phaseQ, p.TemplateID)
	if err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("select phase_template: %w", err)
	}
	defer phaseRows.Close()

	type phaseT struct {
		id    string
		order int
		name  string
	}
	phases := []phaseT{}
	for phaseRows.Next() {
		var ph phaseT
		if err := phaseRows.Scan(&ph.id, &ph.order, &ph.name); err != nil {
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
INSERT INTO phase_instance (instance_id, phase_template_id, phase_order, name, status, is_client_specific)
VALUES ($1::uuid, $2::uuid, $3, $4, $5, false)
RETURNING phase_instance_id::text, phase_order, name, status::text, phase_template_id::text;
`
	const stepQ = `
SELECT step_template_id::text, step_order, name
FROM step_template
WHERE phase_template_id = $1::uuid
ORDER BY step_order ASC;
`
	const insertStepInstanceQ = `
INSERT INTO step_instance (
  phase_instance_id, step_template_id, status, responsibility, owner_user_id, opened_at, closed_at
)
VALUES ($1::uuid, $2::uuid, $3, $4, NULL, now(), NULL)
RETURNING step_instance_id::text, opened_at;
`

	inst.Phases = make([]models.PhaseInstance, 0, len(phases))

	for _, ph := range phases {
		var phaseInstanceID string
		var phaseOrder int
		var phaseName string
		var phaseStatus string
		var phaseTemplateID *string
		if err := tx.QueryRow(ctx, insertPhaseInstanceQ, inst.InstanceID, ph.id, ph.order, ph.name, "not_started").Scan(&phaseInstanceID, &phaseOrder, &phaseName, &phaseStatus, &phaseTemplateID); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("insert phase_instance: %w", err)
		}

		phaseOut := models.PhaseInstance{
			PhaseInstanceID:  phaseInstanceID,
			PhaseTemplateID:  phaseTemplateID,
			Name:             phaseName,
			PhaseOrder:       phaseOrder,
			Status:           phaseStatus,
			IsClientSpecific: false,
			Steps:            []models.StepInstance{},
		}

		type stepT struct {
			id    string
			order int
			name  string
		}

		steps := []stepT{}

		stepRows, err := tx.Query(ctx, stepQ, ph.id)
		if err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("select step_template: %w", err)
		}

		for stepRows.Next() {
			var st stepT
			if err := stepRows.Scan(&st.id, &st.order, &st.name); err != nil {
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
				"not_started",
				p.Responsibility,
			).Scan(&stepInstanceID, &openedAt); err != nil {

				return models.OnboardingInstance{}, fmt.Errorf("insert step_instance: %w", err)
			}

			phaseOut.Steps = append(phaseOut.Steps, models.StepInstance{
				StepInstanceID: stepInstanceID,
				StepTemplateID: st.id,
				Name:           st.name,
				StepOrder:      st.order,
				Status:         "not_started",
				Responsibility: p.Responsibility,
				OwnerUserID:    nil,
				OpenedAt:       openedAt,
				ClosedAt:       nil,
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
  override_used
)
VALUES ($1::uuid, $2::uuid, $3::uuid, NULLIF($4,'')::uuid, $5);
`
	if _, err := tx.Exec(ctx, assignmentAuditQ, p.ClientID, p.TemplateID, inst.InstanceID, p.AssignedByUserID, p.OverrideUsed); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("insert assignment audit: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("commit tx: %w", err)
	}

	return inst, nil
}

func (s *OnboardingInstanceStore) GetInstance(ctx context.Context, instanceID string) (models.OnboardingInstance, error) {
	const instanceQ = `
SELECT instance_id::text, client_id::text, template_id::text, status::text, start_date
FROM onboarding_instance
WHERE instance_id = $1::uuid;
`
	var inst models.OnboardingInstance
	if err := s.DB.QueryRow(ctx, instanceQ, strings.TrimSpace(instanceID)).Scan(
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
  status::text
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
		); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("scan phase instance: %w", err)
		}

		const stepQ = `
SELECT
  si.step_instance_id::text,
  si.step_template_id::text,
  st.name,
  st.step_order,
  si.status::text,
  si.responsibility,
  si.owner_user_id::text,
  si.opened_at,
  si.closed_at
FROM step_instance si
JOIN step_template st ON st.step_template_id = si.step_template_id
WHERE si.phase_instance_id = $1::uuid
ORDER BY st.step_order ASC;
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
				&st.StepOrder,
				&st.Status,
				&st.Responsibility,
				&st.OwnerUserID,
				&st.OpenedAt,
				&st.ClosedAt,
			); err != nil {
				stepRows.Close()
				return models.OnboardingInstance{}, fmt.Errorf("scan step instance: %w", err)
			}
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
