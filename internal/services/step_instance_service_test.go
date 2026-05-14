package services

import (
	"context"
	"strings"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStepInstanceService_CreateStepInstance_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	owner := "owner-1"
	notes := "Initial task notes"

	baseInput := CreateStepInstanceInput{
		PhaseInstanceID: "phase-inst-1",
		StepTemplateID:  "step-tpl-1",
		Status:          "",
		Responsibility:  "",
		OwnerUserID:     &owner,
		Notes:           &notes,
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in CreateStepInstanceInput

		createResult models.StepInstance
		createErr    error

		wantErrIs          error
		wantStatus         string
		wantResponsibility string
		expectCreateCalled bool
	}{
		{
			name:               "forbidden when actor lacks role",
			allow:              false,
			in:                 baseInput,
			wantErrIs:          models.ErrForbidden,
			expectCreateCalled: false,
		},
		{
			name:               "role check error bubbles up",
			allowErr:           assert.AnError,
			in:                 baseInput,
			wantErrIs:          assert.AnError,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails when missing ids",
			allow:              true,
			in:                 CreateStepInstanceInput{PhaseInstanceID: " ", StepTemplateID: ""},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails on invalid status",
			allow:              true,
			in:                 CreateStepInstanceInput{PhaseInstanceID: "phase-inst-1", StepTemplateID: "step-tpl-1", Status: "bad"},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:  "defaults status and responsibility",
			allow: true,
			in:    baseInput,
			createResult: models.StepInstance{
				StepInstanceID: "step-inst-1",
				Status:         "not_started",
				Responsibility: "client",
			},
			expectCreateCalled: true,
			wantStatus:         "not_started",
			wantResponsibility: "client",
		},
		{
			name:               "create error bubbles up",
			allow:              true,
			in:                 baseInput,
			createErr:          models.ErrNotFound,
			wantErrIs:          models.ErrNotFound,
			expectCreateCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManageStepInstances", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManageStepInstances", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectCreateCalled {
				repo.On("CreateStepInstance", ctx, data_access.CreateStepInstanceParams{
					PhaseInstanceID: "phase-inst-1",
					StepTemplateID:  "step-tpl-1",
					Status:          "not_started",
					Responsibility:  "client",
					OwnerUserID:     &owner,
					Notes:           &notes,
				}).Return(tc.createResult, tc.createErr)
			}

			svc := NewStepInstanceService(repo)
			out, err := svc.CreateStepInstance(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.wantStatus != "" {
				require.Equal(t, tc.wantStatus, out.StepInstance.Status)
			}
			if tc.wantResponsibility != "" {
				require.Equal(t, tc.wantResponsibility, out.StepInstance.Responsibility)
			}

			if tc.expectCreateCalled {
				repo.AssertCalled(t, "CreateStepInstance", ctx, data_access.CreateStepInstanceParams{
					PhaseInstanceID: "phase-inst-1",
					StepTemplateID:  "step-tpl-1",
					Status:          "not_started",
					Responsibility:  "client",
					OwnerUserID:     &owner,
					Notes:           &notes,
				})
			} else {
				repo.AssertNotCalled(t, "CreateStepInstance")
			}
		})
	}
}

