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
	TemplateID  string
	Name        string
	Description *string
	PhaseOrder  *int
	Tasks       []CreateOnboardingTemplateTaskParams
}

type ReusePhaseToOnboardingTemplateParams struct {
	TemplateID              string
	SourcePhaseTemplateID   string
	SourcePhaseDefinitionID string
	PhaseOrder              *int
}

type UpdatePhaseTemplateParams struct {
	PhaseTemplateID string
	Name            *string
	Description     *string
	DescriptionSet  bool
	PhaseOrder      *int
}

type ReorderPhasesInTemplateParams struct {
	TemplateID       string
	PhaseTemplateIDs []string
}

func (s *PhaseTemplateStore) CanManagePhaseTemplates(ctx context.Context, userID string) (bool, error) {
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

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, p.TemplateID)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}

	createdPhase, err := insertPhasePlacementWithTasksTx(ctx, tx, editableTemplate.TemplateID, p.Name, p.Description, p.PhaseOrder, p.Tasks, "")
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

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, p.TemplateID)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}

	sourceID := p.SourcePhaseDefinitionID
	if sourceID == "" {
		sourceID = p.SourcePhaseTemplateID
	}

	const sourcePhaseQ = `
SELECT phase_definition_id::text, name, description
FROM phase_definition
WHERE phase_definition_id = $1::uuid
  AND archived_at IS NULL;
`
	var sourceDefinitionID string
	var sourceName string
	var sourceDescription *string
	if err := tx.QueryRow(ctx, sourcePhaseQ, sourceID).Scan(&sourceDefinitionID, &sourceName, &sourceDescription); err != nil {
		if err == pgx.ErrNoRows {
			const placementQ = `
SELECT pd.phase_definition_id::text, pd.name, pd.description
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_phase_id = $1::uuid
  AND pd.archived_at IS NULL;
`
			if placementErr := tx.QueryRow(ctx, placementQ, sourceID).Scan(&sourceDefinitionID, &sourceName, &sourceDescription); placementErr != nil {
				if placementErr == pgx.ErrNoRows {
					return models.OnboardingTemplatePhase{}, models.ErrNotFound
				}
				if pgErr, ok := placementErr.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
					return models.OnboardingTemplatePhase{}, models.ErrValidation
				}
				return models.OnboardingTemplatePhase{}, fmt.Errorf("get source phase placement: %w", placementErr)
			}
		} else {
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
				return models.OnboardingTemplatePhase{}, models.ErrValidation
			}
			return models.OnboardingTemplatePhase{}, fmt.Errorf("get source phase definition: %w", err)
		}
	}

	hasSteps, err := phaseDefinitionHasStepsTx(ctx, tx, sourceDefinitionID)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}
	if !hasSteps {
		return models.OnboardingTemplatePhase{}, models.ErrValidation
	}

	createdPhase, err := insertPhasePlacementWithTasksTx(ctx, tx, editableTemplate.TemplateID, sourceName, sourceDescription, p.PhaseOrder, nil, sourceDefinitionID)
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
  first_tp.template_phase_id::text AS phase_template_id,
  first_tp.template_phase_id::text,
  pd.phase_definition_id::text,
  first_ot.template_id::text,
  first_ot.name,
  first_ot.version,
  first_tp.phase_order,
  pd.name,
  pd.description,
  COUNT(DISTINCT ps.phase_step_id)::int,
  COUNT(DISTINCT tp.template_phase_id)::int
