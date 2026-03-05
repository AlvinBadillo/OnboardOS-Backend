package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type StepInstanceRepository interface {
	CanManageStepInstances(ctx context.Context, userID string) (bool, error)
	CreateStepInstance(ctx context.Context, p data_access.CreateStepInstanceParams) (models.StepInstance, error)
}

type StepInstanceService struct {
	Steps StepInstanceRepository
}

func NewStepInstanceService(steps StepInstanceRepository) *StepInstanceService {
	return &StepInstanceService{Steps: steps}
}

type CreateStepInstanceInput struct {
	PhaseInstanceID string
	StepTemplateID  string
	Status          string
	Responsibility  string
	OwnerUserID     *string
}

type CreateStepInstanceResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

func (s *StepInstanceService) CreateStepInstance(ctx context.Context, actorUserID string, in CreateStepInstanceInput) (CreateStepInstanceResult, error) {
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return CreateStepInstanceResult{}, err
	}
	if !allowed {
		return CreateStepInstanceResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	stepTemplateID := strings.TrimSpace(in.StepTemplateID)
	if phaseInstanceID == "" || stepTemplateID == "" {
		return CreateStepInstanceResult{}, models.ErrValidation
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "not_started"
	}
	switch status {
	case "not_started", "in_progress", "completed", "skipped", "blocked":
	default:
		return CreateStepInstanceResult{}, models.ErrValidation
	}

	responsibility := strings.TrimSpace(in.Responsibility)
	if responsibility == "" {
		responsibility = "client"
	}

	created, err := s.Steps.CreateStepInstance(ctx, data_access.CreateStepInstanceParams{
		PhaseInstanceID: phaseInstanceID,
		StepTemplateID:  stepTemplateID,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     in.OwnerUserID,
	})
	if err != nil {
		return CreateStepInstanceResult{}, err
	}

	return CreateStepInstanceResult{StepInstance: created}, nil
}
