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
	group.POST("/phase-instances/:phase_instance_id/steps", h.CreateClientStep)
	group.PATCH("/step-instances/:step_instance_id/owner", h.AssignStepOwner)
	group.PATCH("/step-instances/:step_instance_id/notes", h.UpdateStepNotes)
	group.PATCH("/step-instances/:step_instance_id/status", h.UpdateStepStatus)
	group.POST("/step-instances/:step_instance_id/submit", h.SubmitStepForApproval)
	group.POST("/step-instances/:step_instance_id/approve", h.ApproveSubmittedStep)
	group.POST("/step-instances/:step_instance_id/reject", h.RejectSubmittedStep)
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

func TestCreateClientStep_NormalizationAndCreate201(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	owner := "owner-1"
	mockSvc.
		On("CreateClientStep", mock.Anything, "user-123", services.CreateClientStepInput{
			PhaseInstanceID: "phase-inst-1",
			Name:            "Collect NDA",
			StepOrder:       ptrInt(2),
			Status:          "in_progress",
			Responsibility:  "internal_team",
			OwnerUserID:     &owner,
		}).
		Return(services.CreateStepInstanceResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-custom-1", Name: "Collect NDA", StepOrder: 2}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":           " Collect NDA ",
		"step_order":     2,
		"status":         "IN_PROGRESS",
		"responsibility": "INTERNAL_TEAM",
		"owner_user_id":  " owner-1 ",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances/phase-inst-1/steps", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step-inst-custom-1", resp["step_instance_id"])
	require.Equal(t, "Collect NDA", resp["name"])
	require.Equal(t, float64(2), resp["step_order"])
}

func TestCreateClientStep_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid client step payload"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "phase instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to create client step"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("CreateClientStep", mock.Anything, "user-123", services.CreateClientStepInput{
					PhaseInstanceID: "phase-inst-1",
					Name:            "Custom",
					StepOrder:       (*int)(nil),
					Status:          "",
					Responsibility:  "",
					OwnerUserID:     (*string)(nil),
				}).
				Return(services.CreateStepInstanceResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{"name": "Custom"})
			w := testkit.DoJSON(t, r, http.MethodPost, "/phase-instances/phase-inst-1/steps", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestAssignStepOwner_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, false)

	body := testkit.MustJSON(t, map[string]any{
		"owner_user_id": "owner-1",
	})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/owner", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "AssignStepOwner")
}

func TestAssignStepOwner_BadRequest_InvalidPayload(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/owner", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "AssignStepOwner")
}

func TestAssignStepOwner_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	reason := "workload balancing"
	mockSvc.
		On("AssignStepOwner", mock.Anything, "user-123", services.AssignStepOwnerInput{
			StepInstanceID: "step-inst-1",
			OwnerUserID:    "owner-1",
			Reason:         &reason,
		}).
		Return(services.AssignStepOwnerResult{StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", OwnerUserID: ptrOwner("owner-1")}}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"owner_user_id": " owner-1 ",
		"reason":        " workload balancing ",
	})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/owner", body)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step-inst-1", resp["step_instance_id"])
	require.Equal(t, "owner-1", resp["owner_user_id"])
}

func TestAssignStepOwner_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid owner assignment"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to assign step owner"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("AssignStepOwner", mock.Anything, "user-123", services.AssignStepOwnerInput{
					StepInstanceID: "step-inst-1",
					OwnerUserID:    "owner-1",
					Reason:         (*string)(nil),
				}).
				Return(services.AssignStepOwnerResult{}, tc.err)

			body := testkit.MustJSON(t, map[string]any{
				"owner_user_id": "owner-1",
			})

			w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/owner", body)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestUpdateStepNotes_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/notes",
		testkit.MustJSON(t, map[string]any{"notes": "Runtime notes"}))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "UpdateStepNotes")
}

func TestUpdateStepNotes_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	description := "Original template instructions"
	notes := " Runtime notes "
	savedNotes := "Runtime notes"
	mockSvc.
		On("UpdateStepNotes", mock.Anything, "user-123", services.UpdateStepNotesInput{
			StepInstanceID: "step-inst-1",
			Notes:          &notes,
		}).
		Return(services.UpdateStepNotesResult{
			StepInstance: models.StepInstance{
				StepInstanceID: "step-inst-1",
				Description:    &description,
				Notes:          &savedNotes,
			},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/notes",
		testkit.MustJSON(t, map[string]any{"notes": notes}))
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step-inst-1", resp["step_instance_id"])
	require.Equal(t, description, resp["description"])
	require.Equal(t, savedNotes, resp["notes"])
}

func TestUpdateStepNotes_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid step notes payload"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to update step notes"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			notes := "Runtime notes"
			mockSvc.
				On("UpdateStepNotes", mock.Anything, "user-123", services.UpdateStepNotesInput{
					StepInstanceID: "step-inst-1",
					Notes:          &notes,
				}).
				Return(services.UpdateStepNotesResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/notes",
				testkit.MustJSON(t, map[string]any{"notes": notes}))
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestUpdateStepStatus_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, false)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/status",
		testkit.MustJSON(t, map[string]any{"status": "in_progress"}))
	require.Equal(t, http.StatusUnauthorized, w.Code)
	mockSvc.AssertNotCalled(t, "UpdateStepStatus")
}