FROM phase_definition pd
JOIN template_phase tp ON tp.phase_definition_id = pd.phase_definition_id
JOIN LATERAL (
  SELECT tp2.template_phase_id, tp2.template_id, tp2.phase_order
  FROM template_phase tp2
  JOIN onboarding_template ot2 ON ot2.template_id = tp2.template_id
  WHERE tp2.phase_definition_id = pd.phase_definition_id
  ORDER BY ot2.created_at DESC, tp2.phase_order ASC
  LIMIT 1
) first_tp ON true
JOIN onboarding_template first_ot ON first_ot.template_id = first_tp.template_id
LEFT JOIN phase_step ps ON ps.phase_definition_id = pd.phase_definition_id
WHERE pd.archived_at IS NULL
GROUP BY pd.phase_definition_id, first_tp.template_phase_id, first_ot.template_id, first_ot.name, first_ot.version, first_tp.phase_order, pd.name, pd.description
ORDER BY pd.name ASC;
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
			&item.TemplatePhaseID,
			&item.PhaseDefinitionID,
			&item.TemplateID,
			&item.TemplateName,
			&item.TemplateVersion,
			&item.PhaseOrder,
			&item.Name,
			&item.Description,
			&item.StepCount,
			&item.UsageCount,
		); err != nil {
			return nil, fmt.Errorf("scan phase template catalog item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *PhaseTemplateStore) GetPhaseTemplateByID(ctx context.Context, phaseTemplateID string) (models.PhaseTemplateCatalogItem, error) {
	const q = `
SELECT
  tp.template_phase_id::text,
  tp.template_phase_id::text,
  pd.phase_definition_id::text,
  ot.template_id::text,
  ot.name,
  ot.version,
  tp.phase_order,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_name, pd.name) ELSE pd.name END,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_description, pd.description) ELSE pd.description END,
  COUNT(DISTINCT COALESCE(snap.template_phase_step_snapshot_id, ps.phase_step_id))::int,
  COUNT(DISTINCT tp_usage.template_phase_id)::int
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
JOIN onboarding_template ot ON ot.template_id = tp.template_id
LEFT JOIN phase_step ps ON ps.phase_definition_id = pd.phase_definition_id AND ot.status <> 'published'
LEFT JOIN template_phase_step_snapshot snap ON snap.template_phase_id = tp.template_phase_id AND ot.status = 'published'
LEFT JOIN template_phase tp_usage ON tp_usage.phase_definition_id = pd.phase_definition_id
WHERE tp.template_phase_id = $1::uuid
GROUP BY tp.template_phase_id, pd.phase_definition_id, ot.template_id, ot.name, ot.version, ot.status, tp.phase_order, pd.name, pd.description, tp.snapshot_name, tp.snapshot_description;
`
	var item models.PhaseTemplateCatalogItem
	if err := s.DB.QueryRow(ctx, q, phaseTemplateID).Scan(
		&item.PhaseTemplateID,
		&item.TemplatePhaseID,
		&item.PhaseDefinitionID,
		&item.TemplateID,
		&item.TemplateName,
		&item.TemplateVersion,
		&item.PhaseOrder,
		&item.Name,
		&item.Description,
		&item.StepCount,
		&item.UsageCount,
	); err != nil {
		if err == pgx.ErrNoRows {
			return models.PhaseTemplateCatalogItem{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.PhaseTemplateCatalogItem{}, models.ErrValidation
		}
		return models.PhaseTemplateCatalogItem{}, fmt.Errorf("get phase template by id: %w", err)
	}
	return item, nil
}

func (s *PhaseTemplateStore) UpdatePhaseTemplate(ctx context.Context, p UpdatePhaseTemplateParams) (models.OnboardingTemplatePhase, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editablePhase, err := ensureEditableTemplateByPhaseIDTx(ctx, tx, p.PhaseTemplateID)
	if err != nil {
		return models.OnboardingTemplatePhase{}, err
	}

	const currentPhaseQ = `
SELECT tp.template_id::text, tp.phase_order, pd.name, pd.description
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_phase_id = $1::uuid;
`
	var templateID string
	var currentOrder int
	var currentName string
	var currentDescription *string
	if err := tx.QueryRow(ctx, currentPhaseQ, editablePhase.PhaseTemplateID).Scan(&templateID, &currentOrder, &currentName, &currentDescription); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplatePhase{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("get phase template: %w", err)
	}

	targetName := currentName
	if p.Name != nil {
		targetName = *p.Name
	}
	targetDescription := currentDescription
	if p.DescriptionSet {
		targetDescription = p.Description
	}

	targetOrder := currentOrder
	if p.PhaseOrder != nil {
		targetOrder = *p.PhaseOrder
	}

	const maxOrderQ = `
SELECT COALESCE(MAX(phase_order), 0)
FROM template_phase
WHERE template_id = $1::uuid;
`
	var maxOrder int
	if err := tx.QueryRow(ctx, maxOrderQ, templateID).Scan(&maxOrder); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("select max phase order: %w", err)
	}
	if targetOrder < 1 || targetOrder > maxOrder {
		return models.OnboardingTemplatePhase{}, models.ErrValidation
	}

	if targetOrder != currentOrder {
		orderedIDs, err := listPhaseTemplateIDsTx(ctx, tx, templateID)
		if err != nil {
			return models.OnboardingTemplatePhase{}, err
		}

		nextIDs := make([]string, 0, len(orderedIDs))
		foundMovingPhase := false
		for _, id := range orderedIDs {
			if id == editablePhase.PhaseTemplateID {
				foundMovingPhase = true
				continue
			}
			nextIDs = append(nextIDs, id)
		}
		if !foundMovingPhase || targetOrder > len(orderedIDs) {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}

		insertAt := targetOrder - 1
		nextIDs = append(nextIDs, "")
		copy(nextIDs[insertAt+1:], nextIDs[insertAt:])
		nextIDs[insertAt] = editablePhase.PhaseTemplateID

		if err := reorderPhaseTemplatesTx(ctx, tx, nextIDs); err != nil {
			return models.OnboardingTemplatePhase{}, err
		}
	}

	const updateDefinitionQ = `
UPDATE phase_definition pd
SET name = $2,
    description = $3,
    updated_at = now()
FROM template_phase tp
WHERE tp.phase_definition_id = pd.phase_definition_id
  AND tp.template_phase_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, updateDefinitionQ, editablePhase.PhaseTemplateID, targetName, targetDescription); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("update phase definition: %w", err)
	}

	const updateQ = `
SELECT tp.template_phase_id::text, tp.phase_definition_id::text, tp.phase_order, pd.name, pd.description
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_phase_id = $1::uuid;
`
	var out models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, updateQ, editablePhase.PhaseTemplateID).Scan(
		&out.TemplatePhaseID,
		&out.PhaseDefinitionID,
		&out.PhaseOrder,
		&out.Name,
		&out.Description,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("update phase template: %w", err)
	}
	out.PhaseTemplateID = out.TemplatePhaseID
	out.Tasks = []models.OnboardingTemplateStep{}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplatePhase{}, fmt.Errorf("commit tx: %w", err)
	}
	return out, nil
}

func (s *PhaseTemplateStore) DeletePhaseTemplate(ctx context.Context, phaseTemplateID string) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editablePhase, err := ensureEditableTemplateByPhaseIDTx(ctx, tx, phaseTemplateID)
	if err != nil {
		return err
	}

	const existingQ = `
SELECT template_id::text, phase_order
FROM template_phase
WHERE template_phase_id = $1::uuid;
`
	var templateID string
	var deletedOrder int
	if err := tx.QueryRow(ctx, existingQ, editablePhase.PhaseTemplateID).Scan(&templateID, &deletedOrder); err != nil {
		if err == pgx.ErrNoRows {
			return models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("get phase template to delete: %w", err)
	}

	const deleteQ = `
DELETE FROM template_phase
WHERE template_phase_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, deleteQ, editablePhase.PhaseTemplateID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("delete phase template: %w", err)
	}

	const normalizeQ = `
UPDATE template_phase
SET phase_order = phase_order - 1
WHERE template_id = $1::uuid
  AND phase_order > $2;
`
	if _, err := tx.Exec(ctx, normalizeQ, templateID, deletedOrder); err != nil {
		return fmt.Errorf("normalize phase order after delete: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func listPhaseTemplateIDsTx(ctx context.Context, tx pgx.Tx, templateID string) ([]string, error) {
	const listCurrentQ = `
SELECT template_phase_id::text
FROM template_phase
WHERE template_id = $1::uuid
ORDER BY phase_order ASC;
`
	rows, err := tx.Query(ctx, listCurrentQ, templateID)
	if err != nil {
		return nil, fmt.Errorf("list current phases: %w", err)
	}
	defer rows.Close()

	current := make([]string, 0)
	for rows.Next() {
		var phaseID string
		if err := rows.Scan(&phaseID); err != nil {
			return nil, fmt.Errorf("scan phase id: %w", err)
		}
		current = append(current, phaseID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate current phases: %w", err)
	}
	return current, nil
}

func reorderPhaseTemplatesTx(ctx context.Context, tx pgx.Tx, phaseTemplateIDs []string) error {
	for i, id := range phaseTemplateIDs {
		const tempQ = `
UPDATE template_phase
SET phase_order = $2
WHERE template_phase_id = $1::uuid;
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
			return fmt.Errorf("move phase to temp order: %w", err)
		}
	}

	for i, id := range phaseTemplateIDs {
		const finalQ = `
UPDATE template_phase
SET phase_order = $2
WHERE template_phase_id = $1::uuid;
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
			return fmt.Errorf("set final phase order: %w", err)
		}
	}
	return nil
}

func (s *PhaseTemplateStore) ReorderPhasesInTemplate(ctx context.Context, p ReorderPhasesInTemplateParams) error {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, p.TemplateID)
	if err != nil {
		return err
	}

	targetPhaseIDs := p.PhaseTemplateIDs
	if editableTemplate.Cloned {
		targetPhaseIDs = make([]string, 0, len(p.PhaseTemplateIDs))
		for _, phaseID := range p.PhaseTemplateIDs {
			mappedPhaseID, ok := editableTemplate.PhaseIDMap[phaseID]
			if !ok {
				return models.ErrValidation
			}
			targetPhaseIDs = append(targetPhaseIDs, mappedPhaseID)
		}
	}

	current, err := listPhaseTemplateIDsTx(ctx, tx, editableTemplate.TemplateID)
	if err != nil {
		return err
	}
	if len(current) != len(targetPhaseIDs) {
		return models.ErrValidation
	}

	currentSet := make(map[string]struct{}, len(current))
	for _, id := range current {
		currentSet[id] = struct{}{}
	}
	for _, id := range targetPhaseIDs {
		if _, ok := currentSet[id]; !ok {
			return models.ErrValidation
		}
	}

	if err := reorderPhaseTemplatesTx(ctx, tx, targetPhaseIDs); err != nil {
		return err
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func insertPhasePlacementWithTasksTx(
	ctx context.Context,
	tx pgx.Tx,
	templateID string,
	phaseName string,
	phaseDescription *string,
	phaseOrder *int,
	tasks []CreateOnboardingTemplateTaskParams,
	sourcePhaseDefinitionID string,
) (models.OnboardingTemplatePhase, error) {

	const maxOrderQ = `
SELECT COALESCE(MAX(phase_order), 0)
FROM template_phase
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
UPDATE template_phase
SET phase_order = phase_order + 1000
WHERE template_id = $1::uuid
  AND phase_order >= $2;
`
		if _, err := tx.Exec(ctx, moveOutOfRangeQ, templateID, targetOrder); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("move existing phases out of range: %w", err)
		}

		const shiftBackQ = `
UPDATE template_phase
SET phase_order = phase_order - 999
WHERE template_id = $1::uuid
  AND phase_order >= $2;
`
		if _, err := tx.Exec(ctx, shiftBackQ, templateID, targetOrder+1000); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("shift existing phases back: %w", err)
		}
	}

	phaseDefinitionID := sourcePhaseDefinitionID
	if phaseDefinitionID == "" {
		const insertPhaseDefinitionQ = `
INSERT INTO phase_definition (name, description)
VALUES ($1, $2)
RETURNING phase_definition_id::text;
`
		if err := tx.QueryRow(ctx, insertPhaseDefinitionQ, phaseName, phaseDescription).Scan(&phaseDefinitionID); err != nil {
			return models.OnboardingTemplatePhase{}, fmt.Errorf("insert phase definition: %w", err)
		}
	}

	const insertTemplatePhaseQ = `
INSERT INTO template_phase (template_id, phase_definition_id, phase_order)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING template_phase_id::text, phase_definition_id::text, phase_order;
`
	var createdPhase models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, insertTemplatePhaseQ, templateID, phaseDefinitionID, targetOrder).Scan(
		&createdPhase.TemplatePhaseID,
		&createdPhase.PhaseDefinitionID,
		&createdPhase.PhaseOrder,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok {
			if pgErr.Code == "23505" {
				return models.OnboardingTemplatePhase{}, models.ErrConflict
			}
			if pgErr.Code == "22P02" {
				return models.OnboardingTemplatePhase{}, models.ErrValidation
			}
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("insert template phase: %w", err)
	}
	createdPhase.PhaseTemplateID = createdPhase.TemplatePhaseID
	createdPhase.Name = phaseName
	createdPhase.Description = phaseDescription

	if sourcePhaseDefinitionID == "" {
		createdPhase.Tasks = make([]models.OnboardingTemplateStep, 0, len(tasks))
		for i, task := range tasks {
			stepOrder := i + 1
			createdStep, err := insertStepPlacementTx(ctx, tx, phaseDefinitionID, task.Name, task.Description, &stepOrder, task.IsMandatory, task.RequiresApproval, task.RequiresAttachment, task.SourceStepDefinitionID)
			if err != nil {
				return models.OnboardingTemplatePhase{}, err
			}
			createdPhase.Tasks = append(createdPhase.Tasks, createdStep)
		}
	} else {
		steps, err := listStepsForPhaseDefinitionTx(ctx, tx, sourcePhaseDefinitionID)
		if err != nil {
			return models.OnboardingTemplatePhase{}, err
		}
		createdPhase.Tasks = steps
	}

	return createdPhase, nil
}

