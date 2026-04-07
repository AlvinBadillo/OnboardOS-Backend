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

func buildTwoPhaseInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (instanceID, phase1ID, phase2ID, step1ID, step2ID string) {
	t.Helper()
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Two Phase Template",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{
			{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Task One", IsMandatory: true}}},
			{Name: "Phase Two", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Task Two", IsMandatory: true}}},
		},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active",
		StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, inst.Phases, 2)
	return inst.InstanceID,
		inst.Phases[0].PhaseInstanceID,
		inst.Phases[1].PhaseInstanceID,
		inst.Phases[0].Steps[0].StepInstanceID,
		inst.Phases[1].Steps[0].StepInstanceID
}

func getStepStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, stepID string) string {
	t.Helper()
	var s string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status::text FROM step_instance WHERE step_instance_id = $1::uuid`, stepID).Scan(&s))
	return s
}

func getPhaseStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phaseID string) string {
	t.Helper()
	var s string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status::text FROM phase_instance WHERE phase_instance_id = $1::uuid`, phaseID).Scan(&s))
	return s
}

func getInstanceStatus(t *testing.T, ctx context.Context, pool *pgxpool.Pool, instanceID string) string {
	t.Helper()
	var s string
	require.NoError(t, pool.QueryRow(ctx, `SELECT status::text FROM onboarding_instance WHERE instance_id = $1::uuid`, instanceID).Scan(&s))
	return s
}

func getPhaseCompletedAt(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phaseID string) *time.Time {
	t.Helper()
	var ts *time.Time
	require.NoError(t, pool.QueryRow(ctx, `SELECT completed_at FROM phase_instance WHERE phase_instance_id = $1::uuid`, phaseID).Scan(&ts))
	return ts
}

func getPhaseCompletedBy(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phaseID string) *string {
	t.Helper()
	var userID *string
	require.NoError(t, pool.QueryRow(ctx, `SELECT completed_by_user_id::text FROM phase_instance WHERE phase_instance_id = $1::uuid`, phaseID).Scan(&userID))
	return userID
}

func countStepStatusAudits(t *testing.T, ctx context.Context, pool *pgxpool.Pool, stepID string) int {
	t.Helper()
	var c int
	require.NoError(t, pool.QueryRow(ctx, `SELECT count(*) FROM step_status_change_audit WHERE step_instance_id = $1::uuid`, stepID).Scan(&c))
	return c
}

func TestStepInstanceStore_UpdateStepStatus_BasicTransition_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "in_progress",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "in_progress", result.StepInstance.Status)
	require.False(t, result.PhaseAutoCompleted)
	require.False(t, result.PhaseReopened)
	require.False(t, result.NextPhaseActivated)
	require.Nil(t, result.StepInstance.ClosedAt)
	require.NotNil(t, result.StepInstance.StartedAt, "started_at must be set on transition to in_progress")
	require.NotNil(t, result.StepInstance.DurationSeconds, "duration_seconds must be computed when started_at is set")
}

func TestStepInstanceStore_UpdateStepStatus_StartedAtPreservedThroughCompletion_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	r1, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "in_progress",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.NotNil(t, r1.StepInstance.StartedAt)
	startedAt := *r1.StepInstance.StartedAt

	r2, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.NotNil(t, r2.StepInstance.StartedAt, "started_at must persist after completion")
	require.Equal(t, startedAt.Unix(), r2.StepInstance.StartedAt.Unix(), "started_at must not change on completion")
	require.NotNil(t, r2.StepInstance.ClosedAt)
	require.NotNil(t, r2.StepInstance.DurationSeconds)
	require.True(t, *r2.StepInstance.DurationSeconds >= 0, "duration must be non-negative")
}

func TestStepInstanceStore_UpdateStepStatus_DirectCompletionLeavesStartedAtNil_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "completed", result.StepInstance.Status)
	require.Nil(t, result.StepInstance.StartedAt, "started_at must remain nil when task was never in_progress")
	require.Nil(t, result.StepInstance.DurationSeconds, "duration must be nil when started_at is nil")
}

