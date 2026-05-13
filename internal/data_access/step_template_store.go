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
	PhaseTemplateID        string
	SourceStepTemplateID   string
	SourceStepDefinitionID string
	StepOrder              *int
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

	phaseDefinitionID, err := phaseDefinitionIDForTemplatePhaseTx(ctx, tx, editablePhase.PhaseTemplateID)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	step, err := insertStepPlacementTx(ctx, tx, phaseDefinitionID, p.Name, p.Description, p.StepOrder, p.IsMandatory, p.RequiresApproval, p.RequiresAttachment, "")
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

	phaseDefinitionID, err := phaseDefinitionIDForTemplatePhaseTx(ctx, tx, editablePhase.PhaseTemplateID)
	if err != nil {
		return models.OnboardingTemplateStep{}, err
	}

	sourceID := p.SourceStepDefinitionID
	if sourceID == "" {
		sourceID = p.SourceStepTemplateID
	}
	const sourceStepQ = `
SELECT step_definition_id::text, name, description, is_mandatory, requires_approval, requires_attachment
FROM step_definition
WHERE step_definition_id = $1::uuid
  AND archived_at IS NULL;
`
	var sourceDefinitionID string
	var name string
	var description *string
	var isMandatory bool
	var requiresApproval bool
	var requiresAttachment bool
	if err := tx.QueryRow(ctx, sourceStepQ, sourceID).Scan(
		&sourceDefinitionID, &name, &description, &isMandatory, &requiresApproval, &requiresAttachment,
	); err != nil {
		if err == pgx.ErrNoRows {
			const placementQ = `
SELECT sd.step_definition_id::text, sd.name, sd.description, sd.is_mandatory, sd.requires_approval, sd.requires_attachment
FROM phase_step ps
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE ps.phase_step_id = $1::uuid
  AND sd.archived_at IS NULL;
`
			if placementErr := tx.QueryRow(ctx, placementQ, sourceID).Scan(&sourceDefinitionID, &name, &description, &isMandatory, &requiresApproval, &requiresAttachment); placementErr != nil {
				if placementErr == pgx.ErrNoRows {
					return models.OnboardingTemplateStep{}, models.ErrNotFound
				}
				if pgErr, ok := placementErr.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
					return models.OnboardingTemplateStep{}, models.ErrValidation
				}
				return models.OnboardingTemplateStep{}, fmt.Errorf("get source step placement: %w", placementErr)
			}
		} else {
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
				return models.OnboardingTemplateStep{}, models.ErrValidation
			}
			return models.OnboardingTemplateStep{}, fmt.Errorf("get source step definition: %w", err)
		}
	}

	step, err := insertStepPlacementTx(ctx, tx, phaseDefinitionID, name, description, p.StepOrder, isMandatory, requiresApproval, requiresAttachment, sourceDefinitionID)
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
  first_ps.phase_step_id::text,
  first_ps.phase_step_id::text,
  sd.step_definition_id::text,
  first_tp.template_phase_id::text,
  first_tp.template_phase_id::text,
  first_tp.phase_definition_id::text,
  first_ot.template_id::text,
  first_ot.name,
  first_ot.version,
  first_pd.name,
  first_ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment,
  COUNT(DISTINCT ps.phase_step_id)::int