func TestStepInstanceService_AssignStepOwner_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := AssignStepOwnerInput{
		StepInstanceID: "step-inst-1",
		OwnerUserID:    "owner-1",
	}

	cases := []struct {
		name string

		allowAssign bool
		allowErr    error

		assignable    bool
		assignableErr error

		in AssignStepOwnerInput

		assignResult models.StepInstance
		assignErr    error

		wantErrIs          error
		expectAssignable   bool
		expectAssignCalled bool
	}{
		{
			name:             "forbidden when actor lacks role",
			allowAssign:      false,
			in:               baseInput,
			wantErrIs:        models.ErrForbidden,
			expectAssignable: false,
		},
		{
			name:             "role check error bubbles up",
			allowErr:         assert.AnError,
			in:               baseInput,
			wantErrIs:        assert.AnError,
			expectAssignable: false,
		},
		{
			name:             "validation when missing ids",
			allowAssign:      true,
			in:               AssignStepOwnerInput{StepInstanceID: " ", OwnerUserID: ""},
			wantErrIs:        models.ErrValidation,
			expectAssignable: false,
		},
		{
			name:             "validation when owner not assignable",
			allowAssign:      true,
			assignable:       false,
			in:               baseInput,
			wantErrIs:        models.ErrValidation,
			expectAssignable: true,
		},
		{
			name:             "assignability check error bubbles up",
			allowAssign:      true,
			assignableErr:    assert.AnError,
			in:               baseInput,
			wantErrIs:        assert.AnError,
			expectAssignable: true,
		},
		{
			name:        "success assigns owner",
			allowAssign: true,
			assignable:  true,
			in: AssignStepOwnerInput{
				StepInstanceID: "step-inst-1",
				OwnerUserID:    "owner-1",
			},
			assignResult:       models.StepInstance{StepInstanceID: "step-inst-1", OwnerUserID: ptrString("owner-1")},
			expectAssignable:   true,
			expectAssignCalled: true,
		},
		{
			name:               "assign error bubbles up",
			allowAssign:        true,
			assignable:         true,
			in:                 baseInput,
			assignErr:          models.ErrNotFound,
			wantErrIs:          models.ErrNotFound,
			expectAssignable:   true,
			expectAssignCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanAssignStepOwners", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanAssignStepOwners", ctx, actor).Return(tc.allowAssign, nil)
			}

			if tc.expectAssignable {
				repo.On("IsAssignableStepOwner", ctx, "step-inst-1", "owner-1", actor).
					Return(tc.assignable, tc.assignableErr)
			}

			if tc.expectAssignCalled {
				repo.On("AssignStepOwner", ctx, data_access.AssignStepOwnerParams{
					StepInstanceID:  "step-inst-1",
					NewOwnerUserID:  "owner-1",
					ChangedByUserID: "user-123",
					Reason:          nil,
				}).Return(tc.assignResult, tc.assignErr)
			}

			svc := NewStepInstanceService(repo)
			out, err := svc.AssignStepOwner(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.expectAssignCalled && tc.wantErrIs == nil {
				require.Equal(t, "step-inst-1", out.StepInstance.StepInstanceID)
			}
		})
	}
}

func TestStepInstanceService_CreateClientStep_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := CreateClientStepInput{
		PhaseInstanceID: "phase-inst-1",
		Name:            "Collect NDA",
		Status:          "",
		Responsibility:  "",
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in CreateClientStepInput

		createResult models.StepInstance
		createErr    error

		wantErrIs          error
		expectCreateCalled bool
	}{
		{
			name:               "forbidden when actor lacks role",
			allow:              false,
			in:                 baseInput,
			wantErrIs:          models.ErrForbidden,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails when name missing",
			allow:              true,
			in:                 CreateClientStepInput{PhaseInstanceID: "phase-inst-1", Name: " "},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails when step order invalid",
			allow:              true,
			in:                 CreateClientStepInput{PhaseInstanceID: "phase-inst-1", Name: "Custom", StepOrder: ptrInt(0)},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails on invalid status",
			allow:              true,
			in:                 CreateClientStepInput{PhaseInstanceID: "phase-inst-1", Name: "Custom", Status: "bad"},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:  "defaults status and responsibility",
			allow: true,
			in:    baseInput,
			createResult: models.StepInstance{
				StepInstanceID: "step-inst-custom-1",
				Status:         "not_started",
				Responsibility: "client",
			},
			expectCreateCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManageStepInstances", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManageStepInstances", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectCreateCalled {
				repo.On("CreateClientStep", ctx, data_access.CreateClientStepParams{
					PhaseInstanceID: "phase-inst-1",
					Name:            "Collect NDA",
					StepOrder:       (*int)(nil),
					Status:          "not_started",
					Responsibility:  "client",
					OwnerUserID:     (*string)(nil),
				}).Return(tc.createResult, tc.createErr)
			}

			svc := NewStepInstanceService(repo)
			out, err := svc.CreateClientStep(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			if tc.expectCreateCalled {
				require.Equal(t, "step-inst-custom-1", out.StepInstance.StepInstanceID)
			}
		})
	}
}

