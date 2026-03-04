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
