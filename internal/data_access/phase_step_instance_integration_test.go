//go:build integration

package data_access

import (
	"context"
	"testing"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestPhaseAndStepInstanceStores_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Integration Template",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase One",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step One", IsMandatory: true},
				},
			},
			{
				Name: "Phase Two",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step Two", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)
	require.Len(t, tpl.Phases, 2)
	require.Len(t, tpl.Phases[0].Tasks, 1)
	require.Len(t, tpl.Phases[1].Tasks, 1)

	clientID := insertIntegrationClient(t, ctx, pool)
	instanceID := insertIntegrationOnboardingInstance(t, ctx, pool, clientID, tpl.TemplateID)

	phaseStart := time.Now()
	phase, err := phaseStore.CreatePhaseInstance(ctx, CreatePhaseInstanceParams{
		InstanceID:      instanceID,
		PhaseTemplateID: tpl.Phases[0].PhaseTemplateID,
		Status:          "not_started",
	})
	require.NoError(t, err)
	t.Logf("CreatePhaseInstance duration: %s", time.Since(phaseStart))

	require.NotNil(t, phase.PhaseTemplateID)
	require.Equal(t, tpl.Phases[0].PhaseTemplateID, *phase.PhaseTemplateID)
	require.Equal(t, "Phase One", phase.Name)
	require.Equal(t, 1, phase.PhaseOrder)
	require.Equal(t, "not_started", phase.Status)

	_, err = phaseStore.CreatePhaseInstance(ctx, CreatePhaseInstanceParams{
		InstanceID:      instanceID,
		PhaseTemplateID: tpl.Phases[0].PhaseTemplateID,
		Status:          "not_started",
	})
	require.ErrorIs(t, err, models.ErrConflict)

	stepStart := time.Now()
	step, err := stepStore.CreateStepInstance(ctx, CreateStepInstanceParams{
		PhaseInstanceID: phase.PhaseInstanceID,
		StepTemplateID:  tpl.Phases[0].Tasks[0].StepTemplateID,
		Status:          "not_started",
		Responsibility:  "client",
	})
	require.NoError(t, err)
	t.Logf("CreateStepInstance duration: %s", time.Since(stepStart))

	require.Equal(t, tpl.Phases[0].Tasks[0].StepTemplateID, step.StepTemplateID)
	require.Equal(t, "Step One", step.Name)
	require.Equal(t, 1, step.StepOrder)
	require.Equal(t, "not_started", step.Status)
	require.Equal(t, "client", step.Responsibility)
	require.NotEmpty(t, step.OpenedAt)

	_, err = stepStore.CreateStepInstance(ctx, CreateStepInstanceParams{
		PhaseInstanceID: phase.PhaseInstanceID,
		StepTemplateID:  tpl.Phases[0].Tasks[0].StepTemplateID,
		Status:          "not_started",
		Responsibility:  "client",
	})
	require.ErrorIs(t, err, models.ErrConflict)

	_, err = stepStore.CreateStepInstance(ctx, CreateStepInstanceParams{
		PhaseInstanceID: phase.PhaseInstanceID,
		StepTemplateID:  tpl.Phases[1].Tasks[0].StepTemplateID,
		Status:          "not_started",
		Responsibility:  "client",
	})
	require.ErrorIs(t, err, models.ErrNotFound)
}

func TestCreateOnboardingInstanceFromTemplate_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "CreateFromTemplate Integration",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Discovery",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Kickoff", IsMandatory: true},
					{Name: "Checklist", IsMandatory: true},
				},
			},
			{
				Name: "Delivery",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Handover", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)

	start := time.Now()
	out, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	t.Logf("CreateFromTemplate duration: %s", time.Since(start))

	require.Equal(t, "active", out.Status)
	require.Len(t, out.Phases, 2)
	require.Len(t, out.Phases[0].Steps, 2)
	require.Len(t, out.Phases[1].Steps, 1)
	require.Equal(t, "in_progress", out.Phases[0].Status)
	require.Equal(t, "not_started", out.Phases[0].Steps[0].Status)
}

