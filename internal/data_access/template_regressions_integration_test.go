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
	err = pool.QueryRow(ctx, `SELECT name FROM phase_template WHERE phase_template_id = $1::uuid;`, created.Phases[0].PhaseTemplateID).Scan(&oldPhaseName)
	require.NoError(t, err)
	require.Equal(t, "Original Phase", oldPhaseName)

	var newTemplateID string
	var newTemplateStatus string
	err = pool.QueryRow(ctx, `
SELECT ot.template_id::text, ot.status::text
FROM phase_template pt
JOIN onboarding_template ot ON ot.template_id = pt.template_id
WHERE pt.phase_template_id = $1::uuid;
`, updated.PhaseTemplateID).Scan(&newTemplateID, &newTemplateStatus)
	require.NoError(t, err)
	require.NotEqual(t, created.TemplateID, newTemplateID)
	require.Equal(t, "draft", newTemplateStatus)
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
