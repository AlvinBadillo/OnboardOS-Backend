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

func TestPhaseInstanceService_CreatePhaseInstance_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := CreatePhaseInstanceInput{
		InstanceID:      "inst-1",
		PhaseTemplateID: "phase-tpl-1",
		Status:          "",
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in CreatePhaseInstanceInput

		createResult models.PhaseInstance
		createErr    error

		wantErrIs          error
		wantStatus         string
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
			in:                 CreatePhaseInstanceInput{InstanceID: "  ", PhaseTemplateID: ""},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:               "validation fails on invalid status",
			allow:              true,
			in:                 CreatePhaseInstanceInput{InstanceID: "inst-1", PhaseTemplateID: "phase-tpl-1", Status: "bad"},
			wantErrIs:          models.ErrValidation,
			expectCreateCalled: false,
		},
		{
			name:  "defaults status to not_started",
			allow: true,
			in:    baseInput,
			createResult: models.PhaseInstance{
				PhaseInstanceID: "phase-inst-1",
				Status:          "not_started",
			},
			expectCreateCalled: true,
			wantStatus:         "not_started",
		},
		{
			name:               "create error bubbles up",
			allow:              true,
			in:                 baseInput,
			createErr:          models.ErrConflict,
			wantErrIs:          models.ErrConflict,
			expectCreateCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockPhaseInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManagePhaseInstances", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManagePhaseInstances", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectCreateCalled {
				repo.On("CreatePhaseInstance", ctx, data_access.CreatePhaseInstanceParams{
					InstanceID:      "inst-1",
					PhaseTemplateID: "phase-tpl-1",
					Status:          "not_started",
				}).Return(tc.createResult, tc.createErr)
			}

			svc := NewPhaseInstanceService(repo)
			out, err := svc.CreatePhaseInstance(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.wantStatus != "" {
				require.Equal(t, tc.wantStatus, out.PhaseInstance.Status)
			}

			if tc.expectCreateCalled {
				repo.AssertCalled(t, "CreatePhaseInstance", ctx, data_access.CreatePhaseInstanceParams{
					InstanceID:      "inst-1",
					PhaseTemplateID: "phase-tpl-1",
					Status:          "not_started",
				})
			} else {
				repo.AssertNotCalled(t, "CreatePhaseInstance")
			}
		})
	}
}

func TestPhaseInstanceService_CreateUpdateDeleteClientPhase(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(MockPhaseInstanceRepository)
	svc := NewPhaseInstanceService(repo)

	desc := "custom"
	notes := "internal"
	days := 7

	repo.On("CanManagePhaseInstances", ctx, actor).Return(true, nil).Times(3)
	repo.On("CreateClientPhase", ctx, data_access.CreateClientPhaseParams{
		InstanceID:         "inst-1",
		Name:               "Compliance",
		Description:        &desc,
		SequencePosition:   2,
		TargetDurationDays: &days,
		InternalNotes:      &notes,
		ChangedByUserID:    actor,
	}).Return(models.PhaseInstance{PhaseInstanceID: "phase-inst-1", Name: "Compliance", IsClientSpecific: true}, nil)
	repo.On("UpdateClientPhase", ctx, data_access.UpdateClientPhaseParams{
		PhaseInstanceID:    "phase-inst-1",
		Name:               "Compliance Updated",
		Description:        &desc,
		TargetDurationDays: &days,
		InternalNotes:      &notes,
		ChangedByUserID:    actor,
	}).Return(models.PhaseInstance{PhaseInstanceID: "phase-inst-1", Name: "Compliance Updated", IsClientSpecific: true}, nil)
	repo.On("DeleteClientPhase", ctx, data_access.DeleteClientPhaseParams{
		PhaseInstanceID: "phase-inst-1",
		ChangedByUserID: actor,
		Reason:          &desc,
	}).Return(nil)

	createOut, err := svc.CreateClientPhase(ctx, actor, CreateClientPhaseInput{
		InstanceID:         "inst-1",
		Name:               "Compliance",
		Description:        &desc,
		SequencePosition:   2,
		TargetDurationDays: &days,
		InternalNotes:      &notes,
	})
	require.NoError(t, err)
	require.Equal(t, "phase-inst-1", createOut.PhaseInstance.PhaseInstanceID)

	updateOut, err := svc.UpdateClientPhase(ctx, actor, UpdateClientPhaseInput{
		PhaseInstanceID:    "phase-inst-1",
		Name:               "Compliance Updated",
		Description:        &desc,
		TargetDurationDays: &days,
		InternalNotes:      &notes,
	})
	require.NoError(t, err)
	require.Equal(t, "Compliance Updated", updateOut.PhaseInstance.Name)

	err = svc.DeleteClientPhase(ctx, actor, DeleteClientPhaseInput{
		PhaseInstanceID: "phase-inst-1",
		Reason:          &desc,
	})
	require.NoError(t, err)
}