func TestStepTemplateDescriptionAndStepInstanceNotes_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepTemplateStore := NewStepTemplateStore(pool)
	stepStore := NewStepInstanceStore(pool)

	description := "Collect the signed implementation worksheet before setup begins."
	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Description Snapshot Integration",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Discovery",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Worksheet received",
				Description: &description,
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)
	require.NotNil(t, tpl.Phases[0].Tasks[0].Description)
	require.Equal(t, description, *tpl.Phases[0].Tasks[0].Description)

	listed, err := stepTemplateStore.ListStepTemplates(ctx)
	require.NoError(t, err)
	var listedStep *models.StepTemplateCatalogItem
	for i := range listed {
		if listed[i].StepTemplateID == tpl.Phases[0].Tasks[0].StepTemplateID {
			listedStep = &listed[i]
			break
		}
	}
	require.NotNil(t, listedStep)
	require.NotNil(t, listedStep.Description)
	require.Equal(t, description, *listedStep.Description)

	gotTemplate, err := stepTemplateStore.GetStepTemplateByID(ctx, tpl.Phases[0].Tasks[0].StepTemplateID)
	require.NoError(t, err)
	require.NotNil(t, gotTemplate.Description)
	require.Equal(t, description, *gotTemplate.Description)

	clientID := insertIntegrationClient(t, ctx, pool)
	created, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, created.Phases, 1)
	require.Len(t, created.Phases[0].Steps, 1)

	step := created.Phases[0].Steps[0]
	require.NotNil(t, step.Description)
	require.Equal(t, description, *step.Description)
	require.Nil(t, step.Notes)

	updatedDescription := "Changed template instructions after onboarding was created."
	_, err = stepTemplateStore.UpdateStepTemplate(ctx, UpdateStepTemplateParams{
		StepTemplateID: tpl.Phases[0].Tasks[0].StepTemplateID,
		Description:    &updatedDescription,
		DescriptionSet: true,
	})
	require.NoError(t, err)

	notes := "Customer sent worksheet on May 6."
	updatedStep, err := stepStore.UpdateStepNotes(ctx, UpdateStepNotesParams{
		StepInstanceID: step.StepInstanceID,
		Notes:          &notes,
	})
	require.NoError(t, err)
	require.NotNil(t, updatedStep.Description)
	require.Equal(t, description, *updatedStep.Description)
	require.NotNil(t, updatedStep.Notes)
	require.Equal(t, notes, *updatedStep.Notes)

	reloaded, err := instanceStore.GetInstance(ctx, "", created.InstanceID)
	require.NoError(t, err)
	reloadedStep := reloaded.Phases[0].Steps[0]
	require.NotNil(t, reloadedStep.Description)
	require.Equal(t, description, *reloadedStep.Description)
	require.NotNil(t, reloadedStep.Notes)
	require.Equal(t, notes, *reloadedStep.Notes)

	statusResult, err := stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID:   step.StepInstanceID,
		NewStatus:        "in_progress",
		CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "in_progress", statusResult.StepInstance.Status)
	require.Equal(t, description, *statusResult.StepInstance.Description)
	require.Equal(t, notes, *statusResult.StepInstance.Notes)
}

func TestStepInstanceStore_CreateClientStep_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	phaseStore := NewPhaseInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Client Step Template",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Base Phase",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Base Task", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	instanceID := insertIntegrationOnboardingInstance(t, ctx, pool, clientID, tpl.TemplateID)

	customPhase, err := phaseStore.CreateClientPhase(ctx, CreateClientPhaseParams{
		InstanceID:       instanceID,
		Name:             "Custom Client Phase",
		SequencePosition: 1,
	})
	require.NoError(t, err)
	require.True(t, customPhase.IsClientSpecific)

	step, err := stepStore.CreateClientStep(ctx, CreateClientStepParams{
		PhaseInstanceID: customPhase.PhaseInstanceID,
		Name:            "Collect signed NDA",
		Status:          "not_started",
		Responsibility:  "client",
	})
	require.NoError(t, err)
	require.Equal(t, "", step.StepTemplateID)
	require.Equal(t, "Collect signed NDA", step.Name)
	require.Equal(t, 1, step.StepOrder)
	require.Equal(t, "not_started", step.Status)
	require.Equal(t, "client", step.Responsibility)
}

func insertIntegrationClient(t *testing.T, ctx context.Context, pool *pgxpool.Pool) string {
	t.Helper()

	const q = `
INSERT INTO client (
  name,
  business_email,
  primary_contact_name,
  primary_contact_email,
  phone_number,
  country_region,
  status
)
VALUES (
  'Integration Client',
  'integration-client@example.com',
  'Primary Contact',
  'primary@example.com',
  '+1 787 555 1212',
  'PR',
  'draft'
)
RETURNING client_id::text;
`
	var clientID string
	err := pool.QueryRow(ctx, q).Scan(&clientID)
	require.NoError(t, err)
	return clientID
}

func insertIntegrationOnboardingInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, clientID, templateID string) string {
	t.Helper()

	const q = `
INSERT INTO onboarding_instance (client_id, template_id, status, start_date)
VALUES ($1::uuid, $2::uuid, 'active', now())
RETURNING instance_id::text;
`
	var instanceID string
	err := pool.QueryRow(ctx, q, clientID, templateID).Scan(&instanceID)
	require.NoError(t, err)
	return instanceID
}
