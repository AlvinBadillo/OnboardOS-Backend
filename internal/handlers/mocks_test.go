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

type MockStepInstanceCreator struct {
	mock.Mock
}

func (m *MockStepInstanceCreator) CreateStepInstance(ctx context.Context, actorUserID string, in services.CreateStepInstanceInput) (services.CreateStepInstanceResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateStepInstanceResult), args.Error(1)
}
