//go:build integration

package data_access

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOnboardingTemplateStore_GetOnboardingTemplateByID_LoadsAllPhaseSteps(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "All Steps Visible",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1.1", IsMandatory: true},
					{Name: "Step 1.2", IsMandatory: true},
				},
			},
			{
				Name: "Phase 2",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 2.1", IsMandatory: true},
					{Name: "Step 2.2", IsMandatory: true},
				},
			},
			{
				Name: "Phase 3",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 3.1", IsMandatory: true},
					{Name: "Step 3.2", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	got, err := templateStore.GetOnboardingTemplateByID(ctx, created.TemplateID)
	require.NoError(t, err)
	require.Len(t, got.Phases, 3)
	for _, phase := range got.Phases {
		require.Len(t, phase.Tasks, 2, "phase %s should include all steps", phase.PhaseTemplateID)
	}
}

func TestPhaseAndStepTemplateStores_Reorder_No500Path(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseTemplateStore(pool)
	stepStore := NewStepTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Reorder Template",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1.1", IsMandatory: true},
					{Name: "Step 1.2", IsMandatory: true},
					{Name: "Step 1.3", IsMandatory: true},
				},
			},
			{
				Name: "Phase 2",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 2.1", IsMandatory: true},
				},
			},
			{
				Name: "Phase 3",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 3.1", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	err = phaseStore.ReorderPhasesInTemplate(ctx, ReorderPhasesInTemplateParams{
		TemplateID: created.TemplateID,
		PhaseTemplateIDs: []string{
			created.Phases[2].PhaseTemplateID,
			created.Phases[0].PhaseTemplateID,
			created.Phases[1].PhaseTemplateID,
		},
	})
	require.NoError(t, err)

	err = stepStore.ReorderStepsInPhase(ctx, ReorderStepsInPhaseParams{
		PhaseTemplateID: created.Phases[0].PhaseTemplateID,
		StepTemplateIDs: []string{
			created.Phases[0].Tasks[2].StepTemplateID,
			created.Phases[0].Tasks[0].StepTemplateID,
			created.Phases[0].Tasks[1].StepTemplateID,
		},
	})
	require.NoError(t, err)
}

