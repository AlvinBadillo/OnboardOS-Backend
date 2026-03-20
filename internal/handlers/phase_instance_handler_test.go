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

func setupPhaseInstanceRouter(h *PhaseInstanceHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/phase-instances", h.CreatePhaseInstance)
	group.POST("/onboarding-instances/:instance_id/phases", h.CreateClientPhase)
	group.PATCH("/phase-instances/:phase_instance_id/client", h.UpdateClientPhase)
	group.DELETE("/phase-instances/:phase_instance_id/client", h.DeleteClientPhase)
	group.PATCH("/phase-instances/:phase_instance_id/complete", h.CompletePhase)
	return r
}

func TestCreatePhaseInstance_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{
		"instance_id":       "inst-1",
		"phase_template_id": "phase-tpl-1",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "CreatePhaseInstance")
}

func TestCreatePhaseInstance_BadRequest_InvalidPayload(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{
		"instance_id": "inst-1",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "CreatePhaseInstance")
}

func TestCreatePhaseInstance_StatusLowercaseAndCreate201(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	mockSvc.
		On("CreatePhaseInstance", mock.Anything, "user-123", services.CreatePhaseInstanceInput{
			InstanceID:      "inst-1",
			PhaseTemplateID: "phase-tpl-1",
			Status:          "in_progress",
		}).
		Return(services.CreatePhaseInstanceResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-1", Status: "in_progress"}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"instance_id":       "inst-1",
		"phase_template_id": "phase-tpl-1",
		"status":            "IN_PROGRESS",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "phase-inst-1", resp["phase_instance_id"])
	require.Equal(t, "in_progress", resp["status"])
}

func TestCreatePhaseInstance_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid phase_instance payload"},
		{name: "conflict", err: models.ErrConflict, statusCode: http.StatusConflict, errorText: "phase_instance already exists"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "onboarding instance or phase template not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to create phase_instance"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockPhaseInstanceCreator)
			h := &PhaseInstanceHTTP{Svc: mockSvc}
			r := setupPhaseInstanceRouter(h, true)

			mockSvc.
				On("CreatePhaseInstance", mock.Anything, "user-123", services.CreatePhaseInstanceInput{
					InstanceID:      "inst-1",
					PhaseTemplateID: "phase-tpl-1",
					Status:          "",
				}).
				Return(services.CreatePhaseInstanceResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{
				"instance_id":       "inst-1",
				"phase_template_id": "phase-tpl-1",
			})

			w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestCreateClientPhase_Created201(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	mockSvc.
		On("CreateClientPhase", mock.Anything, "user-123", services.CreateClientPhaseInput{
			InstanceID:       "inst-1",
			Name:             "Custom Phase",
			SequencePosition: 2,
		}).
		Return(services.CreateClientPhaseResult{PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-inst-custom", Name: "Custom Phase"}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":              "Custom Phase",
		"sequence_position": 2,
	})
	w := testkit.DoJSON(t, r, http.MethodPost, "/onboarding-instances/inst-1/phases", body)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestUpdateClientPhase_ConflictCompleted(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	mockSvc.
		On("UpdateClientPhase", mock.Anything, "user-123", services.UpdateClientPhaseInput{
			PhaseInstanceID: "phase-inst-1",
			Name:            "Renamed",
		}).
		Return(services.UpdateClientPhaseResult{}, models.ErrConflict)

	body := testkit.MustJSON(t, map[string]any{
		"name": "Renamed",
	})
	w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-instances/phase-inst-1/client", body)
	require.Equal(t, http.StatusConflict, w.Code)
}

func TestDeleteClientPhase_Deleted200(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	reason := "not needed"
	mockSvc.
		On("DeleteClientPhase", mock.Anything, "user-123", services.DeleteClientPhaseInput{
			PhaseInstanceID: "phase-inst-1",
			Reason:          &reason,
		}).
		Return(nil)

	body := testkit.MustJSON(t, map[string]any{
		"reason": "not needed",
	})
	w := testkit.DoJSON(t, r, http.MethodDelete, "/phase-instances/phase-inst-1/client", body)
	require.Equal(t, http.StatusOK, w.Code)
}

func TestCompletePhase_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-instances/phase-inst-1/complete",
		testkit.MustJSON(t, map[string]any{}))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "CompletePhase")
}

func TestCompletePhase_Success200(t *testing.T) {
	mockSvc := new(MockPhaseInstanceCreator)
	h := &PhaseInstanceHTTP{Svc: mockSvc}
	r := setupPhaseInstanceRouter(h, true)

	mockSvc.
		On("CompletePhase", mock.Anything, "user-123", services.CompletePhaseInput{
			PhaseInstanceID: "phase-inst-1",
			Reason:          "done",
			Override:        false,
		}).
		Return(services.CompletePhaseResult{
			PhaseInstance:      models.PhaseInstance{PhaseInstanceID: "phase-inst-1", Status: "completed"},
			NextPhaseActivated: true,
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-instances/phase-inst-1/complete",
		testkit.MustJSON(t, map[string]any{"reason": " done "}))
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.True(t, resp["next_phase_activated"].(bool))
}

func TestCompletePhase_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "phase has incomplete tasks or invalid request"},
		{name: "conflict", err: models.ErrConflict, statusCode: http.StatusConflict, errorText: "phase is already completed"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "phase instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to complete phase"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockPhaseInstanceCreator)
			h := &PhaseInstanceHTTP{Svc: mockSvc}
			r := setupPhaseInstanceRouter(h, true)

			mockSvc.
				On("CompletePhase", mock.Anything, "user-123", services.CompletePhaseInput{
					PhaseInstanceID: "phase-inst-1",
				}).
				Return(services.CompletePhaseResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPatch, "/phase-instances/phase-inst-1/complete",
				testkit.MustJSON(t, map[string]any{}))
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

var assertErr = mockError("assert error")

type mockError string

func (e mockError) Error() string { return string(e) }