FROM step_definition sd
JOIN phase_step ps ON ps.step_definition_id = sd.step_definition_id
JOIN LATERAL (
  SELECT ps2.phase_step_id, ps2.phase_definition_id, ps2.step_order
  FROM phase_step ps2
  WHERE ps2.step_definition_id = sd.step_definition_id
  ORDER BY ps2.created_at DESC, ps2.step_order ASC
  LIMIT 1
) first_ps ON true
JOIN phase_definition first_pd ON first_pd.phase_definition_id = first_ps.phase_definition_id
JOIN LATERAL (
  SELECT tp2.template_phase_id, tp2.template_id, tp2.phase_definition_id
  FROM template_phase tp2
  WHERE tp2.phase_definition_id = first_ps.phase_definition_id
  ORDER BY tp2.created_at DESC
  LIMIT 1
) first_tp ON true
JOIN onboarding_template first_ot ON first_ot.template_id = first_tp.template_id
WHERE sd.archived_at IS NULL
GROUP BY sd.step_definition_id, first_ps.phase_step_id, first_tp.template_phase_id, first_tp.phase_definition_id, first_ot.template_id, first_ot.name, first_ot.version, first_pd.name, first_ps.step_order, sd.name, sd.description, sd.is_mandatory, sd.requires_approval, sd.requires_attachment
ORDER BY sd.name ASC;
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
			&item.PhaseStepID,
			&item.StepDefinitionID,
			&item.PhaseTemplateID,
			&item.TemplatePhaseID,
			&item.PhaseDefinitionID,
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
			&item.UsageCount,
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
  ps.phase_step_id::text,
  ps.phase_step_id::text,
  sd.step_definition_id::text,
  tp.template_phase_id::text,
  tp.template_phase_id::text,
  pd.phase_definition_id::text,
  ot.template_id::text,
  ot.name,
  ot.version,
  pd.name,
  ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment,
  COUNT(DISTINCT ps_usage.phase_step_id)::int
