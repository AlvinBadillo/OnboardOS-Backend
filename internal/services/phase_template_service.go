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
	ReusePhaseToOnboardingTemplate(ctx context.Context, p data_access.ReusePhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error)
	ListPhaseTemplates(ctx context.Context) ([]models.PhaseTemplateCatalogItem, error)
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

type ReusePhaseToOnboardingTemplateInput struct {
	TemplateID            string
	SourcePhaseTemplateID string
	PhaseOrder            *int
}

type ReusePhaseToOnboardingTemplateResult struct {
	Phase models.OnboardingTemplatePhase
}

type ListPhaseTemplatesResult struct {
	Phases []models.PhaseTemplateCatalogItem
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

func (s *PhaseTemplateService) ReusePhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in ReusePhaseToOnboardingTemplateInput) (ReusePhaseToOnboardingTemplateResult, error) {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return ReusePhaseToOnboardingTemplateResult{}, err
	}
	if !allowed {
		return ReusePhaseToOnboardingTemplateResult{}, models.ErrForbidden
	}

	templateID := strings.TrimSpace(in.TemplateID)
	sourcePhaseID := strings.TrimSpace(in.SourcePhaseTemplateID)
	if templateID == "" || sourcePhaseID == "" {
		return ReusePhaseToOnboardingTemplateResult{}, models.ErrValidation
	}
	if in.PhaseOrder != nil && *in.PhaseOrder < 1 {
		return ReusePhaseToOnboardingTemplateResult{}, models.ErrValidation
	}

	created, err := s.Repo.ReusePhaseToOnboardingTemplate(ctx, data_access.ReusePhaseToOnboardingTemplateParams{
		TemplateID:            templateID,
		SourcePhaseTemplateID: sourcePhaseID,
		PhaseOrder:            in.PhaseOrder,
	})
	if err != nil {
		return ReusePhaseToOnboardingTemplateResult{}, err
	}
	return ReusePhaseToOnboardingTemplateResult{Phase: created}, nil
}

func (s *PhaseTemplateService) ListPhaseTemplates(ctx context.Context, actorUserID string) (ListPhaseTemplatesResult, error) {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return ListPhaseTemplatesResult{}, err
	}
	if !allowed {
		return ListPhaseTemplatesResult{}, models.ErrForbidden
	}

	items, err := s.Repo.ListPhaseTemplates(ctx)
	if err != nil {
		return ListPhaseTemplatesResult{}, err
	}
	return ListPhaseTemplatesResult{Phases: items}, nil
}
