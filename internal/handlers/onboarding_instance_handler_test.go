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

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupOnboardingInstanceRouter(h *OnboardingInstanceHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/onboarding-instances", h.CreateOnboardingInstance)
	group.GET("/onboarding-instances", h.ListOnboardingInstances)
	group.GET("/onboarding-instances/:instance_id", h.GetOnboardingInstance)
	group.DELETE("/onboarding-instances/:instance_id", h.DeleteOnboardingInstance)
	return r
}

func TestGetOnboardingInstance_Unauthorized_NoUserID(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-instances/inst-1", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	repo.AssertNotCalled(t, "CanManageOnboardingInstances")
}

func TestGetOnboardingInstance_NotFound(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("GetInstance", mock.Anything, "user-123", "inst-1").Return(models.OnboardingInstance{}, models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-instances/inst-1", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_instance not found", resp["error"])
}

func TestGetOnboardingInstance_OK(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	inst := models.OnboardingInstance{
		InstanceID: "inst-1",
		ClientID:   "client-1",
		TemplateID: "template-1",
		Status:     "active",
		StartDate:  time.Now(),
		Phases: []models.PhaseInstance{
			{
				PhaseInstanceID: "phase-1",
				Status:          "in_progress",
				Steps: []models.StepInstance{
					{StepInstanceID: "step-1", Status: "completed"},
					{StepInstanceID: "step-2", Status: "not_started"},
				},
			},
		},
	}

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("GetInstance", mock.Anything, "user-123", "inst-1").Return(inst, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-instances/inst-1", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	progress := resp["progress"].(map[string]any)
	require.Equal(t, float64(2), progress["total_tasks"])
	require.Equal(t, float64(1), progress["completed_tasks"])
	require.Equal(t, float64(1), progress["total_phases"])
	require.Equal(t, float64(0), progress["completed_phases"])
}

func TestListOnboardingInstances_OK(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("ListInstances", mock.Anything, "user-123", 50, 0).Return([]data_access.OnboardingInstanceListItem{
		{
			InstanceID:      "inst-1",
			ClientID:        "client-1",
			TemplateID:      "template-1",
			OnboardingName:  "Enterprise Onboarding",
			Status:          "active",
			StartDate:       time.Now(),
			TotalTasks:      4,
			CompletedTasks:  2,
			TotalPhases:     2,
			CompletedPhases: 1,
		},
	}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-instances", nil)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "Enterprise Onboarding", resp[0]["onboarding_name"])
	progress := resp[0]["progress"].(map[string]any)
	require.Equal(t, float64(4), progress["total_tasks"])
	require.Equal(t, float64(2), progress["completed_tasks"])
	require.Equal(t, float64(50), progress["task_completion_percent"])
}

func TestDeleteOnboardingInstance_OK(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("DeleteInstance", mock.Anything, "inst-1").Return(nil)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/onboarding-instances/inst-1", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "deleted", resp["status"])
}

func TestDeleteOnboardingInstance_NotFound(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("DeleteInstance", mock.Anything, "inst-1").Return(models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/onboarding-instances/inst-1", nil)
	require.Equal(t, http.StatusNotFound, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_instance not found", resp["error"])
}

func TestCreateOnboardingInstance_OverrideWithoutReasonRejected(t *testing.T) {
	repo := new(mockOnboardingInstanceRepo)
	h := &OnboardingInstanceHTTP{Svc: services.NewOnboardingInstanceService(repo)}
	r := setupOnboardingInstanceRouter(h, true)

	repo.On("CanManageOnboardingInstances", mock.Anything, "user-123").Return(true, nil)
	repo.On("IsTemplatePublished", mock.Anything, "template-1").Return(true, nil)
	repo.On("ClientExists", mock.Anything, "client-1").Return(true, nil)
	repo.On("HasActiveOnboarding", mock.Anything, "client-1").Return(true, nil)

	body := testkit.MustJSON(t, map[string]any{
		"client_id":      "client-1",
		"template_id":    "template-1",
		"admin_override": true,
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-instances", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "invalid onboarding_instance payload", resp["error"])
}

type mockOnboardingInstanceRepo struct {
	mock.Mock
}

func (m *mockOnboardingInstanceRepo) CanManageOnboardingInstances(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) GetActorClientID(ctx context.Context, userID string) (*string, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*string), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) IsTemplatePublished(ctx context.Context, templateID string) (bool, error) {
	args := m.Called(ctx, templateID)
	return args.Bool(0), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) ClientExists(ctx context.Context, clientID string) (bool, error) {
	args := m.Called(ctx, clientID)
	return args.Bool(0), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) HasActiveOnboarding(ctx context.Context, clientID string) (bool, error) {
	args := m.Called(ctx, clientID)
	return args.Bool(0), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) IsAdmin(ctx context.Context, userID string) (bool, error) {
	args := m.Called(ctx, userID)
	return args.Bool(0), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) CancelActiveOnboardingForClient(ctx context.Context, clientID string) error {
	args := m.Called(ctx, clientID)
	return args.Error(0)
}

func (m *mockOnboardingInstanceRepo) CreateFromTemplate(ctx context.Context, p data_access.CreateOnboardingInstanceParams) (models.OnboardingInstance, error) {
	args := m.Called(ctx, p)
	return args.Get(0).(models.OnboardingInstance), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) GetInstance(ctx context.Context, actorUserID string, instanceID string) (models.OnboardingInstance, error) {
	args := m.Called(ctx, actorUserID, instanceID)
	return args.Get(0).(models.OnboardingInstance), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) ListInstances(ctx context.Context, actorUserID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error) {
	args := m.Called(ctx, actorUserID, limit, offset)
	return args.Get(0).([]data_access.OnboardingInstanceListItem), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) ListInstancesByClient(ctx context.Context, clientID string, limit, offset int) ([]data_access.OnboardingInstanceListItem, error) {
	args := m.Called(ctx, clientID, limit, offset)
	return args.Get(0).([]data_access.OnboardingInstanceListItem), args.Error(1)
}

func (m *mockOnboardingInstanceRepo) DeleteInstance(ctx context.Context, instanceID string) error {
	args := m.Called(ctx, instanceID)
	return args.Error(0)
}
