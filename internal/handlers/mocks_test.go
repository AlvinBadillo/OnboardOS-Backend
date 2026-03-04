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
