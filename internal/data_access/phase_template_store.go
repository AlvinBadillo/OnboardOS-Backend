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
	TemplateID            string
	SourcePhaseTemplateID string
	PhaseOrder            *int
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

	createdPhase, err := insertPhaseWithTasksTx(ctx, tx, editableTemplate.TemplateID, p.Name, p.Description, p.PhaseOrder, p.Tasks)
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

	const sourcePhaseQ = `
SELECT name, description
FROM phase_template
WHERE phase_template_id = $1::uuid;
`
	var sourceName string
	var sourceDescription *string
	if err := tx.QueryRow(ctx, sourcePhaseQ, p.SourcePhaseTemplateID).Scan(&sourceName, &sourceDescription); err != nil {
		if err == pgx.ErrNoRows {
			return models.OnboardingTemplatePhase{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("get source phase template: %w", err)
	}

	const sourceStepsQ = `
SELECT name, description, is_mandatory, requires_approval, requires_attachment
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
		if err := rows.Scan(&task.Name, &task.Description, &task.IsMandatory, &task.RequiresApproval, &task.RequiresAttachment); err != nil {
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

	createdPhase, err := insertPhaseWithTasksTx(ctx, tx, editableTemplate.TemplateID, sourceName, sourceDescription, p.PhaseOrder, tasks)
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
  ot.version,
  pt.phase_order,
  pt.name,
  pt.description,
  COUNT(st.step_template_id)::int
FROM phase_template pt
JOIN onboarding_template ot ON ot.template_id = pt.template_id
LEFT JOIN step_template st ON st.phase_template_id = pt.phase_template_id
GROUP BY pt.phase_template_id, ot.template_id, ot.name, ot.version, pt.phase_order, pt.name, pt.description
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
			&item.TemplateVersion,
			&item.PhaseOrder,
			&item.Name,
			&item.Description,
			&item.StepCount,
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
  pt.phase_template_id::text,
  ot.template_id::text,
  ot.name,
  ot.version,
  pt.phase_order,
  pt.name,
  pt.description,
  COUNT(st.step_template_id)::int
FROM phase_template pt
JOIN onboarding_template ot ON ot.template_id = pt.template_id
LEFT JOIN step_template st ON st.phase_template_id = pt.phase_template_id
WHERE pt.phase_template_id = $1::uuid
GROUP BY pt.phase_template_id, ot.template_id, ot.name, ot.version, pt.phase_order, pt.name, pt.description;
`
	var item models.PhaseTemplateCatalogItem
	if err := s.DB.QueryRow(ctx, q, phaseTemplateID).Scan(
		&item.PhaseTemplateID,
		&item.TemplateID,
		&item.TemplateName,
		&item.TemplateVersion,
		&item.PhaseOrder,
		&item.Name,
		&item.Description,
		&item.StepCount,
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
SELECT template_id::text, phase_order, name, description
FROM phase_template
WHERE phase_template_id = $1::uuid;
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
FROM phase_template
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

	const updateQ = `
UPDATE phase_template
SET name = $2, phase_order = $3, description = $4
WHERE phase_template_id = $1::uuid
RETURNING phase_template_id::text, phase_order, name, description;
`
	var out models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, updateQ, editablePhase.PhaseTemplateID, targetName, targetOrder, targetDescription).Scan(
		&out.PhaseTemplateID,
		&out.PhaseOrder,
		&out.Name,
		&out.Description,
	); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplatePhase{}, models.ErrValidation
		}
		return models.OnboardingTemplatePhase{}, fmt.Errorf("update phase template: %w", err)
	}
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
FROM phase_template
WHERE phase_template_id = $1::uuid;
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
DELETE FROM phase_template
WHERE phase_template_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, deleteQ, editablePhase.PhaseTemplateID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("delete phase template: %w", err)
	}

	const normalizeQ = `
UPDATE phase_template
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
SELECT phase_template_id::text
FROM phase_template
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
UPDATE phase_template
SET phase_order = $2
WHERE phase_template_id = $1::uuid;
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
UPDATE phase_template
SET phase_order = $2
WHERE phase_template_id = $1::uuid;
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

func insertPhaseWithTasksTx(
	ctx context.Context,
	tx pgx.Tx,
	templateID string,
	phaseName string,
	phaseDescription *string,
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
INSERT INTO phase_template (template_id, phase_order, name, description)
VALUES ($1::uuid, $2, $3, $4)
RETURNING phase_template_id::text, phase_order, name, description;
`
	var createdPhase models.OnboardingTemplatePhase
	if err := tx.QueryRow(ctx, insertPhaseTemplateQ, templateID, targetOrder, phaseName, phaseDescription).Scan(
		&createdPhase.PhaseTemplateID,
		&createdPhase.PhaseOrder,
		&createdPhase.Name,
		&createdPhase.Description,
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
  phase_template_id, step_order, name, description,
  is_mandatory, requires_approval, requires_attachment
)
VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
RETURNING step_template_id::text, step_order, name, description, is_mandatory, requires_approval, requires_attachment;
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
			task.Description,
			task.IsMandatory,
			task.RequiresApproval,
			task.RequiresAttachment,
		).Scan(
			&createdStep.StepTemplateID,
			&createdStep.StepOrder,
			&createdStep.Name,
			&createdStep.Description,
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
