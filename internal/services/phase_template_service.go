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
	GetPhaseTemplateByID(ctx context.Context, phaseTemplateID string) (models.PhaseTemplateCatalogItem, error)
	UpdatePhaseTemplate(ctx context.Context, p data_access.UpdatePhaseTemplateParams) (models.OnboardingTemplatePhase, error)
	DeletePhaseTemplate(ctx context.Context, phaseTemplateID string) error
	ReorderPhasesInTemplate(ctx context.Context, p data_access.ReorderPhasesInTemplateParams) error
}

type PhaseTemplateService struct {
	Auth PhaseTemplateAuthorizer
	Repo PhaseTemplateRepository
}

func NewPhaseTemplateService(auth PhaseTemplateAuthorizer, repo PhaseTemplateRepository) *PhaseTemplateService {
	return &PhaseTemplateService{Auth: auth, Repo: repo}
}

type AddPhaseToOnboardingTemplateInput struct {
	TemplateID  string
	Name        string
	Description *string
	PhaseOrder  *int
	Tasks       []CreateOnboardingTemplateTaskInput
}

type AddPhaseToOnboardingTemplateResult struct {
	Phase models.OnboardingTemplatePhase
}

type ReusePhaseToOnboardingTemplateInput struct {
	TemplateID              string
	SourcePhaseTemplateID   string
	SourcePhaseDefinitionID string
	PhaseOrder              *int
}

type ReusePhaseToOnboardingTemplateResult struct {
	Phase models.OnboardingTemplatePhase
}

type ListPhaseTemplatesResult struct {
	Phases []models.PhaseTemplateCatalogItem
}

type GetPhaseTemplateByIDResult struct {
	Phase models.PhaseTemplateCatalogItem
}

type UpdatePhaseTemplateInput struct {
	PhaseTemplateID string
	Name            *string
	Description     *string
	PhaseOrder      *int
}

type UpdatePhaseTemplateResult struct {
	Phase models.OnboardingTemplatePhase
}

