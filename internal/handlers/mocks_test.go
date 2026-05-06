package handlers

import (
	"context"

	"onboarding-backend/internal/services"

	"github.com/stretchr/testify/mock"
)

type MockClientCreator struct {
	mock.Mock
}

func (m *MockClientCreator) CreateClient(ctx context.Context, actorUserID string, in services.CreateClientInput) (services.CreateClientResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateClientResult), args.Error(1)
}

type MockPhaseInstanceCreator struct {
	mock.Mock
}

func (m *MockPhaseInstanceCreator) CreatePhaseInstance(ctx context.Context, actorUserID string, in services.CreatePhaseInstanceInput) (services.CreatePhaseInstanceResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreatePhaseInstanceResult), args.Error(1)
}

func (m *MockPhaseInstanceCreator) CreateClientPhase(ctx context.Context, actorUserID string, in services.CreateClientPhaseInput) (services.CreateClientPhaseResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateClientPhaseResult), args.Error(1)
}

func (m *MockPhaseInstanceCreator) UpdateClientPhase(ctx context.Context, actorUserID string, in services.UpdateClientPhaseInput) (services.UpdateClientPhaseResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateClientPhaseResult), args.Error(1)
}

func (m *MockPhaseInstanceCreator) DeleteClientPhase(ctx context.Context, actorUserID string, in services.DeleteClientPhaseInput) error {
	args := m.Called(ctx, actorUserID, in)
	return args.Error(0)
}

func (m *MockPhaseInstanceCreator) CompletePhase(ctx context.Context, actorUserID string, in services.CompletePhaseInput) (services.CompletePhaseResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CompletePhaseResult), args.Error(1)
}

type MockStepInstanceCreator struct {
	mock.Mock
}

func (m *MockStepInstanceCreator) CreateStepInstance(ctx context.Context, actorUserID string, in services.CreateStepInstanceInput) (services.CreateStepInstanceResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateStepInstanceResult), args.Error(1)
}

func (m *MockStepInstanceCreator) CreateClientStep(ctx context.Context, actorUserID string, in services.CreateClientStepInput) (services.CreateStepInstanceResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateStepInstanceResult), args.Error(1)
}

func (m *MockStepInstanceCreator) AssignStepOwner(ctx context.Context, actorUserID string, in services.AssignStepOwnerInput) (services.AssignStepOwnerResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.AssignStepOwnerResult), args.Error(1)
}

func (m *MockStepInstanceCreator) UpdateStepNotes(ctx context.Context, actorUserID string, in services.UpdateStepNotesInput) (services.UpdateStepNotesResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateStepNotesResult), args.Error(1)
}

func (m *MockStepInstanceCreator) UpdateStepStatus(ctx context.Context, actorUserID string, in services.UpdateStepStatusInput) (services.UpdateStepStatusResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateStepStatusResult), args.Error(1)
}

func (m *MockStepInstanceCreator) AssignStepApprover(ctx context.Context, actorUserID string, in services.AssignStepApproverInput) (services.AssignStepApproverResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.AssignStepApproverResult), args.Error(1)
}

func (m *MockStepInstanceCreator) SubmitStepForApproval(ctx context.Context, actorUserID string, in services.SubmitStepForApprovalInput) (services.SubmitStepForApprovalResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.SubmitStepForApprovalResult), args.Error(1)
}

func (m *MockStepInstanceCreator) ApproveSubmittedStep(ctx context.Context, actorUserID string, in services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.DecideStepApprovalResult), args.Error(1)
}

func (m *MockStepInstanceCreator) RejectSubmittedStep(ctx context.Context, actorUserID string, in services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.DecideStepApprovalResult), args.Error(1)
}

func (m *MockClientCreator) ListClients(ctx context.Context, actorUserID string, in services.ListClientsInput) (services.ListClientsResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.ListClientsResult), args.Error(1)
}

func (m *MockClientCreator) GetClientByID(ctx context.Context, actorUserID string, clientID string) (services.GetClientByIDResult, error) {
	args := m.Called(ctx, actorUserID, clientID)
	return args.Get(0).(services.GetClientByIDResult), args.Error(1)
}

func (m *MockClientCreator) UpdateClient(ctx context.Context, actorUserID string, in services.UpdateClientInput) (services.UpdateClientResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateClientResult), args.Error(1)
}

type MockOnboardingTemplateCreator struct {
	mock.Mock
}

func (m *MockOnboardingTemplateCreator) CreateOnboardingTemplate(ctx context.Context, actorUserID string, in services.CreateOnboardingTemplateInput) (services.CreateOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateOnboardingTemplateResult), args.Error(1)
}

func (m *MockOnboardingTemplateCreator) ListOnboardingTemplates(ctx context.Context, actorUserID string, in services.ListOnboardingTemplatesInput) (services.ListOnboardingTemplatesResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.ListOnboardingTemplatesResult), args.Error(1)
}

func (m *MockOnboardingTemplateCreator) GetOnboardingTemplateByID(ctx context.Context, actorUserID string, templateID string) (services.GetOnboardingTemplateByIDResult, error) {
	args := m.Called(ctx, actorUserID, templateID)
	return args.Get(0).(services.GetOnboardingTemplateByIDResult), args.Error(1)
}

