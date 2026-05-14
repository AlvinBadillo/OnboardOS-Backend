package services

import (
	"context"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/mock"
)

type MockUserAuthorizer struct {
	mock.Mock
}

func (m *MockUserAuthorizer) CanCreateClient(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockUserAuthorizer) CanViewClient(ctx context.Context, userID string, clientID string) (bool, error) {
	args := m.Called(ctx, userID, clientID)
	return args.Bool(0), args.Error(1)
}

type MockClientRepository struct {
	mock.Mock
}

func (m *MockClientRepository) FindPotentialDuplicates(ctx context.Context, name string, businessEmail string) ([]data_access.DuplicateMatch, error) {
	args := m.Called(ctx, name, businessEmail)
	return args.Get(0).([]data_access.DuplicateMatch), args.Error(1)
}

func (m *MockClientRepository) CreateClient(ctx context.Context, p data_access.CreateClientParams) (data_access.CreatedClient, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.CreatedClient), args.Error(1)
}

type MockPhaseInstanceRepository struct {
	mock.Mock
}

func (m *MockPhaseInstanceRepository) CanManagePhaseInstances(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockPhaseInstanceRepository) CreatePhaseInstance(ctx context.Context, p data_access.CreatePhaseInstanceParams) (models.PhaseInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.PhaseInstance), args.Error(1)
}

func (m *MockPhaseInstanceRepository) CreateClientPhase(ctx context.Context, p data_access.CreateClientPhaseParams) (models.PhaseInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.PhaseInstance), args.Error(1)
}

func (m *MockPhaseInstanceRepository) UpdateClientPhase(ctx context.Context, p data_access.UpdateClientPhaseParams) (models.PhaseInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.PhaseInstance), args.Error(1)
}

func (m *MockPhaseInstanceRepository) DeleteClientPhase(ctx context.Context, p data_access.DeleteClientPhaseParams) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

func (m *MockPhaseInstanceRepository) IsAdmin(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockPhaseInstanceRepository) CompletePhase(ctx context.Context, p data_access.CompletePhaseParams) (data_access.CompletePhaseStoreResult, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.CompletePhaseStoreResult), args.Error(1)
}

type MockStepInstanceRepository struct {
	mock.Mock
}

