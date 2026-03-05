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

type MockOnboardingTemplateCreator struct {
	mock.Mock
}

func (m *MockOnboardingTemplateCreator) CreateOnboardingTemplate(ctx context.Context, actorUserID string, in services.CreateOnboardingTemplateInput) (services.CreateOnboardingTemplateResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateOnboardingTemplateResult), args.Error(1)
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
