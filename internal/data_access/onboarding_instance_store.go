package data_access

import (
	"context"
	"fmt"
	"strings"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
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
	ClientID       string
	TemplateID     string
	Status         string // 'active'|'not_started' etc
	StartDate      time.Time
	Responsibility string // required by step_instance
}

func (s *OnboardingInstanceStore) CreateFromTemplate(ctx context.Context, p CreateOnboardingInstanceParams) (models.OnboardingInstance, error) {
	p.ClientID = strings.TrimSpace(p.ClientID)
	p.TemplateID = strings.TrimSpace(p.TemplateID)
	p.Status = strings.TrimSpace(p.Status)
	p.Responsibility = strings.TrimSpace(p.Responsibility)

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
INSERT INTO phase_instance (instance_id, phase_template_id, status)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING phase_instance_id::text;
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
		if err := tx.QueryRow(ctx, insertPhaseInstanceQ, inst.InstanceID, ph.id, "not_started").Scan(&phaseInstanceID); err != nil {
			return models.OnboardingInstance{}, fmt.Errorf("insert phase_instance: %w", err)
		}

		phaseOut := models.PhaseInstance{
			PhaseInstanceID: phaseInstanceID,
			PhaseTemplateID: ph.id,
			Name:            ph.name,
			PhaseOrder:      ph.order,
			Status:          "not_started",
			Steps:           []models.StepInstance{},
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

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("commit tx: %w", err)
	}

	return inst, nil
}

func (s *OnboardingInstanceStore) GetInstance(ctx context.Context, instanceID string) (models.OnboardingInstance, error) {
	const q = `
SELECT instance_id::text, client_id::text, template_id::text, status::text, start_date
FROM onboarding_instance
WHERE instance_id = $1::uuid;
`
	var inst models.OnboardingInstance
	if err := s.DB.QueryRow(ctx, q, instanceID).Scan(&inst.InstanceID, &inst.ClientID, &inst.TemplateID, &inst.Status, &inst.StartDate); err != nil {
		return models.OnboardingInstance{}, fmt.Errorf("get instance: %w", err)
	}
	return inst, nil
}
