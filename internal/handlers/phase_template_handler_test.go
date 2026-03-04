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
	}

	mockSvc.
		On(
			"AddPhaseToOnboardingTemplate",
			mock.Anything,
			"user-123",
			mock.MatchedBy(func(in services.AddPhaseToOnboardingTemplateInput) bool {
				if in.TemplateID != "template-123" || in.Name != "New Phase" || in.PhaseOrder == nil || *in.PhaseOrder != 2 {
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
	require.Equal(t, float64(3), resp["phase_order"])
}
