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
