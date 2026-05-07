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

func buildSinglePhaseTwoStepInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (phaseID, step1ID, step2ID string) {
	t.Helper()

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Single Phase Two Step Template",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase One",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Task One", IsMandatory: true},
					{Name: "Task Two", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, inst.Phases, 1)
	require.Len(t, inst.Phases[0].Steps, 2)

	return inst.Phases[0].PhaseInstanceID, inst.Phases[0].Steps[0].StepInstanceID, inst.Phases[0].Steps[1].StepInstanceID
}

func listBlockerAuditActions(t *testing.T, ctx context.Context, pool *pgxpool.Pool, blockerID string) []string {
	t.Helper()

	rows, err := pool.Query(ctx, `
SELECT action
FROM step_blocker_audit
WHERE blocker_id = $1::uuid
ORDER BY changed_at ASC
`, blockerID)
	require.NoError(t, err)
	defer rows.Close()

	var actions []string
	for rows.Next() {
		var action string
		require.NoError(t, rows.Scan(&action))
		actions = append(actions, action)
	}
	require.NoError(t, rows.Err())
	return actions
}

func TestStepInstanceStore_CreateStepBlocker_BlocksOnlyAffectedStep_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "blocker-create-actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, step1ID, step2ID := buildSinglePhaseTwoStepInstance(t, ctx, pool)

	description := "Waiting for client document"
	blocker, err := store.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  step1ID,
		Title:           "Missing client input",
		Description:     &description,
		CreatedByUserID: actor,
	})
	require.NoError(t, err)
	require.Equal(t, "open", blocker.Status)
	require.Equal(t, step1ID, blocker.StepInstanceID)
	require.Equal(t, "blocked", getStepStatus(t, ctx, pool, step1ID))
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step2ID))

	actions := listBlockerAuditActions(t, ctx, pool, blocker.BlockerID)
	require.Equal(t, []string{"created"}, actions)
	require.Equal(t, 1, countStepStatusAudits(t, ctx, pool, step1ID))
	require.Equal(t, 0, countStepStatusAudits(t, ctx, pool, step2ID))

	updated, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID:   step2ID,
		NewStatus:        "in_progress",
		ChangedByUserID:  actor,
		CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "in_progress", updated.StepInstance.Status)
}

func TestStepInstanceStore_UpdateStepBlockerStatus_ResolveThenReopen_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "blocker-update-actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, step1ID, step2ID := buildSinglePhaseTwoStepInstance(t, ctx, pool)

	blocker, err := store.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  step1ID,
		Title:           "Vendor dependency",
		CreatedByUserID: actor,
	})
	require.NoError(t, err)
	require.Equal(t, "blocked", getStepStatus(t, ctx, pool, step1ID))
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step2ID))

	resolutionNotes := "Vendor delivered dependency"
	resolved, err := store.UpdateStepBlockerStatus(ctx, UpdateStepBlockerStatusParams{
		BlockerID:       blocker.BlockerID,
		NewStatus:       "resolved",
		ResolutionNotes: &resolutionNotes,
		ChangedByUserID: actor,
	})
	require.NoError(t, err)
	require.Equal(t, "resolved", resolved.Status)
	require.NotNil(t, resolved.ResolvedAt)
	require.NotNil(t, resolved.ResolutionNotes)
	require.Equal(t, resolutionNotes, *resolved.ResolutionNotes)
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step1ID))
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step2ID))

	reopenReason := "Issue recurred"
	reopened, err := store.UpdateStepBlockerStatus(ctx, UpdateStepBlockerStatusParams{
		BlockerID:       blocker.BlockerID,
		NewStatus:       "open",
		Reason:          &reopenReason,
		ChangedByUserID: actor,
	})
	require.NoError(t, err)
	require.Equal(t, "open", reopened.Status)
	require.Nil(t, reopened.ResolutionNotes)
	require.Nil(t, reopened.ResolvedAt)
	require.Equal(t, "blocked", getStepStatus(t, ctx, pool, step1ID))
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step2ID))

	actions := listBlockerAuditActions(t, ctx, pool, blocker.BlockerID)
	require.Equal(t, []string{"created", "closed", "reopened"}, actions)
}

func TestStepInstanceStore_UpdateStepBlockerStatus_ResolveWithSiblingBlockerKeepsStepBlocked_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "blocker-multi-actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, step1ID, step2ID := buildSinglePhaseTwoStepInstance(t, ctx, pool)

	first, err := store.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  step1ID,
		Title:           "Dependency A",
		CreatedByUserID: actor,
	})
	require.NoError(t, err)

	second, err := store.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  step1ID,
		Title:           "Dependency B",
		CreatedByUserID: actor,
	})
	require.NoError(t, err)
	require.NotEqual(t, first.BlockerID, second.BlockerID)

	notes := "Dependency A done"
	_, err = store.UpdateStepBlockerStatus(ctx, UpdateStepBlockerStatusParams{
		BlockerID:       first.BlockerID,
		NewStatus:       "resolved",
		ResolutionNotes: &notes,
		ChangedByUserID: actor,
	})
	require.NoError(t, err)

	// Second blocker is still active, so the affected step remains blocked.
	require.Equal(t, "blocked", getStepStatus(t, ctx, pool, step1ID))
	require.Equal(t, "not_started", getStepStatus(t, ctx, pool, step2ID))
}

func TestStepInstanceStore_UpdateStepBlockerStatus_ResolveRequiresNotes_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "blocker-validation-actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, step1ID, _ := buildSinglePhaseTwoStepInstance(t, ctx, pool)

	blocker, err := store.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  step1ID,
		Title:           "Needs final sign-off",
		CreatedByUserID: actor,
	})
	require.NoError(t, err)

	_, err = store.UpdateStepBlockerStatus(ctx, UpdateStepBlockerStatusParams{
		BlockerID:       blocker.BlockerID,
		NewStatus:       "resolved",
		ResolutionNotes: nil,
		ChangedByUserID: actor,
	})
	require.ErrorIs(t, err, models.ErrValidation)
}
