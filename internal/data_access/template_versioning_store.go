package data_access

import (
	"context"
	"errors"
	"fmt"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type editableTemplateContext struct {
	TemplateID string
	PhaseIDMap map[string]string
	StepIDMap  map[string]string
	Cloned     bool
}

type editablePhaseContext struct {
	Template        editableTemplateContext
	PhaseTemplateID string
}

type editableStepContext struct {
	Template        editableTemplateContext
	PhaseTemplateID string
	StepTemplateID  string
}

func ensureEditableTemplateByTemplateIDTx(ctx context.Context, tx pgx.Tx, templateID string) (editableTemplateContext, error) {
	const templateQ = `
SELECT name, version, status::text, category
FROM onboarding_template
WHERE template_id = $1::uuid
FOR UPDATE;
`
	var name string
	var version int
	var status string
	var category string
	if err := tx.QueryRow(ctx, templateQ, templateID).Scan(&name, &version, &status, &category); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return editableTemplateContext{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return editableTemplateContext{}, models.ErrValidation
		}
		return editableTemplateContext{}, fmt.Errorf("get template mutability: %w", err)
	}

	if status != "published" {
		return editableTemplateContext{TemplateID: templateID}, nil
	}

	clonedTemplateID, phaseMap, stepMap, err := clonePublishedTemplateTx(ctx, tx, templateID, name, version, category)
	if err != nil {
		return editableTemplateContext{}, err
	}
	return editableTemplateContext{
		TemplateID: clonedTemplateID,
		PhaseIDMap: phaseMap,
		StepIDMap:  stepMap,
		Cloned:     true,
	}, nil
}

func ensureEditableTemplateByPhaseIDTx(ctx context.Context, tx pgx.Tx, phaseTemplateID string) (editablePhaseContext, error) {
	const phaseQ = `
SELECT template_id::text
FROM template_phase
WHERE template_phase_id = $1::uuid;
`
	var templateID string
	if err := tx.QueryRow(ctx, phaseQ, phaseTemplateID).Scan(&templateID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return editablePhaseContext{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return editablePhaseContext{}, models.ErrValidation
		}
		return editablePhaseContext{}, fmt.Errorf("get phase template parent template: %w", err)
	}

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, templateID)
	if err != nil {
		return editablePhaseContext{}, err
	}

	targetPhaseID := phaseTemplateID
	if editableTemplate.Cloned {
		mapped, ok := editableTemplate.PhaseIDMap[phaseTemplateID]
		if !ok {
			return editablePhaseContext{}, models.ErrValidation
		}
		targetPhaseID = mapped
	}

	return editablePhaseContext{
		Template:        editableTemplate,
		PhaseTemplateID: targetPhaseID,
	}, nil
}

func ensureEditableTemplateByStepIDTx(ctx context.Context, tx pgx.Tx, stepTemplateID string) (editableStepContext, error) {
	const stepQ = `
SELECT tp.template_phase_id::text, tp.template_id::text
FROM phase_step ps
JOIN template_phase tp ON tp.phase_definition_id = ps.phase_definition_id
WHERE ps.phase_step_id = $1::uuid
ORDER BY tp.created_at DESC
LIMIT 1;
`
	var phaseTemplateID string
	var templateID string
	if err := tx.QueryRow(ctx, stepQ, stepTemplateID).Scan(&phaseTemplateID, &templateID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return editableStepContext{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return editableStepContext{}, models.ErrValidation
		}
		return editableStepContext{}, fmt.Errorf("get step template parent template: %w", err)
	}

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, templateID)
	if err != nil {
		return editableStepContext{}, err
	}

	targetPhaseID := phaseTemplateID
	targetStepID := stepTemplateID
	if editableTemplate.Cloned {
		mappedPhaseID, ok := editableTemplate.PhaseIDMap[phaseTemplateID]
		if !ok {
			return editableStepContext{}, models.ErrValidation
		}
		mappedStepID, ok := editableTemplate.StepIDMap[stepTemplateID]
		if !ok {
			return editableStepContext{}, models.ErrValidation
		}
		targetPhaseID = mappedPhaseID
		targetStepID = mappedStepID
	}

	return editableStepContext{
		Template:        editableTemplate,
		PhaseTemplateID: targetPhaseID,
		StepTemplateID:  targetStepID,
	}, nil
}

