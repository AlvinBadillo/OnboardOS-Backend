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
FROM phase_template
WHERE phase_template_id = $1::uuid;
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
SELECT st.phase_template_id::text, pt.template_id::text
FROM step_template st
JOIN phase_template pt ON pt.phase_template_id = st.phase_template_id
WHERE st.step_template_id = $1::uuid;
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
	nextVersion := sourceVersion + 1
	for {
		err := tx.QueryRow(ctx, insertTemplateQ, name, nextVersion, category).Scan(&clonedTemplateID)
		if err == nil {
			break
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			nextVersion++
			continue
		}
		return "", nil, nil, fmt.Errorf("insert cloned onboarding template: %w", err)
	}

	const sourcePhasesQ = `
SELECT phase_template_id::text, phase_order, name, description
FROM phase_template
WHERE template_id = $1::uuid
ORDER BY phase_order ASC;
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

	const insertPhaseQ = `
INSERT INTO phase_template (template_id, phase_order, name, description)
VALUES ($1::uuid, $2, $3, $4)
RETURNING phase_template_id::text;
`
	phaseMap := make(map[string]string)
	for _, phase := range sourcePhases {
		var newPhaseID string
		if err := tx.QueryRow(ctx, insertPhaseQ, clonedTemplateID, phase.phaseOrder, phase.phaseName, phase.description).Scan(&newPhaseID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned phase template: %w", err)
		}
		phaseMap[phase.oldPhaseID] = newPhaseID
	}

	const sourceStepsQ = `
SELECT
  st.step_template_id::text,
  st.phase_template_id::text,
  st.step_order,
  st.name,
  st.description,
  st.is_mandatory,
  st.requires_approval,
  st.requires_attachment
FROM step_template st
JOIN phase_template pt ON pt.phase_template_id = st.phase_template_id
WHERE pt.template_id = $1::uuid
ORDER BY pt.phase_order ASC, st.step_order ASC;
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

	const insertStepQ = `
INSERT INTO step_template (
  phase_template_id, step_order, name, description,
  is_mandatory, requires_approval, requires_attachment
)
VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
RETURNING step_template_id::text;
`
	stepMap := make(map[string]string)
	for _, step := range sourceSteps {
		newPhaseID, ok := phaseMap[step.oldPhaseID]
		if !ok {
			return "", nil, nil, fmt.Errorf("missing cloned phase mapping for %s", step.oldPhaseID)
		}

		var newStepID string
		if err := tx.QueryRow(
			ctx,
			insertStepQ,
			newPhaseID,
			step.stepOrder,
			step.stepName,
			step.description,
			step.isMandatory,
			step.requiresApproval,
			step.requiresAttachment,
		).Scan(&newStepID); err != nil {
			return "", nil, nil, fmt.Errorf("insert cloned step template: %w", err)
		}
		stepMap[step.oldStepID] = newStepID
	}

	return clonedTemplateID, phaseMap, stepMap, nil
}
