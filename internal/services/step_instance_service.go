package services

import (
	"context"
	"strings"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type StepInstanceRepository interface {
	CanManageStepInstances(ctx context.Context, userID string) (bool, error)
	CanUpdateAssignedStepStatus(ctx context.Context, userID string, stepInstanceID string) (bool, error)
	CreateStepInstance(ctx context.Context, p data_access.CreateStepInstanceParams) (models.StepInstance, error)
	CreateClientStep(ctx context.Context, p data_access.CreateClientStepParams) (models.StepInstance, error)
	CanAssignStepOwners(ctx context.Context, userID string) (bool, error)
	IsAssignableStepOwner(ctx context.Context, stepInstanceID string, userID string) (bool, error)
	AssignStepOwner(ctx context.Context, p data_access.AssignStepOwnerParams) (models.StepInstance, error)
	UpdateStepNotes(ctx context.Context, p data_access.UpdateStepNotesParams) (models.StepInstance, error)
	UpdateStepStatus(ctx context.Context, p data_access.UpdateStepStatusParams) (data_access.UpdateStepStatusStoreResult, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	IsAssignedApprover(ctx context.Context, stepInstanceID string, userID string) (bool, error)
	AssignStepApprover(ctx context.Context, p data_access.AssignStepApproverParams) (models.StepInstance, error)
	SubmitStepForApproval(ctx context.Context, p data_access.SubmitStepForApprovalParams) (models.StepInstance, error)
	DecideStepApproval(ctx context.Context, p data_access.DecideStepApprovalParams) (models.StepInstance, error)
}

type StepInstanceService struct {
	Steps StepInstanceRepository
	Authz RuntimeMutationAuthorizer
}

func NewStepInstanceService(steps StepInstanceRepository, authz ...RuntimeMutationAuthorizer) *StepInstanceService {
	var runtimeAuth RuntimeMutationAuthorizer
	if len(authz) > 0 {
		runtimeAuth = authz[0]
	} else if inferred, ok := steps.(RuntimeMutationAuthorizer); ok {
		runtimeAuth = inferred
	}
	return &StepInstanceService{Steps: steps, Authz: runtimeAuth}
}

type CreateStepInstanceInput struct {
	PhaseInstanceID string
	StepTemplateID  string
	Status          string
	Responsibility  string
	OwnerUserID     *string
	Notes           *string
}

type CreateStepInstanceResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

type CreateClientStepInput struct {
	PhaseInstanceID string
	Name            string
	Description     *string
	StepOrder       *int
	Status          string
	Responsibility  string
	OwnerUserID     *string
	Notes           *string
}

type AssignStepOwnerInput struct {
	StepInstanceID string
	OwnerUserID    string
	Reason         *string
}

type AssignStepOwnerResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

type UpdateStepNotesInput struct {
	StepInstanceID string
	Notes          *string
}

type UpdateStepNotesResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

type UpdateStepStatusInput struct {
	StepInstanceID   string
	Status           string
	CompletionMethod string
}

type UpdateStepStatusResult struct {
	StepInstance       models.StepInstance `json:"step_instance"`
	PhaseAutoCompleted bool                `json:"phase_auto_completed"`
	PhaseReopened      bool                `json:"phase_reopened"`
	NextPhaseActivated bool                `json:"next_phase_activated"`
}

type AssignStepApproverInput struct {
	StepInstanceID string
	ApproverUserID string
	Reason         *string
}

type AssignStepApproverResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

type SubmitStepForApprovalInput struct {
	StepInstanceID string
}

type SubmitStepForApprovalResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

type DecideStepApprovalInput struct {
	StepInstanceID string
	Reason         *string
}

type DecideStepApprovalResult struct {
	StepInstance models.StepInstance `json:"step_instance"`
}

func (s *StepInstanceService) CreateStepInstance(ctx context.Context, actorUserID string, in CreateStepInstanceInput) (CreateStepInstanceResult, error) {
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return CreateStepInstanceResult{}, err
	}
	if !allowed {
		return CreateStepInstanceResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	stepTemplateID := strings.TrimSpace(in.StepTemplateID)
	if phaseInstanceID == "" || stepTemplateID == "" {
		return CreateStepInstanceResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutatePhaseInstanceRuntime(ctx, actorUserID, phaseInstanceID)
	}); err != nil {
		return CreateStepInstanceResult{}, err
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "not_started"
	}
	switch status {
	case "not_started", "in_progress", "completed", "skipped", "blocked", "submitted":
	default:
		return CreateStepInstanceResult{}, models.ErrValidation
	}

	responsibility := strings.TrimSpace(in.Responsibility)
	if responsibility == "" {
		responsibility = "client"
	}

	created, err := s.Steps.CreateStepInstance(ctx, data_access.CreateStepInstanceParams{
		PhaseInstanceID: phaseInstanceID,
		StepTemplateID:  stepTemplateID,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     in.OwnerUserID,
		Notes:           in.Notes,
	})
	if err != nil {
		return CreateStepInstanceResult{}, err
	}

	return CreateStepInstanceResult{StepInstance: created}, nil
}

func (s *StepInstanceService) CreateClientStep(ctx context.Context, actorUserID string, in CreateClientStepInput) (CreateStepInstanceResult, error) {
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return CreateStepInstanceResult{}, err
	}
	if !allowed {
		return CreateStepInstanceResult{}, models.ErrForbidden
	}

	phaseInstanceID := strings.TrimSpace(in.PhaseInstanceID)
	name := strings.TrimSpace(in.Name)
	if phaseInstanceID == "" || name == "" {
		return CreateStepInstanceResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutatePhaseInstanceRuntime(ctx, actorUserID, phaseInstanceID)
	}); err != nil {
		return CreateStepInstanceResult{}, err
	}
	if in.StepOrder != nil && *in.StepOrder < 1 {
		return CreateStepInstanceResult{}, models.ErrValidation
	}

	status := strings.TrimSpace(in.Status)
	if status == "" {
		status = "not_started"
	}
	switch status {
	case "not_started", "in_progress", "completed", "skipped", "blocked":
	default:
		return CreateStepInstanceResult{}, models.ErrValidation
	}

	responsibility := strings.TrimSpace(in.Responsibility)
	if responsibility == "" {
		responsibility = "client"
	}

	created, err := s.Steps.CreateClientStep(ctx, data_access.CreateClientStepParams{
		PhaseInstanceID: phaseInstanceID,
		Name:            name,
		Description:     in.Description,
		StepOrder:       in.StepOrder,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     in.OwnerUserID,
		Notes:           in.Notes,
	})
	if err != nil {
		return CreateStepInstanceResult{}, err
	}

	return CreateStepInstanceResult{StepInstance: created}, nil
}