func clonePublishedTemplateTx(
	ctx context.Context,
	tx pgx.Tx,
	sourceTemplateID string,
	name string,
	sourceVersion int,
	category string,
) (string, map[string]string, map[string]string, error) {
	const insertTemplateQ = `
INSERT INTO onboarding_template (name, version, status, category)
VALUES ($1, $2, 'draft', $3)
RETURNING template_id::text;
`

	var clonedTemplateID string
	const nextVersionQ = `
SELECT COALESCE(MAX(version), $2) + 1
FROM onboarding_template
WHERE lower(name) = lower($1);
`
	nextVersion := sourceVersion + 1
	if err := tx.QueryRow(ctx, nextVersionQ, name, sourceVersion).Scan(&nextVersion); err != nil {
		return "", nil, nil, fmt.Errorf("select cloned onboarding template version: %w", err)
	}
	if err := tx.QueryRow(ctx, insertTemplateQ, name, nextVersion, category).Scan(&clonedTemplateID); err != nil {
		return "", nil, nil, fmt.Errorf("insert cloned onboarding template: %w", err)
	}

	const sourcePhasesQ = `
SELECT
  tp.template_phase_id::text,
  tp.phase_order,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_name, pd.name) ELSE pd.name END AS name,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_description, pd.description) ELSE pd.description END AS description
FROM template_phase tp
JOIN onboarding_template ot ON ot.template_id = tp.template_id
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_id = $1::uuid
ORDER BY tp.phase_order ASC;
`
	sourcePhaseRows, err := tx.Query(ctx, sourcePhasesQ, sourceTemplateID)
	if err != nil {
		return "", nil, nil, fmt.Errorf("list source phases for clone: %w", err)
	}

	type sourcePhase struct {
		oldPhaseID  string
		phaseOrder  int
		phaseName   string
		description *string
	}
	sourcePhases := make([]sourcePhase, 0)
	for sourcePhaseRows.Next() {
		var phase sourcePhase
		if err := sourcePhaseRows.Scan(&phase.oldPhaseID, &phase.phaseOrder, &phase.phaseName, &phase.description); err != nil {
			sourcePhaseRows.Close()
			return "", nil, nil, fmt.Errorf("scan source phase for clone: %w", err)
		}
		sourcePhases = append(sourcePhases, phase)
	}
	if err := sourcePhaseRows.Err(); err != nil {
		sourcePhaseRows.Close()
		return "", nil, nil, fmt.Errorf("iterate source phases for clone: %w", err)
	}
	sourcePhaseRows.Close()

	const insertPhaseDefinitionQ = `
INSERT INTO phase_definition (name, description)
VALUES ($1, $2)
RETURNING phase_definition_id::text;
`
	const insertTemplatePhaseQ = `
INSERT INTO template_phase (template_id, phase_definition_id, phase_order)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING template_phase_id::text;
`
	phaseMap := make(map[string]string)
	phaseDefinitionMap := make(map[string]string)
	for _, phase := range sourcePhases {
		var newPhaseDefinitionID string
		if err := tx.QueryRow(ctx, insertPhaseDefinitionQ, phase.phaseName, phase.description).Scan(&newPhaseDefinitionID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned phase definition: %w", err)
		}
		var newTemplatePhaseID string
		if err := tx.QueryRow(ctx, insertTemplatePhaseQ, clonedTemplateID, newPhaseDefinitionID, phase.phaseOrder).Scan(&newTemplatePhaseID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned template phase: %w", err)
		}
		phaseMap[phase.oldPhaseID] = newTemplatePhaseID
		phaseDefinitionMap[phase.oldPhaseID] = newPhaseDefinitionID
	}

	const sourceStepsQ = `
SELECT
  src.phase_step_id,
  src.template_phase_id,
  src.step_order,
  src.name,
  src.description,
  src.is_mandatory,
  src.requires_approval,
  src.requires_attachment
FROM (
  SELECT
    ps.phase_step_id::text AS phase_step_id,
    tp.template_phase_id::text AS template_phase_id,
    ps.step_order,
    sd.name,
    sd.description,
    sd.is_mandatory,
    sd.requires_approval,
    sd.requires_attachment,
    tp.phase_order
  FROM template_phase tp
  JOIN onboarding_template ot ON ot.template_id = tp.template_id
  JOIN phase_step ps ON ps.phase_definition_id = tp.phase_definition_id
  JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
  WHERE tp.template_id = $1::uuid
    AND ot.status <> 'published'
  UNION ALL
  SELECT
    COALESCE(snap.phase_step_id::text, snap.template_phase_step_snapshot_id::text) AS phase_step_id,
    tp.template_phase_id::text AS template_phase_id,
    snap.step_order,
    snap.name,
    snap.description,
    snap.is_mandatory,
    snap.requires_approval,
    snap.requires_attachment,
    tp.phase_order
  FROM template_phase tp
  JOIN onboarding_template ot ON ot.template_id = tp.template_id
  JOIN template_phase_step_snapshot snap ON snap.template_phase_id = tp.template_phase_id
  WHERE tp.template_id = $1::uuid
    AND ot.status = 'published'
) src
ORDER BY src.phase_order ASC, src.step_order ASC;
`
	sourceStepRows, err := tx.Query(ctx, sourceStepsQ, sourceTemplateID)
	if err != nil {
		return "", nil, nil, fmt.Errorf("list source steps for clone: %w", err)
	}

	type sourceStep struct {
		oldStepID          string
		oldPhaseID         string
		stepOrder          int
		stepName           string
		description        *string
		isMandatory        bool
		requiresApproval   bool
		requiresAttachment bool
	}
	sourceSteps := make([]sourceStep, 0)
	for sourceStepRows.Next() {
		var step sourceStep
		if err := sourceStepRows.Scan(
			&step.oldStepID,
			&step.oldPhaseID,
			&step.stepOrder,
			&step.stepName,
			&step.description,
			&step.isMandatory,
			&step.requiresApproval,
			&step.requiresAttachment,
		); err != nil {
			sourceStepRows.Close()
			return "", nil, nil, fmt.Errorf("scan source step for clone: %w", err)
		}
		sourceSteps = append(sourceSteps, step)
	}
	if err := sourceStepRows.Err(); err != nil {
		sourceStepRows.Close()
		return "", nil, nil, fmt.Errorf("iterate source steps for clone: %w", err)
	}
	sourceStepRows.Close()

	const insertStepDefinitionQ = `
INSERT INTO step_definition (
  name, description, is_mandatory, requires_approval, requires_attachment
)
VALUES ($1, $2, $3, $4, $5)
RETURNING step_definition_id::text;
`
	const insertPhaseStepQ = `
INSERT INTO phase_step (
  phase_definition_id, step_definition_id, step_order
)
VALUES ($1::uuid, $2::uuid, $3)
RETURNING phase_step_id::text;
`
	stepMap := make(map[string]string)
	for _, step := range sourceSteps {
		newPhaseDefinitionID, ok := phaseDefinitionMap[step.oldPhaseID]
		if !ok {
			return "", nil, nil, fmt.Errorf("missing cloned phase mapping for %s", step.oldPhaseID)
		}

		var newStepDefinitionID string
		if err := tx.QueryRow(ctx, insertStepDefinitionQ, step.stepName, step.description, step.isMandatory, step.requiresApproval, step.requiresAttachment).Scan(&newStepDefinitionID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned step definition: %w", err)
		}
		var newPhaseStepID string
		if err := tx.QueryRow(ctx, insertPhaseStepQ, newPhaseDefinitionID, newStepDefinitionID, step.stepOrder).Scan(&newPhaseStepID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned phase step: %w", err)
		}
		stepMap[step.oldStepID] = newPhaseStepID
	}

	return clonedTemplateID, phaseMap, stepMap, nil
}
