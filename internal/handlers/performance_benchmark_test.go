package handlers

import (
	"context"
	"net/http"
	"testing"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"
)

type benchmarkClientService struct {
	listResult   services.ListClientsResult
	createResult services.CreateClientResult
	getResult    services.GetClientByIDResult
	updateResult services.UpdateClientResult
}

func (s benchmarkClientService) CreateClient(context.Context, string, services.CreateClientInput) (services.CreateClientResult, error) {
	return s.createResult, nil
}

func (s benchmarkClientService) ListClients(context.Context, string, services.ListClientsInput) (services.ListClientsResult, error) {
	return s.listResult, nil
}

func (s benchmarkClientService) GetClientByID(context.Context, string, string) (services.GetClientByIDResult, error) {
	return s.getResult, nil
}

func (s benchmarkClientService) UpdateClient(context.Context, string, services.UpdateClientInput) (services.UpdateClientResult, error) {
	return s.updateResult, nil
}

type benchmarkUserService struct {
	listResult        services.ListUsersResult
	getResult         services.GetUserByIDResult
	createResult      services.CreateUserResult
	updateResult      services.UpdateUserResult
	updateRolesResult services.UpdateUserRolesResult
	lifecycleResult   services.SetUserActiveResult
	transferResult    services.TransferUserWorkResult
}

func (s benchmarkUserService) ListUsers(context.Context, string, services.ListUsersInput) (services.ListUsersResult, error) {
	return s.listResult, nil
}

func (s benchmarkUserService) GetUserByID(context.Context, string, string) (services.GetUserByIDResult, error) {
	return s.getResult, nil
}

func (s benchmarkUserService) CreateUser(context.Context, string, services.CreateUserInput) (services.CreateUserResult, error) {
	return s.createResult, nil
}

func (s benchmarkUserService) UpdateUser(context.Context, string, services.UpdateUserInput) (services.UpdateUserResult, error) {
	return s.updateResult, nil
}

func (s benchmarkUserService) UpdateUserRoles(context.Context, string, services.UpdateUserRolesInput) (services.UpdateUserRolesResult, error) {
	return s.updateRolesResult, nil
}

func (s benchmarkUserService) SetUserActive(context.Context, string, services.SetUserActiveInput) (services.SetUserActiveResult, error) {
	return s.lifecycleResult, nil
}

func (s benchmarkUserService) TransferActiveWork(context.Context, string, services.TransferUserWorkInput) (services.TransferUserWorkResult, error) {
	return s.transferResult, nil
}

func (s benchmarkUserService) DeleteUser(context.Context, string, services.DeleteUserInput) error {
	return nil
}

type benchmarkOnboardingTemplateService struct {
	createResult  services.CreateOnboardingTemplateResult
	listResult    services.ListOnboardingTemplatesResult
	getResult     services.GetOnboardingTemplateByIDResult
	updateResult  services.UpdateOnboardingTemplateResult
	publishResult services.PublishOnboardingTemplateResult
}

func (s benchmarkOnboardingTemplateService) CreateOnboardingTemplate(context.Context, string, services.CreateOnboardingTemplateInput) (services.CreateOnboardingTemplateResult, error) {
	return s.createResult, nil
}

func (s benchmarkOnboardingTemplateService) ListOnboardingTemplates(context.Context, string, services.ListOnboardingTemplatesInput) (services.ListOnboardingTemplatesResult, error) {
	return s.listResult, nil
}

func (s benchmarkOnboardingTemplateService) GetOnboardingTemplateByID(context.Context, string, string) (services.GetOnboardingTemplateByIDResult, error) {
	return s.getResult, nil
}

func (s benchmarkOnboardingTemplateService) UpdateOnboardingTemplate(context.Context, string, services.UpdateOnboardingTemplateInput) (services.UpdateOnboardingTemplateResult, error) {
	return s.updateResult, nil
}

func (s benchmarkOnboardingTemplateService) PublishOnboardingTemplate(context.Context, string, string) (services.PublishOnboardingTemplateResult, error) {
	return s.publishResult, nil
}

type benchmarkOnboardingInstanceRepo struct {
	getInstance   models.OnboardingInstance
	listInstances []data_access.OnboardingInstanceListItem
}

func (r benchmarkOnboardingInstanceRepo) CanManageOnboardingInstances(context.Context, string) (bool, error) {
	return true, nil
}

func (r benchmarkOnboardingInstanceRepo) GetActorClientID(context.Context, string) (*string, error) {
	return nil, nil
}

func (r benchmarkOnboardingInstanceRepo) IsTemplatePublished(context.Context, string) (bool, error) {
	return true, nil
}

func (r benchmarkOnboardingInstanceRepo) IsClientDraft(context.Context, string) (bool, error) {
	return true, nil
}

func (r benchmarkOnboardingInstanceRepo) ClientExists(context.Context, string) (bool, error) {
	return true, nil
}

