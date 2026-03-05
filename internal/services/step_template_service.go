package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type StepTemplateAuthorizer interface {
	CanManageStepTemplates(ctx context.Context, userID string) (bool, error)
}

type StepTemplateRepository interface {
	AddStepToPhaseTemplate(ctx context.Context, p data_access.AddStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error)
	ReuseStepToPhaseTemplate(ctx context.Context, p data_access.ReuseStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error)
	ListStepTemplates(ctx context.Context) ([]models.StepTemplateCatalogItem, error)
}

type StepTemplateService struct {
	Auth StepTemplateAuthorizer
	Repo StepTemplateRepository
}

func NewStepTemplateService(auth StepTemplateAuthorizer, repo StepTemplateRepository) *StepTemplateService {
	return &StepTemplateService{Auth: auth, Repo: repo}
}

type AddStepToPhaseTemplateInput struct {
	PhaseTemplateID     string
	Name                string
	StepOrder           *int
	IsMandatory         bool
	RequiresApproval    bool
	RequiresAttachment  bool
}

type AddStepToPhaseTemplateResult struct {
	Step models.OnboardingTemplateStep
}

type ReuseStepToPhaseTemplateInput struct {
	PhaseTemplateID      string
	SourceStepTemplateID string
	StepOrder            *int
}

type ReuseStepToPhaseTemplateResult struct {
	Step models.OnboardingTemplateStep
}

type ListStepTemplatesResult struct {
	Steps []models.StepTemplateCatalogItem
}

func (s *StepTemplateService) AddStepToPhaseTemplate(ctx context.Context, actorUserID string, in AddStepToPhaseTemplateInput) (AddStepToPhaseTemplateResult, error) {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return AddStepToPhaseTemplateResult{}, err
	}
	if !allowed {
		return AddStepToPhaseTemplateResult{}, models.ErrForbidden
	}

	phaseTemplateID := strings.TrimSpace(in.PhaseTemplateID)
	name := strings.TrimSpace(in.Name)
	if phaseTemplateID == "" || name == "" {
		return AddStepToPhaseTemplateResult{}, models.ErrValidation
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
		return AddStepToPhaseTemplateResult{}, models.ErrValidation
	}

	step, err := s.Repo.AddStepToPhaseTemplate(ctx, data_access.AddStepToPhaseTemplateParams{
		PhaseTemplateID:    phaseTemplateID,
		Name:               name,
		StepOrder:          in.StepOrder,
		IsMandatory:        in.IsMandatory,
		RequiresApproval:   in.RequiresApproval,
		RequiresAttachment: in.RequiresAttachment,
	})
	if err != nil {
		return AddStepToPhaseTemplateResult{}, err
	}
	return AddStepToPhaseTemplateResult{Step: step}, nil
}

func (s *StepTemplateService) ReuseStepToPhaseTemplate(ctx context.Context, actorUserID string, in ReuseStepToPhaseTemplateInput) (ReuseStepToPhaseTemplateResult, error) {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return ReuseStepToPhaseTemplateResult{}, err
	}
	if !allowed {
		return ReuseStepToPhaseTemplateResult{}, models.ErrForbidden
	}

	phaseTemplateID := strings.TrimSpace(in.PhaseTemplateID)
	sourceStepID := strings.TrimSpace(in.SourceStepTemplateID)
	if phaseTemplateID == "" || sourceStepID == "" {
		return ReuseStepToPhaseTemplateResult{}, models.ErrValidation
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
		return ReuseStepToPhaseTemplateResult{}, models.ErrValidation
	}

	step, err := s.Repo.ReuseStepToPhaseTemplate(ctx, data_access.ReuseStepToPhaseTemplateParams{
		PhaseTemplateID:      phaseTemplateID,
		SourceStepTemplateID: sourceStepID,
		StepOrder:            in.StepOrder,
	})
	if err != nil {
		return ReuseStepToPhaseTemplateResult{}, err
	}
	return ReuseStepToPhaseTemplateResult{Step: step}, nil
}

func (s *StepTemplateService) ListStepTemplates(ctx context.Context, actorUserID string) (ListStepTemplatesResult, error) {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return ListStepTemplatesResult{}, err
	}
	if !allowed {
		return ListStepTemplatesResult{}, models.ErrForbidden
	}

	steps, err := s.Repo.ListStepTemplates(ctx)
	if err != nil {
		return ListStepTemplatesResult{}, err
	}
	return ListStepTemplatesResult{Steps: steps}, nil
}
