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

func setupStepBlockerRouter(h *StepBlockerHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/step-instances/:step_instance_id/blockers", h.CreateStepBlocker)
	group.PATCH("/step-blockers/:blocker_id/status", h.UpdateStepBlockerStatus)
	group.POST("/step-blockers/:blocker_id/close", h.CloseStepBlocker)
	return r
}

func TestCreateStepBlocker_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockStepBlockerCreator)
	h := &StepBlockerHTTP{Svc: mockSvc}
	r := setupStepBlockerRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{"title": "Missing docs"})
	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/blockers", body)

	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "CreateStepBlocker")
}

func TestCreateStepBlocker_BadRequest_InvalidPayload(t *testing.T) {
	mockSvc := new(MockStepBlockerCreator)
	h := &StepBlockerHTTP{Svc: mockSvc}
	r := setupStepBlockerRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})
	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/blockers", body)

	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "CreateStepBlocker")
}

func TestCreateStepBlocker_Success201(t *testing.T) {
	mockSvc := new(MockStepBlockerCreator)
	h := &StepBlockerHTTP{Svc: mockSvc}
	r := setupStepBlockerRouter(h, true)

	description := "Awaiting legal approval"
	mockSvc.
		On("CreateStepBlocker", mock.Anything, "user-123", services.CreateStepBlockerInput{
			StepInstanceID: "step-inst-1",
			Title:          "Missing client input",
			Description:    &description,
		}).
		Return(services.CreateStepBlockerResult{Blocker: models.StepBlocker{BlockerID: "blocker-1", StepInstanceID: "step-inst-1", Title: "Missing client input", Status: "open", Description: &description}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"title":       " Missing client input ",
		"description": "Awaiting legal approval",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/blockers", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "blocker-1", resp["blocker_id"])
	require.Equal(t, "step-inst-1", resp["step_instance_id"])
	require.Equal(t, "open", resp["status"])
}

func TestCreateStepBlocker_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid blocker payload"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to create blocker"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepBlockerCreator)
			h := &StepBlockerHTTP{Svc: mockSvc}
			r := setupStepBlockerRouter(h, true)

			mockSvc.
				On("CreateStepBlocker", mock.Anything, "user-123", services.CreateStepBlockerInput{
					StepInstanceID: "step-inst-1",
					Title:          "Missing client input",
					Description:    (*string)(nil),
				}).
				Return(services.CreateStepBlockerResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{"title": "Missing client input"})
			w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/blockers", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestUpdateStepBlockerStatus_Success200(t *testing.T) {
	mockSvc := new(MockStepBlockerCreator)
	h := &StepBlockerHTTP{Svc: mockSvc}
	r := setupStepBlockerRouter(h, true)

	notes := "Investigating with provider"
	reason := "triage"
	mockSvc.
		On("UpdateStepBlockerStatus", mock.Anything, "user-123", services.UpdateStepBlockerStatusInput{
			BlockerID:       "blocker-1",
			Status:          "in_progress",
			ResolutionNotes: &notes,
			Reason:          &reason,
		}).
		Return(services.UpdateStepBlockerStatusResult{Blocker: models.StepBlocker{BlockerID: "blocker-1", Status: "in_progress", ResolutionNotes: &notes}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"status":           " in_progress ",
		"resolution_notes": notes,
		"reason":           reason,
	})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-blockers/blocker-1/status", body)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "blocker-1", resp["blocker_id"])
	require.Equal(t, "in_progress", resp["status"])
}

func TestUpdateStepBlockerStatus_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid blocker status update"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "blocker not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to update blocker status"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepBlockerCreator)
			h := &StepBlockerHTTP{Svc: mockSvc}
			r := setupStepBlockerRouter(h, true)

			mockSvc.
				On("UpdateStepBlockerStatus", mock.Anything, "user-123", services.UpdateStepBlockerStatusInput{
					BlockerID:       "blocker-1",
					Status:          "in_progress",
					ResolutionNotes: (*string)(nil),
					Reason:          (*string)(nil),
				}).
				Return(services.UpdateStepBlockerStatusResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{"status": "in_progress"})
			w := testkit.DoJSON(t, r, http.MethodPatch, "/step-blockers/blocker-1/status", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestCloseStepBlocker_Success200(t *testing.T) {
	mockSvc := new(MockStepBlockerCreator)
	h := &StepBlockerHTTP{Svc: mockSvc}
	r := setupStepBlockerRouter(h, true)

	notes := "Received signed legal packet"
	reason := "resolved"
	mockSvc.
		On("CloseStepBlocker", mock.Anything, "user-123", services.CloseStepBlockerInput{
			BlockerID:       "blocker-1",
			ResolutionNotes: notes,
			Reason:          &reason,
		}).
		Return(services.CloseStepBlockerResult{Blocker: models.StepBlocker{BlockerID: "blocker-1", Status: "resolved", ResolutionNotes: &notes}}, nil)

	body := testkit.MustJSON(t, map[string]any{"resolution_notes": notes, "reason": reason})
	w := testkit.DoJSON(t, r, http.MethodPost, "/step-blockers/blocker-1/close", body)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "resolved", resp["status"])
}

func TestCloseStepBlocker_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid blocker close payload"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "blocker not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to close blocker"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepBlockerCreator)
			h := &StepBlockerHTTP{Svc: mockSvc}
			r := setupStepBlockerRouter(h, true)

			mockSvc.
				On("CloseStepBlocker", mock.Anything, "user-123", services.CloseStepBlockerInput{
					BlockerID:       "blocker-1",
					ResolutionNotes: "fixed",
					Reason:          (*string)(nil),
				}).
				Return(services.CloseStepBlockerResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{"resolution_notes": "fixed"})
			w := testkit.DoJSON(t, r, http.MethodPost, "/step-blockers/blocker-1/close", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}
