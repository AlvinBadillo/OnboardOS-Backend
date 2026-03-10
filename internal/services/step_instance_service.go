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
	CreateClientStep(ctx context.Context, p data_access.CreateClientStepParams) (models.StepInstance, error)
	CanAssignStepOwners(ctx context.Context, userID string) (bool, error)
	IsAssignableStepOwner(ctx context.Context, stepInstanceID string, userID string) (bool, error)
	AssignStepOwner(ctx context.Context, p data_access.AssignStepOwnerParams) (models.StepInstance, error)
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

type CreateClientStepInput struct {
	PhaseInstanceID string
	Name            string
	StepOrder       *int
	Status          string
	Responsibility  string
	OwnerUserID     *string
}

type AssignStepOwnerInput struct {
	StepInstanceID string
	OwnerUserID    string
	Reason         *string
}

type AssignStepOwnerResult struct {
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

func (s *StepInstanceService) CreateClientStep(ctx context.Context, actorUserID string, in CreateClientStepInput) (CreateStepInstanceResult, error) {
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return CreateStepInstanceResult{}, err
	}
	if !allowed {
		return CreateStepInstanceResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	name := strings.TrimSpace(in.Name)
	if phaseInstanceID == "" || name == "" {
		return CreateStepInstanceResult{}, models.ErrValidation
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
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

	created, err := s.Steps.CreateClientStep(ctx, data_access.CreateClientStepParams{
		PhaseInstanceID: phaseInstanceID,
		Name:            name,
		StepOrder:       in.StepOrder,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     in.OwnerUserID,
	})
	if err != nil {
		return CreateStepInstanceResult{}, err
	}

	return CreateStepInstanceResult{StepInstance: created}, nil
}

func (s *StepInstanceService) AssignStepOwner(ctx context.Context, actorUserID string, in AssignStepOwnerInput) (AssignStepOwnerResult, error) {
	allowed, err := s.Steps.CanAssignStepOwners(ctx, actorUserID)
	if err != nil {
		return AssignStepOwnerResult{}, err
	}
	if !allowed {
		return AssignStepOwnerResult{}, models.ErrForbidden
	}

	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	ownerUserID := strings.TrimSpace(in.OwnerUserID)
	if stepInstanceID == "" || ownerUserID == "" {
		return AssignStepOwnerResult{}, models.ErrValidation
	}

	assignable, err := s.Steps.IsAssignableStepOwner(ctx, stepInstanceID, ownerUserID)
	if err != nil {
		return AssignStepOwnerResult{}, err
	}
	if !assignable {
		return AssignStepOwnerResult{}, models.ErrValidation
	}

	updated, err := s.Steps.AssignStepOwner(ctx, data_access.AssignStepOwnerParams{
		StepInstanceID:  stepInstanceID,
		NewOwnerUserID:  ownerUserID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
	if err != nil {
		return AssignStepOwnerResult{}, err
	}

	return AssignStepOwnerResult{StepInstance: updated}, nil
}
