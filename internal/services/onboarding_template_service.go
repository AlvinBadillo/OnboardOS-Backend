package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type OnboardingTemplateAuthorizer interface {
	CanManageOnboardingTemplates(ctx context.Context, userID string) (bool, error)
}

type OnboardingTemplateRepository interface {
	ExistsOnboardingTemplateNameCI(ctx context.Context, name string) (bool, error)
	CreateOnboardingTemplate(ctx context.Context, p data_access.CreateOnboardingTemplateParams) (models.OnboardingTemplate, error)
	ListOnboardingTemplates(ctx context.Context, search string, limit int, offset int) ([]models.OnboardingTemplate, error)
	GetOnboardingTemplateByID(ctx context.Context, templateID string) (models.OnboardingTemplate, error)
	UpdateOnboardingTemplate(ctx context.Context, p data_access.UpdateOnboardingTemplateParams) (models.OnboardingTemplate, error)
	PublishOnboardingTemplate(ctx context.Context, templateID string) (models.OnboardingTemplate, error)
}

type OnboardingTemplateService struct {
	Auth OnboardingTemplateAuthorizer
	Repo OnboardingTemplateRepository
}

func NewOnboardingTemplateService(auth OnboardingTemplateAuthorizer, repo OnboardingTemplateRepository) *OnboardingTemplateService {
	return &OnboardingTemplateService{Auth: auth, Repo: repo}
}

type CreateOnboardingTemplateTaskInput struct {
	Name                   string
	Description            *string
	IsMandatory            bool
	RequiresApproval       bool
	RequiresAttachment     bool
	SourceStepDefinitionID string
}

type CreateOnboardingTemplatePhaseInput struct {
	Name                    string
	Description             *string
	Tasks                   []CreateOnboardingTemplateTaskInput
	SourcePhaseDefinitionID string
}

type CreateOnboardingTemplateInput struct {
	Name     string
	Status   string
	Category string
	Phases   []CreateOnboardingTemplatePhaseInput
}

type CreateOnboardingTemplateResult struct {
	OnboardingTemplate models.OnboardingTemplate
}

type ListOnboardingTemplatesInput struct {
	Search string
	Limit  int
	Offset int
}

type ListOnboardingTemplatesResult struct {
	OnboardingTemplates []models.OnboardingTemplate
}

type GetOnboardingTemplateByIDResult struct {
	OnboardingTemplate models.OnboardingTemplate
}

type UpdateOnboardingTemplateInput struct {
	TemplateID string
	Name       *string
	Category   *string
}

type UpdateOnboardingTemplateResult struct {
	OnboardingTemplate models.OnboardingTemplate
}

type PublishOnboardingTemplateResult struct {
	OnboardingTemplate models.OnboardingTemplate
}

func (s *OnboardingTemplateService) CreateOnboardingTemplate(ctx context.Context, actorUserID string, in CreateOnboardingTemplateInput) (CreateOnboardingTemplateResult, error) {
	allowed, err := s.Auth.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}
	if !allowed {
		return CreateOnboardingTemplateResult{}, models.ErrForbidden
	}

	if in.Status == "published" {
	} else if in.Status != "draft" {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}
	category := strings.TrimSpace(in.Category)
	if category == "" {
		category = "general"
	}

	name := strings.TrimSpace(in.Name)
	if name == "" {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}

	if len(in.Phases) == 0 {
		return CreateOnboardingTemplateResult{}, models.ErrValidation
	}

	for _, phase := range in.Phases {
		sourcePhaseDefinitionID := strings.TrimSpace(phase.SourcePhaseDefinitionID)
		if sourcePhaseDefinitionID == "" && strings.TrimSpace(phase.Name) == "" {
			return CreateOnboardingTemplateResult{}, models.ErrValidation
		}
		if sourcePhaseDefinitionID == "" && len(phase.Tasks) == 0 {
			return CreateOnboardingTemplateResult{}, models.ErrValidation
		}
		for _, task := range phase.Tasks {
			if strings.TrimSpace(task.SourceStepDefinitionID) == "" && strings.TrimSpace(task.Name) == "" {
				return CreateOnboardingTemplateResult{}, models.ErrValidation
			}
		}
	}

	exists, err := s.Repo.ExistsOnboardingTemplateNameCI(ctx, name)
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}
	if exists {
		return CreateOnboardingTemplateResult{}, models.ErrConflict
	}

	phases := make([]data_access.CreateOnboardingTemplatePhaseParams, 0, len(in.Phases))
	for _, phase := range in.Phases {
		sourcePhaseDefinitionID := strings.TrimSpace(phase.SourcePhaseDefinitionID)
		var phaseDescription *string
		if phase.Description != nil {
			trimmed := strings.TrimSpace(*phase.Description)
			if trimmed != "" {
				phaseDescription = &trimmed
			}
		}
		tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(phase.Tasks))
		if sourcePhaseDefinitionID == "" {
			for _, task := range phase.Tasks {
				var description *string
				if task.Description != nil {
					trimmed := strings.TrimSpace(*task.Description)
					if trimmed != "" {
						description = &trimmed
					}
				}
				tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
					Name:                   strings.TrimSpace(task.Name),
					Description:            description,
					IsMandatory:            task.IsMandatory,
					RequiresApproval:       task.RequiresApproval,
					RequiresAttachment:     task.RequiresAttachment,
					SourceStepDefinitionID: strings.TrimSpace(task.SourceStepDefinitionID),
				})
			}
		}
		phases = append(phases, data_access.CreateOnboardingTemplatePhaseParams{
			Name:                    strings.TrimSpace(phase.Name),
			Description:             phaseDescription,
			Tasks:                   tasks,
			SourcePhaseDefinitionID: sourcePhaseDefinitionID,
		})
	}

	created, err := s.Repo.CreateOnboardingTemplate(ctx, data_access.CreateOnboardingTemplateParams{
		Name:     name,
		Version:  1,
		Status:   in.Status,
		Category: category,
		Phases:   phases,
	})
	if err != nil {
		return CreateOnboardingTemplateResult{}, err
	}

	return CreateOnboardingTemplateResult{OnboardingTemplate: created}, nil
}

