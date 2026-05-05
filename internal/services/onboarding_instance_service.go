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
	GetActorClientID(ctx context.Context, userID string) (*string, error)
	IsTemplatePublished(ctx context.Context, templateID string) (bool, error)
	ClientExists(ctx context.Context, clientID string) (bool, error)
	HasActiveOnboarding(ctx context.Context, clientID string) (bool, error)
	IsAdmin(ctx context.Context, userID string) (bool, error)
	CancelActiveOnboardingForClient(ctx context.Context, clientID string) error
	CreateFromTemplate(ctx context.Context, p data_access.CreateOnboardingInstanceParams) (models.OnboardingInstance, error)
	GetInstance(ctx context.Context, actorUserID string, instanceID string) (models.OnboardingInstance, error)
	ListInstances(ctx context.Context, actorUserID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error)
	ListInstancesByClient(ctx context.Context, clientID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error)
	DeleteInstance(ctx context.Context, instanceID string) error
}

type OnboardingInstanceService struct {
	Instances OnboardingInstanceRepository
	Authz     RuntimeMutationAuthorizer
}

func NewOnboardingInstanceService(instances OnboardingInstanceRepository, authz ...RuntimeMutationAuthorizer) *OnboardingInstanceService {
	var runtimeAuth RuntimeMutationAuthorizer
	if len(authz) > 0 {
		runtimeAuth = authz[0]
	} else if inferred, ok := instances.(RuntimeMutationAuthorizer); ok {
		runtimeAuth = inferred
	}
	return &OnboardingInstanceService{Instances: instances, Authz: runtimeAuth}
}

type CreateOnboardingInstanceInput struct {
	ClientID       string
	TemplateID     string
	Status         string // optional; default to active
	Responsibility string // required by schema; default to "client"
	AdminOverride  bool
	OverrideReason string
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

type ListOnboardingInstancesInput struct {
	Limit  int
	Offset int
}

type OnboardingInstanceListItem struct {
	InstanceID     string                     `json:"instance_id"`
	ClientID       string                     `json:"client_id"`
	TemplateID     string                     `json:"template_id"`
	OnboardingName string                     `json:"onboarding_name"`
	Status         string                     `json:"status"`
	StartDate      time.Time                  `json:"start_date"`
	Progress       OnboardingInstanceProgress `json:"progress"`
}

type ListOnboardingInstancesResult struct {
	Instances []OnboardingInstanceListItem `json:"instances"`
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
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateClientRuntime(ctx, actorUserID, clientID)
	}); err != nil {
		return CreateOnboardingInstanceResult{}, err
	}

	published, err := s.Instances.IsTemplatePublished(ctx, templateID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if !published {
		return CreateOnboardingInstanceResult{}, models.ErrValidation
	}

	clientExists, err := s.Instances.ClientExists(ctx, clientID)
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}
	if !clientExists {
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
		overrideReason := strings.TrimSpace(in.OverrideReason)
		if overrideReason == "" {
			return CreateOnboardingInstanceResult{}, models.ErrValidation
		}
		isAdmin, err := s.Instances.IsAdmin(ctx, actorUserID)
		if err != nil {
			return CreateOnboardingInstanceResult{}, err
		}
		if !isAdmin {
			return CreateOnboardingInstanceResult{}, models.ErrForbidden
		}
		in.OverrideReason = overrideReason
	}

	if in.AdminOverride && strings.TrimSpace(in.OverrideReason) == "" {
		return CreateOnboardingInstanceResult{}, models.ErrValidation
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
		OverrideReason:   strings.TrimSpace(in.OverrideReason),
	})
	if err != nil {
		return CreateOnboardingInstanceResult{}, err
	}

	return CreateOnboardingInstanceResult{OnboardingInstance: created}, nil
}

