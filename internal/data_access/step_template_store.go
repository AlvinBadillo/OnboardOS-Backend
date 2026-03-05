package data_access

import (
	"context"
	"fmt"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type StepTemplateStore struct {
	DB *pgxpool.Pool
}

func NewStepTemplateStore(db *pgxpool.Pool) *StepTemplateStore {
	return &StepTemplateStore{DB: db}
}

type AddStepToPhaseTemplateParams struct {
	PhaseTemplateID     string
	Name                string
	StepOrder           *int
	IsMandatory         bool
	RequiresApproval    bool
	RequiresAttachment  bool
}

type ReuseStepToPhaseTemplateParams struct {
	PhaseTemplateID      string
	SourceStepTemplateID string
	StepOrder            *int
}

func (s *StepTemplateStore) CanManageStepTemplates(ctx context.Context, userID string) (bool, error) {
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
		return false, fmt.Errorf("step template role check: %w", err)
	}
	return ok, nil
}

func (s *StepTemplateStore) AddStepToPhaseTemplate(ctx context.Context, p AddStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const existsPhaseQ = `
SELECT EXISTS (
  SELECT 1
  FROM phase_template
  WHERE phase_template_id = $1::uuid
);
`
	var exists bool
	if err := tx.QueryRow(ctx, existsPhaseQ, p.PhaseTemplateID).Scan(&exists); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("check phase template exists: %w", err)
	}
	if !exists {
		return models.OnboardingTemplateStep{}, models.ErrNotFound
	}

	step, err := insertStepTx(ctx, tx, p.PhaseTemplateID, p.Name, p.StepOrder, p.IsMandatory, p.RequiresApproval, p.RequiresAttachment)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("commit tx: %w", err)
	}
	return step, nil
}

func (s *StepTemplateStore) ReuseStepToPhaseTemplate(ctx context.Context, p ReuseStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const existsPhaseQ = `
SELECT EXISTS (
  SELECT 1
  FROM phase_template
  WHERE phase_template_id = $1::uuid
);
`
	var exists bool
	if err := tx.QueryRow(ctx, existsPhaseQ, p.PhaseTemplateID).Scan(&exists); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("check phase template exists: %w", err)
	}
	if !exists {
		return models.OnboardingTemplateStep{}, models.ErrNotFound
	}

	const sourceStepQ = `
SELECT name, is_mandatory, requires_approval, requires_attachment
FROM step_template
WHERE step_template_id = $1::uuid;
`
	var name string
	var isMandatory bool
	var requiresApproval bool
	var requiresAttachment bool
	if err := tx.QueryRow(ctx, sourceStepQ, p.SourceStepTemplateID).Scan(
		&name, &isMandatory, &requiresApproval, &requiresAttachment,
	); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplateStep{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("get source step template: %w", err)
	}

	step, err := insertStepTx(ctx, tx, p.PhaseTemplateID, name, p.StepOrder, isMandatory, requiresApproval, requiresAttachment)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("commit tx: %w", err)
	}
	return step, nil
}

func (s *StepTemplateStore) ListStepTemplates(ctx context.Context) ([]models.StepTemplateCatalogItem, error) {
	const q = `
SELECT
  st.step_template_id::text,
  pt.phase_template_id::text,
  ot.template_id::text,
  ot.name,
  pt.name,
  st.step_order,
  st.name,
  st.is_mandatory,
  st.requires_approval,
  st.requires_attachment
FROM step_template st
JOIN phase_template pt ON pt.phase_template_id = st.phase_template_id
JOIN onboarding_template ot ON ot.template_id = pt.template_id
ORDER BY ot.name ASC, pt.phase_order ASC, st.step_order ASC;
`
	rows, err := s.DB.Query(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("list step templates: %w", err)
	}
	defer rows.Close()

	out := make([]models.StepTemplateCatalogItem, 0)
	for rows.Next() {
		var item models.StepTemplateCatalogItem
		if err := rows.Scan(
			&item.StepTemplateID,
			&item.PhaseTemplateID,
			&item.TemplateID,
			&item.TemplateName,
			&item.PhaseName,
			&item.StepOrder,
			&item.Name,
			&item.IsMandatory,
			&item.RequiresApproval,
			&item.RequiresAttachment,
		); err != nil {
			return nil, fmt.Errorf("scan step template catalog item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func insertStepTx(
	ctx context.Context,
	tx pgx.Tx,
	phaseTemplateID string,
	name string,
	stepOrder *int,
	isMandatory bool,
	requiresApproval bool,
	requiresAttachment bool,
) (models.OnboardingTemplateStep, error) {
	const maxOrderQ = `
SELECT COALESCE(MAX(step_order), 0)
FROM step_template
WHERE phase_template_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, phaseTemplateID).Scan(&maxOrder); err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("select max step order: %w", err)
	}

	targetOrder := maxOrder + 1
	if stepOrder != nil {
		targetOrder = *stepOrder
	}
	if targetOrder < 1 || targetOrder > maxOrder+1 {
		return models.OnboardingTemplateStep{}, models.ErrValidation
	}

	if targetOrder <= maxOrder {
		const moveOutOfRangeQ = `
UPDATE step_template
SET step_order = step_order + 1000
WHERE phase_template_id = $1::uuid
  AND step_order >= $2;
`
		if _, err := tx.Exec(ctx, moveOutOfRangeQ, phaseTemplateID, targetOrder); err != nil {
			return models.OnboardingTemplateStep{}, fmt.Errorf("move existing steps out of range: %w", err)
		}

		const shiftBackQ = `
UPDATE step_template
SET step_order = step_order - 999
WHERE phase_template_id = $1::uuid
  AND step_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftBackQ, phaseTemplateID, targetOrder+1000); err != nil {
			return models.OnboardingTemplateStep{}, fmt.Errorf("shift existing steps back: %w", err)
		}
	}

	const insertStepQ = `
INSERT INTO step_template (
  phase_template_id, step_order, name,
  is_mandatory, requires_approval, requires_attachment
)
VALUES ($1::uuid, $2, $3, $4, $5, $6)
RETURNING step_template_id::text, step_order, name, is_mandatory, requires_approval, requires_attachment;
`
	var out models.OnboardingTemplateStep
	if err := tx.QueryRow(
		ctx,
		insertStepQ,
		phaseTemplateID,
		targetOrder,
		name,
		isMandatory,
		requiresApproval,
		requiresAttachment,
	).Scan(
		&out.StepTemplateID,
		&out.StepOrder,
		&out.Name,
		&out.IsMandatory,
		&out.RequiresApproval,
		&out.RequiresAttachment,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "22P02" {
				return models.OnboardingTemplateStep{}, models.ErrValidation
			}
			if pgErr.Code == "23505" {
				return models.OnboardingTemplateStep{}, models.ErrConflict
			}
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("insert step template: %w", err)
	}
	return out, nil
}