func TestPhaseInstanceService_CompletePhase_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in CompletePhaseInput

		isAdmin    bool
		isAdminErr error

		storeResult data_access.CompletePhaseStoreResult
		storeErr    error

		wantErrIs         error
		expectIsAdmin     bool
		expectStoreCalled bool
	}{
		{
			name:      "forbidden when actor lacks role",
			allow:     false,
			in:        CompletePhaseInput{PhaseInstanceID: "phase-1"},
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "role check error bubbles up",
			allowErr:  assert.AnError,
			in:        CompletePhaseInput{PhaseInstanceID: "phase-1"},
			wantErrIs: assert.AnError,
		},
		{
			name:      "validation fails when phase_instance_id empty",
			allow:     true,
			in:        CompletePhaseInput{PhaseInstanceID: "  "},
			wantErrIs: models.ErrValidation,
		},
		{
			name:          "override forbidden when actor is not admin",
			allow:         true,
			in:            CompletePhaseInput{PhaseInstanceID: "phase-1", Override: true, Reason: "bypass"},
			isAdmin:       false,
			wantErrIs:     models.ErrForbidden,
			expectIsAdmin: true,
		},
		{
			name:          "override validation fails when reason empty",
			allow:         true,
			in:            CompletePhaseInput{PhaseInstanceID: "phase-1", Override: true, Reason: "  "},
			isAdmin:       true,
			wantErrIs:     models.ErrValidation,
			expectIsAdmin: true,
		},
		{
			name:  "success without override",
			allow: true,
			in:    CompletePhaseInput{PhaseInstanceID: "phase-1", Reason: "done"},
			storeResult: data_access.CompletePhaseStoreResult{
				PhaseInstance:      models.PhaseInstance{PhaseInstanceID: "phase-1", Status: "completed"},
				NextPhaseActivated: true,
			},
			expectStoreCalled: true,
		},
		{
			name:    "success with override",
			allow:   true,
			in:      CompletePhaseInput{PhaseInstanceID: "phase-1", Override: true, Reason: "bypass"},
			isAdmin: true,
			storeResult: data_access.CompletePhaseStoreResult{
				PhaseInstance: models.PhaseInstance{PhaseInstanceID: "phase-1", Status: "completed"},
			},
			expectIsAdmin:     true,
			expectStoreCalled: true,
		},
		{
			name:              "store error bubbles up",
			allow:             true,
			in:                CompletePhaseInput{PhaseInstanceID: "phase-1"},
			storeErr:          models.ErrNotFound,
			wantErrIs:         models.ErrNotFound,
			expectStoreCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockPhaseInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManagePhaseInstances", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManagePhaseInstances", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectIsAdmin {
				if tc.isAdminErr != nil {
					repo.On("IsAdmin", ctx, actor).Return(false, tc.isAdminErr)
				} else {
					repo.On("IsAdmin", ctx, actor).Return(tc.isAdmin, nil)
				}
			}

			if tc.expectStoreCalled {
				repo.On("CompletePhase", ctx, data_access.CompletePhaseParams{
					PhaseInstanceID: "phase-1",
					ChangedByUserID: actor,
					Reason:          strings.TrimSpace(tc.in.Reason),
					Override:        tc.in.Override,
				}).Return(tc.storeResult, tc.storeErr)
			}

			svc := NewPhaseInstanceService(repo)
			out, err := svc.CompletePhase(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.storeResult.PhaseInstance.Status, out.PhaseInstance.Status)
				require.Equal(t, tc.storeResult.NextPhaseActivated, out.NextPhaseActivated)
			}
		})
	}
}