func TestUpdateStepStatus_BadRequest_MissingStatus(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/status",
		testkit.MustJSON(t, map[string]any{}))
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "UpdateStepStatus")
}

func TestUpdateStepStatus_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	mockSvc.
		On("UpdateStepStatus", mock.Anything, "user-123", services.UpdateStepStatusInput{
			StepInstanceID:   "step-inst-1",
			Status:           "in_progress",
			CompletionMethod: "manual",
		}).
		Return(services.UpdateStepStatusResult{
			StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", Status: "in_progress"},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/status",
		testkit.MustJSON(t, map[string]any{"status": "IN_PROGRESS", "completion_method": "manual"}))
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	si := resp["step_instance"].(map[string]any)
	require.Equal(t, "step-inst-1", si["step_instance_id"])
	require.Equal(t, "in_progress", si["status"])
}

func TestUpdateStepStatus_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid status transition"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "conflict", err: models.ErrConflict, statusCode: http.StatusConflict, errorText: "step status conflict"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to update step status"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("UpdateStepStatus", mock.Anything, "user-123", services.UpdateStepStatusInput{
					StepInstanceID:   "step-inst-1",
					Status:           "in_progress",
					CompletionMethod: "",
				}).
				Return(services.UpdateStepStatusResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPatch, "/step-instances/step-inst-1/status",
				testkit.MustJSON(t, map[string]any{"status": "in_progress"}))
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestSubmitStepForApproval_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	mockSvc.
		On("SubmitStepForApproval", mock.Anything, "user-123", services.SubmitStepForApprovalInput{
			StepInstanceID: "step-inst-1",
		}).
		Return(services.SubmitStepForApprovalResult{
			StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", Status: "submitted"},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/submit", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "step-inst-1", resp["step_instance_id"])
	require.Equal(t, "submitted", resp["status"])
}

func TestSubmitStepForApproval_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "attachment required", err: models.ErrAttachmentRequired, statusCode: http.StatusBadRequest, errorText: "attachment required before progression"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid submit transition"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to submit step for approval"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("SubmitStepForApproval", mock.Anything, "user-123", services.SubmitStepForApprovalInput{
					StepInstanceID: "step-inst-1",
				}).
				Return(services.SubmitStepForApprovalResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/submit", nil)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestApproveSubmittedStep_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	mockSvc.
		On("ApproveSubmittedStep", mock.Anything, "user-123", services.DecideStepApprovalInput{
			StepInstanceID: "step-inst-1",
		}).
		Return(services.DecideStepApprovalResult{
			StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", Status: "completed"},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/approve", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "completed", resp["status"])
}

func TestApproveSubmittedStep_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid approval transition"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to approve submitted step"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			mockSvc.
				On("ApproveSubmittedStep", mock.Anything, "user-123", services.DecideStepApprovalInput{
					StepInstanceID: "step-inst-1",
				}).
				Return(services.DecideStepApprovalResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/approve", nil)
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func TestRejectSubmittedStep_Success200(t *testing.T) {
	mockSvc := new(MockStepInstanceCreator)
	h := &StepInstanceHTTP{Svc: mockSvc}
	r := setupStepInstanceRouter(h, true)

	reason := "needs edits"
	mockSvc.
		On("RejectSubmittedStep", mock.Anything, "user-123", services.DecideStepApprovalInput{
			StepInstanceID: "step-inst-1",
			Reason:         &reason,
		}).
		Return(services.DecideStepApprovalResult{
			StepInstance: models.StepInstance{StepInstanceID: "step-inst-1", Status: "in_progress"},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/reject",
		testkit.MustJSON(t, map[string]any{"reason": " needs edits "}))
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "in_progress", resp["status"])
}

func TestRejectSubmittedStep_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
		errorText  string
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden, errorText: "insufficient permissions"},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest, errorText: "invalid rejection transition"},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound, errorText: "step instance not found"},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError, errorText: "failed to reject submitted step"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mockSvc := new(MockStepInstanceCreator)
			h := &StepInstanceHTTP{Svc: mockSvc}
			r := setupStepInstanceRouter(h, true)

			reason := "needs edits"
			mockSvc.
				On("RejectSubmittedStep", mock.Anything, "user-123", services.DecideStepApprovalInput{
					StepInstanceID: "step-inst-1",
					Reason:         &reason,
				}).
				Return(services.DecideStepApprovalResult{}, tc.err)

			w := testkit.DoJSON(t, r, http.MethodPost, "/step-instances/step-inst-1/reject",
				testkit.MustJSON(t, map[string]any{"reason": reason}))
			require.Equal(t, tc.statusCode, w.Code)

			resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
			require.Equal(t, tc.errorText, resp["error"])
		})
	}
}

func ptrOwner(v string) *string {
	return &v
}

func ptrInt(v int) *int {
	return &v
}
