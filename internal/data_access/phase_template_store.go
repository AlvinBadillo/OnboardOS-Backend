package data_access

import (
	"context"
	"fmt"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PhaseTemplateStore struct {
	DB *pgxpool.Pool
}

func NewPhaseTemplateStore(db *pgxpool.Pool) *PhaseTemplateStore {
	return &PhaseTemplateStore{DB: db}
}

type AddPhaseToOnboardingTemplateParams struct {
	TemplateID string
	Name       string
	PhaseOrder *int
	Tasks      []CreateOnboardingTemplateTaskParams
}

func (s *PhaseTemplateStore) CanManagePhaseTemplates(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1
    AND r.name IN ('admin','onboarding_manager')
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("phase template role check: %w", err)
	}
	return ok, nil
}

func (s *PhaseTemplateStore) AddPhaseToOnboardingTemplate(ctx context.Context, p AddPhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const existsTemplateQ = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_template
  WHERE template_id = $1::uuid
);
`

	var exists bool
	if err := tx.QueryRow(ctx, existsTemplateQ, p.TemplateID).Scan(&exists); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("check onboarding template exists: %w", err)
	}
	if !exists {
		return models.OnboardingTemplatePhase{}, models.ErrNotFound
	}

	const maxOrderQ = `
SELECT COALESCE(MAX(phase_order), 0)
FROM phase_template
WHERE template_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, p.TemplateID).Scan(&maxOrder); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("select max phase order: %w", err)
	}

	targetOrder := maxOrder + 1
	if p.PhaseOrder != nil {
		targetOrder = *p.PhaseOrder
	}
	if targetOrder < 1 || targetOrder > maxOrder+1 {
		return models.OnboardingTemplatePhase{}, models.ErrValidation
	}

	if targetOrder <= maxOrder {
		const moveOutOfRangeQ = `
UPDATE phase_template
SET phase_order = phase_order + 1000
WHERE template_id = $1::uuid
  AND phase_order >= $2;
`
		if _, err := tx.Exec(ctx, moveOutOfRangeQ, p.TemplateID, targetOrder); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("move existing phases out of range: %w", err)
		}

		const shiftBackQ = `
UPDATE phase_template
SET phase_order = phase_order - 999
WHERE template_id = $1::uuid
  AND phase_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftBackQ, p.TemplateID, targetOrder+1000); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("shift existing phases back: %w", err)
		}
	}

	const insertPhaseTemplateQ = `
INSERT INTO phase_template (template_id, phase_order, name)
VALUES ($1::uuid, $2, $3)
RETURNING phase_template_id::text, phase_order, name;
`
	var createdPhase models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, insertPhaseTemplateQ, p.TemplateID, targetOrder, p.Name).Scan(
		&createdPhase.PhaseTemplateID,
		&createdPhase.PhaseOrder,
		&createdPhase.Name,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return models.OnboardingTemplatePhase{}, models.ErrConflict
			}
			if pgErr.Code == "22P02" {
				return models.OnboardingTemplatePhase{}, models.ErrValidation
			}
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("insert phase template: %w", err)
	}

	const insertStepTemplateQ = `
INSERT INTO step_template (
  phase_template_id, step_order, name,
  is_mandatory, requires_approval, requires_attachment
)
VALUES ($1::uuid, $2, $3, $4, $5, $6)
RETURNING step_template_id::text, step_order, name, is_mandatory, requires_approval, requires_attachment;
`

	createdPhase.Tasks = make([]models.OnboardingTemplateStep, 0, len(p.Tasks))
	for i, task := range p.Tasks {
		stepOrder := i + 1
		var createdStep models.OnboardingTemplateStep
		if err := tx.QueryRow(
			ctx,
			insertStepTemplateQ,
			createdPhase.PhaseTemplateID,
			stepOrder,
			task.Name,
			task.IsMandatory,
			task.RequiresApproval,
			task.RequiresAttachment,
		).Scan(
			&createdStep.StepTemplateID,
			&createdStep.StepOrder,
			&createdStep.Name,
			&createdStep.IsMandatory,
			&createdStep.RequiresApproval,
			&createdStep.RequiresAttachment,
		); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("insert step template: %w", err)
		}
		createdPhase.Tasks = append(createdPhase.Tasks, createdStep)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("commit tx: %w", err)
	}

	return createdPhase, nil
}
