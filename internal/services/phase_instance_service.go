package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type PhaseInstanceRepository interface {
	CanManagePhaseInstances(ctx context.Context, userID string) (bool, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	CreatePhaseInstance(ctx context.Context, p data_access.CreatePhaseInstanceParams) (models.PhaseInstance, error)
	CreateClientPhase(ctx context.Context, p data_access.CreateClientPhaseParams) (models.PhaseInstance, error)
	UpdateClientPhase(ctx context.Context, p data_access.UpdateClientPhaseParams) (models.PhaseInstance, error)
	DeleteClientPhase(ctx context.Context, p data_access.DeleteClientPhaseParams) error
	CompletePhase(ctx context.Context, p data_access.CompletePhaseParams) (data_access.CompletePhaseStoreResult, error)
}

type PhaseInstanceService struct {
	Phases PhaseInstanceRepository
	Authz  RuntimeMutationAuthorizer
}

func NewPhaseInstanceService(phases PhaseInstanceRepository, authz ...RuntimeMutationAuthorizer) *PhaseInstanceService {
	var runtimeAuth RuntimeMutationAuthorizer
	if len(authz) > 0 {
		runtimeAuth = authz[0]
	} else if inferred, ok := phases.(RuntimeMutationAuthorizer); ok {
		runtimeAuth = inferred
	}
	return &PhaseInstanceService{Phases: phases, Authz: runtimeAuth}
}

type CreatePhaseInstanceInput struct {
	InstanceID      string
	PhaseTemplateID string
	Status          string
}

type CreatePhaseInstanceResult struct {
	PhaseInstance models.PhaseInstance `json:"phase_instance"`
}

type CreateClientPhaseInput struct {
	InstanceID         string
	Name               string
	Description        *string
	SequencePosition   int
	TargetDurationDays *int
	InternalNotes      *string
}

type CreateClientPhaseResult struct {
	PhaseInstance models.PhaseInstance `json:"phase_instance"`
}

type UpdateClientPhaseInput struct {
	PhaseInstanceID    string
	Name               string
	Description        *string
	TargetDurationDays *int
	InternalNotes      *string
}

type UpdateClientPhaseResult struct {
	PhaseInstance models.PhaseInstance `json:"phase_instance"`
}

type DeleteClientPhaseInput struct {
	PhaseInstanceID string
	Reason          *string
}

type CompletePhaseInput struct {
	PhaseInstanceID string
	Reason          string
	Override        bool
}

type CompletePhaseResult struct {
	PhaseInstance       models.PhaseInstance        `json:"phase_instance"`
	NextPhaseActivated  bool                        `json:"next_phase_activated"`
	OnboardingCompleted bool                        `json:"onboarding_completed"`
	IncompleteTasks     []data_access.IncompleteTask `json:"incomplete_tasks,omitempty"`
}

func (s *PhaseInstanceService) CreatePhaseInstance(ctx context.Context, actorUserID string, in CreatePhaseInstanceInput) (CreatePhaseInstanceResult, error) {
	allowed, err := s.Phases.CanManagePhaseInstances(ctx, actorUserID)
	if err != nil {
		return CreatePhaseInstanceResult{}, err
	}
	if !allowed {
		return CreatePhaseInstanceResult{}, models.ErrForbidden
	}

	instanceID := strings.TrimSpace(in.InstanceID)
	phaseTemplateID := strings.TrimSpace(in.PhaseTemplateID)
	if instanceID == "" || phaseTemplateID == "" {
		return CreatePhaseInstanceResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateOnboardingInstanceRuntime(ctx, actorUserID, instanceID)
	}); err != nil {
		return CreatePhaseInstanceResult{}, err
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "not_started"
	}
	switch status {
	case "not_started", "in_progress", "completed", "blocked":
	default:
		return CreatePhaseInstanceResult{}, models.ErrValidation
	}

	created, err := s.Phases.CreatePhaseInstance(ctx, data_access.CreatePhaseInstanceParams{
		InstanceID:      instanceID,
		PhaseTemplateID: phaseTemplateID,
		Status:          status,
	})
	if err != nil {
		return CreatePhaseInstanceResult{}, err
	}

	return CreatePhaseInstanceResult{PhaseInstance: created}, nil
}