func (r benchmarkOnboardingInstanceRepo) HasActiveOnboarding(context.Context, string) (bool, error) {
	return false, nil
}

func (r benchmarkOnboardingInstanceRepo) IsAdmin(context.Context, string) (bool, error) {
	return true, nil
}

func (r benchmarkOnboardingInstanceRepo) CancelActiveOnboardingForClient(context.Context, string) error {
	return nil
}

func (r benchmarkOnboardingInstanceRepo) CreateFromTemplate(context.Context, data_access.CreateOnboardingInstanceParams) (models.OnboardingInstance, error) {
	return r.getInstance, nil
}

func (r benchmarkOnboardingInstanceRepo) GetInstance(context.Context, string, string) (models.OnboardingInstance, error) {
	return r.getInstance, nil
}

func (r benchmarkOnboardingInstanceRepo) ListInstances(context.Context, string, int, int) ([]data_access.OnboardingInstanceListItem, error) {
	return r.listInstances, nil
}

func (r benchmarkOnboardingInstanceRepo) ListInstancesByClient(context.Context, string, int, int) ([]data_access.OnboardingInstanceListItem, error) {
	return r.listInstances, nil
}

func (r benchmarkOnboardingInstanceRepo) DeleteInstance(context.Context, string) error {
	return nil
}

type benchmarkPhaseInstanceService struct {
	createResult       services.CreatePhaseInstanceResult
	createClientResult services.CreateClientPhaseResult
	updateResult       services.UpdateClientPhaseResult
	completeResult     services.CompletePhaseResult
}

func (s benchmarkPhaseInstanceService) CreatePhaseInstance(context.Context, string, services.CreatePhaseInstanceInput) (services.CreatePhaseInstanceResult, error) {
	return s.createResult, nil
}

func (s benchmarkPhaseInstanceService) CreateClientPhase(context.Context, string, services.CreateClientPhaseInput) (services.CreateClientPhaseResult, error) {
	return s.createClientResult, nil
}

func (s benchmarkPhaseInstanceService) UpdateClientPhase(context.Context, string, services.UpdateClientPhaseInput) (services.UpdateClientPhaseResult, error) {
	return s.updateResult, nil
}

func (s benchmarkPhaseInstanceService) DeleteClientPhase(context.Context, string, services.DeleteClientPhaseInput) error {
	return nil
}

func (s benchmarkPhaseInstanceService) CompletePhase(context.Context, string, services.CompletePhaseInput) (services.CompletePhaseResult, error) {
	return s.completeResult, nil
}

type benchmarkStepInstanceService struct {
	createResult         services.CreateStepInstanceResult
	assignResult         services.AssignStepOwnerResult
	notesResult          services.UpdateStepNotesResult
	updateResult         services.UpdateStepStatusResult
	assignApproverResult services.AssignStepApproverResult
	submitApprovalResult services.SubmitStepForApprovalResult
	decideApprovalResult services.DecideStepApprovalResult
}

func (s benchmarkStepInstanceService) CreateStepInstance(context.Context, string, services.CreateStepInstanceInput) (services.CreateStepInstanceResult, error) {
	return s.createResult, nil
}

func (s benchmarkStepInstanceService) CreateClientStep(context.Context, string, services.CreateClientStepInput) (services.CreateStepInstanceResult, error) {
	return s.createResult, nil
}

func (s benchmarkStepInstanceService) AssignStepOwner(context.Context, string, services.AssignStepOwnerInput) (services.AssignStepOwnerResult, error) {
	return s.assignResult, nil
}

func (s benchmarkStepInstanceService) UpdateStepNotes(context.Context, string, services.UpdateStepNotesInput) (services.UpdateStepNotesResult, error) {
	return s.notesResult, nil
}

func (s benchmarkStepInstanceService) UpdateStepStatus(context.Context, string, services.UpdateStepStatusInput) (services.UpdateStepStatusResult, error) {
	return s.updateResult, nil
}

func (s benchmarkStepInstanceService) AssignStepApprover(context.Context, string, services.AssignStepApproverInput) (services.AssignStepApproverResult, error) {
	return s.assignApproverResult, nil
}

func (s benchmarkStepInstanceService) SubmitStepForApproval(context.Context, string, services.SubmitStepForApprovalInput) (services.SubmitStepForApprovalResult, error) {
	return s.submitApprovalResult, nil
}

func (s benchmarkStepInstanceService) ApproveSubmittedStep(context.Context, string, services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error) {
	return s.decideApprovalResult, nil
}

func (s benchmarkStepInstanceService) RejectSubmittedStep(context.Context, string, services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error) {
	return s.decideApprovalResult, nil
}

type benchmarkStepBlockerService struct {
	createResult services.CreateStepBlockerResult
	updateResult services.UpdateStepBlockerStatusResult
	closeResult  services.CloseStepBlockerResult
}