func (s *OnboardingInstanceService) DeleteOnboardingInstance(ctx context.Context, actorUserID string, instanceID string) error {
	allowed, err := s.Instances.CanManageOnboardingInstances(ctx, actorUserID)
	if err != nil {
		return err
	}
	if !allowed {
		return models.ErrForbidden
	}

	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return models.ErrValidation
	}
	if err := requireRuntimeMutationScope(ctx, s.Authz, actorUserID, func(auth RuntimeMutationAuthorizer) (bool, error) {
		return auth.CanMutateOnboardingInstanceRuntime(ctx, actorUserID, instanceID)
	}); err != nil {
		return err
	}

	if err := s.Instances.DeleteInstance(ctx, instanceID); err != nil {
		return err
	}

	return nil
}

func (s *OnboardingInstanceService) GetOnboardingInstance(ctx context.Context, actorUserID string, instanceID string) (GetOnboardingInstanceResult, error) {
	instanceID = strings.TrimSpace(instanceID)
	if instanceID == "" {
		return GetOnboardingInstanceResult{}, models.ErrValidation
	}

	allowed, err := s.Instances.CanManageOnboardingInstances(ctx, actorUserID)
	if err != nil {
		return GetOnboardingInstanceResult{}, err
	}

	actorClientID := (*string)(nil)
	if !allowed {
		actorClientID, err = s.Instances.GetActorClientID(ctx, actorUserID)
		if err != nil {
			return GetOnboardingInstanceResult{}, err
		}
		if actorClientID == nil || strings.TrimSpace(*actorClientID) == "" {
			return GetOnboardingInstanceResult{}, models.ErrForbidden
		}
	}

	inst, err := s.Instances.GetInstance(ctx, actorUserID, instanceID)
	if err != nil {
		return GetOnboardingInstanceResult{}, err
	}
	if !allowed {
		if strings.TrimSpace(*actorClientID) != inst.ClientID {
			return GetOnboardingInstanceResult{}, models.ErrForbidden
		}
	}

	return GetOnboardingInstanceResult{
		OnboardingInstance: inst,
		Progress:           computeOnboardingProgress(inst),
	}, nil
}

func (s *OnboardingInstanceService) ListOnboardingInstances(ctx context.Context, actorUserID string, in ListOnboardingInstancesInput) (ListOnboardingInstancesResult, error) {
	allowed, err := s.Instances.CanManageOnboardingInstances(ctx, actorUserID)
	if err != nil {
		return ListOnboardingInstancesResult{}, err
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

	var rows []data_access.OnboardingInstanceListItem
	if allowed {
		rows, err = s.Instances.ListInstances(ctx, actorUserID, limit, offset)
	} else {
		actorClientID, lookupErr := s.Instances.GetActorClientID(ctx, actorUserID)
		if lookupErr != nil {
			return ListOnboardingInstancesResult{}, lookupErr
		}
		if actorClientID == nil || strings.TrimSpace(*actorClientID) == "" {
			return ListOnboardingInstancesResult{}, models.ErrForbidden
		}
		rows, err = s.Instances.ListInstancesByClient(ctx, *actorClientID, limit, offset)
	}
	if err != nil {
		return ListOnboardingInstancesResult{}, err
	}

	items := make([]OnboardingInstanceListItem, 0, len(rows))
	for _, row := range rows {
		progress := progressFromCounts(row.TotalTasks, row.CompletedTasks, row.TotalPhases, row.CompletedPhases)
		items = append(items, OnboardingInstanceListItem{
			InstanceID:     row.InstanceID,
			ClientID:       row.ClientID,
			TemplateID:     row.TemplateID,
			OnboardingName: row.OnboardingName,
			Status:         row.Status,
			StartDate:      row.StartDate,
			Progress:       progress,
		})
	}

	return ListOnboardingInstancesResult{Instances: items}, nil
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

	return progressFromCounts(totalTasks, completedTasks, totalPhases, completedPhases)
}

func progressFromCounts(totalTasks, completedTasks, totalPhases, completedPhases int) OnboardingInstanceProgress {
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
