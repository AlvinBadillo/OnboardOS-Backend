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

func getClientStatusForInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, instanceID string) string {
	t.Helper()
	var s string
	require.NoError(t, pool.QueryRow(ctx, `
SELECT c.status::text
FROM client c
JOIN onboarding_instance oi ON oi.client_id = c.client_id
WHERE oi.instance_id = $1::uuid
`, instanceID).Scan(&s))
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

func TestStepInstanceStore_CanUpdateAssignedStepStatus_ClientMemberOwnerOnly_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Assigned Client Member Status Template",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Assigned Task", IsMandatory: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	ownerID := insertIntegrationUser(t, ctx, pool, "assigned-status-owner")
	otherID := insertIntegrationUser(t, ctx, pool, "assigned-status-other")
	assignRoleToUser(t, ctx, pool, ownerID, "client_member")
	assignRoleToUser(t, ctx, pool, otherID, "client_member")
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, ownerID, clientID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, otherID, clientID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE step_instance SET owner_user_id = $2::uuid WHERE step_instance_id = $1::uuid`, stepID, ownerID)
	require.NoError(t, err)

	ok, err := store.CanUpdateAssignedStepStatus(ctx, ownerID, stepID)
	require.NoError(t, err)
	require.True(t, ok)

	ok, err = store.CanUpdateAssignedStepStatus(ctx, otherID, stepID)
	require.NoError(t, err)
	require.False(t, ok)
}

func TestStepInstanceStore_UpdateStepStatus_BasicTransition_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
}

func TestStepInstanceStore_UpdateStepStatus_CompletingSetsClosedAt_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")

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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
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
	require.Equal(t, "active", getClientStatusForInstance(t, ctx, pool, instanceID))
}

func TestStepApprovalWorkflow_SubmitApproveReject_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewStepInstanceStore(pool)
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	actor := insertIntegrationUser(t, ctx, pool, "submitter")
	approver := insertIntegrationUser(t, ctx, pool, "approver")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, approver, "medido_admin")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Approval Template",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Approval Task", IsMandatory: true, RequiresApproval: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientID, approver)
	require.NoError(t, err)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = store.UpdateStepStatus(ctx, UpdateStepStatusParams{StepInstanceID: stepID, NewStatus: "completed", ChangedByUserID: actor, CompletionMethod: "manual"})
	require.ErrorIs(t, err, models.ErrValidation)

	submitted, err := store.SubmitStepForApproval(ctx, SubmitStepForApprovalParams{StepInstanceID: stepID, SubmittedByUserID: actor})
	require.NoError(t, err)
	require.Equal(t, "submitted", submitted.Status)

	rejected, err := store.DecideStepApproval(ctx, DecideStepApprovalParams{StepInstanceID: stepID, ChangedByUserID: approver, Approve: false, Reason: ptrString("needs edits")})
	require.NoError(t, err)
	require.Equal(t, "in_progress", rejected.Status)

	submittedAgain, err := store.SubmitStepForApproval(ctx, SubmitStepForApprovalParams{StepInstanceID: stepID, SubmittedByUserID: actor})
	require.NoError(t, err)
	require.Equal(t, "submitted", submittedAgain.Status)

	approved, err := store.DecideStepApproval(ctx, DecideStepApprovalParams{StepInstanceID: stepID, ChangedByUserID: approver, Approve: true})
	require.NoError(t, err)
	require.Equal(t, "completed", approved.Status)

	var phaseStatus, instanceStatus string
	require.NoError(t, pool.QueryRow(ctx, `
SELECT pi.status::text, oi.status::text
FROM phase_instance pi
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
WHERE pi.phase_instance_id = $1::uuid
`, inst.Phases[0].PhaseInstanceID).Scan(&phaseStatus, &instanceStatus))
	require.Equal(t, "completed", phaseStatus)
	require.Equal(t, "completed", instanceStatus)
	require.Equal(t, "active", getClientStatusForInstance(t, ctx, pool, inst.InstanceID))
}

func TestPhaseComplete_BlockedBySubmittedStep_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	stepStore := NewStepInstanceStore(pool)
	phaseStore := NewPhaseInstanceStore(pool)
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	actor := insertIntegrationUser(t, ctx, pool, "phase-submit")
	approver := insertIntegrationUser(t, ctx, pool, "phase-approver")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, approver, "medido_admin")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Phase Submit Guard",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Approval Task", IsMandatory: true, RequiresApproval: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientID, approver)
	require.NoError(t, err)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)
	phaseID := inst.Phases[0].PhaseInstanceID
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='in_progress' WHERE phase_instance_id=$1::uuid`, phaseID)
	require.NoError(t, err)

	_, err = stepStore.SubmitStepForApproval(ctx, SubmitStepForApprovalParams{StepInstanceID: stepID, SubmittedByUserID: actor})
	require.NoError(t, err)

	_, err = phaseStore.CompletePhase(ctx, CompletePhaseParams{PhaseInstanceID: phaseID, ChangedByUserID: actor, Override: false})
	require.ErrorIs(t, err, models.ErrValidation)
}

