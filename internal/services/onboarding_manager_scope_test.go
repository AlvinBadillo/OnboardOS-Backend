package services

import (
	"context"
	"testing"

	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/require"
)

func TestStepInstanceService_AssignStepOwner_BlockedWhenOutOfScope(t *testing.T) {
	ctx := context.Background()
	repo := new(MockStepInstanceRepository)
	authz := new(MockRuntimeMutationAuthorizer)
	svc := NewStepInstanceService(repo, authz)

	repo.On("CanAssignStepOwners", ctx, "manager-1").Return(true, nil)
	authz.On("CanMutateStepInstanceRuntime", ctx, "manager-1", "step-1").Return(false, nil)

	_, err := svc.AssignStepOwner(ctx, "manager-1", AssignStepOwnerInput{
		StepInstanceID: "step-1",
		OwnerUserID:    "owner-1",
	})
	require.ErrorIs(t, err, models.ErrForbidden)
}

func TestStepInstanceService_UpdateStepStatus_BlockedWhenOutOfScope(t *testing.T) {
	ctx := context.Background()
	repo := new(MockStepInstanceRepository)
	authz := new(MockRuntimeMutationAuthorizer)
	svc := NewStepInstanceService(repo, authz)

	repo.On("CanManageStepInstances", ctx, "manager-1").Return(true, nil)
	authz.On("CanMutateStepInstanceRuntime", ctx, "manager-1", "step-1").Return(false, nil)

	_, err := svc.UpdateStepStatus(ctx, "manager-1", UpdateStepStatusInput{
		StepInstanceID: "step-1",
		Status:         "in_progress",
	})
	require.ErrorIs(t, err, models.ErrForbidden)
}

func TestStepBlockerService_CloseStepBlocker_BlockedWhenOutOfScope(t *testing.T) {
	ctx := context.Background()
	repo := new(MockStepInstanceRepository)
	authz := new(MockRuntimeMutationAuthorizer)
	svc := NewStepBlockerService(repo, authz)

	repo.On("CanManageStepBlockers", ctx, "manager-1").Return(true, nil)
	authz.On("CanMutateStepBlockerRuntime", ctx, "manager-1", "blocker-1").Return(false, nil)

	_, err := svc.CloseStepBlocker(ctx, "manager-1", CloseStepBlockerInput{
		BlockerID:       "blocker-1",
		ResolutionNotes: "resolved",
	})
	require.ErrorIs(t, err, models.ErrForbidden)
}

func TestPhaseInstanceService_CompletePhase_BlockedWhenOutOfScope(t *testing.T) {
	ctx := context.Background()
	repo := new(MockPhaseInstanceRepository)
	authz := new(MockRuntimeMutationAuthorizer)
	svc := NewPhaseInstanceService(repo, authz)

	repo.On("CanManagePhaseInstances", ctx, "manager-1").Return(true, nil)
	authz.On("CanMutatePhaseInstanceRuntime", ctx, "manager-1", "phase-1").Return(false, nil)

	_, err := svc.CompletePhase(ctx, "manager-1", CompletePhaseInput{PhaseInstanceID: "phase-1"})
	require.ErrorIs(t, err, models.ErrForbidden)
}

func TestOnboardingInstanceService_DeleteOnboardingInstance_BlockedWhenOutOfScope(t *testing.T) {
	ctx := context.Background()
	repo := new(MockOnboardingInstanceRepository)
	authz := new(MockRuntimeMutationAuthorizer)
	svc := NewOnboardingInstanceService(repo, authz)

	repo.On("CanManageOnboardingInstances", ctx, "manager-1").Return(true, nil)
	authz.On("CanMutateOnboardingInstanceRuntime", ctx, "manager-1", "instance-1").Return(false, nil)

	err := svc.DeleteOnboardingInstance(ctx, "manager-1", "instance-1")
	require.ErrorIs(t, err, models.ErrForbidden)
}

var _ StepBlockerRepository = (*MockStepInstanceRepository)(nil)
