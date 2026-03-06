package services

import (
	"context"
	"strings"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type OnboardingInstanceService struct {
	Instances *data_access.OnboardingInstanceStore
}

func NewOnboardingInstanceService(instances *data_access.OnboardingInstanceStore) *OnboardingInstanceService {
	return &OnboardingInstanceService{Instances: instances}
}

type CreateOnboardingInstanceInput struct {
	ClientID       string
	TemplateID     string
	Status         string // optional; default to active
	Responsibility string // required by schema; default to "client"
}

type CreateOnboardingInstanceResult struct {
	OnboardingInstance models.OnboardingInstance `json:"onboarding_instance"`
}

func (s *OnboardingInstanceService) CreateOnboardingInstance(ctx context.Context, actorUserID string, in CreateOnboardingInstanceInput) (CreateOnboardingInstanceResult, error) {
	allowed, err := s.Instances.CanManageOnboardingInstances(ctx, actorUserID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if !allowed {
		return CreateOnboardingInstanceResult{}, models.ErrForbidden
	}

	clientID := strings.TrimSpace(in.ClientID)
	templateID := strings.TrimSpace(in.TemplateID)
	if clientID == "" || templateID == "" {
		return CreateOnboardingInstanceResult{}, models.ErrValidation
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "active"
	}
	switch status {
	case "active", "not_started", "completed", "cancelled":
	default:
		return CreateOnboardingInstanceResult{}, models.ErrValidation
	}

	resp := strings.TrimSpace(in.Responsibility)
	if resp == "" {
		resp = "client"
	}

	created, err := s.Instances.CreateFromTemplate(ctx, data_access.CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     templateID,
		Status:         status,
		StartDate:      time.Now(),
		Responsibility: resp,
	})
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}

	return CreateOnboardingInstanceResult{OnboardingInstance: created}, nil
}