func TestStepInstanceService_UpdateStepStatus_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	cases := []struct {
		name string

		allow         bool
		allowErr      error
		assignedAllow bool
		assignedErr   error

		in UpdateStepStatusInput

		storeResult  data_access.UpdateStepStatusStoreResult
		storeErr     error
		submitResult models.StepInstance
		submitErr    error

		wantErrIs          error
		expectStoreCalled  bool
		expectSubmitCalled bool
	}{
		{
			name:      "forbidden when actor lacks role",
			allow:     false,
			in:        UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress"},
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "role check error bubbles up",
			allowErr:  assert.AnError,
			in:        UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress"},
			wantErrIs: assert.AnError,
		},
		{
			name:      "validation fails when step_instance_id empty",
			allow:     true,
			in:        UpdateStepStatusInput{StepInstanceID: "  ", Status: "in_progress"},
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "validation fails when status invalid",
			allow:     true,
			in:        UpdateStepStatusInput{StepInstanceID: "step-1", Status: "bad"},
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "validation fails when completion_method invalid",
			allow:     true,
			in:        UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress", CompletionMethod: "bad"},
			wantErrIs: models.ErrValidation,
		},
		{
			name:  "defaults completion_method to manual",
			allow: true,
			in:    UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress"},
			storeResult: data_access.UpdateStepStatusStoreResult{
				StepInstance: models.StepInstance{StepInstanceID: "step-1", Status: "in_progress"},
			},
			expectStoreCalled: true,
		},
		{
			name:          "assigned client member can update assigned status",
			allow:         false,
			assignedAllow: true,
			in:            UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress"},
			storeResult: data_access.UpdateStepStatusStoreResult{
				StepInstance: models.StepInstance{StepInstanceID: "step-1", Status: "in_progress"},
			},
			expectStoreCalled: true,
		},
		{
			name:  "submitted uses approval submission workflow",
			allow: true,
			in:    UpdateStepStatusInput{StepInstanceID: "step-1", Status: "submitted"},
			submitResult: models.StepInstance{
				StepInstanceID: "step-1",
				Status:         "submitted",
			},
			expectSubmitCalled: true,
		},
		{
			name:  "success returns phase flags",
			allow: true,
			in:    UpdateStepStatusInput{StepInstanceID: "step-1", Status: "completed", CompletionMethod: "system"},
			storeResult: data_access.UpdateStepStatusStoreResult{
				StepInstance:       models.StepInstance{StepInstanceID: "step-1", Status: "completed"},
				PhaseAutoCompleted: true,
				NextPhaseActivated: true,
			},
			expectStoreCalled: true,
		},
		{
			name:              "store error bubbles up",
			allow:             true,
			in:                UpdateStepStatusInput{StepInstanceID: "step-1", Status: "in_progress"},
			storeErr:          models.ErrNotFound,
			wantErrIs:         models.ErrNotFound,
			expectStoreCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)

			if strings.TrimSpace(tc.in.StepInstanceID) != "" && strings.TrimSpace(tc.in.Status) != "bad" {
				if tc.allowErr != nil {
					repo.On("CanManageStepInstances", ctx, actor).Return(false, tc.allowErr)
				} else {
					repo.On("CanManageStepInstances", ctx, actor).Return(tc.allow, nil)
				}
				if tc.allowErr == nil && !tc.allow {
					repo.On("CanUpdateAssignedStepStatus", ctx, actor, strings.TrimSpace(tc.in.StepInstanceID)).
						Return(tc.assignedAllow, tc.assignedErr)
				}
			}

			if tc.expectStoreCalled {
				method := tc.in.CompletionMethod
				if method == "" {
					method = "manual"
				}
				repo.On("UpdateStepStatus", ctx, data_access.UpdateStepStatusParams{
					StepInstanceID:   "step-1",
					NewStatus:        tc.in.Status,
					ChangedByUserID:  actor,
					CompletionMethod: method,
				}).Return(tc.storeResult, tc.storeErr)
			}
			if tc.expectSubmitCalled {
				repo.On("SubmitStepForApproval", ctx, data_access.SubmitStepForApprovalParams{
					StepInstanceID:    "step-1",
					SubmittedByUserID: actor,
				}).Return(tc.submitResult, tc.submitErr)
			}

			svc := NewStepInstanceService(repo)
			out, err := svc.UpdateStepStatus(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
				if tc.expectSubmitCalled {
					require.Equal(t, tc.submitResult.Status, out.StepInstance.Status)
				} else {
					require.Equal(t, tc.storeResult.PhaseAutoCompleted, out.PhaseAutoCompleted)
					require.Equal(t, tc.storeResult.NextPhaseActivated, out.NextPhaseActivated)
				}
			}
		})
	}
}

