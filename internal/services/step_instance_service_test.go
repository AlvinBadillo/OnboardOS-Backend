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