type ReorderPhasesInTemplateInput struct {
	TemplateID       string
	PhaseTemplateIDs []string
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

	var phaseDescription *string
	if in.Description != nil {
		trimmed := strings.TrimSpace(*in.Description)
		if trimmed != "" {
			phaseDescription = &trimmed
		}
	}

	tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(in.Tasks))
	for _, task := range in.Tasks {
		taskName := strings.TrimSpace(task.Name)
		if taskName == "" {
			return AddPhaseToOnboardingTemplateResult{}, models.ErrValidation
		}
		var description *string
		if task.Description != nil {
			trimmed := strings.TrimSpace(*task.Description)
			if trimmed != "" {
				description = &trimmed
			}
		}
		tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
			Name:               taskName,
			Description:        description,
			IsMandatory:        task.IsMandatory,
			RequiresApproval:   task.RequiresApproval,
			RequiresAttachment: task.RequiresAttachment,
		})
	}

	added, err := s.Repo.AddPhaseToOnboardingTemplate(ctx, data_access.AddPhaseToOnboardingTemplateParams{
		TemplateID:  templateID,
		Name:        name,
		Description: phaseDescription,
		PhaseOrder:  in.PhaseOrder,
		Tasks:       tasks,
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
	sourcePhaseDefinitionID := strings.TrimSpace(in.SourcePhaseDefinitionID)
	if templateID == "" || (sourcePhaseID == "" && sourcePhaseDefinitionID == "") {
		return ReusePhaseToOnboardingTemplateResult{}, models.ErrValidation
	}
	if in.PhaseOrder != nil && *in.PhaseOrder < 1 {
		return ReusePhaseToOnboardingTemplateResult{}, models.ErrValidation
	}

	created, err := s.Repo.ReusePhaseToOnboardingTemplate(ctx, data_access.ReusePhaseToOnboardingTemplateParams{
		TemplateID:              templateID,
		SourcePhaseTemplateID:   sourcePhaseID,
		SourcePhaseDefinitionID: sourcePhaseDefinitionID,
		PhaseOrder:              in.PhaseOrder,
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

func (s *PhaseTemplateService) GetPhaseTemplateByID(ctx context.Context, actorUserID string, phaseTemplateID string) (GetPhaseTemplateByIDResult, error) {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return GetPhaseTemplateByIDResult{}, err
	}
	if !allowed {
		return GetPhaseTemplateByIDResult{}, models.ErrForbidden
	}

	phaseTemplateID = strings.TrimSpace(phaseTemplateID)
	if phaseTemplateID == "" {
		return GetPhaseTemplateByIDResult{}, models.ErrValidation
	}

	item, err := s.Repo.GetPhaseTemplateByID(ctx, phaseTemplateID)
	if err != nil {
		return GetPhaseTemplateByIDResult{}, err
	}
	return GetPhaseTemplateByIDResult{Phase: item}, nil
}

func (s *PhaseTemplateService) UpdatePhaseTemplate(ctx context.Context, actorUserID string, in UpdatePhaseTemplateInput) (UpdatePhaseTemplateResult, error) {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return UpdatePhaseTemplateResult{}, err
	}
	if !allowed {
		return UpdatePhaseTemplateResult{}, models.ErrForbidden
	}

	phaseTemplateID := strings.TrimSpace(in.PhaseTemplateID)
	if phaseTemplateID == "" {
		return UpdatePhaseTemplateResult{}, models.ErrValidation
	}
	if in.Name == nil && in.Description == nil && in.PhaseOrder == nil {
		return UpdatePhaseTemplateResult{}, models.ErrValidation
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return UpdatePhaseTemplateResult{}, models.ErrValidation
	}
	if in.PhaseOrder != nil && *in.PhaseOrder < 1 {
		return UpdatePhaseTemplateResult{}, models.ErrValidation
	}

	var name *string
	if in.Name != nil {
		trimmed := strings.TrimSpace(*in.Name)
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

	phase, err := s.Repo.UpdatePhaseTemplate(ctx, data_access.UpdatePhaseTemplateParams{
		PhaseTemplateID: phaseTemplateID,
		Name:            name,
		Description:     description,
		DescriptionSet:  descriptionSet,
		PhaseOrder:      in.PhaseOrder,
	})
	if err != nil {
		return UpdatePhaseTemplateResult{}, err
	}

	return UpdatePhaseTemplateResult{Phase: phase}, nil
}

func (s *PhaseTemplateService) DeletePhaseTemplate(ctx context.Context, actorUserID string, phaseTemplateID string) error {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	phaseTemplateID = strings.TrimSpace(phaseTemplateID)
	if phaseTemplateID == "" {
		return models.ErrValidation
	}

	return s.Repo.DeletePhaseTemplate(ctx, phaseTemplateID)
}

func (s *PhaseTemplateService) ReorderPhasesInTemplate(ctx context.Context, actorUserID string, in ReorderPhasesInTemplateInput) error {
	allowed, err := s.Auth.CanManagePhaseTemplates(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	templateID := strings.TrimSpace(in.TemplateID)
	if templateID == "" || len(in.PhaseTemplateIDs) == 0 {
		return models.ErrValidation
	}

	phaseIDs := make([]string, 0, len(in.PhaseTemplateIDs))
	seen := make(map[string]struct{}, len(in.PhaseTemplateIDs))
	for _, rawID := range in.PhaseTemplateIDs {
		id := strings.TrimSpace(rawID)
		if id == "" {
			return models.ErrValidation
		}
		if _, ok := seen[id]; ok {
			return models.ErrValidation
		}
		seen[id] = struct{}{}
		phaseIDs = append(phaseIDs, id)
	}

	return s.Repo.ReorderPhasesInTemplate(ctx, data_access.ReorderPhasesInTemplateParams{
		TemplateID:       templateID,
		PhaseTemplateIDs: phaseIDs,
	})
}
