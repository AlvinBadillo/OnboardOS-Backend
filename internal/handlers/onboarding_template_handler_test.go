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

func setupOnboardingTemplateRouter(h *OnboardingTemplateHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()

	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/onboarding-templates", h.CreateOnboardingTemplate)
	group.GET("/onboarding-templates", h.ListOnboardingTemplates)
	group.GET("/onboarding-templates/:template_id", h.GetOnboardingTemplateByID)
	group.PATCH("/onboarding-templates/:template_id", h.UpdateOnboardingTemplate)
	group.PATCH("/onboarding-templates/:template_id/publish", h.PublishOnboardingTemplate)

	return r
}

func TestCreateOnboardingTemplate_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}

	r := setupOnboardingTemplateRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{
		"name":   "Template A",
		"status": "draft",
		"phases": []any{
			map[string]any{
				"name":  "Phase 1",
				"tasks": []any{map[string]any{"name": "Task 1"}},
			},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateOnboardingTemplate_BadRequest_BindingError(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}

	r := setupOnboardingTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	mockSvc.AssertNotCalled(t, "CreateOnboardingTemplate")
}

func TestCreateOnboardingTemplate_BadRequest_ServiceValidation(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("CreateOnboardingTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.CreateOnboardingTemplateInput")).
		Return(services.CreateOnboardingTemplateResult{}, models.ErrValidation)

	body := testkit.MustJSON(t, map[string]any{
		"name":   "Template A",
		"status": "draft",
		"phases": []any{
			map[string]any{
				"name":  "Phase 1",
				"tasks": []any{map[string]any{"name": "Task 1"}},
			},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "invalid onboarding_template payload", resp["error"])
}

func TestCreateOnboardingTemplate_Conflict_NameExists(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("CreateOnboardingTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.CreateOnboardingTemplateInput")).
		Return(services.CreateOnboardingTemplateResult{}, models.ErrConflict)

	body := testkit.MustJSON(t, map[string]any{
		"name":   "Template A",
		"status": "draft",
		"phases": []any{
			map[string]any{
				"name":  "Phase 1",
				"tasks": []any{map[string]any{"name": "Task 1"}},
			},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates", body)
	require.Equal(t, http.StatusConflict, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_template name already exists", resp["error"])
}

func TestCreateOnboardingTemplate_Created_201(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	created := models.OnboardingTemplate{TemplateID: "tmpl-001", Name: "Template A", Version: 1}

	mockSvc.
		On(
			"CreateOnboardingTemplate",
			mock.Anything,
			"user-123",
			mock.MatchedBy(func(in services.CreateOnboardingTemplateInput) bool {
				// Handler should default is_mandatory to true when omitted.
				if len(in.Phases) != 1 || len(in.Phases[0].Tasks) != 1 {
					return false
				}
				return in.Phases[0].Tasks[0].IsMandatory == true
			}),
		).
		Return(services.CreateOnboardingTemplateResult{OnboardingTemplate: created}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":   "Template A",
		"status": "draft",
		"phases": []any{
			map[string]any{
				"name":  "Phase 1",
				"tasks": []any{map[string]any{"name": "Task 1"}},
			},
		},
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-templates", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "tmpl-001", resp["template_id"])
	require.Equal(t, "Template A", resp["name"])
	require.Equal(t, float64(1), resp["version"]) // JSON numbers unmarshal as float64 into map
}

func TestListOnboardingTemplates_OK(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("ListOnboardingTemplates", mock.Anything, "user-123", services.ListOnboardingTemplatesInput{Search: "ent", Limit: 10, Offset: 0}).
		Return(services.ListOnboardingTemplatesResult{
			OnboardingTemplates: []models.OnboardingTemplate{{TemplateID: "tmpl-001", Name: "Enterprise", Version: 1}},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-templates?search=ent&limit=10&offset=0", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "tmpl-001", resp[0]["template_id"])
}

func TestGetOnboardingTemplateByID_NotFound(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("GetOnboardingTemplateByID", mock.Anything, "user-123", "missing-tmpl").
		Return(services.GetOnboardingTemplateByIDResult{}, models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodGet, "/onboarding-templates/missing-tmpl", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestUpdateOnboardingTemplate_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{"name": "Updated Template"})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	mockSvc.AssertNotCalled(t, "UpdateOnboardingTemplate")
}

func TestUpdateOnboardingTemplate_BadRequest_NoEditableFields(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "provide at least one editable template field", resp["error"])
	mockSvc.AssertNotCalled(t, "UpdateOnboardingTemplate")
}

func TestUpdateOnboardingTemplate_BadRequest_BlankName(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{"name": "   "})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "template name is required", resp["error"])
	mockSvc.AssertNotCalled(t, "UpdateOnboardingTemplate")
}

func TestUpdateOnboardingTemplate_Conflict_NameExists(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("UpdateOnboardingTemplate", mock.Anything, "user-123", mock.AnythingOfType("services.UpdateOnboardingTemplateInput")).
		Return(services.UpdateOnboardingTemplateResult{}, models.ErrConflict)

	body := testkit.MustJSON(t, map[string]any{"name": "Updated Template"})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001", body)
	require.Equal(t, http.StatusConflict, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_template name already exists", resp["error"])
}

func TestUpdateOnboardingTemplate_OK(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	updatedName := "Updated Template"
	blankCategory := "   "

	mockSvc.
		On(
			"UpdateOnboardingTemplate",
			mock.Anything,
			"user-123",
			mock.MatchedBy(func(in services.UpdateOnboardingTemplateInput) bool {
				return in.TemplateID == "tmpl-001" &&
					in.Name != nil && *in.Name == updatedName &&
					in.Category != nil && *in.Category == blankCategory
			}),
		).
		Return(services.UpdateOnboardingTemplateResult{
			OnboardingTemplate: models.OnboardingTemplate{
				TemplateID: "tmpl-002",
				Name:       updatedName,
				Version:    2,
				Status:     "draft",
				Category:   "general",
			},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":     updatedName,
		"category": blankCategory,
	})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001", body)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "tmpl-002", resp["template_id"])
	require.Equal(t, "Updated Template", resp["name"])
	require.Equal(t, "general", resp["category"])
}

func TestPublishOnboardingTemplate_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001/publish", nil)
	require.Equal(t, http.StatusUnauthorized, w.Code)

	mockSvc.AssertNotCalled(t, "PublishOnboardingTemplate")
}

func TestPublishOnboardingTemplate_NotFound(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("PublishOnboardingTemplate", mock.Anything, "user-123", "missing-tmpl").
		Return(services.PublishOnboardingTemplateResult{}, models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/missing-tmpl/publish", nil)
	require.Equal(t, http.StatusNotFound, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "onboarding_template not found", resp["error"])
}

func TestPublishOnboardingTemplate_BadRequest_StructuredValidationErrors(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("PublishOnboardingTemplate", mock.Anything, "user-123", "tmpl-001").
		Return(services.PublishOnboardingTemplateResult{}, services.TemplatePublishValidationError{
			Issues: []services.TemplatePublishValidationIssue{{
				Code:    "template.phases.required",
				Field:   "phases",
				Message: "Template must include at least one phase before publishing.",
			}},
		})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001/publish", nil)
	require.Equal(t, http.StatusBadRequest, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "template publish validation failed", resp["error"])
	issues, ok := resp["validation_errors"].([]any)
	require.True(t, ok)
	require.Len(t, issues, 1)
	first, ok := issues[0].(map[string]any)
	require.True(t, ok)
	require.Equal(t, "template.phases.required", first["code"])
	require.Equal(t, "phases", first["field"])
}

func TestPublishOnboardingTemplate_OK(t *testing.T) {
	mockSvc := new(MockOnboardingTemplateCreator)
	h := &OnboardingTemplateHTTP{Svc: mockSvc}
	r := setupOnboardingTemplateRouter(h, true)

	mockSvc.
		On("PublishOnboardingTemplate", mock.Anything, "user-123", "tmpl-001").
		Return(services.PublishOnboardingTemplateResult{
			OnboardingTemplate: models.OnboardingTemplate{
				TemplateID: "tmpl-001",
				Name:       "Template A",
				Version:    1,
				Status:     "published",
				Category:   "general",
			},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/onboarding-templates/tmpl-001/publish", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "tmpl-001", resp["template_id"])
	require.Equal(t, "published", resp["status"])
}