func TestStepInstanceService_UpdateStepNotes(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	notes := "Resolved after customer supplied the worksheet."

	repo := new(MockStepInstanceRepository)
	repo.On("CanManageStepInstances", ctx, actor).Return(true, nil)
	repo.On("UpdateStepNotes", ctx, data_access.UpdateStepNotesParams{
		StepInstanceID:  "step-1",
		Notes:           &notes,
		ChangedByUserID: actor,
	}).Return(models.StepInstance{
		StepInstanceID: "step-1",
		Description:    ptrString("Original instructions"),
		Notes:          &notes,
	}, nil)

	svc := NewStepInstanceService(repo)
	out, err := svc.UpdateStepNotes(ctx, actor, UpdateStepNotesInput{
		StepInstanceID: "step-1",
		Notes:          &notes,
	})
	require.NoError(t, err)
	require.Equal(t, "Original instructions", *out.StepInstance.Description)
	require.Equal(t, notes, *out.StepInstance.Notes)
}

func TestStepInstanceService_UpdateStepNotes_AssignedClientMember(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	notes := "I uploaded the requested worksheet."

	repo := new(MockStepInstanceRepository)
	repo.On("CanManageStepInstances", ctx, actor).Return(false, nil)
	repo.On("CanUpdateAssignedStepStatus", ctx, actor, "step-1").Return(true, nil)
	repo.On("UpdateStepNotes", ctx, data_access.UpdateStepNotesParams{
		StepInstanceID:  "step-1",
		Notes:           &notes,
		ChangedByUserID: actor,
	}).Return(models.StepInstance{
		StepInstanceID: "step-1",
		Notes:          &notes,
	}, nil)

	svc := NewStepInstanceService(repo)
	out, err := svc.UpdateStepNotes(ctx, actor, UpdateStepNotesInput{
		StepInstanceID: "step-1",
		Notes:          &notes,
	})
	require.NoError(t, err)
	require.Equal(t, notes, *out.StepInstance.Notes)
}

func ptrString(v string) *string {
	return &v
}

func ptrInt(v int) *int {
	return &v
}

func TestStepInstanceService_ApproveSubmittedStep_Unauthorized(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(MockStepInstanceRepository)

	repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(false, nil)
	repo.On("IsAdmin", ctx, actor).Return(false, nil)

	svc := NewStepInstanceService(repo)
	_, err := svc.ApproveSubmittedStep(ctx, actor, DecideStepApprovalInput{StepInstanceID: "step-1"})
	require.ErrorIs(t, err, models.ErrForbidden)
}