func TestPhaseTemplateStore_PublishedMutationCreatesNewDraftVersion(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Versioned Template",
		Version:  1,
		Status:   "published",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Original Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step A", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	newName := "Edited Phase"
	updated, err := phaseStore.UpdatePhaseTemplate(ctx, UpdatePhaseTemplateParams{
		PhaseTemplateID: created.Phases[0].PhaseTemplateID,
		Name:            &newName,
	})
	require.NoError(t, err)
	require.NotEqual(t, created.Phases[0].PhaseTemplateID, updated.PhaseTemplateID)
	require.Equal(t, "Edited Phase", updated.Name)

	var templateCount int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM onboarding_template WHERE name = $1;`, created.Name).Scan(&templateCount)
	require.NoError(t, err)
	require.Equal(t, 2, templateCount)

	var originalStatus string
	err = pool.QueryRow(ctx, `SELECT status::text FROM onboarding_template WHERE template_id = $1::uuid;`, created.TemplateID).Scan(&originalStatus)
	require.NoError(t, err)
	require.Equal(t, "published", originalStatus)

	var oldPhaseName string
	err = pool.QueryRow(ctx, `
SELECT COALESCE(tp.snapshot_name, pd.name)
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE tp.template_phase_id = $1::uuid;
`, created.Phases[0].PhaseTemplateID).Scan(&oldPhaseName)
	require.NoError(t, err)
	require.Equal(t, "Original Phase", oldPhaseName)

	var newTemplateID string
	var newTemplateStatus string
	err = pool.QueryRow(ctx, `
SELECT ot.template_id::text, ot.status::text
FROM template_phase tp
JOIN onboarding_template ot ON ot.template_id = tp.template_id
WHERE tp.template_phase_id = $1::uuid;
`, updated.PhaseTemplateID).Scan(&newTemplateID, &newTemplateStatus)
	require.NoError(t, err)
	require.NotEqual(t, created.TemplateID, newTemplateID)
	require.Equal(t, "draft", newTemplateStatus)
}

func TestPhaseTemplateStore_UpdatePhaseTemplate_CanMovePhaseOrder(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Editable Phase Reorder Template",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1", IsMandatory: true},
				},
			},
			{
				Name: "Phase 2",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 2", IsMandatory: true},
				},
			},
			{
				Name: "Phase 3",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 3", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	targetOrder := 1
	updated, err := phaseStore.UpdatePhaseTemplate(ctx, UpdatePhaseTemplateParams{
		PhaseTemplateID: created.Phases[2].PhaseTemplateID,
		PhaseOrder:      &targetOrder,
	})
	require.NoError(t, err)
	require.Equal(t, targetOrder, updated.PhaseOrder)

	var phaseNames []string
	rows, err := pool.Query(ctx, `
SELECT pd.name
FROM template_phase tp
JOIN phase_definition pd ON pd.phase_definition_id = tp.phase_definition_id
WHERE template_id = $1::uuid
ORDER BY phase_order ASC;
`, created.TemplateID)
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		phaseNames = append(phaseNames, name)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []string{"Phase 3", "Phase 1", "Phase 2"}, phaseNames)
}

func TestStepTemplateStore_AddAndReuseStep_CanInsertAtMiddleOrder(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	stepStore := NewStepTemplateStore(pool)

	target, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Editable Step Insert Template",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1", IsMandatory: true},
					{Name: "Step 2", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	source, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Reusable Step Source Template",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Source Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Reusable Step", IsMandatory: true, RequiresAttachment: true},
				},
			},
		},
	})
	require.NoError(t, err)

	insertAtTwo := 2
	_, err = stepStore.AddStepToPhaseTemplate(ctx, AddStepToPhaseTemplateParams{
		PhaseTemplateID: target.Phases[0].PhaseTemplateID,
		Name:            "Inserted Step",
		StepOrder:       &insertAtTwo,
		IsMandatory:     true,
	})
	require.NoError(t, err)

	_, err = stepStore.ReuseStepToPhaseTemplate(ctx, ReuseStepToPhaseTemplateParams{
		PhaseTemplateID:      target.Phases[0].PhaseTemplateID,
		SourceStepTemplateID: source.Phases[0].Tasks[0].StepTemplateID,
		StepOrder:            &insertAtTwo,
	})
	require.NoError(t, err)

	var stepNames []string
	rows, err := pool.Query(ctx, `
SELECT sd.name
FROM phase_step ps
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE ps.phase_definition_id = (
  SELECT phase_definition_id
  FROM template_phase
  WHERE template_phase_id = $1::uuid
)
ORDER BY step_order ASC;
`, target.Phases[0].PhaseTemplateID)
	require.NoError(t, err)
	defer rows.Close()

	for rows.Next() {
		var name string
		require.NoError(t, rows.Scan(&name))
		stepNames = append(stepNames, name)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []string{"Step 1", "Reusable Step", "Inserted Step", "Step 2"}, stepNames)
}

func TestOnboardingTemplateStore_UpdateOnboardingTemplate_DraftUpdatesInPlace(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Editable Draft Template",
		Version:  1,
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	newName := "Updated Draft Template"
	newCategory := "enterprise"
	updated, err := templateStore.UpdateOnboardingTemplate(ctx, UpdateOnboardingTemplateParams{
		TemplateID: created.TemplateID,
		Name:       &newName,
		Category:   &newCategory,
	})
	require.NoError(t, err)
	require.Equal(t, created.TemplateID, updated.TemplateID)
	require.Equal(t, 1, updated.Version)
	require.Equal(t, "draft", updated.Status)
	require.Equal(t, newName, updated.Name)
	require.Equal(t, newCategory, updated.Category)
	require.Len(t, updated.Phases, 1)
	require.Len(t, updated.Phases[0].Tasks, 1)
}

func TestOnboardingTemplateStore_UpdateOnboardingTemplate_PublishedMutationCreatesNewDraftVersion(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Published Metadata Template",
		Version:  1,
		Status:   "published",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Original Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Original Step", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	newName := "Published Metadata Template v2"
	newCategory := "enterprise"
	updated, err := templateStore.UpdateOnboardingTemplate(ctx, UpdateOnboardingTemplateParams{
		TemplateID: created.TemplateID,
		Name:       &newName,
		Category:   &newCategory,
	})
	require.NoError(t, err)
	require.NotEqual(t, created.TemplateID, updated.TemplateID)
	require.Equal(t, 2, updated.Version)
	require.Equal(t, "draft", updated.Status)
	require.Equal(t, newName, updated.Name)
	require.Equal(t, newCategory, updated.Category)
	require.Len(t, updated.Phases, 1)
	require.Len(t, updated.Phases[0].Tasks, 1)
	require.Equal(t, "Original Phase", updated.Phases[0].Name)
	require.Equal(t, "Original Step", updated.Phases[0].Tasks[0].Name)

	var templateCount int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM onboarding_template WHERE template_id IN ($1::uuid, $2::uuid);`, created.TemplateID, updated.TemplateID).Scan(&templateCount)
	require.NoError(t, err)
	require.Equal(t, 2, templateCount)

	var originalName string
	var originalStatus string
	var originalCategory string
	err = pool.QueryRow(ctx, `SELECT name, status::text, category FROM onboarding_template WHERE template_id = $1::uuid;`, created.TemplateID).Scan(&originalName, &originalStatus, &originalCategory)
	require.NoError(t, err)
	require.Equal(t, "Published Metadata Template", originalName)
	require.Equal(t, "published", originalStatus)
	require.Equal(t, "general", originalCategory)
}