func (s *OnboardingTemplateService) ListOnboardingTemplates(ctx context.Context, actorUserID string, in ListOnboardingTemplatesInput) (ListOnboardingTemplatesResult, error) {
	allowed, err := s.Auth.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return ListOnboardingTemplatesResult{}, err
	}
	if !allowed {
		return ListOnboardingTemplatesResult{}, models.ErrForbidden
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}

	out, err := s.Repo.ListOnboardingTemplates(ctx, in.Search, limit, offset)
	if err != nil {
		return ListOnboardingTemplatesResult{}, err
	}
	return ListOnboardingTemplatesResult{OnboardingTemplates: out}, nil
}

func (s *OnboardingTemplateService) GetOnboardingTemplateByID(ctx context.Context, actorUserID string, templateID string) (GetOnboardingTemplateByIDResult, error) {
	allowed, err := s.Auth.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return GetOnboardingTemplateByIDResult{}, err
	}
	if !allowed {
		return GetOnboardingTemplateByIDResult{}, models.ErrForbidden
	}

	out, err := s.Repo.GetOnboardingTemplateByID(ctx, templateID)
	if err != nil {
		return GetOnboardingTemplateByIDResult{}, err
	}
	return GetOnboardingTemplateByIDResult{OnboardingTemplate: out}, nil
}

func (s *OnboardingTemplateService) UpdateOnboardingTemplate(ctx context.Context, actorUserID string, in UpdateOnboardingTemplateInput) (UpdateOnboardingTemplateResult, error) {
	allowed, err := s.Auth.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return UpdateOnboardingTemplateResult{}, err
	}
	if !allowed {
		return UpdateOnboardingTemplateResult{}, models.ErrForbidden
	}

	templateID := strings.TrimSpace(in.TemplateID)
	if templateID == "" {
		return UpdateOnboardingTemplateResult{}, models.ErrValidation
	}
	if in.Name == nil && in.Category == nil {
		return UpdateOnboardingTemplateResult{}, models.ErrValidation
	}

	var name *string
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" {
			return UpdateOnboardingTemplateResult{}, models.ErrValidation
		}
		name = &trimmed
	}

	var category *string
	if in.Category != nil {
		trimmed := strings.TrimSpace(*in.Category)
		if trimmed == "" {
			trimmed = "general"
		}
		category = &trimmed
	}

	out, err := s.Repo.UpdateOnboardingTemplate(ctx, data_access.UpdateOnboardingTemplateParams{
		TemplateID: templateID,
		Name:       name,
		Category:   category,
	})
	if err != nil {
		return UpdateOnboardingTemplateResult{}, err
	}
	return UpdateOnboardingTemplateResult{OnboardingTemplate: out}, nil
}

func (s *OnboardingTemplateService) PublishOnboardingTemplate(ctx context.Context, actorUserID string, templateID string) (PublishOnboardingTemplateResult, error) {
	allowed, err := s.Auth.CanManageOnboardingTemplates(ctx, actorUserID)
	if err != nil {
		return PublishOnboardingTemplateResult{}, err
	}
	if !allowed {
		return PublishOnboardingTemplateResult{}, models.ErrForbidden
	}

	id := strings.TrimSpace(templateID)
	if id == "" {
		return PublishOnboardingTemplateResult{}, models.ErrValidation
	}

	template, err := s.Repo.GetOnboardingTemplateByID(ctx, id)
	if err != nil {
		return PublishOnboardingTemplateResult{}, err
	}

	if issues := validateTemplateForPublish(template); len(issues) > 0 {
		return PublishOnboardingTemplateResult{}, TemplatePublishValidationError{Issues: issues}
	}

	out, err := s.Repo.PublishOnboardingTemplate(ctx, id)
	if err != nil {
		return PublishOnboardingTemplateResult{}, err
	}
	return PublishOnboardingTemplateResult{OnboardingTemplate: out}, nil
}
