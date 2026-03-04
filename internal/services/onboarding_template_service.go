package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type OnboardingTemplateService struct {
	OnboardingTemplates *data_access.OnboardingTemplateStore
}

func NewOnboardingTemplateService(onboardingTemplates *data_access.OnboardingTemplateStore) *OnboardingTemplateService {
	return &OnboardingTemplateService{OnboardingTemplates: onboardingTemplates}
}

type CreateOnboardingTemplateTaskInput struct {
	Name               string
	IsMandatory        bool
	RequiresApproval   bool
	RequiresAttachment bool
}

type CreateOnboardingTemplatePhaseInput struct {
	Name  string
	Tasks []CreateOnboardingTemplateTaskInput
}

type CreateOnboardingTemplateInput struct {
	Name   string
	Status string
	Phases []CreateOnboardingTemplatePhaseInput
}

type CreateOnboardingTemplateResult struct {
	OnboardingTemplate models.OnboardingTemplate
}

func (s *OnboardingTemplateService) CreateOnboardingTemplate(ctx context.Context, actorUserID string, in CreateOnboardingTemplateInput) (CreateOnboardingTemplateResult, error) {
	allowed, err := s.OnboardingTemplates.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}
	if !allowed {
		return CreateOnboardingTemplateResult{}, models.ErrForbidden
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}

	if len(in.Phases) == 0 {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}

	for _, phase := range in.Phases {
		if strings.TrimSpace(phase.Name) == "" {
			return CreateOnboardingTemplateResult{}, models.ErrValidation
		}
		if len(phase.Tasks) == 0 {
			return CreateOnboardingTemplateResult{}, models.ErrValidation
		}
		for _, task := range phase.Tasks {
			if strings.TrimSpace(task.Name) == "" {
				return CreateOnboardingTemplateResult{}, models.ErrValidation
			}
		}
	}

	exists, err := s.OnboardingTemplates.ExistsOnboardingTemplateNameCI(ctx, name)
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}
	if exists {
		return CreateOnboardingTemplateResult{}, models.ErrConflict
	}

	if in.Status == "published" {
		// Current DB schema does not store onboarding_template status.
		// This publish input is validated at request time only.
	} else if in.Status != "draft" {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}

	phases := make([]data_access.CreateOnboardingTemplatePhaseParams, 0, len(in.Phases))
	for _, phase := range in.Phases {
		tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(phase.Tasks))
		for _, task := range phase.Tasks {
			tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
				Name:               strings.TrimSpace(task.Name),
				IsMandatory:        task.IsMandatory,
				RequiresApproval:   task.RequiresApproval,
				RequiresAttachment: task.RequiresAttachment,
			})
		}
		phases = append(phases, data_access.CreateOnboardingTemplatePhaseParams{
			Name:  strings.TrimSpace(phase.Name),
			Tasks: tasks,
		})
	}

	created, err := s.OnboardingTemplates.CreateOnboardingTemplate(ctx, data_access.CreateOnboardingTemplateParams{
		Name:    name,
		Version: 1,
		Phases:  phases,
	})
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}

	return CreateOnboardingTemplateResult{OnboardingTemplate: created}, nil
}
