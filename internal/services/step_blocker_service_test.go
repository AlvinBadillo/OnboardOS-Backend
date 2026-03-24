package services

import (
	"context"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStepBlockerService_CreateStepBlocker_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	description := "Need client tax document"

	baseInput := CreateStepBlockerInput{
		StepInstanceID: "step-inst-1",
		Title:          "Missing client input",
		Description:    &description,
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in CreateStepBlockerInput

		createResult models.StepBlocker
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
			name:               "role check error bubbles up",
			allowErr:           assert.AnError,
			in:                 baseInput,
			wantErrIs:          assert.AnError,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails when step id missing",
			allow:              true,
			in:                 CreateStepBlockerInput{StepInstanceID: " ", Title: "x"},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails when title missing",
			allow:              true,
			in:                 CreateStepBlockerInput{StepInstanceID: "step-inst-1", Title: "   "},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:  "success creates blocker",
			allow: true,
			in:    baseInput,
			createResult: models.StepBlocker{
				BlockerID:      "blocker-1",
				StepInstanceID: "step-inst-1",
				Title:          "Missing client input",
				Status:         "open",
			},
			expectCreateCalled: true,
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
				repo.On("CanManageStepBlockers", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManageStepBlockers", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectCreateCalled {
				repo.On("CreateStepBlocker", ctx, data_access.CreateStepBlockerParams{
					StepInstanceID:  "step-inst-1",
					Title:           "Missing client input",
					Description:     &description,
					CreatedByUserID: "user-123",
				}).Return(tc.createResult, tc.createErr)
			}

			svc := NewStepBlockerService(repo)
			out, err := svc.CreateStepBlocker(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.expectCreateCalled && tc.wantErrIs == nil {
				require.Equal(t, "blocker-1", out.Blocker.BlockerID)
			}
		})
	}
}

func TestStepBlockerService_UpdateStepBlockerStatus_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	reason := "working with vendor"
	notes := "Dependency fixed by vendor"

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in UpdateStepBlockerStatusInput

		updateResult models.StepBlocker
		updateErr    error

		wantErrIs          error
		expectUpdateCalled bool
	}{
		{
			name:               "forbidden when actor lacks role",
			allow:              false,
			in:                 UpdateStepBlockerStatusInput{BlockerID: "b-1", Status: "in_progress"},
			wantErrIs:          models.ErrForbidden,
			expectUpdateCalled: false,
		},
		{
			name:               "validation fails on missing blocker id",
			allow:              true,
			in:                 UpdateStepBlockerStatusInput{BlockerID: " ", Status: "open"},
			wantErrIs:          models.ErrValidation,
			expectUpdateCalled: false,
		},
		{
			name:               "validation fails on invalid status",
			allow:              true,
			in:                 UpdateStepBlockerStatusInput{BlockerID: "b-1", Status: "done"},
			wantErrIs:          models.ErrValidation,
			expectUpdateCalled: false,
		},
		{
			name:               "resolved requires notes",
			allow:              true,
			in:                 UpdateStepBlockerStatusInput{BlockerID: "b-1", Status: "resolved"},
			wantErrIs:          models.ErrValidation,
			expectUpdateCalled: false,
		},
		{
			name:  "success updates status",
			allow: true,
			in: UpdateStepBlockerStatusInput{
				BlockerID:       " b-1 ",
				Status:          "resolved",
				ResolutionNotes: &notes,
				Reason:          &reason,
			},
			updateResult:       models.StepBlocker{BlockerID: "b-1", Status: "resolved", ResolutionNotes: &notes},
			expectUpdateCalled: true,
		},
		{
			name:  "repository update error bubbles up",
			allow: true,
			in: UpdateStepBlockerStatusInput{
				BlockerID:       "b-1",
				Status:          "open",
				Reason:          &reason,
				ResolutionNotes: &notes,
			},
			updateErr:          models.ErrNotFound,
			wantErrIs:          models.ErrNotFound,
			expectUpdateCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManageStepBlockers", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManageStepBlockers", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectUpdateCalled {
				repo.On("UpdateStepBlockerStatus", ctx, data_access.UpdateStepBlockerStatusParams{
					BlockerID:       "b-1",
					NewStatus:       tc.in.Status,
					ResolutionNotes: tc.in.ResolutionNotes,
					Reason:          tc.in.Reason,
					ChangedByUserID: actor,
				}).Return(tc.updateResult, tc.updateErr)
			}

			svc := NewStepBlockerService(repo)
			out, err := svc.UpdateStepBlockerStatus(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.expectUpdateCalled && tc.wantErrIs == nil {
				require.Equal(t, "b-1", out.Blocker.BlockerID)
			}
		})
	}
}

func TestStepBlockerService_CloseStepBlocker(t *testing.T) {
	ctx := context.Background()
	repo := new(MockStepInstanceRepository)
	svc := NewStepBlockerService(repo)

	notes := "Issue resolved with client"
	reason := "closure reason"
	repo.On("CanManageStepBlockers", ctx, "user-123").Return(true, nil)
	repo.On("UpdateStepBlockerStatus", ctx, data_access.UpdateStepBlockerStatusParams{
		BlockerID:       "blocker-1",
		NewStatus:       "resolved",
		ResolutionNotes: &notes,
		Reason:          &reason,
		ChangedByUserID: "user-123",
	}).Return(models.StepBlocker{BlockerID: "blocker-1", Status: "resolved", ResolutionNotes: &notes}, nil)

	out, err := svc.CloseStepBlocker(ctx, "user-123", CloseStepBlockerInput{
		BlockerID:       "blocker-1",
		ResolutionNotes: notes,
		Reason:          &reason,
	})
	require.NoError(t, err)
	require.Equal(t, "resolved", out.Blocker.Status)
}
