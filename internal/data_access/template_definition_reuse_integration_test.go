//go:build integration

package data_access

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestTemplateDefinitionReuseDoesNotCloneDefinitions_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseTemplateStore(pool)
	stepStore := NewStepTemplateStore(pool)

	source, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Reusable Source",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Reusable Phase",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:               "Reusable Step",
				IsMandatory:        true,
				RequiresAttachment: true,
			}},
		}},
	})
	require.NoError(t, err)

	target, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Reuse Target",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Target Phase",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Target Step",
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)

	var phaseDefinitionsBefore int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM phase_definition`).Scan(&phaseDefinitionsBefore))
	reusedPhase, err := phaseStore.ReusePhaseToOnboardingTemplate(ctx, ReusePhaseToOnboardingTemplateParams{
		TemplateID:              target.TemplateID,
		SourcePhaseDefinitionID: source.Phases[0].PhaseDefinitionID,
		PhaseOrder:              intPtr(1),
	})
	require.NoError(t, err)
	require.NotEqual(t, source.Phases[0].PhaseTemplateID, reusedPhase.PhaseTemplateID)
	require.Equal(t, source.Phases[0].PhaseDefinitionID, reusedPhase.PhaseDefinitionID)

	var phaseDefinitionsAfter int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM phase_definition`).Scan(&phaseDefinitionsAfter))
	require.Equal(t, phaseDefinitionsBefore, phaseDefinitionsAfter)

	phaseOrder := map[string]int{}
	rows, err := pool.Query(ctx, `SELECT phase_definition_id::text, phase_order FROM template_phase WHERE template_id = $1::uuid`, target.TemplateID)
	require.NoError(t, err)
	for rows.Next() {
		var phaseDefinitionID string
		var order int
		require.NoError(t, rows.Scan(&phaseDefinitionID, &order))
		phaseOrder[phaseDefinitionID] = order
	}
	rows.Close()
	require.Equal(t, 1, phaseOrder[source.Phases[0].PhaseDefinitionID])
	require.Equal(t, 2, phaseOrder[target.Phases[0].PhaseDefinitionID])

	var stepDefinitionsBefore int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM step_definition`).Scan(&stepDefinitionsBefore))
	reusedStep, err := stepStore.ReuseStepToPhaseTemplate(ctx, ReuseStepToPhaseTemplateParams{
		PhaseTemplateID:        target.Phases[0].PhaseTemplateID,
		SourceStepDefinitionID: source.Phases[0].Tasks[0].StepDefinitionID,
		StepOrder:              intPtr(1),
	})
	require.NoError(t, err)
	require.NotEqual(t, source.Phases[0].Tasks[0].StepTemplateID, reusedStep.StepTemplateID)
	require.Equal(t, source.Phases[0].Tasks[0].StepDefinitionID, reusedStep.StepDefinitionID)

	var stepDefinitionsAfter int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM step_definition`).Scan(&stepDefinitionsAfter))
	require.Equal(t, stepDefinitionsBefore, stepDefinitionsAfter)

	err = phaseStore.ReorderPhasesInTemplate(ctx, ReorderPhasesInTemplateParams{
		TemplateID:       target.TemplateID,
		PhaseTemplateIDs: []string{target.Phases[0].PhaseTemplateID, reusedPhase.PhaseTemplateID},
	})
	require.NoError(t, err)
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM phase_definition`).Scan(&phaseDefinitionsAfter))
	require.Equal(t, phaseDefinitionsBefore, phaseDefinitionsAfter)

	err = stepStore.DeleteStepTemplate(ctx, reusedStep.StepTemplateID)
	require.NoError(t, err)
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM step_definition`).Scan(&stepDefinitionsAfter))
	require.Equal(t, stepDefinitionsBefore, stepDefinitionsAfter)
}

func TestPublishedTemplateSnapshotsAreStableForInstanceCreation_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	template, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Snapshot Stable",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Published Phase",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Published Step",
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)

	_, err = pool.Exec(ctx, `UPDATE phase_definition SET name = 'Edited Live Phase' WHERE phase_definition_id = $1::uuid`, template.Phases[0].PhaseDefinitionID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE step_definition SET name = 'Edited Live Step' WHERE step_definition_id = $1::uuid`, template.Phases[0].Tasks[0].StepDefinitionID)
	require.NoError(t, err)

	published, err := templateStore.GetOnboardingTemplateByID(ctx, template.TemplateID)
	require.NoError(t, err)
	require.Equal(t, "Published Phase", published.Phases[0].Name)
	require.Equal(t, "Published Step", published.Phases[0].Tasks[0].Name)

	clientID := insertIntegrationClient(t, ctx, pool)
	instance, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     template.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Equal(t, "Published Phase", instance.Phases[0].Name)
	require.Equal(t, "Published Step", instance.Phases[0].Steps[0].Name)
}

func intPtr(value int) *int {
	return &value
}