func (s *PhaseInstanceService) CreateClientPhase(ctx context.Context, actorUserID string, in CreateClientPhaseInput) (CreateClientPhaseResult, error) {
	allowed, err := s.Phases.CanManagePhaseInstances(ctx, actorUserID)
	if err != nil {
		return CreateClientPhaseResult{}, err
	}
	if !allowed {
		return CreateClientPhaseResult{}, models.ErrForbidden
	}

	instanceID := strings.TrimSpace(in.InstanceID)
	name := strings.TrimSpace(in.Name)
	if instanceID == "" || name == "" {
		return CreateClientPhaseResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateOnboardingInstanceRuntime(ctx, actorUserID, instanceID)
	}); err != nil {
		return CreateClientPhaseResult{}, err
	}
	if in.TargetDurationDays != nil && *in.TargetDurationDays <= 0 {
		return CreateClientPhaseResult{}, models.ErrValidation
	}

	created, err := s.Phases.CreateClientPhase(ctx, data_access.CreateClientPhaseParams{
		InstanceID:         instanceID,
		Name:               name,
		Description:        in.Description,
		SequencePosition:   in.SequencePosition,
		TargetDurationDays: in.TargetDurationDays,
		InternalNotes:      in.InternalNotes,
		ChangedByUserID:    strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return CreateClientPhaseResult{}, err
	}
	return CreateClientPhaseResult{PhaseInstance: created}, nil
}

func (s *PhaseInstanceService) UpdateClientPhase(ctx context.Context, actorUserID string, in UpdateClientPhaseInput) (UpdateClientPhaseResult, error) {
	allowed, err := s.Phases.CanManagePhaseInstances(ctx, actorUserID)
	if err != nil {
		return UpdateClientPhaseResult{}, err
	}
	if !allowed {
		return UpdateClientPhaseResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	name := strings.TrimSpace(in.Name)
	if phaseInstanceID == "" || name == "" {
		return UpdateClientPhaseResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutatePhaseInstanceRuntime(ctx, actorUserID, phaseInstanceID)
	}); err != nil {
		return UpdateClientPhaseResult{}, err
	}
	if in.TargetDurationDays != nil && *in.TargetDurationDays <= 0 {
		return UpdateClientPhaseResult{}, models.ErrValidation
	}

	updated, err := s.Phases.UpdateClientPhase(ctx, data_access.UpdateClientPhaseParams{
		PhaseInstanceID:    phaseInstanceID,
		Name:               name,
		Description:        in.Description,
		TargetDurationDays: in.TargetDurationDays,
		InternalNotes:      in.InternalNotes,
		ChangedByUserID:    strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return UpdateClientPhaseResult{}, err
	}
	return UpdateClientPhaseResult{PhaseInstance: updated}, nil
}

func (s *PhaseInstanceService) DeleteClientPhase(ctx context.Context, actorUserID string, in DeleteClientPhaseInput) error {
	allowed, err := s.Phases.CanManagePhaseInstances(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	if phaseInstanceID == "" {
		return models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutatePhaseInstanceRuntime(ctx, actorUserID, phaseInstanceID)
	}); err != nil {
		return err
	}

	return s.Phases.DeleteClientPhase(ctx, data_access.DeleteClientPhaseParams{
		PhaseInstanceID: phaseInstanceID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
}

func (s *PhaseInstanceService) CompletePhase(ctx context.Context, actorUserID string, in CompletePhaseInput) (CompletePhaseResult, error) {
	allowed, err := s.Phases.CanManagePhaseInstances(ctx, actorUserID)
	if err != nil {
		return CompletePhaseResult{}, err
	}
	if !allowed {
		return CompletePhaseResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	if phaseInstanceID == "" {
		return CompletePhaseResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutatePhaseInstanceRuntime(ctx, actorUserID, phaseInstanceID)
	}); err != nil {
		return CompletePhaseResult{}, err
	}

	if in.Override {
		isAdmin, err := s.Phases.IsAdmin(ctx, actorUserID)
		if err != nil {
			return CompletePhaseResult{}, err
		}
		if !isAdmin {
			return CompletePhaseResult{}, models.ErrForbidden
		}
		if strings.TrimSpace(in.Reason) == "" {
			return CompletePhaseResult{}, models.ErrValidation
		}
	}

	storeResult, err := s.Phases.CompletePhase(ctx, data_access.CompletePhaseParams{
		PhaseInstanceID: phaseInstanceID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          strings.TrimSpace(in.Reason),
		Override:        in.Override,
	})
	if err != nil {
		return CompletePhaseResult{}, err
	}

	return CompletePhaseResult{
		PhaseInstance:       storeResult.PhaseInstance,
		NextPhaseActivated:  storeResult.NextPhaseActivated,
		OnboardingCompleted: storeResult.OnboardingCompleted,
		IncompleteTasks:     storeResult.IncompleteTasks,
	}, nil
}
