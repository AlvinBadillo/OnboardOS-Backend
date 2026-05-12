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
	GetStepTemplateByID(ctx context.Context, stepTemplateID string) (models.StepTemplateCatalogItem, error)
	UpdateStepTemplate(ctx context.Context, p data_access.UpdateStepTemplateParams) (models.OnboardingTemplateStep, error)
	DeleteStepTemplate(ctx context.Context, stepTemplateID string) error
	ReorderStepsInPhase(ctx context.Context, p data_access.ReorderStepsInPhaseParams) error
}

type StepTemplateService struct {
	Auth StepTemplateAuthorizer
	Repo StepTemplateRepository
}

func NewStepTemplateService(auth StepTemplateAuthorizer, repo StepTemplateRepository) *StepTemplateService {
	return &StepTemplateService{Auth: auth, Repo: repo}
}

type AddStepToPhaseTemplateInput struct {
	PhaseTemplateID    string
	Name               string
	Description        *string
	StepOrder          *int
	IsMandatory        bool
	RequiresApproval   bool
	RequiresAttachment bool
}

type AddStepToPhaseTemplateResult struct {
	Step models.OnboardingTemplateStep
}

type ReuseStepToPhaseTemplateInput struct {
	PhaseTemplateID        string
	SourceStepTemplateID   string
	SourceStepDefinitionID string
	StepOrder              *int
}

type ReuseStepToPhaseTemplateResult struct {
	Step models.OnboardingTemplateStep
}

type ListStepTemplatesResult struct {
	Steps []models.StepTemplateCatalogItem
}

type GetStepTemplateByIDResult struct {
	Step models.StepTemplateCatalogItem
}

type UpdateStepTemplateInput struct {
	StepTemplateID     string
	Name               *string
	Description        *string
	IsMandatory        *bool
	RequiresApproval   *bool
	RequiresAttachment *bool
}

type UpdateStepTemplateResult struct {
	Step models.OnboardingTemplateStep
}

type ReorderStepsInPhaseInput struct {
	PhaseTemplateID string
	StepTemplateIDs []string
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
	var description *string
	if in.Description != nil {
		trimmed := strings.TrimSpace(*in.Description)
		if trimmed != "" {
			description = &trimmed
		}
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
		return AddStepToPhaseTemplateResult{}, models.ErrValidation
	}

	step, err := s.Repo.AddStepToPhaseTemplate(ctx, data_access.AddStepToPhaseTemplateParams{
		PhaseTemplateID:    phaseTemplateID,
		Name:               name,
		Description:        description,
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
	sourceStepDefinitionID := strings.TrimSpace(in.SourceStepDefinitionID)
	if phaseTemplateID == "" || (sourceStepID == "" && sourceStepDefinitionID == "") {
		return ReuseStepToPhaseTemplateResult{}, models.ErrValidation
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
		return ReuseStepToPhaseTemplateResult{}, models.ErrValidation
	}

	step, err := s.Repo.ReuseStepToPhaseTemplate(ctx, data_access.ReuseStepToPhaseTemplateParams{
		PhaseTemplateID:        phaseTemplateID,
		SourceStepTemplateID:   sourceStepID,
		SourceStepDefinitionID: sourceStepDefinitionID,
		StepOrder:              in.StepOrder,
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

func (s *StepTemplateService) GetStepTemplateByID(ctx context.Context, actorUserID string, stepTemplateID string) (GetStepTemplateByIDResult, error) {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return GetStepTemplateByIDResult{}, err
	}
	if !allowed {
		return GetStepTemplateByIDResult{}, models.ErrForbidden
	}

	stepTemplateID = strings.TrimSpace(stepTemplateID)
	if stepTemplateID == "" {
		return GetStepTemplateByIDResult{}, models.ErrValidation
	}

	step, err := s.Repo.GetStepTemplateByID(ctx, stepTemplateID)
	if err != nil {
		return GetStepTemplateByIDResult{}, err
	}
	return GetStepTemplateByIDResult{Step: step}, nil
}

func (s *StepTemplateService) UpdateStepTemplate(ctx context.Context, actorUserID string, in UpdateStepTemplateInput) (UpdateStepTemplateResult, error) {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return UpdateStepTemplateResult{}, err
	}
	if !allowed {
		return UpdateStepTemplateResult{}, models.ErrForbidden
	}

	stepTemplateID := strings.TrimSpace(in.StepTemplateID)
	if stepTemplateID == "" {
		return UpdateStepTemplateResult{}, models.ErrValidation
	}
	if in.Name == nil && in.Description == nil && in.IsMandatory == nil && in.RequiresApproval == nil && in.RequiresAttachment == nil {
		return UpdateStepTemplateResult{}, models.ErrValidation
	}

	var name *string
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
		if trimmed == "" {
			return UpdateStepTemplateResult{}, models.ErrValidation
		}
		name = &trimmed
	}
	var description *string
	descriptionSet := in.Description != nil
	if in.Description != nil {
		trimmed := strings.TrimSpace(*in.Description)
		if trimmed != "" {
			description = &trimmed
		}
	}

	step, err := s.Repo.UpdateStepTemplate(ctx, data_access.UpdateStepTemplateParams{
		StepTemplateID:     stepTemplateID,
		Name:               name,
		Description:        description,
		DescriptionSet:     descriptionSet,
		IsMandatory:        in.IsMandatory,
		RequiresApproval:   in.RequiresApproval,
		RequiresAttachment: in.RequiresAttachment,
	})
	if err != nil {
		return UpdateStepTemplateResult{}, err
	}
	return UpdateStepTemplateResult{Step: step}, nil
}

func (s *StepTemplateService) DeleteStepTemplate(ctx context.Context, actorUserID string, stepTemplateID string) error {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	stepTemplateID = strings.TrimSpace(stepTemplateID)
	if stepTemplateID == "" {
		return models.ErrValidation
	}

	return s.Repo.DeleteStepTemplate(ctx, stepTemplateID)
}

func (s *StepTemplateService) ReorderStepsInPhase(ctx context.Context, actorUserID string, in ReorderStepsInPhaseInput) error {
	allowed, err := s.Auth.CanManageStepTemplates(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	phaseTemplateID := strings.TrimSpace(in.PhaseTemplateID)
	if phaseTemplateID == "" || len(in.StepTemplateIDs) == 0 {
		return models.ErrValidation
	}

	stepIDs := make([]string, 0, len(in.StepTemplateIDs))
	seen := make(map[string]struct{}, len(in.StepTemplateIDs))
	for _, rawID := range in.StepTemplateIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			return models.ErrValidation
		}
		if _, ok := seen[id]; ok {
			return models.ErrValidation
		}
		seen[id] = struct{}{}
		stepIDs = append(stepIDs, id)
	}

	return s.Repo.ReorderStepsInPhase(ctx, data_access.ReorderStepsInPhaseParams{
		PhaseTemplateID: phaseTemplateID,
		StepTemplateIDs: stepIDs,
	})
}
