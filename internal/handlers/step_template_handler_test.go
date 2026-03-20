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
	group.POST("/phase-templates/:phase_template_id/steps/reorder", h.ReorderStepsInPhase)
	group.GET("/step-templates", h.ListStepTemplates)
	group.PATCH("/step-templates/:step_template_id", h.UpdateStepTemplate)
	group.DELETE("/step-templates/:step_template_id", h.DeleteStepTemplate)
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

func TestUpdateStepTemplate_OK(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	trueVal := true
	name := "Renamed Task"
	mockSvc.
		On("UpdateStepTemplate", mock.Anything, "user-123", services.UpdateStepTemplateInput{
			StepTemplateID:   "step-001",
			Name:             &name,
			RequiresApproval: &trueVal,
		}).
		Return(services.UpdateStepTemplateResult{
			Step: models.OnboardingTemplateStep{StepTemplateID: "step-001", Name: "Renamed Task", StepOrder: 1},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{"name": "Renamed Task", "requires_approval": true})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-templates/step-001", body)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdateStepTemplate_Forbidden(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("UpdateStepTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.UpdateStepTemplateInput")).
		Return(services.UpdateStepTemplateResult{}, models.ErrForbidden)

	body := testkit.MustJSON(t, map[string]any{"name": "Renamed Task"})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-templates/step-001", body)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestDeleteStepTemplate_NoContent(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.On("DeleteStepTemplate", mock.Anything, "user-123", "step-001").Return(nil)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/step-templates/step-001", nil)
	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteStepTemplate_NotFound(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.On("DeleteStepTemplate", mock.Anything, "user-123", "step-001").Return(models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/step-templates/step-001", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestReorderStepsInPhase_OK(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.On("ReorderStepsInPhase", mock.Anything, "user-123", services.ReorderStepsInPhaseInput{
		PhaseTemplateID: "phase-1",
		StepTemplateIDs: []string{"step-2", "step-1"},
	}).Return(nil)

	body := testkit.MustJSON(t, map[string]any{"step_template_ids": []string{"step-2", "step-1"}})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps/reorder", body)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "ok", resp["status"])
}

func TestReorderStepsInPhase_BadRequest_BindingError(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps/reorder", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "ReorderStepsInPhase")
}

func TestReorderStepsInPhase_BadRequest_ServiceValidation(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("ReorderStepsInPhase", mock.Anything, "user-123", services.ReorderStepsInPhaseInput{
			PhaseTemplateID: "phase-1",
			StepTemplateIDs: []string{"step-2", "step-1"},
		}).
		Return(models.ErrValidation)

	body := testkit.MustJSON(t, map[string]any{"step_template_ids": []string{"step-2", "step-1"}})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps/reorder", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "invalid step reorder payload: provide all step_template_ids for this phase exactly once", resp["error"])
}

func TestReorderStepsInPhase_Conflict(t *testing.T) {
	mockSvc := new(MockStepTemplateCreator)
	h := &StepTemplateHTTP{Svc: mockSvc}
	r := setupStepTemplateRouter(h, true)

	mockSvc.
		On("ReorderStepsInPhase", mock.Anything, "user-123", services.ReorderStepsInPhaseInput{
			PhaseTemplateID: "phase-1",
			StepTemplateIDs: []string{"step-2", "step-1"},
		}).
		Return(models.ErrConflict)

	body := testkit.MustJSON(t, map[string]any{"step_template_ids": []string{"step-2", "step-1"}})
	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-templates/phase-1/steps/reorder", body)
	require.Equal(t, http.StatusConflict, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step reorder conflict: refresh template data and retry", resp["error"])
}