func (s *StepInstanceService) AssignStepApprover(ctx context.Context, actorUserID string, in AssignStepApproverInput) (AssignStepApproverResult, error) {
	allowed, err := s.Steps.CanAssignStepOwners(ctx, actorUserID)
	if err != nil {
		return AssignStepApproverResult{}, err
	}
	if !allowed {
		return AssignStepApproverResult{}, models.ErrForbidden
	}
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	approverUserID := strings.TrimSpace(in.ApproverUserID)
	if stepInstanceID == "" || approverUserID == "" {
		return AssignStepApproverResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return AssignStepApproverResult{}, err
	}
	assignable, err := s.Steps.IsAssignableStepOwner(ctx, stepInstanceID, approverUserID)
	if err != nil {
		return AssignStepApproverResult{}, err
	}
	if !assignable {
		return AssignStepApproverResult{}, models.ErrValidation
	}
	out, err := s.Steps.AssignStepApprover(ctx, data_access.AssignStepApproverParams{
		StepInstanceID:  stepInstanceID,
		ApproverUserID:  approverUserID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
	if err != nil {
		return AssignStepApproverResult{}, err
	}
	return AssignStepApproverResult{StepInstance: out}, nil
}

func (s *StepInstanceService) SubmitStepForApproval(ctx context.Context, actorUserID string, in SubmitStepForApprovalInput) (SubmitStepForApprovalResult, error) {
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	if stepInstanceID == "" {
		return SubmitStepForApprovalResult{}, models.ErrValidation
	}
	if err := s.canUpdateStepStatus(ctx, actorUserID, stepInstanceID); err != nil {
		return SubmitStepForApprovalResult{}, err
	}
	out, err := s.Steps.SubmitStepForApproval(ctx, data_access.SubmitStepForApprovalParams{
		StepInstanceID:    stepInstanceID,
		SubmittedByUserID: strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return SubmitStepForApprovalResult{}, err
	}
	return SubmitStepForApprovalResult{StepInstance: out}, nil
}

func (s *StepInstanceService) ApproveSubmittedStep(ctx context.Context, actorUserID string, in DecideStepApprovalInput) (DecideStepApprovalResult, error) {
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	if stepInstanceID == "" {
		return DecideStepApprovalResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return DecideStepApprovalResult{}, err
	}
	isApprover, err := s.Steps.IsAssignedApprover(ctx, stepInstanceID, strings.TrimSpace(actorUserID))
	if err != nil {
		return DecideStepApprovalResult{}, err
	}
	isAdmin := false
	if !isApprover {
		isAdmin, err = s.Steps.IsAdmin(ctx, strings.TrimSpace(actorUserID))
		if err != nil {
			return DecideStepApprovalResult{}, err
		}
	}
	if !isApprover && !isAdmin {
		return DecideStepApprovalResult{}, models.ErrForbidden
	}
	out, err := s.Steps.DecideStepApproval(ctx, data_access.DecideStepApprovalParams{
		StepInstanceID:  stepInstanceID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Approve:         true,
	})
	if err != nil {
		return DecideStepApprovalResult{}, err
	}
	return DecideStepApprovalResult{StepInstance: out}, nil
}

func (s *StepInstanceService) RejectSubmittedStep(ctx context.Context, actorUserID string, in DecideStepApprovalInput) (DecideStepApprovalResult, error) {
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	if stepInstanceID == "" {
		return DecideStepApprovalResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return DecideStepApprovalResult{}, err
	}
	reason := ""
	if in.Reason != nil {
		reason = strings.TrimSpace(*in.Reason)
	}
	if reason == "" {
		return DecideStepApprovalResult{}, models.ErrValidation
	}
	isApprover, err := s.Steps.IsAssignedApprover(ctx, stepInstanceID, strings.TrimSpace(actorUserID))
	if err != nil {
		return DecideStepApprovalResult{}, err
	}
	isAdmin := false
	if !isApprover {
		isAdmin, err = s.Steps.IsAdmin(ctx, strings.TrimSpace(actorUserID))
		if err != nil {
			return DecideStepApprovalResult{}, err
		}
	}
	if !isApprover && !isAdmin {
		return DecideStepApprovalResult{}, models.ErrForbidden
	}
	out, err := s.Steps.DecideStepApproval(ctx, data_access.DecideStepApprovalParams{
		StepInstanceID:  stepInstanceID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Approve:         false,
		Reason:          &reason,
	})
	if err != nil {
		return DecideStepApprovalResult{}, err
	}
	return DecideStepApprovalResult{StepInstance: out}, nil
}

func (s *StepInstanceService) AssignStepOwner(ctx context.Context, actorUserID string, in AssignStepOwnerInput) (AssignStepOwnerResult, error) {
	allowed, err := s.Steps.CanAssignStepOwners(ctx, actorUserID)
	if err != nil {
		return AssignStepOwnerResult{}, err
	}
	if !allowed {
		return AssignStepOwnerResult{}, models.ErrForbidden
	}

	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	ownerUserID := strings.TrimSpace(in.OwnerUserID)
	if stepInstanceID == "" || ownerUserID == "" {
		return AssignStepOwnerResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return AssignStepOwnerResult{}, err
	}

	assignable, err := s.Steps.IsAssignableStepOwner(ctx, stepInstanceID, ownerUserID)
	if err != nil {
		return AssignStepOwnerResult{}, err
	}
	if !assignable {
		return AssignStepOwnerResult{}, models.ErrValidation
	}

	updated, err := s.Steps.AssignStepOwner(ctx, data_access.AssignStepOwnerParams{
		StepInstanceID:  stepInstanceID,
		NewOwnerUserID:  ownerUserID,
		ChangedByUserID: strings.TrimSpace(actorUserID),
		Reason:          in.Reason,
	})
	if err != nil {
		return AssignStepOwnerResult{}, err
	}

	return AssignStepOwnerResult{StepInstance: updated}, nil
}

func (s *StepInstanceService) UpdateStepNotes(ctx context.Context, actorUserID string, in UpdateStepNotesInput) (UpdateStepNotesResult, error) {
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return UpdateStepNotesResult{}, err
	}
	if !allowed {
		return UpdateStepNotesResult{}, models.ErrForbidden
	}

	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	if stepInstanceID == "" {
		return UpdateStepNotesResult{}, models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
	}); err != nil {
		return UpdateStepNotesResult{}, err
	}

	var notes *string
	if in.Notes != nil {
		trimmed := strings.TrimSpace(*in.Notes)
		if trimmed != "" {
			notes = &trimmed
		}
	}

	updated, err := s.Steps.UpdateStepNotes(ctx, data_access.UpdateStepNotesParams{
		StepInstanceID:  stepInstanceID,
		Notes:           notes,
		ChangedByUserID: strings.TrimSpace(actorUserID),
	})
	if err != nil {
		return UpdateStepNotesResult{}, err
	}
	return UpdateStepNotesResult{StepInstance: updated}, nil
}

func (s *StepInstanceService) UpdateStepStatus(ctx context.Context, actorUserID string, in UpdateStepStatusInput) (UpdateStepStatusResult, error) {
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	if stepInstanceID == "" {
		return UpdateStepStatusResult{}, models.ErrValidation
	}

	status := strings.TrimSpace(in.Status)
	switch status {
	case "not_started", "in_progress", "submitted", "completed", "skipped", "blocked":
	default:
		return UpdateStepStatusResult{}, models.ErrValidation
	}
	if err := s.canUpdateStepStatus(ctx, actorUserID, stepInstanceID); err != nil {
		return UpdateStepStatusResult{}, err
	}

	completionMethod := strings.TrimSpace(in.CompletionMethod)
	if completionMethod == "" {
		completionMethod = "manual"
	}
	switch completionMethod {
	case "manual", "system":
	default:
		return UpdateStepStatusResult{}, models.ErrValidation
	}

	if status == "submitted" {
		out, err := s.Steps.SubmitStepForApproval(ctx, data_access.SubmitStepForApprovalParams{
			StepInstanceID:    stepInstanceID,
			SubmittedByUserID: strings.TrimSpace(actorUserID),
		})
		if err != nil {
			return UpdateStepStatusResult{}, err
		}
		return UpdateStepStatusResult{StepInstance: out}, nil
	}

	storeResult, err := s.Steps.UpdateStepStatus(ctx, data_access.UpdateStepStatusParams{
		StepInstanceID:   stepInstanceID,
		NewStatus:        status,
		ChangedByUserID:  strings.TrimSpace(actorUserID),
		CompletionMethod: completionMethod,
	})
	if err != nil {
		return UpdateStepStatusResult{}, err
	}

	return UpdateStepStatusResult{
		StepInstance:       storeResult.StepInstance,
		PhaseAutoCompleted: storeResult.PhaseAutoCompleted,
		PhaseReopened:      storeResult.PhaseReopened,
		NextPhaseActivated: storeResult.NextPhaseActivated,
	}, nil
}

func (s *StepInstanceService) canUpdateStepStatus(ctx context.Context, actorUserID, stepInstanceID string) error {
	actorUserID = strings.TrimSpace(actorUserID)
	allowed, err := s.Steps.CanManageStepInstances(ctx, actorUserID)
	if err != nil {
		return err
	}
	if allowed {
		return requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
			return auth.CanMutateStepInstanceRuntime(ctx, actorUserID, stepInstanceID)
		})
	}

	assigned, err := s.Steps.CanUpdateAssignedStepStatus(ctx, actorUserID, stepInstanceID)
	if err != nil {
		return err
	}
	if !assigned {
		return models.ErrForbidden
	}
	return nil
}
