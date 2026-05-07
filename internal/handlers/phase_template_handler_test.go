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

func setupPhaseTemplateRouter(h *PhaseTemplateHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()

	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/onboarding-templates/:template_id/phases", h.AddPhaseToOnboardingTemplate)
	group.POST("/onboarding-templates/:template_id/phases/reuse", h.ReusePhaseToOnboardingTemplate)
	group.POST("/onboarding-templates/:template_id/phases/reorder", h.ReorderPhasesInTemplate)
	group.GET("/phase-templates", h.ListPhaseTemplates)
	group.PATCH("/phase-templates/:phase_template_id", h.UpdatePhaseTemplate)
	group.DELETE("/phase-templates/:phase_template_id", h.DeletePhaseTemplate)

	return r
}

func TestAddPhaseToOnboardingTemplate_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{
		"name": "New Phase",
		"tasks": []any{
			map[string]any{"name": "Task 1"},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestAddPhaseToOnboardingTemplate_BadRequest_BindingError(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	mockSvc.AssertNotCalled(t, "AddPhaseToOnboardingTemplate")
}

func TestAddPhaseToOnboardingTemplate_NotFound(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.
		On("AddPhaseToOnboardingTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.AddPhaseToOnboardingTemplateInput")).
		Return(services.AddPhaseToOnboardingTemplateResult{}, models.ErrNotFound)

	body := testkit.MustJSON(t, map[string]any{
		"name": "New Phase",
		"tasks": []any{
			map[string]any{"name": "Task 1"},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases", body)
	require.Equal(t, http.StatusNotFound, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_template not found", resp["error"])
}

func TestAddPhaseToOnboardingTemplate_Created_201(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	created := models.OnboardingTemplatePhase{
		PhaseTemplateID: "phase-001",
		PhaseOrder:      3,
		Name:            "New Phase",
		Description:     func() *string { s := "Phase instructions"; return &s }(),
	}

	mockSvc.
		On(
			"AddPhaseToOnboardingTemplate",
			mock.Anything,
			"user-123",
			mock.MatchedBy(func(in services.AddPhaseToOnboardingTemplateInput) bool {
				if in.TemplateID != "template-123" || in.Name != "New Phase" || in.Description == nil || *in.Description != "Phase instructions" || in.PhaseOrder == nil || *in.PhaseOrder != 2 {
					return false
				}
				if len(in.Tasks) != 1 {
					return false
				}
				return in.Tasks[0].Name == "Task 1" && in.Tasks[0].IsMandatory
			}),
		).
		Return(services.AddPhaseToOnboardingTemplateResult{Phase: created}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":        "New Phase",
		"description": "Phase instructions",
		"phase_order": 2,
		"tasks": []any{
			map[string]any{"name": "Task 1"},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "phase-001", resp["phase_template_id"])
	require.Equal(t, "New Phase", resp["name"])
	require.Equal(t, "Phase instructions", resp["description"])
	require.Equal(t, float64(3), resp["phase_order"])
}

func TestReusePhaseToOnboardingTemplate_Created_201(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)
	order := 2

	mockSvc.
		On(
			"ReusePhaseToOnboardingTemplate",
			mock.Anything,
			"user-123",
			services.ReusePhaseToOnboardingTemplateInput{
				TemplateID:            "template-123",
				SourcePhaseTemplateID: "phase-src-001",
				PhaseOrder:            &order,
			},
		).
		Return(services.ReusePhaseToOnboardingTemplateResult{
			Phase: models.OnboardingTemplatePhase{PhaseTemplateID: "phase-002", PhaseOrder: 2, Name: "Copied"},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"source_phase_template_id": "phase-src-001",
		"phase_order":              2,
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases/reuse", body)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestListPhaseTemplates_OK(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.
		On("ListPhaseTemplates", mock.Anything, "user-123").
		Return(services.ListPhaseTemplatesResult{
			Phases: []models.PhaseTemplateCatalogItem{
				{PhaseTemplateID: "phase-001", Name: "Kickoff"},
			},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/phase-templates", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "phase-001", resp[0]["phase_template_id"])
}

func TestUpdatePhaseTemplate_OK(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.
		On("UpdatePhaseTemplate", mock.Anything, "user-123", services.UpdatePhaseTemplateInput{
			PhaseTemplateID: "phase-001",
			Name:            func() *string { s := "Renamed"; return &s }(),
			Description:     func() *string { s := "Updated description"; return &s }(),
		}).
		Return(services.UpdatePhaseTemplateResult{
			Phase: models.OnboardingTemplatePhase{
				PhaseTemplateID: "phase-001",
				Name:            "Renamed",
				Description:     func() *string { s := "Updated description"; return &s }(),
				PhaseOrder:      1,
			},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{"name": "Renamed", "description": "Updated description"})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-templates/phase-001", body)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestUpdatePhaseTemplate_Forbidden(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.
		On("UpdatePhaseTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.UpdatePhaseTemplateInput")).
		Return(services.UpdatePhaseTemplateResult{}, models.ErrForbidden)

	body := testkit.MustJSON(t, map[string]any{"name": "Renamed"})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-templates/phase-001", body)
	require.Equal(t, http.StatusForbidden, w.Code)
}

func TestDeletePhaseTemplate_NoContent(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.On("DeletePhaseTemplate", mock.Anything, "user-123", "phase-001").Return(nil)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/phase-templates/phase-001", nil)
	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeletePhaseTemplate_NotFound(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.On("DeletePhaseTemplate", mock.Anything, "user-123", "phase-001").Return(models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodDelete, "/phase-templates/phase-001", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestReorderPhasesInTemplate_OK(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.On("ReorderPhasesInTemplate", mock.Anything, "user-123", services.ReorderPhasesInTemplateInput{
		TemplateID:       "template-123",
		PhaseTemplateIDs: []string{"phase-2", "phase-1"},
	}).Return(nil)

	body := testkit.MustJSON(t, map[string]any{
		"phase_template_ids": []string{"phase-2", "phase-1"},
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases/reorder", body)
	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "ok", resp["status"])
}

func TestReorderPhasesInTemplate_BadRequest_BindingError(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases/reorder", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "ReorderPhasesInTemplate")
}

func TestReorderPhasesInTemplate_BadRequest_ServiceValidation(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.On("ReorderPhasesInTemplate", mock.Anything, "user-123", services.ReorderPhasesInTemplateInput{
		TemplateID:       "template-123",
		PhaseTemplateIDs: []string{"phase-2", "phase-1"},
	}).Return(models.ErrValidation)

	body := testkit.MustJSON(t, map[string]any{
		"phase_template_ids": []string{"phase-2", "phase-1"},
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases/reorder", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "invalid phase reorder payload: provide all phase_template_ids for this template exactly once", resp["error"])
}

func TestReorderPhasesInTemplate_Conflict(t *testing.T) {
	mockSvc := new(MockPhaseTemplateCreator)
	h := &PhaseTemplateHTTP{Svc: mockSvc}
	r := setupPhaseTemplateRouter(h, true)

	mockSvc.On("ReorderPhasesInTemplate", mock.Anything, "user-123", services.ReorderPhasesInTemplateInput{
		TemplateID:       "template-123",
		PhaseTemplateIDs: []string{"phase-2", "phase-1"},
	}).Return(models.ErrConflict)

	body := testkit.MustJSON(t, map[string]any{
		"phase_template_ids": []string{"phase-2", "phase-1"},
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates/template-123/phases/reorder", body)
	require.Equal(t, http.StatusConflict, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "phase reorder conflict: refresh template data and retry", resp["error"])
}
