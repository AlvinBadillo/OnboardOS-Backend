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

type ReusePhaseToOnboardingTemplateParams struct {
	TemplateID           string
	SourcePhaseTemplateID string
	PhaseOrder           *int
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

	createdPhase, err := insertPhaseWithTasksTx(ctx, tx, p.TemplateID, p.Name, p.PhaseOrder, p.Tasks)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("commit tx: %w", err)
	}

	return createdPhase, nil
}

func (s *PhaseTemplateStore) ReusePhaseToOnboardingTemplate(ctx context.Context, p ReusePhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error) {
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

	const sourcePhaseQ = `
SELECT name
FROM phase_template
WHERE phase_template_id = $1::uuid;
`
	var sourceName string
	if err := tx.QueryRow(ctx, sourcePhaseQ, p.SourcePhaseTemplateID).Scan(&sourceName); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplatePhase{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("get source phase template: %w", err)
	}

	const sourceStepsQ = `
SELECT name, is_mandatory, requires_approval, requires_attachment
FROM step_template
WHERE phase_template_id = $1::uuid
ORDER BY step_order ASC;
`
	rows, err := tx.Query(ctx, sourceStepsQ, p.SourcePhaseTemplateID)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("get source step templates: %w", err)
	}
	defer rows.Close()

	tasks := make([]CreateOnboardingTemplateTaskParams, 0)
	for rows.Next() {
		var task CreateOnboardingTemplateTaskParams
		if err := rows.Scan(&task.Name, &task.IsMandatory, &task.RequiresApproval, &task.RequiresAttachment); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("scan source step template: %w", err)
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("iterate source step templates: %w", err)
	}
	if len(tasks) == 0 {
		return models.OnboardingTemplatePhase{}, models.ErrValidation
	}

	createdPhase, err := insertPhaseWithTasksTx(ctx, tx, p.TemplateID, sourceName, p.PhaseOrder, tasks)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("commit tx: %w", err)
	}

	return createdPhase, nil
}

func (s *PhaseTemplateStore) ListPhaseTemplates(ctx context.Context) ([]models.PhaseTemplateCatalogItem, error) {
	const q = `
SELECT
  pt.phase_template_id::text,
  ot.template_id::text,
  ot.name,
  pt.phase_order,
  pt.name,
  COUNT(st.step_template_id)::int
FROM phase_template pt
JOIN onboarding_template ot ON ot.template_id = pt.template_id
LEFT JOIN step_template st ON st.phase_template_id = pt.phase_template_id
GROUP BY pt.phase_template_id, ot.template_id, ot.name, pt.phase_order, pt.name
ORDER BY ot.name ASC, pt.phase_order ASC;
`
	rows, err := s.DB.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list phase templates: %w", err)
	}
	defer rows.Close()

	out := make([]models.PhaseTemplateCatalogItem, 0)
	for rows.Next() {
		var item models.PhaseTemplateCatalogItem
		if err := rows.Scan(
			&item.PhaseTemplateID,
			&item.TemplateID,
			&item.TemplateName,
			&item.PhaseOrder,
			&item.Name,
			&item.StepCount,
		); err != nil {
			return nil, fmt.Errorf("scan phase template catalog item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func insertPhaseWithTasksTx(
	ctx context.Context,
	tx pgx.Tx,
	templateID string,
	phaseName string,
	phaseOrder *int,
	tasks []CreateOnboardingTemplateTaskParams,
) (models.OnboardingTemplatePhase, error) {

	const maxOrderQ = `
SELECT COALESCE(MAX(phase_order), 0)
FROM phase_template
WHERE template_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, templateID).Scan(&maxOrder); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("select max phase order: %w", err)
	}

	targetOrder := maxOrder + 1
	if phaseOrder != nil {
		targetOrder = *phaseOrder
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
		if _, err := tx.Exec(ctx, moveOutOfRangeQ, templateID, targetOrder); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("move existing phases out of range: %w", err)
		}

		const shiftBackQ = `
UPDATE phase_template
SET phase_order = phase_order - 999
WHERE template_id = $1::uuid
  AND phase_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftBackQ, templateID, targetOrder+1000); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("shift existing phases back: %w", err)
		}
	}

	const insertPhaseTemplateQ = `
INSERT INTO phase_template (template_id, phase_order, name)
VALUES ($1::uuid, $2, $3)
RETURNING phase_template_id::text, phase_order, name;
`
	var createdPhase models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, insertPhaseTemplateQ, templateID, targetOrder, phaseName).Scan(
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

	createdPhase.Tasks = make([]models.OnboardingTemplateStep, 0, len(tasks))
	for i, task := range tasks {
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

	return createdPhase, nil
}
