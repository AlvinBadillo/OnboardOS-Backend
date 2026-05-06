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
	PhaseTemplateID    string
	Name               string
	Description        *string
	StepOrder          *int
	IsMandatory        bool
	RequiresApproval   bool
	RequiresAttachment bool
}

type ReuseStepToPhaseTemplateParams struct {
	PhaseTemplateID      string
	SourceStepTemplateID string
	StepOrder            *int
}

type UpdateStepTemplateParams struct {
	StepTemplateID     string
	Name               *string
	Description        *string
	DescriptionSet     bool
	IsMandatory        *bool
	RequiresApproval   *bool
	RequiresAttachment *bool
}

type ReorderStepsInPhaseParams struct {
	PhaseTemplateID string
	StepTemplateIDs []string
}

func (s *StepTemplateStore) CanManageStepTemplates(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1
    AND r.name IN ('medido_admin','medido_onboarding_manager')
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

	editablePhase, err := ensureEditableTemplateByPhaseIDTx(ctx, tx, p.PhaseTemplateID)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	step, err := insertStepTx(ctx, tx, editablePhase.PhaseTemplateID, p.Name, p.Description, p.StepOrder, p.IsMandatory, p.RequiresApproval, p.RequiresAttachment)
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

	editablePhase, err := ensureEditableTemplateByPhaseIDTx(ctx, tx, p.PhaseTemplateID)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	const sourceStepQ = `
SELECT name, description, is_mandatory, requires_approval, requires_attachment
FROM step_template
WHERE step_template_id = $1::uuid;
`
	var name string
	var description *string
	var isMandatory bool
	var requiresApproval bool
	var requiresAttachment bool
	if err := tx.QueryRow(ctx, sourceStepQ, p.SourceStepTemplateID).Scan(
		&name, &description, &isMandatory, &requiresApproval, &requiresAttachment,
	); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplateStep{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("get source step template: %w", err)
	}

	step, err := insertStepTx(ctx, tx, editablePhase.PhaseTemplateID, name, description, p.StepOrder, isMandatory, requiresApproval, requiresAttachment)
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
  ot.version,
  pt.name,
  st.step_order,
  st.name,
  st.description,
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
			&item.TemplateVersion,
			&item.PhaseName,
			&item.StepOrder,
			&item.Name,
			&item.Description,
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

func (s *StepTemplateStore) GetStepTemplateByID(ctx context.Context, stepTemplateID string) (models.StepTemplateCatalogItem, error) {
	const q = `
SELECT
  st.step_template_id::text,
  pt.phase_template_id::text,
  ot.template_id::text,
  ot.name,
  ot.version,
  pt.name,
  st.step_order,
  st.name,
  st.description,
  st.is_mandatory,
  st.requires_approval,
  st.requires_attachment
FROM step_template st
JOIN phase_template pt ON pt.phase_template_id = st.phase_template_id
JOIN onboarding_template ot ON ot.template_id = pt.template_id
WHERE st.step_template_id = $1::uuid;
`
	var item models.StepTemplateCatalogItem
	if err := s.DB.QueryRow(ctx, q, stepTemplateID).Scan(
		&item.StepTemplateID,
		&item.PhaseTemplateID,
		&item.TemplateID,
		&item.TemplateName,
		&item.TemplateVersion,
		&item.PhaseName,
		&item.StepOrder,
		&item.Name,
		&item.Description,
		&item.IsMandatory,
		&item.RequiresApproval,
		&item.RequiresAttachment,
	); err != nil {
		if err == pgx.ErrNoRows {
			return models.StepTemplateCatalogItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.StepTemplateCatalogItem{}, models.ErrValidation
		}
		return models.StepTemplateCatalogItem{}, fmt.Errorf("get step template by id: %w", err)
	}
	return item, nil
}

func (s *StepTemplateStore) UpdateStepTemplate(ctx context.Context, p UpdateStepTemplateParams) (models.OnboardingTemplateStep, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editableStep, err := ensureEditableTemplateByStepIDTx(ctx, tx, p.StepTemplateID)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	const currentQ = `
SELECT name, description, is_mandatory, requires_approval, requires_attachment
FROM step_template
WHERE step_template_id = $1::uuid;
`
	var currentName string
	var currentDescription *string
	var currentMandatory bool
	var currentRequiresApproval bool
	var currentRequiresAttachment bool
	if err := tx.QueryRow(ctx, currentQ, editableStep.StepTemplateID).Scan(
		&currentName,
		&currentDescription,
		&currentMandatory,
		&currentRequiresApproval,
		&currentRequiresAttachment,
	); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplateStep{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("get step template: %w", err)
	}

	targetName := currentName
	targetDescription := currentDescription
	targetMandatory := currentMandatory
	targetRequiresApproval := currentRequiresApproval
	targetRequiresAttachment := currentRequiresAttachment

	if p.Name != nil {
		targetName = *p.Name
	}
	if p.DescriptionSet {
		targetDescription = p.Description
	}
	if p.IsMandatory != nil {
		targetMandatory = *p.IsMandatory
	}
	if p.RequiresApproval != nil {
		targetRequiresApproval = *p.RequiresApproval
	}
	if p.RequiresAttachment != nil {
		targetRequiresAttachment = *p.RequiresAttachment
	}

	const updateQ = `
UPDATE step_template
SET name = $2,
    description = $3,
    is_mandatory = $4,
    requires_approval = $5,
    requires_attachment = $6
WHERE step_template_id = $1::uuid
	RETURNING step_template_id::text, step_order, name, description, is_mandatory, requires_approval, requires_attachment;
`
	var out models.OnboardingTemplateStep
	if err := tx.QueryRow(
		ctx,
		updateQ,
		editableStep.StepTemplateID,
		targetName,
		targetDescription,
		targetMandatory,
		targetRequiresApproval,
		targetRequiresAttachment,
	).Scan(
		&out.StepTemplateID,
		&out.StepOrder,
		&out.Name,
		&out.Description,
		&out.IsMandatory,
		&out.RequiresApproval,
		&out.RequiresAttachment,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplateStep{}, models.ErrValidation
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("update step template: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplateStep{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *StepTemplateStore) DeleteStepTemplate(ctx context.Context, stepTemplateID string) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editableStep, err := ensureEditableTemplateByStepIDTx(ctx, tx, stepTemplateID)
	if err != nil {
		return err
	}

	const existingQ = `
SELECT phase_template_id::text, step_order
FROM step_template
WHERE step_template_id = $1::uuid;
`
	var phaseTemplateID string
	var deletedOrder int
	if err := tx.QueryRow(ctx, existingQ, editableStep.StepTemplateID).Scan(&phaseTemplateID, &deletedOrder); err != nil {
		if err == pgx.ErrNoRows {
			return models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("get step template to delete: %w", err)
	}

	const deleteQ = `
DELETE FROM step_template
WHERE step_template_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, deleteQ, editableStep.StepTemplateID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("delete step template: %w", err)
	}

	const normalizeQ = `
UPDATE step_template
SET step_order = step_order - 1
WHERE phase_template_id = $1::uuid
  AND step_order > $2;
`
	if _, err := tx.Exec(ctx, normalizeQ, phaseTemplateID, deletedOrder); err != nil {
		return fmt.Errorf("normalize step order after delete: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (s *StepTemplateStore) ReorderStepsInPhase(ctx context.Context, p ReorderStepsInPhaseParams) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editablePhase, err := ensureEditableTemplateByPhaseIDTx(ctx, tx, p.PhaseTemplateID)
	if err != nil {
		return err
	}

	targetStepIDs := p.StepTemplateIDs
	if editablePhase.Template.Cloned {
		targetStepIDs = make([]string, 0, len(p.StepTemplateIDs))
		for _, stepID := range p.StepTemplateIDs {
			mappedStepID, ok := editablePhase.Template.StepIDMap[stepID]
			if !ok {
				return models.ErrValidation
			}
			targetStepIDs = append(targetStepIDs, mappedStepID)
		}
	}

	const listCurrentQ = `
SELECT step_template_id::text
FROM step_template
WHERE phase_template_id = $1::uuid
ORDER BY step_order ASC;
`
	rows, err := tx.Query(ctx, listCurrentQ, editablePhase.PhaseTemplateID)
	if err != nil {
		return fmt.Errorf("list current steps: %w", err)
	}

	current := make([]string, 0)
	for rows.Next() {
		var stepID string
		if err := rows.Scan(&stepID); err != nil {
			return fmt.Errorf("scan step id: %w", err)
		}
		current = append(current, stepID)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("iterate current steps: %w", err)
	}
	rows.Close()

	if len(current) != len(targetStepIDs) {
		return models.ErrValidation
	}

	currentSet := make(map[string]struct{}, len(current))
	for _, id := range current {
		currentSet[id] = struct{}{}
	}
	for _, id := range targetStepIDs {
		if _, ok := currentSet[id]; !ok {
			return models.ErrValidation
		}
	}

	for i, id := range targetStepIDs {
		const tempQ = `
UPDATE step_template
SET step_order = $2
WHERE step_template_id = $1::uuid;
`
		if _, err := tx.Exec(ctx, tempQ, id, -(i + 1)); err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok {
				if pgErr.Code == "22P02" {
					return models.ErrValidation
				}
				if pgErr.Code == "23505" {
					return models.ErrConflict
				}
			}
			return fmt.Errorf("move step to temp order: %w", err)
		}
	}

	for i, id := range targetStepIDs {
		const finalQ = `
UPDATE step_template
SET step_order = $2
WHERE step_template_id = $1::uuid;
`
		if _, err := tx.Exec(ctx, finalQ, id, i+1); err != nil {
			if pgErr, ok := err.(*pgconn.PgError); ok {
				if pgErr.Code == "22P02" {
					return models.ErrValidation
				}
				if pgErr.Code == "23505" {
					return models.ErrConflict
				}
			}
			return fmt.Errorf("set final step order: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func insertStepTx(
	ctx context.Context,
	tx pgx.Tx,
	phaseTemplateID string,
	name string,
	description *string,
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
  phase_template_id, step_order, name, description,
  is_mandatory, requires_approval, requires_attachment
)
VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
RETURNING step_template_id::text, step_order, name, description, is_mandatory, requires_approval, requires_attachment;
`
	var out models.OnboardingTemplateStep
	if err := tx.QueryRow(
		ctx,
		insertStepQ,
		phaseTemplateID,
		targetOrder,
		name,
		description,
		isMandatory,
		requiresApproval,
		requiresAttachment,
	).Scan(
		&out.StepTemplateID,
		&out.StepOrder,
		&out.Name,
		&out.Description,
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