FROM phase_step ps
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
JOIN phase_definition pd ON pd.phase_definition_id = ps.phase_definition_id
JOIN template_phase tp ON tp.phase_definition_id = pd.phase_definition_id
JOIN onboarding_template ot ON ot.template_id = tp.template_id
LEFT JOIN phase_step ps_usage ON ps_usage.step_definition_id = sd.step_definition_id
WHERE ps.phase_step_id = $1::uuid
GROUP BY ps.phase_step_id, sd.step_definition_id, tp.template_phase_id, pd.phase_definition_id, ot.template_id, ot.name, ot.version, pd.name, ps.step_order, sd.name, sd.description, sd.is_mandatory, sd.requires_approval, sd.requires_attachment
ORDER BY ot.created_at DESC
LIMIT 1;
`
	var item models.StepTemplateCatalogItem
	if err := s.DB.QueryRow(ctx, q, stepTemplateID).Scan(
		&item.StepTemplateID,
		&item.PhaseStepID,
		&item.StepDefinitionID,
		&item.PhaseTemplateID,
		&item.TemplatePhaseID,
		&item.PhaseDefinitionID,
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
		&item.UsageCount,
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
FROM step_definition sd
JOIN phase_step ps ON ps.step_definition_id = sd.step_definition_id
WHERE ps.phase_step_id = $1::uuid;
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
UPDATE step_definition sd
SET name = $2,
    description = $3,
    is_mandatory = $4,
    requires_approval = $5,
    requires_attachment = $6,
    updated_at = now()
FROM phase_step ps
WHERE ps.step_definition_id = sd.step_definition_id
  AND ps.phase_step_id = $1::uuid
RETURNING ps.phase_step_id::text, sd.step_definition_id::text, ps.step_order, sd.name, sd.description, sd.is_mandatory, sd.requires_approval, sd.requires_attachment;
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
		&out.PhaseStepID,
		&out.StepDefinitionID,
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
	out.StepTemplateID = out.PhaseStepID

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
SELECT phase_definition_id::text, step_order
FROM phase_step
WHERE phase_step_id = $1::uuid;
`
	var phaseDefinitionID string
	var deletedOrder int
	if err := tx.QueryRow(ctx, existingQ, editableStep.StepTemplateID).Scan(&phaseDefinitionID, &deletedOrder); err != nil {
		if err == pgx.ErrNoRows {
			return models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("get step template to delete: %w", err)
	}

	const deleteQ = `
DELETE FROM phase_step
WHERE phase_step_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, deleteQ, editableStep.StepTemplateID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("delete step template: %w", err)
	}

	const normalizeQ = `
UPDATE phase_step
SET step_order = step_order - 1
WHERE phase_definition_id = $1::uuid
  AND step_order > $2;
`
	if _, err := tx.Exec(ctx, normalizeQ, phaseDefinitionID, deletedOrder); err != nil {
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
SELECT phase_step_id::text
FROM phase_step
WHERE phase_definition_id = (
  SELECT phase_definition_id
  FROM template_phase
  WHERE template_phase_id = $1::uuid
)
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
UPDATE phase_step
SET step_order = $2
WHERE phase_step_id = $1::uuid;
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
UPDATE phase_step
SET step_order = $2
WHERE phase_step_id = $1::uuid;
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

func insertStepPlacementTx(
	ctx context.Context,
	tx pgx.Tx,
	phaseDefinitionID string,
	name string,
	description *string,
	stepOrder *int,
	isMandatory bool,
	requiresApproval bool,
	requiresAttachment bool,
	sourceStepDefinitionID string,
) (models.OnboardingTemplateStep, error) {
	const maxOrderQ = `
SELECT COALESCE(MAX(step_order), 0)
FROM phase_step
WHERE phase_definition_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, phaseDefinitionID).Scan(&maxOrder); err != nil {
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
UPDATE phase_step
SET step_order = step_order + 1000
WHERE phase_definition_id = $1::uuid
  AND step_order >= $2;
`
		if _, err := tx.Exec(ctx, moveOutOfRangeQ, phaseDefinitionID, targetOrder); err != nil {
			return models.OnboardingTemplateStep{}, fmt.Errorf("move existing steps out of range: %w", err)
		}

		const shiftBackQ = `
UPDATE phase_step
SET step_order = step_order - 999
WHERE phase_definition_id = $1::uuid
  AND step_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftBackQ, phaseDefinitionID, targetOrder+1000); err != nil {
			return models.OnboardingTemplateStep{}, fmt.Errorf("shift existing steps back: %w", err)
		}
	}

	stepDefinitionID := sourceStepDefinitionID
	if stepDefinitionID == "" {
		const insertDefinitionQ = `
INSERT INTO step_definition (name, description, is_mandatory, requires_approval, requires_attachment)
VALUES ($1, $2, $3, $4, $5)
RETURNING step_definition_id::text;
`
		if err := tx.QueryRow(ctx, insertDefinitionQ, name, description, isMandatory, requiresApproval, requiresAttachment).Scan(&stepDefinitionID); err != nil {
			return models.OnboardingTemplateStep{}, fmt.Errorf("insert step definition: %w", err)
		}
	}

	const insertStepQ = `
INSERT INTO phase_step (
  phase_definition_id, step_definition_id, step_order
)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING phase_step_id::text, step_definition_id::text, step_order;
`
	var out models.OnboardingTemplateStep
	if err := tx.QueryRow(
		ctx,
		insertStepQ,
		phaseDefinitionID,
		stepDefinitionID,
		targetOrder,
	).Scan(
		&out.PhaseStepID,
		&out.StepDefinitionID,
		&out.StepOrder,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "22P02" {
				return models.OnboardingTemplateStep{}, models.ErrValidation
			}
			if pgErr.Code == "23505" {
				return models.OnboardingTemplateStep{}, models.ErrConflict
			}
		}
		return models.OnboardingTemplateStep{}, fmt.Errorf("insert phase step: %w", err)
	}
	out.StepTemplateID = out.PhaseStepID
	out.Name = name
	out.Description = description
	out.IsMandatory = isMandatory
	out.RequiresApproval = requiresApproval
	out.RequiresAttachment = requiresAttachment
	return out, nil
}

func phaseDefinitionIDForTemplatePhaseTx(ctx context.Context, tx pgx.Tx, templatePhaseID string) (string, error) {
	const q = `
SELECT phase_definition_id::text
FROM template_phase
WHERE template_phase_id = $1::uuid;
`
	var out string
	if err := tx.QueryRow(ctx, q, templatePhaseID).Scan(&out); err != nil {
		if err == pgx.ErrNoRows {
			return "", models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return "", models.ErrValidation
		}
		return "", fmt.Errorf("get phase definition for template phase: %w", err)
	}
	return out, nil
}
