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

type MockStepInstanceRepository struct {
	mock.Mock
}

func (m *MockStepInstanceRepository) CanManageStepInstances(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *MockStepInstanceRepository) CreateStepInstance(ctx context.Context, p data_access.CreateStepInstanceParams) (models.StepInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.StepInstance), args.Error(1)
}
