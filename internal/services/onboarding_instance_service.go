package services

import (
	"context"
	"strings"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type OnboardingInstanceRepository interface {
	CanManageOnboardingInstances(ctx context.Context, userID string) (bool, error)
	IsTemplatePublished(ctx context.Context, templateID string) (bool, error)
	IsClientDraft(ctx context.Context, clientID string) (bool, error)
	HasActiveOnboarding(ctx context.Context, clientID string) (bool, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	CancelActiveOnboardingForClient(ctx context.Context, clientID string) error
	CreateFromTemplate(ctx context.Context, p data_access.CreateOnboardingInstanceParams) (models.OnboardingInstance, error)
	GetInstance(ctx context.Context, instanceID string) (models.OnboardingInstance, error)
}

type OnboardingInstanceService struct {
	Instances OnboardingInstanceRepository
}

func NewOnboardingInstanceService(instances OnboardingInstanceRepository) *OnboardingInstanceService {
	return &OnboardingInstanceService{Instances: instances}
}

type CreateOnboardingInstanceInput struct {
	ClientID       string
	TemplateID     string
	Status         string // optional; default to active
	Responsibility string // required by schema; default to "client"
	AdminOverride  bool
}

type CreateOnboardingInstanceResult struct {
	OnboardingInstance models.OnboardingInstance `json:"onboarding_instance"`
}

type OnboardingInstanceProgress struct {
	TotalTasks            int     `json:"total_tasks"`
	CompletedTasks        int     `json:"completed_tasks"`
	TotalPhases           int     `json:"total_phases"`
	CompletedPhases       int     `json:"completed_phases"`
	TaskCompletionPercent float64 `json:"task_completion_percent"`
	IsComplete            bool    `json:"is_complete"`
}

type GetOnboardingInstanceResult struct {
	OnboardingInstance models.OnboardingInstance  `json:"onboarding_instance"`
	Progress           OnboardingInstanceProgress `json:"progress"`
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

	published, err := s.Instances.IsTemplatePublished(ctx, templateID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if !published {
		return CreateOnboardingInstanceResult{}, models.ErrValidation
	}

	clientDraft, err := s.Instances.IsClientDraft(ctx, clientID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if !clientDraft {
		return CreateOnboardingInstanceResult{}, models.ErrValidation
	}

	activeExists, err := s.Instances.HasActiveOnboarding(ctx, clientID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if activeExists {
		if !in.AdminOverride {
			return CreateOnboardingInstanceResult{}, models.ErrConflict
		}
		isAdmin, err := s.Instances.IsAdmin(ctx, actorUserID)
		if err != nil {
			return CreateOnboardingInstanceResult{}, err
		}
		if !isAdmin {
			return CreateOnboardingInstanceResult{}, models.ErrForbidden
		}
		if err := s.Instances.CancelActiveOnboardingForClient(ctx, clientID); err != nil {
			return CreateOnboardingInstanceResult{}, err
		}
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
		ClientID:         clientID,
		TemplateID:       templateID,
		Status:           status,
		StartDate:        time.Now(),
		Responsibility:   resp,
		AssignedByUserID: actorUserID,
		OverrideUsed:     in.AdminOverride,
	})
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}

	return CreateOnboardingInstanceResult{OnboardingInstance: created}, nil
}

func (s *OnboardingInstanceService) GetOnboardingInstance(ctx context.Context, actorUserID string, instanceID string) (GetOnboardingInstanceResult, error) {
	allowed, err := s.Instances.CanManageOnboardingInstances(ctx, actorUserID)
	if err != nil {
		return GetOnboardingInstanceResult{}, err
	}
	if !allowed {
		return GetOnboardingInstanceResult{}, models.ErrForbidden
	}

	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return GetOnboardingInstanceResult{}, models.ErrValidation
	}

	inst, err := s.Instances.GetInstance(ctx, instanceID)
	if err != nil {
		return GetOnboardingInstanceResult{}, err
	}

	return GetOnboardingInstanceResult{
		OnboardingInstance: inst,
		Progress:           computeOnboardingProgress(inst),
	}, nil
}

func computeOnboardingProgress(inst models.OnboardingInstance) OnboardingInstanceProgress {
	totalTasks := 0
	completedTasks := 0
	totalPhases := len(inst.Phases)
	completedPhases := 0

	for _, ph := range inst.Phases {
		phaseTotalTasks := len(ph.Steps)
		phaseCompletedTasks := 0

		totalTasks += phaseTotalTasks
		for _, st := range ph.Steps {
			if st.Status == "completed" {
				completedTasks++
				phaseCompletedTasks++
			}
		}

		if phaseTotalTasks > 0 && phaseCompletedTasks == phaseTotalTasks {
			completedPhases++
			continue
		}
		if phaseTotalTasks == 0 && ph.Status == "completed" {
			completedPhases++
		}
	}

	percent := 0.0
	if totalTasks > 0 {
		percent = float64(completedTasks) * 100 / float64(totalTasks)
	}
	isComplete := totalPhases > 0 && completedPhases == totalPhases

	return OnboardingInstanceProgress{
		TotalTasks:            totalTasks,
		CompletedTasks:        completedTasks,
		TotalPhases:           totalPhases,
		CompletedPhases:       completedPhases,
		TaskCompletionPercent: percent,
		IsComplete:            isComplete,
	}
}
