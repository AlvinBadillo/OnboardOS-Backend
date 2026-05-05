package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type StepBlockerRepository interface {
	CanManageStepBlockers(ctx context.Context, userID string) (bool, error)
	CreateStepBlocker(ctx context.Context, p data_access.CreateStepBlockerParams) (models.StepBlocker, error)
	UpdateStepBlockerStatus(ctx context.Context, p data_access.UpdateStepBlockerStatusParams) (models.StepBlocker, error)
}

type StepBlockerService struct {
	Repo  StepBlockerRepository
	Authz RuntimeMutationAuthorizer
}

func NewStepBlockerService(repo StepBlockerRepository, authz ...RuntimeMutationAuthorizer) *StepBlockerService {
	var runtimeAuth RuntimeMutationAuthorizer
	if len(authz) > 0 {
		runtimeAuth = authz[0]
	} else if inferred, ok := repo.(RuntimeMutationAuthorizer); ok {
		runtimeAuth = inferred
	}
	return &StepBlockerService{Repo: repo, Authz: runtimeAuth}
}

type CreateStepBlockerInput struct {
	StepInstanceID string
	Title          string
	Description    *string
}

type CreateStepBlockerResult struct {
	Blocker models.StepBlocker `json:"blocker"`
}

type UpdateStepBlockerStatusInput struct {
	BlockerID       string
	Status          string
	ResolutionNotes *string
	Reason          *string
}

type UpdateStepBlockerStatusResult struct {
	Blocker models.StepBlocker `json:"blocker"`
}

type CloseStepBlockerInput struct {
	BlockerID       string
	ResolutionNotes string
	Reason          *string
}

type CloseStepBlockerResult struct {
	Blocker models.StepBlocker `json:"blocker"`
}

func (s *StepBlockerService) CreateStepBlocker(ctx context.Context, actorUserID string, in CreateStepBlockerInput) (CreateStepBlockerResult, error) {
	allowed, err := s.Repo.CanManageStepBlockers(ctx, actorUserID)
	if err != nil {
		return CreateStepBlockerResult{}, err
	}
	if !allowed {
		return CreateStepBlockerResult{}, models.ErrForbidden
	}

	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	title := strings.TrimSpace(in.Title)
	if stepInstanceID == "" || title == "" {
		return CreateStepBlockerResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return CreateStepBlockerResult{}, err
	}

	description := normalizeOptionalText(in.Description)

	created, err := s.Repo.CreateStepBlocker(ctx, data_access.CreateStepBlockerParams{
		StepInstanceID:  stepInstanceID,
		Title:           title,
		Description:     description,
		CreatedByUserID: strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return CreateStepBlockerResult{}, err
	}

	return CreateStepBlockerResult{Blocker: created}, nil
}

func (s *StepBlockerService) UpdateStepBlockerStatus(ctx context.Context, actorUserID string, in UpdateStepBlockerStatusInput) (UpdateStepBlockerStatusResult, error) {
	allowed, err := s.Repo.CanManageStepBlockers(ctx, actorUserID)
	if err != nil {
		return UpdateStepBlockerStatusResult{}, err
	}
	if !allowed {
		return UpdateStepBlockerStatusResult{}, models.ErrForbidden
	}

	blockerID := strings.TrimSpace(in.BlockerID)
	newStatus := strings.TrimSpace(in.Status)
	if blockerID == "" || newStatus == "" {
		return UpdateStepBlockerStatusResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepBlockerRuntime(ctx, actorUserID, blockerID)
	}); err != nil {
		return UpdateStepBlockerStatusResult{}, err
	}
	switch newStatus {
	case "open", "in_progress", "resolved":
	default:
		return UpdateStepBlockerStatusResult{}, models.ErrValidation
	}

	resolutionNotes := normalizeOptionalText(in.ResolutionNotes)
	if newStatus == "resolved" && resolutionNotes == nil {
		return UpdateStepBlockerStatusResult{}, models.ErrValidation
	}

	updated, err := s.Repo.UpdateStepBlockerStatus(ctx, data_access.UpdateStepBlockerStatusParams{
		BlockerID:       blockerID,
		NewStatus:       newStatus,
		ResolutionNotes: resolutionNotes,
		Reason:          normalizeOptionalText(in.Reason),
		ChangedByUserID: strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return UpdateStepBlockerStatusResult{}, err
	}

	return UpdateStepBlockerStatusResult{Blocker: updated}, nil
}

func (s *StepBlockerService) CloseStepBlocker(ctx context.Context, actorUserID string, in CloseStepBlockerInput) (CloseStepBlockerResult, error) {
	resolutionNotes := strings.TrimSpace(in.ResolutionNotes)
	if strings.TrimSpace(in.BlockerID) == "" || resolutionNotes == "" {
		return CloseStepBlockerResult{}, models.ErrValidation
	}

	updated, err := s.UpdateStepBlockerStatus(ctx, actorUserID, UpdateStepBlockerStatusInput{
		BlockerID:       strings.TrimSpace(in.BlockerID),
		Status:          "resolved",
		ResolutionNotes: &resolutionNotes,
		Reason:          in.Reason,
	})
	if err != nil {
		return CloseStepBlockerResult{}, err
	}

	return CloseStepBlockerResult{Blocker: updated.Blocker}, nil
}

func normalizeOptionalText(v *string) *string {
	if v == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*v)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
