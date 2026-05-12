package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OnboardingTemplateStore struct {
	DB *pgxpool.Pool
}

func NewOnboardingTemplateStore(db *pgxpool.Pool) *OnboardingTemplateStore {
	return &OnboardingTemplateStore{DB: db}
}

type CreateOnboardingTemplateTaskParams struct {
	Name                   string
	Description            *string
	IsMandatory            bool
	RequiresApproval       bool
	RequiresAttachment     bool
	SourceStepDefinitionID string
}

type CreateOnboardingTemplatePhaseParams struct {
	Name                    string
	Description             *string
	Tasks                   []CreateOnboardingTemplateTaskParams
	SourcePhaseDefinitionID string
}

type CreateOnboardingTemplateParams struct {
	Name     string
	Version  int
	Status   string
	Category string
	Phases   []CreateOnboardingTemplatePhaseParams
}

type UpdateOnboardingTemplateParams struct {
	TemplateID string
	Name       *string
	Category   *string
}

func (s *OnboardingTemplateStore) CanManageOnboardingTemplates(ctx context.Context, userID string) (bool, error) {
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
		return false, fmt.Errorf("onboarding template role check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingTemplateStore) ExistsOnboardingTemplateNameCI(ctx context.Context, name string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_template
  WHERE lower(name) = lower($1)
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(name)).Scan(&ok); err != nil {
		return false, fmt.Errorf("onboarding template name exists check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingTemplateStore) CreateOnboardingTemplate(ctx context.Context, p CreateOnboardingTemplateParams) (models.OnboardingTemplate, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const insertOnboardingTemplateQ = `
INSERT INTO onboarding_template (name, version, status, category)
VALUES ($1, $2, $3, $4)
RETURNING template_id::text, name, version, status::text, category, created_at;
`

	var out models.OnboardingTemplate
	status := strings.TrimSpace(p.Status)
	if status == "" {
		status = "draft"
	}
	category := strings.TrimSpace(p.Category)
	if category == "" {
		category = "general"
	}

	if err := tx.QueryRow(ctx, insertOnboardingTemplateQ, p.Name, p.Version, status, category).Scan(&out.TemplateID, &out.Name, &out.Version, &out.Status, &out.Category, &out.CreatedAt); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return models.OnboardingTemplate{}, models.ErrConflict
		}
		return models.OnboardingTemplate{}, fmt.Errorf("insert onboarding template: %w", err)
	}

	out.Phases = make([]models.OnboardingTemplatePhase, 0, len(p.Phases))
	for i, phase := range p.Phases {
		phaseOrder := i + 1
		createdPhase, err := insertPhasePlacementWithTasksTx(ctx, tx, out.TemplateID, phase.Name, phase.Description, &phaseOrder, phase.Tasks, phase.SourcePhaseDefinitionID)
		if err != nil {
			return models.OnboardingTemplate{}, err
		}
		out.Phases = append(out.Phases, createdPhase)
	}

	if status == "published" {
		if err := captureTemplateSnapshotsTx(ctx, tx, out.TemplateID); err != nil {
			return models.OnboardingTemplate{}, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("commit tx: %w", err)
	}

	return out, nil
}

func (s *OnboardingTemplateStore) ListOnboardingTemplates(ctx context.Context, search string, limit int, offset int) ([]models.OnboardingTemplate, error) {
	const q = `
SELECT template_id::text, name, version, status::text, category, created_at
FROM onboarding_template
WHERE ($1 = '' OR lower(name) LIKE '%' || lower($1) || '%')
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;
`
	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(search), limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list onboarding templates: %w", err)
	}
	defer rows.Close()

	out := make([]models.OnboardingTemplate, 0)
	for rows.Next() {
		var tmpl models.OnboardingTemplate
		if err := rows.Scan(&tmpl.TemplateID, &tmpl.Name, &tmpl.Version, &tmpl.Status, &tmpl.Category, &tmpl.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan onboarding template list row: %w", err)
		}
		tmpl.Phases = []models.OnboardingTemplatePhase{}
		out = append(out, tmpl)
	}
	return out, rows.Err()
}

func (s *OnboardingTemplateStore) GetOnboardingTemplateByID(ctx context.Context, templateID string) (models.OnboardingTemplate, error) {
	const templateQ = `
SELECT template_id::text, name, version, status::text, category, created_at
FROM onboarding_template
WHERE template_id = $1::uuid;
`
	var tmpl models.OnboardingTemplate
	if err := s.DB.QueryRow(ctx, templateQ, templateID).Scan(&tmpl.TemplateID, &tmpl.Name, &tmpl.Version, &tmpl.Status, &tmpl.Category, &tmpl.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnboardingTemplate{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplate{}, models.ErrValidation
		}
		return models.OnboardingTemplate{}, fmt.Errorf("get onboarding template: %w", err)
	}

	const phaseQ = `
SELECT
  tp.template_phase_id::text,
  tp.phase_definition_id::text,
  tp.phase_order,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_name, pd.name) ELSE pd.name END AS name,
  CASE WHEN ot.status = 'published' THEN COALESCE(tp.snapshot_description, pd.description) ELSE pd.description END AS description
FROM template_phase tp
JOIN onboarding_template ot ON ot.template_id = tp.template_id
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_id = $1::uuid
ORDER BY tp.phase_order ASC;
`
	phaseRows, err := s.DB.Query(ctx, phaseQ, templateID)
	if err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("list phase templates for onboarding template: %w", err)
	}
	defer phaseRows.Close()

	phases := make([]models.OnboardingTemplatePhase, 0)
	phaseIDs := make([]string, 0)
	phaseIndexByID := make(map[string]int)
	for phaseRows.Next() {
		var phase models.OnboardingTemplatePhase
		if err := phaseRows.Scan(&phase.TemplatePhaseID, &phase.PhaseDefinitionID, &phase.PhaseOrder, &phase.Name, &phase.Description); err != nil {
			return models.OnboardingTemplate{}, fmt.Errorf("scan phase template row: %w", err)
		}
		phase.PhaseTemplateID = phase.TemplatePhaseID
		phase.Tasks = []models.OnboardingTemplateStep{}
		phases = append(phases, phase)
		phaseIDs = append(phaseIDs, phase.TemplatePhaseID)
		phaseIndexByID[phase.TemplatePhaseID] = len(phases) - 1
	}
	if err := phaseRows.Err(); err != nil {
		return models.OnboardingTemplate{}, err
	}

	draftStepQ := `
SELECT
  $1::uuid::text AS template_phase_id,
  ps.phase_step_id::text,
  ps.step_definition_id::text,
  ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment
FROM template_phase tp
JOIN phase_step ps ON ps.phase_definition_id = tp.phase_definition_id
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE tp.template_phase_id = $1::uuid
ORDER BY ps.step_order ASC;
`
	publishedStepQ := `
SELECT
  template_phase_id::text,
  COALESCE(phase_step_id::text, template_phase_step_snapshot_id::text) AS phase_step_id,
  COALESCE(step_definition_id::text, '') AS step_definition_id,
  step_order,
  name,
  description,
  is_mandatory,
  requires_approval,
  requires_attachment
FROM template_phase_step_snapshot
WHERE template_phase_id = $1::uuid
ORDER BY step_order ASC;
`
	stepQ := draftStepQ
	if tmpl.Status == "published" {
		stepQ = publishedStepQ
	}
	for _, phaseID := range phaseIDs {
		stepRows, err := s.DB.Query(ctx, stepQ, phaseID)
		if err != nil {
			return models.OnboardingTemplate{}, fmt.Errorf("list step templates for phase: %w", err)
		}

		for stepRows.Next() {
			var phaseTemplateID string
			var step models.OnboardingTemplateStep
			if err := stepRows.Scan(
				&phaseTemplateID,
				&step.PhaseStepID,
				&step.StepDefinitionID,
				&step.StepOrder,
				&step.Name,
				&step.Description,
				&step.IsMandatory,
				&step.RequiresApproval,
				&step.RequiresAttachment,
			); err != nil {
				stepRows.Close()
				return models.OnboardingTemplate{}, fmt.Errorf("scan step template row: %w", err)
			}
			step.StepTemplateID = step.PhaseStepID
			if idx, ok := phaseIndexByID[phaseTemplateID]; ok {
				phases[idx].Tasks = append(phases[idx].Tasks, step)
			}
		}
		if err := stepRows.Err(); err != nil {
			stepRows.Close()
			return models.OnboardingTemplate{}, err
		}
		stepRows.Close()
	}

	tmpl.Phases = phases
	return tmpl, nil
}

func onboardingTemplateNameExistsExceptTx(ctx context.Context, tx pgx.Tx, name string, excludeTemplateID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM onboarding_template
  WHERE lower(name) = lower($1)
    AND template_id <> $2::uuid
);
`
	var ok bool
	if err := tx.QueryRow(ctx, q, strings.TrimSpace(name), excludeTemplateID).Scan(&ok); err != nil {
		if pgErr, exists := err.(*pgconn.PgError); exists && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("onboarding template name exists check: %w", err)
	}
	return ok, nil
}

func (s *OnboardingTemplateStore) UpdateOnboardingTemplate(ctx context.Context, p UpdateOnboardingTemplateParams) (models.OnboardingTemplate, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	const currentTemplateQ = `
SELECT name, category
FROM onboarding_template
WHERE template_id = $1::uuid
FOR UPDATE;
`
	var currentName string
	var currentCategory string
	if err := tx.QueryRow(ctx, currentTemplateQ, p.TemplateID).Scan(&currentName, &currentCategory); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnboardingTemplate{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.OnboardingTemplate{}, models.ErrValidation
		}
		return models.OnboardingTemplate{}, fmt.Errorf("get onboarding template for update: %w", err)
	}

	targetName := currentName
	if p.Name != nil {
		targetName = strings.TrimSpace(*p.Name)
	}

	targetCategory := currentCategory
	if p.Category != nil {
		targetCategory = strings.TrimSpace(*p.Category)
		if targetCategory == "" {
			targetCategory = "general"
		}
	}

	if strings.EqualFold(targetName, currentName) && targetCategory == currentCategory {
		if err := tx.Commit(ctx); err != nil {
			return models.OnboardingTemplate{}, fmt.Errorf("commit tx: %w", err)
		}
		return s.GetOnboardingTemplateByID(ctx, p.TemplateID)
	}

	editableTemplate, err := ensureEditableTemplateByTemplateIDTx(ctx, tx, p.TemplateID)
	if err != nil {
		return models.OnboardingTemplate{}, err
	}

	if p.Name != nil && !strings.EqualFold(targetName, currentName) {
		exists, err := onboardingTemplateNameExistsExceptTx(ctx, tx, targetName, editableTemplate.TemplateID)
		if err != nil {
			return models.OnboardingTemplate{}, err
		}
		if exists {
			return models.OnboardingTemplate{}, models.ErrConflict
		}
	}

	const updateQ = `
UPDATE onboarding_template
SET name = $2, category = $3
WHERE template_id = $1::uuid
RETURNING template_id::text;
`
	var updatedTemplateID string
	if err := tx.QueryRow(ctx, updateQ, editableTemplate.TemplateID, targetName, targetCategory).Scan(&updatedTemplateID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnboardingTemplate{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok {
			switch pgErr.Code {
			case "22P02", "23514", "23502":
				return models.OnboardingTemplate{}, models.ErrValidation
			}
		}
		return models.OnboardingTemplate{}, fmt.Errorf("update onboarding template: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("commit tx: %w", err)
	}

	return s.GetOnboardingTemplateByID(ctx, updatedTemplateID)
}

func (s *OnboardingTemplateStore) PublishOnboardingTemplate(ctx context.Context, templateID string) (models.OnboardingTemplate, error) {
	tx, err := s.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	if err := captureTemplateSnapshotsTx(ctx, tx, strings.TrimSpace(templateID)); err != nil {
		return models.OnboardingTemplate{}, err
	}

	const q = `
UPDATE onboarding_template
SET status = 'published'
WHERE template_id = $1::uuid
RETURNING template_id::text, name, version, status::text, category, created_at;
`

	var tmpl models.OnboardingTemplate
	if err := tx.QueryRow(ctx, q, strings.TrimSpace(templateID)).Scan(
		&tmpl.TemplateID,
		&tmpl.Name,
		&tmpl.Version,
		&tmpl.Status,
		&tmpl.Category,
		&tmpl.CreatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.OnboardingTemplate{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok {
			switch pgErr.Code {
			case "22P02", "23514", "23502":
				return models.OnboardingTemplate{}, models.ErrValidation
			}
		}
		return models.OnboardingTemplate{}, fmt.Errorf("publish onboarding template: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return models.OnboardingTemplate{}, fmt.Errorf("commit tx: %w", err)
	}
	return s.GetOnboardingTemplateByID(ctx, tmpl.TemplateID)
}

func captureTemplateSnapshotsTx(ctx context.Context, tx pgx.Tx, templateID string) error {
	const phaseSnapshotQ = `
UPDATE template_phase tp
SET snapshot_name = pd.name,
    snapshot_description = pd.description,
    snapshot_captured_at = now()
FROM phase_definition pd
WHERE tp.phase_definition_id = pd.phase_definition_id
  AND tp.template_id = $1::uuid;
`
	if _, err := tx.Exec(ctx, phaseSnapshotQ, templateID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return models.ErrValidation
		}
		return fmt.Errorf("capture phase snapshots: %w", err)
	}

	const clearStepSnapshotsQ = `
DELETE FROM template_phase_step_snapshot
WHERE template_phase_id IN (
  SELECT template_phase_id
  FROM template_phase
  WHERE template_id = $1::uuid
);
`
	if _, err := tx.Exec(ctx, clearStepSnapshotsQ, templateID); err != nil {
		return fmt.Errorf("clear step snapshots: %w", err)
	}

	const insertStepSnapshotsQ = `
INSERT INTO template_phase_step_snapshot (
  template_phase_id,
  phase_step_id,
  step_definition_id,
  step_order,
  name,
  description,
  is_mandatory,
  requires_approval,
  requires_attachment
)
SELECT
  tp.template_phase_id,
  ps.phase_step_id,
  sd.step_definition_id,
  ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment
FROM template_phase tp
JOIN phase_step ps ON ps.phase_definition_id = tp.phase_definition_id
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE tp.template_id = $1::uuid
ORDER BY tp.phase_order ASC, ps.step_order ASC;
`
	if _, err := tx.Exec(ctx, insertStepSnapshotsQ, templateID); err != nil {
		return fmt.Errorf("insert step snapshots: %w", err)
	}
	return nil
}