func TestStepInstanceService_AssignStepApprover_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	reason := "coverage rotation"

	cases := []struct {
		name string

		allow         bool
		allowErr      error
		assignable    bool
		assignableErr error
		in            AssignStepApproverInput
		assignErr     error

		wantErrIs        error
		expectAssignable bool
		expectAssignCall bool
	}{
		{
			name:      "forbidden when actor cannot assign owners",
			allow:     false,
			in:        AssignStepApproverInput{StepInstanceID: "step-1", ApproverUserID: "approver-1"},
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "role check error bubbles up",
			allowErr:  assert.AnError,
			in:        AssignStepApproverInput{StepInstanceID: "step-1", ApproverUserID: "approver-1"},
			wantErrIs: assert.AnError,
		},
		{
			name:      "validation when ids are blank",
			allow:     true,
			in:        AssignStepApproverInput{StepInstanceID: " ", ApproverUserID: ""},
			wantErrIs: models.ErrValidation,
		},
		{
			name:             "validation when approver is not assignable",
			allow:            true,
			assignable:       false,
			in:               AssignStepApproverInput{StepInstanceID: "step-1", ApproverUserID: "approver-1"},
			wantErrIs:        models.ErrValidation,
			expectAssignable: true,
		},
		{
			name:             "assignability check error bubbles up",
			allow:            true,
			assignableErr:    assert.AnError,
			in:               AssignStepApproverInput{StepInstanceID: "step-1", ApproverUserID: "approver-1"},
			wantErrIs:        assert.AnError,
			expectAssignable: true,
		},
		{
			name:             "success assigns approver",
			allow:            true,
			assignable:       true,
			in:               AssignStepApproverInput{StepInstanceID: " step-1 ", ApproverUserID: " approver-1 ", Reason: &reason},
			expectAssignable: true,
			expectAssignCall: true,
		},
		{
			name:             "assign error bubbles up",
			allow:            true,
			assignable:       true,
			in:               AssignStepApproverInput{StepInstanceID: "step-1", ApproverUserID: "approver-1"},
			assignErr:        models.ErrNotFound,
			wantErrIs:        models.ErrNotFound,
			expectAssignable: true,
			expectAssignCall: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)
			if tc.allowErr != nil {
				repo.On("CanAssignStepOwners", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanAssignStepOwners", ctx, actor).Return(tc.allow, nil)
			}
			if tc.expectAssignable {
				repo.On("IsAssignableStepOwner", ctx, "step-1", "approver-1", actor).Return(tc.assignable, tc.assignableErr)
			}
			if tc.expectAssignCall {
				repo.On("AssignStepApprover", ctx, data_access.AssignStepApproverParams{
					StepInstanceID:  "step-1",
					ApproverUserID:  "approver-1",
					ChangedByUserID: actor,
					Reason:          tc.in.Reason,
				}).Return(models.StepInstance{StepInstanceID: "step-1", ApproverUserID: ptrString("approver-1")}, tc.assignErr)
			}

			svc := NewStepInstanceService(repo)
			out, err := svc.AssignStepApprover(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
				return
			}
			require.NoError(t, err)
			require.Equal(t, "approver-1", *out.StepInstance.ApproverUserID)
		})
	}
}