func (s benchmarkStepBlockerService) CreateStepBlocker(context.Context, string, services.CreateStepBlockerInput) (services.CreateStepBlockerResult, error) {
	return s.createResult, nil
}

func (s benchmarkStepBlockerService) UpdateStepBlockerStatus(context.Context, string, services.UpdateStepBlockerStatusInput) (services.UpdateStepBlockerStatusResult, error) {
	return s.updateResult, nil
}

func (s benchmarkStepBlockerService) CloseStepBlocker(context.Context, string, services.CloseStepBlockerInput) (services.CloseStepBlockerResult, error) {
	return s.closeResult, nil
}

type benchmarkPhaseTemplateService struct {
	addResult    services.AddPhaseToOnboardingTemplateResult
	reuseResult  services.ReusePhaseToOnboardingTemplateResult
	listResult   services.ListPhaseTemplatesResult
	getResult    services.GetPhaseTemplateByIDResult
	updateResult services.UpdatePhaseTemplateResult
}

func (s benchmarkPhaseTemplateService) AddPhaseToOnboardingTemplate(context.Context, string, services.AddPhaseToOnboardingTemplateInput) (services.AddPhaseToOnboardingTemplateResult, error) {
	return s.addResult, nil
}

func (s benchmarkPhaseTemplateService) ReusePhaseToOnboardingTemplate(context.Context, string, services.ReusePhaseToOnboardingTemplateInput) (services.ReusePhaseToOnboardingTemplateResult, error) {
	return s.reuseResult, nil
}

func (s benchmarkPhaseTemplateService) ListPhaseTemplates(context.Context, string) (services.ListPhaseTemplatesResult, error) {
	return s.listResult, nil
}

func (s benchmarkPhaseTemplateService) GetPhaseTemplateByID(context.Context, string, string) (services.GetPhaseTemplateByIDResult, error) {
	return s.getResult, nil
}

func (s benchmarkPhaseTemplateService) UpdatePhaseTemplate(context.Context, string, services.UpdatePhaseTemplateInput) (services.UpdatePhaseTemplateResult, error) {
	return s.updateResult, nil
}

func (s benchmarkPhaseTemplateService) DeletePhaseTemplate(context.Context, string, string) error {
	return nil
}

func (s benchmarkPhaseTemplateService) ReorderPhasesInTemplate(context.Context, string, services.ReorderPhasesInTemplateInput) error {
	return nil
}

type benchmarkStepTemplateService struct {
	addResult    services.AddStepToPhaseTemplateResult
	reuseResult  services.ReuseStepToPhaseTemplateResult
	listResult   services.ListStepTemplatesResult
	getResult    services.GetStepTemplateByIDResult
	updateResult services.UpdateStepTemplateResult
}

func (s benchmarkStepTemplateService) AddStepToPhaseTemplate(context.Context, string, services.AddStepToPhaseTemplateInput) (services.AddStepToPhaseTemplateResult, error) {
	return s.addResult, nil
}

func (s benchmarkStepTemplateService) ReuseStepToPhaseTemplate(context.Context, string, services.ReuseStepToPhaseTemplateInput) (services.ReuseStepToPhaseTemplateResult, error) {
	return s.reuseResult, nil
}

func (s benchmarkStepTemplateService) ListStepTemplates(context.Context, string) (services.ListStepTemplatesResult, error) {
	return s.listResult, nil
}

func (s benchmarkStepTemplateService) GetStepTemplateByID(context.Context, string, string) (services.GetStepTemplateByIDResult, error) {
	return s.getResult, nil
}

func (s benchmarkStepTemplateService) UpdateStepTemplate(context.Context, string, services.UpdateStepTemplateInput) (services.UpdateStepTemplateResult, error) {
	return s.updateResult, nil
}

func (s benchmarkStepTemplateService) DeleteStepTemplate(context.Context, string, string) error {
	return nil
}

func (s benchmarkStepTemplateService) ReorderStepsInPhase(context.Context, string, services.ReorderStepsInPhaseInput) error {
	return nil
}

func benchStringPtr(v string) *string {
	return &v
}

func benchBoolPtr(v bool) *bool {
	return &v
}

func benchIntPtr(v int) *int {
	return &v
}

