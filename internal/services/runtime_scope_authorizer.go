package services

import (
	"context"

	"onboarding-backend/internal/models"
)

type RuntimeMutationAuthorizer interface {
	CanMutateClientRuntime(ctx context.Context, actorUserID, clientID string) (bool, error)
	CanMutateOnboardingInstanceRuntime(ctx context.Context, actorUserID, instanceID string) (bool, error)
	CanMutatePhaseInstanceRuntime(ctx context.Context, actorUserID, phaseInstanceID string) (bool, error)
	CanMutateStepInstanceRuntime(ctx context.Context, actorUserID, stepInstanceID string) (bool, error)
	CanMutateStepBlockerRuntime(ctx context.Context, actorUserID, blockerID string) (bool, error)
}

func requireRuntimeMutationScope(ctx context.Context, auth RuntimeMutationAuthorizer, actorUserID string, check func(RuntimeMutationAuthorizer) (bool, error)) error {
	if auth == nil {
		return nil
	}
	ok, err := check(auth)
	if err != nil {
		return err
	}
	if !ok {
		return models.ErrForbidden
	}
	return nil
}