func TestAssignStepApprover_RequiresAssignedOnboardingManager_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	stepStore := NewStepInstanceStore(pool)
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	manager := insertIntegrationUser(t, ctx, pool, "mgr")
	other := insertIntegrationUser(t, ctx, pool, "other")
	actor := insertIntegrationUser(t, ctx, pool, "actor")
	assignRoleToUser(t, ctx, pool, manager, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, other, "medido_admin")
	assignRoleToUser(t, ctx, pool, actor, "medido_admin")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Approver Assignment Guard",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Approval Task", IsMandatory: true, RequiresApproval: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientID, manager)
	require.NoError(t, err)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client",
	})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = stepStore.AssignStepApprover(ctx, AssignStepApproverParams{StepInstanceID: stepID, ApproverUserID: other, ChangedByUserID: actor})
	require.ErrorIs(t, err, models.ErrValidation)

	updated, err := stepStore.AssignStepApprover(ctx, AssignStepApproverParams{StepInstanceID: stepID, ApproverUserID: manager, ChangedByUserID: actor})
	require.NoError(t, err)
	require.NotNil(t, updated.ApproverUserID)
	require.Equal(t, manager, *updated.ApproverUserID)
}

func ptrString(v string) *string { return &v }

func TestStepAttachmentRequired_MissingBlocksProgression_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "attach-block")
	approver := insertIntegrationUser(t, ctx, pool, "attach-approver")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, approver, "medido_admin")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Attachment Required Progression",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Provide file", IsMandatory: true, RequiresApproval: true, RequiresAttachment: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientID, approver)
	require.NoError(t, err)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client"})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = stepStore.SubmitStepForApproval(ctx, SubmitStepForApprovalParams{StepInstanceID: stepID, SubmittedByUserID: actor})
	require.ErrorIs(t, err, models.ErrAttachmentRequired)
}

func TestStepAttachmentRequired_PresentAllowsProgression_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "attach-pass")
	approver := insertIntegrationUser(t, ctx, pool, "attach-pass-approver")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, approver, "medido_admin")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Attachment Present Progression",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Provide file", IsMandatory: true, RequiresApproval: true, RequiresAttachment: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientID, approver)
	require.NoError(t, err)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client"})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = stepStore.CreateStepAttachment(ctx, CreateStepAttachmentParams{StepInstanceID: stepID, UploaderUserID: actor, FileName: "doc.txt", ContentType: "text/plain", FileSizeBytes: 5, StoragePath: "step_attachments/test/doc.txt"})
	require.NoError(t, err)

	submitted, err := stepStore.SubmitStepForApproval(ctx, SubmitStepForApprovalParams{StepInstanceID: stepID, SubmittedByUserID: actor})
	require.NoError(t, err)
	require.Equal(t, "submitted", submitted.Status)
}

func TestStepAttachmentRequired_MissingBlocksCompletionForNonApprovalStep_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)
	actor := insertIntegrationUser(t, ctx, pool, "attach-complete-block")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Attachment Completion Block",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Provide file", IsMandatory: true, RequiresApproval: false, RequiresAttachment: true}}}},
	})
	require.NoError(t, err)
	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{ClientID: clientID, TemplateID: tpl.TemplateID, Status: "active", StartDate: time.Now(), Responsibility: "client"})
	require.NoError(t, err)
	stepID := inst.Phases[0].Steps[0].StepInstanceID

	_, err = stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{StepInstanceID: stepID, NewStatus: "completed", ChangedByUserID: actor, CompletionMethod: "manual"})
	require.ErrorIs(t, err, models.ErrAttachmentRequired)
}
