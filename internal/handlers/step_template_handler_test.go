package handlers

import (
	"net/http"
	"testing"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupStepTemplateRouter(h *StepTemplateHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()

	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/phase-templates/:phase_template_id/steps", h.AddStepToPhaseTemplate)
	group.POST("/phase-templates/:phase_template_id/steps/reuse", h.ReuseStepToPhaseTemplate)
	group.GET("/step-templates", h.ListStepTemplates)
	return r
}

func TestAddStepToPhaseTemplate_Created_201(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("AddStepToPhaseTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.AddStepToPhaseTemplateInput")).
		Return(services.AddStepToPhaseTemplateResult{
			Step: models.OnboardingTemplateStep{StepTemplateID: "step-001", Name: "Task A", StepOrder: 1},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{"name": "Task A"})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps", body)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestReuseStepToPhaseTemplate_Created_201(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("ReuseStepToPhaseTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.ReuseStepToPhaseTemplateInput")).
		Return(services.ReuseStepToPhaseTemplateResult{
			Step: models.OnboardingTemplateStep{StepTemplateID: "step-002", Name: "Task A", StepOrder: 2},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{"source_step_template_id": "step-src-1", "step_order": 2})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps/reuse", body)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestListStepTemplates_OK(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("ListStepTemplates", mock.Anything, "user-123").
		Return(services.ListStepTemplatesResult{
			Steps: []models.StepTemplateCatalogItem{
				{StepTemplateID: "step-001", Name: "Task A"},
			},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/step-templates", nil)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "step-001", resp[0]["step_template_id"])
}
