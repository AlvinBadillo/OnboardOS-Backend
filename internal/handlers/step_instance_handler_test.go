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

func setupStepInstanceRouter(h *StepInstanceHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/step-instances", h.CreateStepInstance)
	return r
}

func TestCreateStepInstance_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{
		"phase_instance_id": "phase-inst-1",
		"step_template_id":  "step-tpl-1",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "CreateStepInstance")
}

func TestCreateStepInstance_BadRequest_InvalidPayload(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{
		"phase_instance_id": "phase-inst-1",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "CreateStepInstance")
}

func TestCreateStepInstance_NormalizationAndCreate201(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	owner := "owner-1"
	mockSvc.
		On("CreateStepInstance", mock.Anything, "user-123", services.CreateStepInstanceInput{
			PhaseInstanceID: "phase-inst-1",
			StepTemplateID:  "step-tpl-1",
			Status:          "in_progress",
			Responsibility:  "internal_team",
			OwnerUserID:     &owner,
		}).
		Return(services.CreateStepInstanceResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", Status: "in_progress", Responsibility: "internal_team"}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"phase_instance_id": "phase-inst-1",
		"step_template_id":  "step-tpl-1",
		"status":            "IN_PROGRESS",
		"responsibility":    "INTERNAL_TEAM",
		"owner_user_id":     " owner-1 ",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step-inst-1", resp["step_instance_id"])
	require.Equal(t, "in_progress", resp["status"])
	require.Equal(t, "internal_team", resp["responsibility"])
}

func TestCreateStepInstance_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid step_instance payload"},
		{name: "conflict", err: models.ErrConflict, statusCode: http.StatusConflict, errorText: "step_instance already exists"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "phase instance or step template not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to create step_instance"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("CreateStepInstance", mock.Anything, "user-123", services.CreateStepInstanceInput{
					PhaseInstanceID: "phase-inst-1",
					StepTemplateID:  "step-tpl-1",
					Status:          "",
					Responsibility:  "",
					OwnerUserID:     (*string)(nil),
				}).
				Return(services.CreateStepInstanceResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{
				"phase_instance_id": "phase-inst-1",
				"step_template_id":  "step-tpl-1",
			})

			w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}
