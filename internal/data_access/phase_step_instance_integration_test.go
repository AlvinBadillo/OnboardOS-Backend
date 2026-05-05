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
