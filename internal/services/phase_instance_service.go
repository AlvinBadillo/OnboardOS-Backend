package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type PhaseInstanceRepository interface {
	CanManagePhaseInstances(ctx context.Context, userID string) (bool, error)
	CreatePhaseInstance(ctx context.Context, p data_access.CreatePhaseInstanceParams) (models.PhaseInstance, error)
	CreateClientPhase(ctx context.Context, p data_access.CreateClientPhaseParams) (models.PhaseInstance, error)
	UpdateClientPhase(ctx context.Context, p data_access.UpdateClientPhaseParams) (models.PhaseInstance, error)
	DeleteClientPhase(ctx context.Context, p data_access.DeleteClientPhaseParams) error
}

type PhaseInstanceService struct {
	Phases PhaseInstanceRepository
}

func NewPhaseInstanceService(phases PhaseInstanceRepository) *PhaseInstanceService {
	return &PhaseInstanceService{Phases: phases}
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

	return s.Phases.DeleteClientPhase(ctx, data_access.DeleteClientPhaseParams{
		PhaseInstanceID: phaseInstanceID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
}
