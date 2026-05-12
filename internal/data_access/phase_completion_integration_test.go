//go:build integration

package data_access

import (
	"context"
	"testing"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func countPhaseAuditOverrides(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phaseID string) int {
	t.Helper()
	var c int
	require.NoError(t, pool.QueryRow(ctx,
		`SELECT count(*) FROM phase_instance_audit WHERE phase_instance_id = $1::uuid AND override_used = true`, phaseID,
	).Scan(&c))
	return c
}

func TestPhaseInstanceStore_IsAdmin_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)

	adminUserID := insertIntegrationUser(t, ctx, pool, "admin-user")
	assignRoleToUser(t, ctx, pool, adminUserID, "medido_admin")
	managerUserID := insertIntegrationUser(t, ctx, pool, "manager-user")
	assignRoleToUser(t, ctx, pool, managerUserID, "medido_onboarding_manager")
	noRoleUserID := insertIntegrationUser(t, ctx, pool, "no-role-user")

	ok, err := store.IsAdmin(ctx, adminUserID)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = store.IsAdmin(ctx, managerUserID)
	require.NoError(t, err)
	require.False(t, ok)

	ok, err = store.IsAdmin(ctx, noRoleUserID)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestPhaseInstanceStore_CompletePhase_AllTasksDone_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	instanceID, phase1ID, phase2ID, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE step_instance SET status='completed', closed_at=now() WHERE step_instance_id=$1::uuid`, step1ID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='not_started' WHERE phase_instance_id=$1::uuid`, phase2ID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress', completed_at=NULL, completed_by_user_id=NULL WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)

	result, err := store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase1ID, ChangedByUserID: actor, Reason: "all done", Override: false,
	})
	require.NoError(t, err)
	require.Equal(t, "completed", result.PhaseInstance.Status)
	require.True(t, result.NextPhaseActivated)
	require.False(t, result.OnboardingCompleted)
	require.Empty(t, result.IncompleteTasks)
	require.NotNil(t, result.PhaseInstance.CompletedAt)
	require.NotNil(t, result.PhaseInstance.CompletedByUserID)
	require.Equal(t, actor, *result.PhaseInstance.CompletedByUserID)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase1ID))
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phase2ID))
	require.Equal(t, "active", getInstanceStatus(t, ctx, pool, instanceID))
}

func TestPhaseInstanceStore_CompletePhase_RejectsIncompleteWithoutOverride_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, phase1ID, _, _, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)

	_, err = store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase1ID, ChangedByUserID: actor, Override: false,
	})
	require.ErrorIs(t, err, models.ErrValidation)
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phase1ID))
}

func TestPhaseInstanceStore_CompletePhase_AdminOverrideWithIncompleteTasks_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	admin := insertIntegrationUser(t, ctx, pool, "medido_admin")
	assignRoleToUser(t, ctx, pool, admin, "medido_admin")
	_, phase1ID, phase2ID, _, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)

	result, err := store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase1ID, ChangedByUserID: admin, Reason: "client approved bypass", Override: true,
	})
	require.NoError(t, err)
	require.Equal(t, "completed", result.PhaseInstance.Status)
	require.True(t, result.NextPhaseActivated)
	require.Len(t, result.IncompleteTasks, 1)
	require.Equal(t, "Task One", result.IncompleteTasks[0].Name)
	require.Equal(t, "not_started", result.IncompleteTasks[0].Status)
	require.Equal(t, 1, countPhaseAuditOverrides(t, ctx, pool, phase1ID))
	require.Equal(t, "in_progress", getPhaseStatus(t, ctx, pool, phase2ID))
}

func TestPhaseInstanceStore_CompletePhase_RejectsBlockedWithoutOverride_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, phase1ID, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='blocked' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE step_instance SET status='completed' WHERE step_instance_id=$1::uuid`, step1ID)
	require.NoError(t, err)

	_, err = store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase1ID, ChangedByUserID: actor, Override: false,
	})
	require.ErrorIs(t, err, models.ErrValidation)
}

func TestPhaseInstanceStore_CompletePhase_RejectsAlreadyCompleted_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	_, phase1ID, _, step1ID, _ := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='completed' WHERE phase_instance_id=$1::uuid`, phase1ID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE step_instance SET status='completed' WHERE step_instance_id=$1::uuid`, step1ID)
	require.NoError(t, err)

	_, err = store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase1ID, ChangedByUserID: actor, Override: false,
	})
	require.ErrorIs(t, err, models.ErrConflict)
}

func TestPhaseInstanceStore_CompletePhase_NotFound_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)

	_, err := store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: "00000000-0000-0000-0000-000000000000",
		ChangedByUserID: "00000000-0000-0000-0000-000000000000",
		Override:        false,
	})
	require.ErrorIs(t, err, models.ErrNotFound)
}

func TestPhaseInstanceStore_CompletePhase_CompletesOnboardingOnLastPhase_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewPhaseInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	instanceID, phase1ID, phase2ID, step1ID, step2ID := buildTwoPhaseInstance(t, ctx, pool)

	_, err := pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE instance_id=$1::uuid`, instanceID)
	require.NoError(t, err)
	_, err = stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step1ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	require.Equal(t, "completed", getPhaseStatus(t, ctx, pool, phase1ID))

	_, err = stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{
		StepInstanceID: step2ID, NewStatus: "completed",
		ChangedByUserID: actor, CompletionMethod: "manual",
	})
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress', completed_at=NULL, completed_by_user_id=NULL WHERE phase_instance_id=$1::uuid`, phase2ID)
	require.NoError(t, err)

	result, err := store.CompletePhase(ctx, CompletePhaseParams{
		PhaseInstanceID: phase2ID, ChangedByUserID: actor, Override: false,
	})
	require.NoError(t, err)
	require.True(t, result.OnboardingCompleted)
	require.False(t, result.NextPhaseActivated)
	require.Equal(t, "completed", getInstanceStatus(t, ctx, pool, instanceID))
	require.Equal(t, "active", getClientStatusForInstance(t, ctx, pool, instanceID))
}