func setupBenchmarkRouter() http.Handler {
	now := time.Date(2026, time.April, 15, 12, 0, 0, 0, time.UTC)
	desc := "Needs client input"
	notes := "Reviewed and resolved"
	clientID := "client-bench-001"
	templateID := "tmpl-bench-001"
	phaseTemplateID := "phase-tmpl-001"
	stepTemplateID := "step-tmpl-001"
	ownerID := "owner-001"

	clientHTTP := &ClientHTTP{Svc: benchmarkClientService{
		createResult: services.CreateClientResult{
			Client: data_access.CreatedClient{
				ClientID: "client-bench-001",
				Name:     "Benchmark Client",
				Status:   "draft",
			},
		},
		listResult: services.ListClientsResult{
			Clients: []data_access.CreatedClient{
				{ClientID: "client-bench-001", Name: "Benchmark Client", Status: "draft"},
				{ClientID: "client-bench-002", Name: "Fast Co", Status: "active"},
			},
		},
		getResult: services.GetClientByIDResult{
			Client: data_access.ClientDetails{
				ClientID:             clientID,
				Name:                 "Benchmark Client",
				OnboardingTemplateID: &templateID,
			},
		},
	}}

	userHTTP := &UserHTTP{Svc: benchmarkUserService{
		listResult: services.ListUsersResult{
			Users: []data_access.UserListItem{
				{UserID: "user-001", Name: "Bench User", Email: "bench@example.com", IsActive: true, ClientID: &clientID, Roles: []string{"medido_admin"}},
			},
		},
		createResult: services.CreateUserResult{
			User: data_access.UserListItem{
				UserID:   "user-002",
				Name:     "New Bench User",
				Email:    "new-bench@example.com",
				IsActive: true,
				ClientID: &clientID,
				Roles:    []string{"client_member"},
			},
		},
	}}

	templateModel := models.OnboardingTemplate{
		TemplateID: templateID,
		Name:       "Enterprise Onboarding",
		Version:    1,
		Status:     "draft",
		Category:   "general",
		CreatedAt:  now,
		Phases: []models.OnboardingTemplatePhase{
			{
				PhaseTemplateID: phaseTemplateID,
				PhaseOrder:      1,
				Name:            "Kickoff",
				Tasks: []models.OnboardingTemplateStep{
					{StepTemplateID: stepTemplateID, StepOrder: 1, Name: "Review docs", IsMandatory: true},
				},
			},
		},
	}

	onboardingTemplateHTTP := &OnboardingTemplateHTTP{Svc: benchmarkOnboardingTemplateService{
		createResult:  services.CreateOnboardingTemplateResult{OnboardingTemplate: templateModel},
		listResult:    services.ListOnboardingTemplatesResult{OnboardingTemplates: []models.OnboardingTemplate{templateModel}},
		getResult:     services.GetOnboardingTemplateByIDResult{OnboardingTemplate: templateModel},
		publishResult: services.PublishOnboardingTemplateResult{OnboardingTemplate: models.OnboardingTemplate{TemplateID: templateID, Name: "Enterprise Onboarding", Version: 1, Status: "published", Category: "general", CreatedAt: now}},
	}}

	onboardingInstance := models.OnboardingInstance{
		InstanceID: "inst-bench-001",
		ClientID:   clientID,
		TemplateID: templateID,
		Status:     "active",
		StartDate:  now,
		Phases: []models.PhaseInstance{
			{
				PhaseInstanceID: "phase-inst-001",
				Name:            "Kickoff",
				PhaseOrder:      1,
				Status:          "in_progress",
				Steps: []models.StepInstance{
					{StepInstanceID: "step-inst-001", StepTemplateID: stepTemplateID, Name: "Review docs", StepOrder: 1, Status: "in_progress", Responsibility: "client", OpenedAt: now},
				},
			},
		},
	}

	onboardingInstanceHTTP := &OnboardingInstanceHTTP{
		Svc: services.NewOnboardingInstanceService(benchmarkOnboardingInstanceRepo{
			getInstance: onboardingInstance,
			listInstances: []data_access.OnboardingInstanceListItem{
				{
					InstanceID:      onboardingInstance.InstanceID,
					ClientID:        onboardingInstance.ClientID,
					TemplateID:      onboardingInstance.TemplateID,
					OnboardingName:  "Enterprise Onboarding",
					Status:          onboardingInstance.Status,
					StartDate:       onboardingInstance.StartDate,
					TotalTasks:      4,
					CompletedTasks:  2,
					TotalPhases:     2,
					CompletedPhases: 1,
				},
			},
		}),
	}

	phaseInstanceHTTP := &PhaseInstanceHTTP{Svc: benchmarkPhaseInstanceService{
		createResult:       services.CreatePhaseInstanceResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-001", Name: "Kickoff", Status: "in_progress"}},
		createClientResult: services.CreateClientPhaseResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-custom-001", Name: "Custom Phase", Status: "not_started"}},
		updateResult:       services.UpdateClientPhaseResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-001", Name: "Updated Kickoff", Status: "in_progress"}},
		completeResult:     services.CompletePhaseResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-001", Name: "Kickoff", Status: "completed"}, NextPhaseActivated: true},
	}}

	stepInstanceHTTP := &StepInstanceHTTP{Svc: benchmarkStepInstanceService{
		createResult: services.CreateStepInstanceResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-001", StepTemplateID: stepTemplateID, Name: "Review docs", StepOrder: 1, Status: "in_progress", Responsibility: "client", OwnerUserID: &ownerID, OpenedAt: now}},
		assignResult: services.AssignStepOwnerResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-001", OwnerUserID: &ownerID, OpenedAt: now}},
		updateResult: services.UpdateStepStatusResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-001", Status: "completed", OpenedAt: now}, PhaseAutoCompleted: true},
	}}

	stepBlockerHTTP := &StepBlockerHTTP{Svc: benchmarkStepBlockerService{
		createResult: services.CreateStepBlockerResult{Blocker: models.StepBlocker{BlockerID: "blocker-001", StepInstanceID: "step-inst-001", Title: "Waiting on client", Description: &desc, Status: "open", ResolutionNotes: nil, CreatedAt: now}},
		updateResult: services.UpdateStepBlockerStatusResult{Blocker: models.StepBlocker{BlockerID: "blocker-001", StepInstanceID: "step-inst-001", Title: "Waiting on client", Status: "in_progress", ResolutionNotes: &notes, CreatedAt: now}},
		closeResult:  services.CloseStepBlockerResult{Blocker: models.StepBlocker{BlockerID: "blocker-001", StepInstanceID: "step-inst-001", Title: "Waiting on client", Status: "resolved", ResolutionNotes: &notes, CreatedAt: now}},
	}}

	phaseTemplateHTTP := &PhaseTemplateHTTP{Svc: benchmarkPhaseTemplateService{
		addResult:    services.AddPhaseToOnboardingTemplateResult{Phase: models.OnboardingTemplatePhase{PhaseTemplateID: phaseTemplateID, PhaseOrder: 1, Name: "Kickoff"}},
		reuseResult:  services.ReusePhaseToOnboardingTemplateResult{Phase: models.OnboardingTemplatePhase{PhaseTemplateID: "phase-tmpl-002", PhaseOrder: 2, Name: "Copied Phase"}},
		listResult:   services.ListPhaseTemplatesResult{Phases: []models.PhaseTemplateCatalogItem{{PhaseTemplateID: phaseTemplateID, TemplateID: templateID, TemplateName: "Enterprise Onboarding", TemplateVersion: 1, PhaseOrder: 1, Name: "Kickoff", StepCount: 3}}},
		getResult:    services.GetPhaseTemplateByIDResult{Phase: models.PhaseTemplateCatalogItem{PhaseTemplateID: phaseTemplateID, TemplateID: templateID, TemplateName: "Enterprise Onboarding", TemplateVersion: 1, PhaseOrder: 1, Name: "Kickoff", StepCount: 3}},
		updateResult: services.UpdatePhaseTemplateResult{Phase: models.OnboardingTemplatePhase{PhaseTemplateID: phaseTemplateID, PhaseOrder: 1, Name: "Updated Kickoff"}},
	}}

	stepTemplateHTTP := &StepTemplateHTTP{Svc: benchmarkStepTemplateService{
		addResult:    services.AddStepToPhaseTemplateResult{Step: models.OnboardingTemplateStep{StepTemplateID: stepTemplateID, StepOrder: 1, Name: "Review docs", IsMandatory: true}},
		reuseResult:  services.ReuseStepToPhaseTemplateResult{Step: models.OnboardingTemplateStep{StepTemplateID: "step-tmpl-002", StepOrder: 2, Name: "Copied Step", IsMandatory: true}},
		listResult:   services.ListStepTemplatesResult{Steps: []models.StepTemplateCatalogItem{{StepTemplateID: stepTemplateID, PhaseTemplateID: phaseTemplateID, TemplateID: templateID, TemplateName: "Enterprise Onboarding", TemplateVersion: 1, PhaseName: "Kickoff", StepOrder: 1, Name: "Review docs", IsMandatory: true}}},
		getResult:    services.GetStepTemplateByIDResult{Step: models.StepTemplateCatalogItem{StepTemplateID: stepTemplateID, PhaseTemplateID: phaseTemplateID, TemplateID: templateID, TemplateName: "Enterprise Onboarding", TemplateVersion: 1, PhaseName: "Kickoff", StepOrder: 1, Name: "Review docs", IsMandatory: true}},
		updateResult: services.UpdateStepTemplateResult{Step: models.OnboardingTemplateStep{StepTemplateID: stepTemplateID, StepOrder: 1, Name: "Updated Step", IsMandatory: true}},
	}}

	r := testkit.NewTestRouter()
	r.Use(testkit.AttachUser("bench-user"))

	r.POST("/clients", clientHTTP.CreateClient)
	r.GET("/clients", clientHTTP.ListClients)
	r.GET("/clients/:client_id", clientHTTP.GetClientByID)
	r.POST("/users", userHTTP.CreateUser)
	r.GET("/users", userHTTP.ListUsers)
	r.POST("/onboarding-templates", onboardingTemplateHTTP.CreateOnboardingTemplate)
	r.GET("/onboarding-templates", onboardingTemplateHTTP.ListOnboardingTemplates)
	r.GET("/onboarding-templates/:template_id", onboardingTemplateHTTP.GetOnboardingTemplateByID)
	r.PATCH("/onboarding-templates/:template_id/publish", onboardingTemplateHTTP.PublishOnboardingTemplate)
	r.POST("/onboarding-instances", onboardingInstanceHTTP.CreateOnboardingInstance)
	r.GET("/onboarding-instances", onboardingInstanceHTTP.ListOnboardingInstances)
	r.GET("/onboarding-instances/:instance_id", onboardingInstanceHTTP.GetOnboardingInstance)
	r.POST("/phase-instances", phaseInstanceHTTP.CreatePhaseInstance)
	r.POST("/onboarding-instances/:instance_id/phases", phaseInstanceHTTP.CreateClientPhase)
	r.PATCH("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.UpdateClientPhase)
	r.DELETE("/phase-instances/:phase_instance_id/client", phaseInstanceHTTP.DeleteClientPhase)
	r.PATCH("/phase-instances/:phase_instance_id/complete", phaseInstanceHTTP.CompletePhase)
	r.POST("/step-instances", stepInstanceHTTP.CreateStepInstance)
	r.POST("/phase-instances/:phase_instance_id/steps", stepInstanceHTTP.CreateClientStep)
	r.PATCH("/step-instances/:step_instance_id/owner", stepInstanceHTTP.AssignStepOwner)
	r.PATCH("/step-instances/:step_instance_id/status", stepInstanceHTTP.UpdateStepStatus)
	r.POST("/step-instances/:step_instance_id/blockers", stepBlockerHTTP.CreateStepBlocker)
	r.PATCH("/step-blockers/:blocker_id/status", stepBlockerHTTP.UpdateStepBlockerStatus)
	r.POST("/step-blockers/:blocker_id/close", stepBlockerHTTP.CloseStepBlocker)
	r.POST("/onboarding-templates/:template_id/phases", phaseTemplateHTTP.AddPhaseToOnboardingTemplate)
	r.POST("/onboarding-templates/:template_id/phases/reuse", phaseTemplateHTTP.ReusePhaseToOnboardingTemplate)
	r.POST("/onboarding-templates/:template_id/phases/reorder", phaseTemplateHTTP.ReorderPhasesInTemplate)
	r.GET("/phase-templates", phaseTemplateHTTP.ListPhaseTemplates)
	r.GET("/phase-templates/:phase_template_id", phaseTemplateHTTP.GetPhaseTemplateByID)
	r.PATCH("/phase-templates/:phase_template_id", phaseTemplateHTTP.UpdatePhaseTemplate)
	r.DELETE("/phase-templates/:phase_template_id", phaseTemplateHTTP.DeletePhaseTemplate)
	r.POST("/phase-templates/:phase_template_id/steps", stepTemplateHTTP.AddStepToPhaseTemplate)
	r.POST("/phase-templates/:phase_template_id/steps/reuse", stepTemplateHTTP.ReuseStepToPhaseTemplate)
	r.POST("/phase-templates/:phase_template_id/steps/reorder", stepTemplateHTTP.ReorderStepsInPhase)
	r.GET("/step-templates", stepTemplateHTTP.ListStepTemplates)
	r.GET("/step-templates/:step_template_id", stepTemplateHTTP.GetStepTemplateByID)
	r.PATCH("/step-templates/:step_template_id", stepTemplateHTTP.UpdateStepTemplate)
	r.DELETE("/step-templates/:step_template_id", stepTemplateHTTP.DeleteStepTemplate)

	return r
}

func BenchmarkAPIResponseTimes(b *testing.B) {
	router := setupBenchmarkRouter()
	active := true

	createClientBody := testkit.MustJSON(b, map[string]any{
		"name":                  "Benchmark Client",
		"business_email":        "bench@example.com",
		"primary_contact_name":  "Bench User",
		"primary_contact_email": "owner@example.com",
		"phone_number":          "+1 787 555 9999",
		"country_region":        "PR",
		"confirm_duplicate":     true,
	})
	createUserBody := testkit.MustJSON(b, map[string]any{
		"name":      "New Bench User",
		"email":     "new-bench@example.com",
		"is_active": active,
		"client_id": "client-bench-001",
		"roles":     []string{"client_member"},
	})
	createTemplateBody := testkit.MustJSON(b, map[string]any{
		"name":     "Enterprise Onboarding",
		"status":   "draft",
		"category": "general",
		"phases": []any{
			map[string]any{
				"name": "Kickoff",
				"tasks": []any{
					map[string]any{"name": "Review docs", "is_mandatory": true},
				},
			},
		},
	})
	createOnboardingInstanceBody := testkit.MustJSON(b, map[string]any{
		"client_id":      "client-bench-001",
		"template_id":    "tmpl-bench-001",
		"status":         "active",
		"responsibility": "client",
		"admin_override": false,
	})
	createPhaseInstanceBody := testkit.MustJSON(b, map[string]any{
		"instance_id":       "inst-bench-001",
		"phase_template_id": "phase-tmpl-001",
		"status":            "in_progress",
	})
	createClientPhaseBody := testkit.MustJSON(b, map[string]any{
		"name":                 "Custom Phase",
		"description":          "Custom client phase",
		"sequence_position":    2,
		"target_duration_days": 14,
		"internal_notes":       "Keep an eye on approvals",
	})
	updateClientPhaseBody := testkit.MustJSON(b, map[string]any{
		"name":                 "Updated Kickoff",
		"description":          "Updated description",
		"target_duration_days": 10,
		"internal_notes":       "Updated notes",
	})
	deleteClientPhaseBody := testkit.MustJSON(b, map[string]any{"reason": "cleanup"})
	completePhaseBody := testkit.MustJSON(b, map[string]any{"reason": "done", "override": false})
	createStepInstanceBody := testkit.MustJSON(b, map[string]any{
		"phase_instance_id": "phase-inst-001",
		"step_template_id":  "step-tmpl-001",
		"status":            "in_progress",
		"responsibility":    "client",
		"owner_user_id":     "owner-001",
	})
	createClientStepBody := testkit.MustJSON(b, map[string]any{
		"name":           "Collect documents",
		"step_order":     2,
		"status":         "not_started",
		"responsibility": "internal_team",
		"owner_user_id":  "owner-001",
	})
	assignOwnerBody := testkit.MustJSON(b, map[string]any{"owner_user_id": "owner-001", "reason": "assignment"})
	updateStatusBody := testkit.MustJSON(b, map[string]any{"status": "completed", "completion_method": "manual"})
	createBlockerBody := testkit.MustJSON(b, map[string]any{"title": "Waiting on client", "description": "Needs client input"})
	updateBlockerBody := testkit.MustJSON(b, map[string]any{"status": "in_progress", "resolution_notes": "Investigating", "reason": "follow-up"})
	closeBlockerBody := testkit.MustJSON(b, map[string]any{"resolution_notes": "Resolved", "reason": "completed"})
	addPhaseTemplateBody := testkit.MustJSON(b, map[string]any{
		"name":        "Kickoff",
		"phase_order": 1,
		"tasks": []any{
			map[string]any{"name": "Review docs", "is_mandatory": true},
		},
	})
	reusePhaseTemplateBody := testkit.MustJSON(b, map[string]any{"source_phase_template_id": "phase-tmpl-source-001", "phase_order": 2})
	reorderPhaseTemplateBody := testkit.MustJSON(b, map[string]any{"phase_template_ids": []string{"phase-tmpl-001", "phase-tmpl-002"}})
	updatePhaseTemplateBody := testkit.MustJSON(b, map[string]any{"name": "Updated Kickoff", "phase_order": 1})
	addStepTemplateBody := testkit.MustJSON(b, map[string]any{
		"name":                "Review docs",
		"step_order":          1,
		"is_mandatory":        true,
		"requires_approval":   false,
		"requires_attachment": false,
	})
	reuseStepTemplateBody := testkit.MustJSON(b, map[string]any{"source_step_template_id": "step-tmpl-source-001", "step_order": 2})
	reorderStepTemplateBody := testkit.MustJSON(b, map[string]any{"step_template_ids": []string{"step-tmpl-001", "step-tmpl-002"}})
	updateStepTemplateBody := testkit.MustJSON(b, map[string]any{"name": "Updated Step", "is_mandatory": true, "requires_approval": false, "requires_attachment": false})

	benchmarks := []struct {
		name   string
		method string
		path   string
		body   []byte
		code   int
	}{
		{name: "create_client", method: http.MethodPost, path: "/clients", body: createClientBody, code: http.StatusCreated},
		{name: "list_clients", method: http.MethodGet, path: "/clients?search=bench&limit=10&offset=0", code: http.StatusOK},
		{name: "get_client_by_id", method: http.MethodGet, path: "/clients/client-bench-001", code: http.StatusOK},
		{name: "create_user", method: http.MethodPost, path: "/users", body: createUserBody, code: http.StatusCreated},
		{name: "list_users", method: http.MethodGet, path: "/users?search=bench&limit=10&offset=0", code: http.StatusOK},
		{name: "create_onboarding_template", method: http.MethodPost, path: "/onboarding-templates", body: createTemplateBody, code: http.StatusCreated},
		{name: "list_onboarding_templates", method: http.MethodGet, path: "/onboarding-templates?search=enterprise&limit=10&offset=0", code: http.StatusOK},
		{name: "get_onboarding_template_by_id", method: http.MethodGet, path: "/onboarding-templates/tmpl-bench-001", code: http.StatusOK},
		{name: "publish_onboarding_template", method: http.MethodPatch, path: "/onboarding-templates/tmpl-bench-001/publish", code: http.StatusOK},
		{name: "create_onboarding_instance", method: http.MethodPost, path: "/onboarding-instances", body: createOnboardingInstanceBody, code: http.StatusCreated},
		{name: "list_onboarding_instances", method: http.MethodGet, path: "/onboarding-instances?limit=10&offset=0", code: http.StatusOK},
		{name: "get_onboarding_instance", method: http.MethodGet, path: "/onboarding-instances/inst-bench-001", code: http.StatusOK},
		{name: "create_phase_instance", method: http.MethodPost, path: "/phase-instances", body: createPhaseInstanceBody, code: http.StatusCreated},
		{name: "create_client_phase", method: http.MethodPost, path: "/onboarding-instances/inst-bench-001/phases", body: createClientPhaseBody, code: http.StatusCreated},
		{name: "update_client_phase", method: http.MethodPatch, path: "/phase-instances/phase-inst-001/client", body: updateClientPhaseBody, code: http.StatusOK},
		{name: "delete_client_phase", method: http.MethodDelete, path: "/phase-instances/phase-inst-001/client", body: deleteClientPhaseBody, code: http.StatusOK},
		{name: "complete_phase", method: http.MethodPatch, path: "/phase-instances/phase-inst-001/complete", body: completePhaseBody, code: http.StatusOK},
		{name: "create_step_instance", method: http.MethodPost, path: "/step-instances", body: createStepInstanceBody, code: http.StatusCreated},
		{name: "create_client_step", method: http.MethodPost, path: "/phase-instances/phase-inst-001/steps", body: createClientStepBody, code: http.StatusCreated},
		{name: "assign_step_owner", method: http.MethodPatch, path: "/step-instances/step-inst-001/owner", body: assignOwnerBody, code: http.StatusOK},
		{name: "update_step_status", method: http.MethodPatch, path: "/step-instances/step-inst-001/status", body: updateStatusBody, code: http.StatusOK},
		{name: "create_step_blocker", method: http.MethodPost, path: "/step-instances/step-inst-001/blockers", body: createBlockerBody, code: http.StatusCreated},
		{name: "update_step_blocker_status", method: http.MethodPatch, path: "/step-blockers/blocker-001/status", body: updateBlockerBody, code: http.StatusOK},
		{name: "close_step_blocker", method: http.MethodPost, path: "/step-blockers/blocker-001/close", body: closeBlockerBody, code: http.StatusOK},
		{name: "add_phase_template", method: http.MethodPost, path: "/onboarding-templates/tmpl-bench-001/phases", body: addPhaseTemplateBody, code: http.StatusCreated},
		{name: "reuse_phase_template", method: http.MethodPost, path: "/onboarding-templates/tmpl-bench-001/phases/reuse", body: reusePhaseTemplateBody, code: http.StatusCreated},
		{name: "reorder_phase_templates", method: http.MethodPost, path: "/onboarding-templates/tmpl-bench-001/phases/reorder", body: reorderPhaseTemplateBody, code: http.StatusOK},
		{name: "list_phase_templates", method: http.MethodGet, path: "/phase-templates", code: http.StatusOK},
		{name: "get_phase_template_by_id", method: http.MethodGet, path: "/phase-templates/phase-tmpl-001", code: http.StatusOK},
		{name: "update_phase_template", method: http.MethodPatch, path: "/phase-templates/phase-tmpl-001", body: updatePhaseTemplateBody, code: http.StatusOK},
		{name: "delete_phase_template", method: http.MethodDelete, path: "/phase-templates/phase-tmpl-001", code: http.StatusNoContent},
		{name: "add_step_template", method: http.MethodPost, path: "/phase-templates/phase-tmpl-001/steps", body: addStepTemplateBody, code: http.StatusCreated},
		{name: "reuse_step_template", method: http.MethodPost, path: "/phase-templates/phase-tmpl-001/steps/reuse", body: reuseStepTemplateBody, code: http.StatusCreated},
		{name: "reorder_step_templates", method: http.MethodPost, path: "/phase-templates/phase-tmpl-001/steps/reorder", body: reorderStepTemplateBody, code: http.StatusOK},
		{name: "list_step_templates", method: http.MethodGet, path: "/step-templates", code: http.StatusOK},
		{name: "get_step_template_by_id", method: http.MethodGet, path: "/step-templates/step-tmpl-001", code: http.StatusOK},
		{name: "update_step_template", method: http.MethodPatch, path: "/step-templates/step-tmpl-001", body: updateStepTemplateBody, code: http.StatusOK},
		{name: "delete_step_template", method: http.MethodDelete, path: "/step-templates/step-tmpl-001", code: http.StatusNoContent},
	}

	for _, bm := range benchmarks {
		b.Run(bm.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				w := testkit.DoJSON(b, router, bm.method, bm.path, bm.body)
				if w.Code != bm.code {
					b.Fatalf("unexpected status code: got %d want %d", w.Code, bm.code)
				}
			}
		})
	}
}