func (m *MockStepInstanceRepository) CanManageStepInstances(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CanUpdateAssignedStepStatus(ctx context.Context, userID string, stepInstanceID string) (bool, error) {
	args := m.Called(ctx, userID, stepInstanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CreateStepInstance(ctx context.Context, p data_access.CreateStepInstanceParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) CreateClientStep(ctx context.Context, p data_access.CreateClientStepParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) CanAssignStepOwners(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) IsAssignableStepOwner(ctx context.Context, stepInstanceID string, userID string, actorUserID string) (bool, error) {
	args := m.Called(ctx, stepInstanceID, userID, actorUserID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) AssignStepOwner(ctx context.Context, p data_access.AssignStepOwnerParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) UpdateStepNotes(ctx context.Context, p data_access.UpdateStepNotesParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) UpdateStepStatus(ctx context.Context, p data_access.UpdateStepStatusParams) (data_access.UpdateStepStatusStoreResult, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(data_access.UpdateStepStatusStoreResult), args.Error(1)
}

func (m *MockStepInstanceRepository) IsAdmin(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) IsAssignedApprover(ctx context.Context, stepInstanceID string, userID string) (bool, error) {
	args := m.Called(ctx, stepInstanceID, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) AssignStepApprover(ctx context.Context, p data_access.AssignStepApproverParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) SubmitStepForApproval(ctx context.Context, p data_access.SubmitStepForApprovalParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) DecideStepApproval(ctx context.Context, p data_access.DecideStepApprovalParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}

func (m *MockStepInstanceRepository) CanAccessStepAttachments(ctx context.Context, userID string, stepInstanceID string) (bool, error) {
	args := m.Called(ctx, userID, stepInstanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CanAccessStepAttachment(ctx context.Context, userID string, attachmentID string) (bool, error) {
	args := m.Called(ctx, userID, attachmentID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) StepRequiresAttachment(ctx context.Context, stepInstanceID string) (bool, error) {
	args := m.Called(ctx, stepInstanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CreateStepAttachment(ctx context.Context, p data_access.CreateStepAttachmentParams) (models.StepAttachment, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepAttachment), args.Error(1)
}

func (m *MockStepInstanceRepository) ListStepAttachments(ctx context.Context, stepInstanceID string) ([]models.StepAttachment, error) {
	args := m.Called(ctx, stepInstanceID)
	return args.Get(0).([]models.StepAttachment), args.Error(1)
}

func (m *MockStepInstanceRepository) GetStepAttachment(ctx context.Context, attachmentID string) (models.StepAttachment, error) {
	args := m.Called(ctx, attachmentID)
	return args.Get(0).(models.StepAttachment), args.Error(1)
}

func (m *MockStepInstanceRepository) DeleteStepAttachment(ctx context.Context, attachmentID string) error {
	args := m.Called(ctx, attachmentID)
	return args.Error(0)
}

func (m *MockStepInstanceRepository) CanManageStepBlockers(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CreateStepBlocker(ctx context.Context, p data_access.CreateStepBlockerParams) (models.StepBlocker, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepBlocker), args.Error(1)
}

func (m *MockStepInstanceRepository) UpdateStepBlockerStatus(ctx context.Context, p data_access.UpdateStepBlockerStatusParams) (models.StepBlocker, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepBlocker), args.Error(1)
}

func (m *MockClientRepository) ListClients(ctx context.Context, actorUserID string, search string, assignment string, limit int, offset int) ([]data_access.CreatedClient, error) {
	args := m.Called(ctx, actorUserID, search, assignment, limit, offset)
	return args.Get(0).([]data_access.CreatedClient), args.Error(1)
}

func (m *MockClientRepository) GetClientByID(ctx context.Context, actorUserID string, clientID string) (data_access.ClientDetails, error) {
	args := m.Called(ctx, actorUserID, clientID)
	return args.Get(0).(data_access.ClientDetails), args.Error(1)
}

func (m *MockClientRepository) UpdateClient(ctx context.Context, actorUserID string, p data_access.UpdateClientParams) (data_access.ClientDetails, error) {
	args := m.Called(ctx, actorUserID, p)
	return args.Get(0).(data_access.ClientDetails), args.Error(1)
}

type MockOnboardingTemplateAuthorizer struct {
	mock.Mock
}

func (m *MockOnboardingTemplateAuthorizer) CanManageOnboardingTemplates(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

type MockOnboardingTemplateRepository struct {
	mock.Mock
}

func (m *MockOnboardingTemplateRepository) ExistsOnboardingTemplateNameCI(ctx context.Context, name string) (bool, error) {
	args := m.Called(ctx, name)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingTemplateRepository) CreateOnboardingTemplate(ctx context.Context, p data_access.CreateOnboardingTemplateParams) (models.OnboardingTemplate, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplate), args.Error(1)
}

func (m *MockOnboardingTemplateRepository) ListOnboardingTemplates(ctx context.Context, search string, limit int, offset int) ([]models.OnboardingTemplate, error) {
	args := m.Called(ctx, search, limit, offset)
	return args.Get(0).([]models.OnboardingTemplate), args.Error(1)
}

func (m *MockOnboardingTemplateRepository) GetOnboardingTemplateByID(ctx context.Context, templateID string) (models.OnboardingTemplate, error) {
	args := m.Called(ctx, templateID)
	return args.Get(0).(models.OnboardingTemplate), args.Error(1)
}

func (m *MockOnboardingTemplateRepository) UpdateOnboardingTemplate(ctx context.Context, p data_access.UpdateOnboardingTemplateParams) (models.OnboardingTemplate, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplate), args.Error(1)
}

func (m *MockOnboardingTemplateRepository) PublishOnboardingTemplate(ctx context.Context, templateID string) (models.OnboardingTemplate, error) {
	args := m.Called(ctx, templateID)
	return args.Get(0).(models.OnboardingTemplate), args.Error(1)
}

type MockPhaseTemplateAuthorizer struct {
	mock.Mock
}

func (m *MockPhaseTemplateAuthorizer) CanManagePhaseTemplates(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

type MockPhaseTemplateRepository struct {
	mock.Mock
}

func (m *MockPhaseTemplateRepository) AddPhaseToOnboardingTemplate(ctx context.Context, p data_access.AddPhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplatePhase), args.Error(1)
}

func (m *MockPhaseTemplateRepository) ReusePhaseToOnboardingTemplate(ctx context.Context, p data_access.ReusePhaseToOnboardingTemplateParams) (models.OnboardingTemplatePhase, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplatePhase), args.Error(1)
}

func (m *MockPhaseTemplateRepository) ListPhaseTemplates(ctx context.Context) ([]models.PhaseTemplateCatalogItem, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.PhaseTemplateCatalogItem), args.Error(1)
}

func (m *MockPhaseTemplateRepository) GetPhaseTemplateByID(ctx context.Context, phaseTemplateID string) (models.PhaseTemplateCatalogItem, error) {
	args := m.Called(ctx, phaseTemplateID)
	return args.Get(0).(models.PhaseTemplateCatalogItem), args.Error(1)
}

func (m *MockPhaseTemplateRepository) UpdatePhaseTemplate(ctx context.Context, p data_access.UpdatePhaseTemplateParams) (models.OnboardingTemplatePhase, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplatePhase), args.Error(1)
}

func (m *MockPhaseTemplateRepository) DeletePhaseTemplate(ctx context.Context, phaseTemplateID string) error {
	args := m.Called(ctx, phaseTemplateID)
	return args.Error(0)
}

func (m *MockPhaseTemplateRepository) ReorderPhasesInTemplate(ctx context.Context, p data_access.ReorderPhasesInTemplateParams) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

type MockStepTemplateAuthorizer struct {
	mock.Mock
}

func (m *MockStepTemplateAuthorizer) CanManageStepTemplates(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

type MockStepTemplateRepository struct {
	mock.Mock
}

func (m *MockStepTemplateRepository) AddStepToPhaseTemplate(ctx context.Context, p data_access.AddStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplateStep), args.Error(1)
}

type MockRuntimeMutationAuthorizer struct {
	mock.Mock
}

func (m *MockRuntimeMutationAuthorizer) CanMutateClientRuntime(ctx context.Context, actorUserID, clientID string) (bool, error) {
	args := m.Called(ctx, actorUserID, clientID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRuntimeMutationAuthorizer) CanMutateOnboardingInstanceRuntime(ctx context.Context, actorUserID, instanceID string) (bool, error) {
	args := m.Called(ctx, actorUserID, instanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRuntimeMutationAuthorizer) CanMutatePhaseInstanceRuntime(ctx context.Context, actorUserID, phaseInstanceID string) (bool, error) {
	args := m.Called(ctx, actorUserID, phaseInstanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRuntimeMutationAuthorizer) CanMutateStepInstanceRuntime(ctx context.Context, actorUserID, stepInstanceID string) (bool, error) {
	args := m.Called(ctx, actorUserID, stepInstanceID)
	return args.Bool(0), args.Error(1)
}

func (m *MockRuntimeMutationAuthorizer) CanMutateStepBlockerRuntime(ctx context.Context, actorUserID, blockerID string) (bool, error) {
	args := m.Called(ctx, actorUserID, blockerID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepTemplateRepository) ReuseStepToPhaseTemplate(ctx context.Context, p data_access.ReuseStepToPhaseTemplateParams) (models.OnboardingTemplateStep, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplateStep), args.Error(1)
}

func (m *MockStepTemplateRepository) ListStepTemplates(ctx context.Context) ([]models.StepTemplateCatalogItem, error) {
	args := m.Called(ctx)
	return args.Get(0).([]models.StepTemplateCatalogItem), args.Error(1)
}

func (m *MockStepTemplateRepository) GetStepTemplateByID(ctx context.Context, stepTemplateID string) (models.StepTemplateCatalogItem, error) {
	args := m.Called(ctx, stepTemplateID)
	return args.Get(0).(models.StepTemplateCatalogItem), args.Error(1)
}

func (m *MockStepTemplateRepository) UpdateStepTemplate(ctx context.Context, p data_access.UpdateStepTemplateParams) (models.OnboardingTemplateStep, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingTemplateStep), args.Error(1)
}

func (m *MockStepTemplateRepository) DeleteStepTemplate(ctx context.Context, stepTemplateID string) error {
	args := m.Called(ctx, stepTemplateID)
	return args.Error(0)
}

func (m *MockStepTemplateRepository) ReorderStepsInPhase(ctx context.Context, p data_access.ReorderStepsInPhaseParams) error {
	args := m.Called(ctx, p)
	return args.Error(0)
}

type MockOnboardingInstanceRepository struct {
	mock.Mock
}

func (m *MockOnboardingInstanceRepository) CanManageOnboardingInstances(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) GetActorClientID(ctx context.Context, userID string) (*string, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*string), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) IsTemplatePublished(ctx context.Context, templateID string) (bool, error) {
	args := m.Called(ctx, templateID)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) ClientExists(ctx context.Context, clientID string) (bool, error) {
	args := m.Called(ctx, clientID)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) HasActiveOnboarding(ctx context.Context, clientID string) (bool, error) {
	args := m.Called(ctx, clientID)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) IsAdmin(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) CancelActiveOnboardingForClient(ctx context.Context, clientID string) error {
	args := m.Called(ctx, clientID)
	return args.Error(0)
}

func (m *MockOnboardingInstanceRepository) CreateFromTemplate(ctx context.Context, p data_access.CreateOnboardingInstanceParams) (models.OnboardingInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingInstance), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) GetInstance(ctx context.Context, actorUserID string, instanceID string) (models.OnboardingInstance, error) {
	args := m.Called(ctx, actorUserID, instanceID)
	return args.Get(0).(models.OnboardingInstance), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) ListInstances(ctx context.Context, actorUserID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error) {
	args := m.Called(ctx, actorUserID, limit, offset)
	return args.Get(0).([]data_access.OnboardingInstanceListItem), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) ListInstancesByClient(ctx context.Context, clientID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error) {
	args := m.Called(ctx, clientID, limit, offset)
	return args.Get(0).([]data_access.OnboardingInstanceListItem), args.Error(1)
}

func (m *MockOnboardingInstanceRepository) DeleteInstance(ctx context.Context, instanceID string) error {
	args := m.Called(ctx, instanceID)
	return args.Error(0)
}
