package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type PhaseTemplateAuthorizer interface {
	CanManagePhaseTemplates(ctx context.Context, userID string) (bool, error)
}

type PhaseTemplateRepository interface {
	AddPhaseToOnboardingTemplate(ctx context.Context, p data_access.AddPhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error)
}

type PhaseTemplateService struct {
	Auth PhaseTemplateAuthorizer
	Repo PhaseTemplateRepository
}

func NewPhaseTemplateService(auth PhaseTemplateAuthorizer, repo PhaseTemplateRepository) *PhaseTemplateService {
	return &PhaseTemplateService{Auth: auth, Repo: repo}
}

type AddPhaseToOnboardingTemplateInput struct {
	TemplateID string
	Name       string
	PhaseOrder *int
	Tasks      []CreateOnboardingTemplateTaskInput
}

type AddPhaseToOnboardingTemplateResult struct {
	Phase models.OnboardingTemplatePhase
}

func (s *PhaseTemplateService) AddPhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in AddPhaseToOnboardingTemplateInput) (AddPhaseToOnboardingTemplateResult, error) {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return AddPhaseToOnboardingTemplateResult{}, err
	}
	if !allowed {
		return AddPhaseToOnboardingTemplateResult{}, models.ErrForbidden
	}

	templateID := strings.TrimSpace(in.TemplateID)
	name := strings.TrimSpace(in.Name)
	if templateID == "" || name == "" {
		return AddPhaseToOnboardingTemplateResult{}, models.ErrValidation
	}
	if in.PhaseOrder != nil && *in.PhaseOrder < 1 {
		return AddPhaseToOnboardingTemplateResult{}, models.ErrValidation
	}
	if len(in.Tasks) == 0 {
		return AddPhaseToOnboardingTemplateResult{}, models.ErrValidation
	}

	tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(in.Tasks))
	for _, task := range in.Tasks {
		taskName := strings.TrimSpace(task.Name)
		if taskName == "" {
			return AddPhaseToOnboardingTemplateResult{}, models.ErrValidation
		}
		tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
			Name:               taskName,
			IsMandatory:        task.IsMandatory,
			RequiresApproval:   task.RequiresApproval,
			RequiresAttachment: task.RequiresAttachment,
		})
	}

	added, err := s.Repo.AddPhaseToOnboardingTemplate(ctx, data_access.AddPhaseToOnboardingTemplateParams{
		TemplateID: templateID,
		Name:       name,
		PhaseOrder: in.PhaseOrder,
		Tasks:      tasks,
	})
	if err != nil {
		return AddPhaseToOnboardingTemplateResult{}, err
	}

	return AddPhaseToOnboardingTemplateResult{Phase: added}, nil
}