func phaseDefinitionHasStepsTx(ctx context.Context, tx pgx.Tx, phaseDefinitionID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM phase_step
  WHERE phase_definition_id = $1::uuid
);
`
	var ok bool
	if err := tx.QueryRow(ctx, q, phaseDefinitionID).Scan(&ok); err != nil {
		if pgErr, exists := err.(*pgconn.PgError); exists && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("check phase definition steps: %w", err)
	}
	return ok, nil
}

func listStepsForPhaseDefinitionTx(ctx context.Context, tx pgx.Tx, phaseDefinitionID string) ([]models.OnboardingTemplateStep, error) {
	const q = `
SELECT
  ps.phase_step_id::text,
  ps.step_definition_id::text,
  ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment
FROM phase_step ps
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE ps.phase_definition_id = $1::uuid
ORDER BY ps.step_order ASC;
`
	rows, err := tx.Query(ctx, q, phaseDefinitionID)
	if err != nil {
		return nil, fmt.Errorf("list phase definition steps: %w", err)
	}
	defer rows.Close()

	out := []models.OnboardingTemplateStep{}
	for rows.Next() {
		var step models.OnboardingTemplateStep
		if err := rows.Scan(&step.PhaseStepID, &step.StepDefinitionID, &step.StepOrder, &step.Name, &step.Description, &step.IsMandatory, &step.RequiresApproval, &step.RequiresAttachment); err != nil {
			return nil, fmt.Errorf("scan phase definition step: %w", err)
		}
		step.StepTemplateID = step.PhaseStepID
		out = append(out, step)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate phase definition steps: %w", err)
	}
	return out, nil
}
