package services

import (
	"context"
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

	baseInput := CreateStepInstanceInput{
		PhaseInstanceID: "phase-inst-1",
		StepTemplateID:  "step-tpl-1",
		Status:          "",
		Responsibility:  "",
		OwnerUserID:     &owner,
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
				repo.On("IsAssignableStepOwner", ctx, "step-inst-1", "owner-1").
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

func ptrString(v string) *string {
	return &v
}

func ptrInt(v int) *int {
	return &v
}