func TestStepInstanceStore_UpdateStepStatus_CompletingSetsClosedAt_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "completed", result.StepInstance.Status)
	require.NotNil(t, result.StepInstance.ClosedAt)
}

func TestStepInstanceStore_UpdateStepStatus_RevertingCompletedClearsClosedAt_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "in_progress",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Nil(t, result.StepInstance.ClosedAt)
}

func TestStepInstanceStore_UpdateStepStatus_RejectsBlockedToCompleted_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "blocked",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.ErrorIs(t, err, models.ErrValidation)
	require.Equal(t, "blocked", getStepStatus(t, ctx, pool, step1ID))
}

func TestStepInstanceStore_UpdateStepStatus_RejectsSameStatus_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "not_started",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.ErrorIs(t, err, models.ErrValidation)
}

func TestStepInstanceStore_UpdateStepStatus_NotFound_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)

	_, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: "00000000-0000-0000-0000-000000000000", NewStatus: "completed",
		ChangedByUserID: "00000000-0000-0000-0000-000000000000", CompletionMethod: "manual",
	})
	require.ErrorIs(t, err, models.ErrNotFound)
}

func TestStepInstanceStore_UpdateStepStatus_WritesAuditRecord_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, _, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "in_progress",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, 1, countStepStatusAudits(t, ctx, pool, step1ID))

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "system",
	})
	require.NoError(t, err)
	require.Equal(t, 2, countStepStatusAudits(t, ctx, pool, step1ID))
}

func TestStepInstanceStore_UpdateStepStatus_AutoCompletesPhase_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, phase1ID, phase2ID, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.True(t, result.PhaseAutoCompleted)
	require.True(t, result.NextPhaseActivated)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase1ID))
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phase2ID))
	require.NotNil(t, getPhaseCompletedAt(t, ctx, pool, phase1ID))
	require.NotNil(t, getPhaseCompletedBy(t, ctx, pool, phase1ID))
	require.Equal(t, 1, countPhaseAuditActions(t, ctx, pool, phase1ID, "updated"))
}

func TestStepInstanceStore_UpdateStepStatus_SkippedStepsExcluded_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Skipped Steps Template",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Only Phase",
			Tasks: []CreateOnboardingTemplateTaskParams{
				{Name: "Task A", IsMandatory: true},
				{Name: "Task B", IsMandatory: false},
			},
		}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active",
		StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)

	phaseID := inst.Phases[0].PhaseInstanceID
	stepAID := inst.Phases[0].Steps[0].StepInstanceID
	stepBID := inst.Phases[0].Steps[1].StepInstanceID

	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phaseID)
	require.NoError(t, err)

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: stepBID, NewStatus: "skipped",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phaseID))

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: stepAID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.True(t, result.PhaseAutoCompleted)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phaseID))
}

func TestStepInstanceStore_UpdateStepStatus_ReopensPhaseOnRevert_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	_, phase1ID, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase1ID))

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "in_progress",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.True(t, result.PhaseReopened)
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phase1ID))
	require.Nil(t, getPhaseCompletedAt(t, ctx, pool, phase1ID))
	require.Nil(t, getPhaseCompletedBy(t, ctx, pool, phase1ID))
}

func TestStepInstanceStore_UpdateStepStatus_AutoCompletesOnboarding_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "onboarding_manager")
	instanceID, phase1ID, phase2ID, step1ID, step2ID := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE instance_id=$1::uuid`, instanceID)
	require.NoError(t, err)

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase1ID))
	require.Equal(t, "active", getInstanceStatus(t, ctx, pool, instanceID))

	result, err := store.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step2ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.True(t, result.PhaseAutoCompleted)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase2ID))
	require.Equal(t, "completed", getInstanceStatus(t, ctx, pool, instanceID))
}