func TestStepInstanceService_SubmitStepForApproval(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	t.Run("manager can submit approval step", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("CanManageStepInstances", ctx, actor).Return(true, nil)
		repo.On("SubmitStepForApproval", ctx, data_access.SubmitStepForApprovalParams{
			StepInstanceID:    "step-1",
			SubmittedByUserID: actor,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "submitted"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.SubmitStepForApproval(ctx, actor, SubmitStepForApprovalInput{StepInstanceID: " step-1 "})

		require.NoError(t, err)
		require.Equal(t, "submitted", out.StepInstance.Status)
	})

	t.Run("assigned client user can submit approval step", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("CanManageStepInstances", ctx, actor).Return(false, nil)
		repo.On("CanUpdateAssignedStepStatus", ctx, actor, "step-1").Return(true, nil)
		repo.On("SubmitStepForApproval", ctx, data_access.SubmitStepForApprovalParams{
			StepInstanceID:    "step-1",
			SubmittedByUserID: actor,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "submitted"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.SubmitStepForApproval(ctx, actor, SubmitStepForApprovalInput{StepInstanceID: "step-1"})

		require.NoError(t, err)
		require.Equal(t, "submitted", out.StepInstance.Status)
	})

	t.Run("blank step id is validation error", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		svc := NewStepInstanceService(repo)

		_, err := svc.SubmitStepForApproval(ctx, actor, SubmitStepForApprovalInput{StepInstanceID: " "})

		require.ErrorIs(t, err, models.ErrValidation)
		repo.AssertNotCalled(t, "CanManageStepInstances")
	})
}

func TestStepInstanceService_ApproveSubmittedStep_AuthorizationPaths(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	t.Run("assigned approver can approve", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(true, nil)
		repo.On("DecideStepApproval", ctx, data_access.DecideStepApprovalParams{
			StepInstanceID:  "step-1",
			ChangedByUserID: actor,
			Approve:         true,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "completed"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.ApproveSubmittedStep(ctx, actor, DecideStepApprovalInput{StepInstanceID: " step-1 "})

		require.NoError(t, err)
		require.Equal(t, "completed", out.StepInstance.Status)
		repo.AssertNotCalled(t, "IsAdmin")
	})

	t.Run("admin can approve when not assigned approver", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(false, nil)
		repo.On("IsAdmin", ctx, actor).Return(true, nil)
		repo.On("DecideStepApproval", ctx, data_access.DecideStepApprovalParams{
			StepInstanceID:  "step-1",
			ChangedByUserID: actor,
			Approve:         true,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "completed"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.ApproveSubmittedStep(ctx, actor, DecideStepApprovalInput{StepInstanceID: "step-1"})

		require.NoError(t, err)
		require.Equal(t, "completed", out.StepInstance.Status)
	})

	t.Run("assigned approver check error bubbles up", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(false, assert.AnError)

		svc := NewStepInstanceService(repo)
		_, err := svc.ApproveSubmittedStep(ctx, actor, DecideStepApprovalInput{StepInstanceID: "step-1"})

		require.ErrorIs(t, err, assert.AnError)
		repo.AssertNotCalled(t, "IsAdmin")
	})
}

func TestStepInstanceService_RejectSubmittedStep(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	reason := "needs edits"

	t.Run("reject requires reason before auth checks", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		svc := NewStepInstanceService(repo)

		_, err := svc.RejectSubmittedStep(ctx, actor, DecideStepApprovalInput{
			StepInstanceID: "step-1",
			Reason:         ptrString(" "),
		})

		require.ErrorIs(t, err, models.ErrValidation)
		repo.AssertNotCalled(t, "IsAssignedApprover")
	})

	t.Run("assigned approver can reject with trimmed reason", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(true, nil)
		repo.On("DecideStepApproval", ctx, data_access.DecideStepApprovalParams{
			StepInstanceID:  "step-1",
			ChangedByUserID: actor,
			Approve:         false,
			Reason:          &reason,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "in_progress"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.RejectSubmittedStep(ctx, actor, DecideStepApprovalInput{
			StepInstanceID: " step-1 ",
			Reason:         ptrString(" needs edits "),
		})

		require.NoError(t, err)
		require.Equal(t, "in_progress", out.StepInstance.Status)
	})

	t.Run("admin can reject when not assigned approver", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		repo.On("IsAssignedApprover", ctx, "step-1", actor).Return(false, nil)
		repo.On("IsAdmin", ctx, actor).Return(true, nil)
		repo.On("DecideStepApproval", ctx, data_access.DecideStepApprovalParams{
			StepInstanceID:  "step-1",
			ChangedByUserID: actor,
			Approve:         false,
			Reason:          &reason,
		}).Return(models.StepInstance{StepInstanceID: "step-1", Status: "in_progress"}, nil)

		svc := NewStepInstanceService(repo)
		out, err := svc.RejectSubmittedStep(ctx, actor, DecideStepApprovalInput{
			StepInstanceID: "step-1",
			Reason:         &reason,
		})

		require.NoError(t, err)
		require.Equal(t, "in_progress", out.StepInstance.Status)
	})
}