func (m *MockOnboardingTemplateCreator) UpdateOnboardingTemplate(ctx context.Context, actorUserID string, in services.UpdateOnboardingTemplateInput) (services.UpdateOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateOnboardingTemplateResult), args.Error(1)
}

func (m *MockOnboardingTemplateCreator) PublishOnboardingTemplate(ctx context.Context, actorUserID string, templateID string) (services.PublishOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, templateID)
	return args.Get(0).(services.PublishOnboardingTemplateResult), args.Error(1)
}

type MockPhaseTemplateCreator struct {
	mock.Mock
}

func (m *MockPhaseTemplateCreator) AddPhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in services.AddPhaseToOnboardingTemplateInput) (services.AddPhaseToOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.AddPhaseToOnboardingTemplateResult), args.Error(1)
}

func (m *MockPhaseTemplateCreator) ReusePhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in services.ReusePhaseToOnboardingTemplateInput) (services.ReusePhaseToOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.ReusePhaseToOnboardingTemplateResult), args.Error(1)
}

func (m *MockPhaseTemplateCreator) ListPhaseTemplates(ctx context.Context, actorUserID string) (services.ListPhaseTemplatesResult, error) {
	args := m.Called(ctx, actorUserID)
	return args.Get(0).(services.ListPhaseTemplatesResult), args.Error(1)
}

func (m *MockPhaseTemplateCreator) GetPhaseTemplateByID(ctx context.Context, actorUserID string, phaseTemplateID string) (services.GetPhaseTemplateByIDResult, error) {
	args := m.Called(ctx, actorUserID, phaseTemplateID)
	return args.Get(0).(services.GetPhaseTemplateByIDResult), args.Error(1)
}

func (m *MockPhaseTemplateCreator) UpdatePhaseTemplate(ctx context.Context, actorUserID string, in services.UpdatePhaseTemplateInput) (services.UpdatePhaseTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdatePhaseTemplateResult), args.Error(1)
}

func (m *MockPhaseTemplateCreator) DeletePhaseTemplate(ctx context.Context, actorUserID string, phaseTemplateID string) error {
	args := m.Called(ctx, actorUserID, phaseTemplateID)
	return args.Error(0)
}

func (m *MockPhaseTemplateCreator) ReorderPhasesInTemplate(ctx context.Context, actorUserID string, in services.ReorderPhasesInTemplateInput) error {
	args := m.Called(ctx, actorUserID, in)
	return args.Error(0)
}

type MockStepTemplateCreator struct {
	mock.Mock
}

func (m *MockStepTemplateCreator) AddStepToPhaseTemplate(ctx context.Context, actorUserID string, in services.AddStepToPhaseTemplateInput) (services.AddStepToPhaseTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.AddStepToPhaseTemplateResult), args.Error(1)
}

func (m *MockStepTemplateCreator) ReuseStepToPhaseTemplate(ctx context.Context, actorUserID string, in services.ReuseStepToPhaseTemplateInput) (services.ReuseStepToPhaseTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.ReuseStepToPhaseTemplateResult), args.Error(1)
}

func (m *MockStepTemplateCreator) ListStepTemplates(ctx context.Context, actorUserID string) (services.ListStepTemplatesResult, error) {
	args := m.Called(ctx, actorUserID)
	return args.Get(0).(services.ListStepTemplatesResult), args.Error(1)
}

func (m *MockStepTemplateCreator) GetStepTemplateByID(ctx context.Context, actorUserID string, stepTemplateID string) (services.GetStepTemplateByIDResult, error) {
	args := m.Called(ctx, actorUserID, stepTemplateID)
	return args.Get(0).(services.GetStepTemplateByIDResult), args.Error(1)
}

func (m *MockStepTemplateCreator) UpdateStepTemplate(ctx context.Context, actorUserID string, in services.UpdateStepTemplateInput) (services.UpdateStepTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateStepTemplateResult), args.Error(1)
}

func (m *MockStepTemplateCreator) DeleteStepTemplate(ctx context.Context, actorUserID string, stepTemplateID string) error {
	args := m.Called(ctx, actorUserID, stepTemplateID)
	return args.Error(0)
}

func (m *MockStepTemplateCreator) ReorderStepsInPhase(ctx context.Context, actorUserID string, in services.ReorderStepsInPhaseInput) error {
	args := m.Called(ctx, actorUserID, in)
	return args.Error(0)
}

type MockStepBlockerCreator struct {
	mock.Mock
}

func (m *MockStepBlockerCreator) CreateStepBlocker(ctx context.Context, actorUserID string, in services.CreateStepBlockerInput) (services.CreateStepBlockerResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateStepBlockerResult), args.Error(1)
}

func (m *MockStepBlockerCreator) UpdateStepBlockerStatus(ctx context.Context, actorUserID string, in services.UpdateStepBlockerStatusInput) (services.UpdateStepBlockerStatusResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.UpdateStepBlockerStatusResult), args.Error(1)
}

func (m *MockStepBlockerCreator) CloseStepBlocker(ctx context.Context, actorUserID string, in services.CloseStepBlockerInput) (services.CloseStepBlockerResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CloseStepBlockerResult), args.Error(1)
}