func TestOnboardingTemplateStore_UpdateOnboardingTemplate_PublishedNoopDoesNotClone(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Published Noop Template",
		Version:  1,
		Status:   "published",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Original Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Original Step", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	sameName := created.Name
	sameCategory := created.Category
	updated, err := templateStore.UpdateOnboardingTemplate(ctx, UpdateOnboardingTemplateParams{
		TemplateID: created.TemplateID,
		Name:       &sameName,
		Category:   &sameCategory,
	})
	require.NoError(t, err)
	require.Equal(t, created.TemplateID, updated.TemplateID)
	require.Equal(t, 1, updated.Version)
	require.Equal(t, "published", updated.Status)

	var templateCount int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM onboarding_template WHERE name = $1;`, created.Name).Scan(&templateCount)
	require.NoError(t, err)
	require.Equal(t, 1, templateCount)
}

func TestPhaseTemplateStore_ReorderPublishedTemplate_DoesNotError(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseTemplateStore(pool)

	created, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Published Reorder Template",
		Version:  1,
		Status:   "published",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1", IsMandatory: true},
				},
			},
			{
				Name: "Phase 2",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 2", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	err = phaseStore.ReorderPhasesInTemplate(ctx, ReorderPhasesInTemplateParams{
		TemplateID: created.TemplateID,
		PhaseTemplateIDs: []string{
			created.Phases[1].PhaseTemplateID,
			created.Phases[0].PhaseTemplateID,
		},
	})
	require.NoError(t, err)
}

func TestClientStore_GetClientByID_IncludesOnboardingInstanceMetadata(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	clientStore := NewClientStore(pool)
	templateStore := NewOnboardingTemplateStore(pool)

	template, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:     "Client Details Template",
		Version:  1,
		Status:   "published",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	instanceID := insertIntegrationOnboardingInstance(t, ctx, pool, clientID, template.TemplateID)

	details, err := clientStore.GetClientByID(ctx, "", clientID)
	require.NoError(t, err)
	require.NotNil(t, details.OnboardingInstanceID)
	require.NotNil(t, details.OnboardingTemplateID)
	require.NotNil(t, details.OnboardingStatus)
	require.Equal(t, instanceID, *details.OnboardingInstanceID)
	require.Equal(t, template.TemplateID, *details.OnboardingTemplateID)
	require.Equal(t, "active", *details.OnboardingStatus)
}
