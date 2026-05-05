package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestOnboardingInstanceService_CreateOnboardingInstance_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := CreateOnboardingInstanceInput{
		ClientID:       "client-1",
		TemplateID:     "template-1",
		Status:         "",
		Responsibility: "",
		AdminOverride:  false,
		OverrideReason: "",
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		templatePublished bool
		templateErr       error

		clientExists bool
		clientErr    error

		hasActive bool
		activeErr error

		isAdmin  bool
		adminErr error

		in CreateOnboardingInstanceInput

		createResult models.OnboardingInstance
		createErr    error

		wantErrIs          error
		expectCreateCalled bool
	}{
		{
			name:      "forbidden when actor lacks role",
			allow:     false,
			in:        baseInput,
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "requires published template",
			allow:     true,
			in:        baseInput,
			wantErrIs: models.ErrValidation,
		},
		{
			name:              "requires existing client",
			allow:             true,
			templatePublished: true,
			clientExists:      false,
			in:                baseInput,
			wantErrIs:         models.ErrValidation,
		},
		{
			name:              "duplicate active onboarding rejected without override",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			in:                baseInput,
			wantErrIs:         models.ErrConflict,
		},
		{
			name:              "duplicate not_started onboarding rejected without override",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			in: func() CreateOnboardingInstanceInput {
				in := baseInput
				in.Status = "not_started"
				return in
			}(),
			wantErrIs: models.ErrConflict,
		},
		{
			name:              "override requires admin",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			in: func() CreateOnboardingInstanceInput {
				in := baseInput
				in.AdminOverride = true
				in.OverrideReason = "executive exception"
				return in
			}(),
			isAdmin:   false,
			wantErrIs: models.ErrForbidden,
		},
		{
			name:              "override requires reason",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			in: func() CreateOnboardingInstanceInput {
				in := baseInput
				in.AdminOverride = true
				return in
			}(),
			wantErrIs: models.ErrValidation,
		},
		{
			name:              "admin override handles existing active onboarding",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			isAdmin:           true,
			in: func() CreateOnboardingInstanceInput {
				in := baseInput
				in.AdminOverride = true
				in.OverrideReason = "client requested replacement"
				return in
			}(),
			createResult:       models.OnboardingInstance{InstanceID: "inst-1", Status: "active", StartDate: time.Now()},
			expectCreateCalled: true,
		},
		{
			name:              "admin override handles existing not_started onboarding",
			allow:             true,
			templatePublished: true,
			clientExists:      true,
			hasActive:         true,
			isAdmin:           true,
			in: func() CreateOnboardingInstanceInput {
				in := baseInput
				in.Status = "not_started"
				in.AdminOverride = true
				in.OverrideReason = "replace queued onboarding"
				return in
			}(),
			createResult:       models.OnboardingInstance{InstanceID: "inst-3", Status: "not_started", StartDate: time.Now()},
			expectCreateCalled: true,
		},
		{
			name:               "creates with defaults",
			allow:              true,
			templatePublished:  true,
			clientExists:       true,
			hasActive:          false,
			in:                 baseInput,
			createResult:       models.OnboardingInstance{InstanceID: "inst-2", Status: "active", StartDate: time.Now()},
			expectCreateCalled: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockOnboardingInstanceRepository)

			if tc.allowErr != nil {
				repo.On("CanManageOnboardingInstances", ctx, actor).Return(false, tc.allowErr)
			} else {
				repo.On("CanManageOnboardingInstances", ctx, actor).Return(tc.allow, nil)
			}

			if tc.allow {
				repo.On("IsTemplatePublished", ctx, "template-1").Return(tc.templatePublished, tc.templateErr)
				if tc.templatePublished {
					repo.On("ClientExists", ctx, "client-1").Return(tc.clientExists, tc.clientErr)
					if tc.clientExists {
						repo.On("HasActiveOnboarding", ctx, "client-1").Return(tc.hasActive, tc.activeErr)
						if tc.hasActive && tc.in.AdminOverride {
							repo.On("IsAdmin", ctx, actor).Return(tc.isAdmin, tc.adminErr)
						}
					}
				}
			}

			if tc.expectCreateCalled {
				repo.On("CreateFromTemplate", ctx, mock.MatchedBy(func(p data_access.CreateOnboardingInstanceParams) bool {
					wantStatus := strings.TrimSpace(tc.in.Status)
					if wantStatus == "" {
						wantStatus = "active"
					}
					return p.ClientID == "client-1" &&
						p.TemplateID == "template-1" &&
						p.Status == wantStatus &&
						p.Responsibility == "client" &&
						p.AssignedByUserID == actor &&
						p.OverrideUsed == tc.in.AdminOverride &&
						p.OverrideReason == strings.TrimSpace(tc.in.OverrideReason)
				})).Return(tc.createResult, tc.createErr)
			}

			svc := NewOnboardingInstanceService(repo)
			out, err := svc.CreateOnboardingInstance(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.expectCreateCalled && tc.wantErrIs == nil {
				require.NotEmpty(t, out.OnboardingInstance.InstanceID)
			}

		})
	}
}

func TestOnboardingInstanceService_DeleteOnboardingInstance_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	cases := []struct {
		name      string
		allow     bool
		allowErr  error
		instance  string
		deleteErr error
		wantErrIs error
	}{
		{
			name:      "forbidden when actor lacks role",
			allow:     false,
			instance:  "inst-1",
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "rejects blank instance id",
			allow:     true,
			instance:  "   ",
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "bubbles delete errors",
			allow:     true,
			instance:  "inst-1",
			deleteErr: models.ErrNotFound,
			wantErrIs: models.ErrNotFound,
		},
		{
			name:     "deletes instance",
			allow:    true,
			instance: "inst-1",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockOnboardingInstanceRepository)
			repo.On("CanManageOnboardingInstances", ctx, actor).Return(tc.allow, tc.allowErr)

			if tc.allow && strings.TrimSpace(tc.instance) != "" {
				repo.On("DeleteInstance", ctx, strings.TrimSpace(tc.instance)).Return(tc.deleteErr)
			}

			svc := NewOnboardingInstanceService(repo)
			err := svc.DeleteOnboardingInstance(ctx, actor, tc.instance)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
				repo.AssertCalled(t, "DeleteInstance", ctx, "inst-1")
			}
		})
	}
}

func TestOnboardingInstanceService_GetOnboardingInstance_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	instanceID := "inst-1"

	completed := "completed"
	inProgress := "in_progress"
	inst := models.OnboardingInstance{
		InstanceID: instanceID,
		ClientID:   "client-1",
		TemplateID: "template-1",
		Status:     "active",
		StartDate:  time.Now(),
		Phases: []models.PhaseInstance{
			{
				PhaseInstanceID: "phase-1",
				Status:          "in_progress",
				Steps: []models.StepInstance{
					{StepInstanceID: "step-1", Status: completed},
					{StepInstanceID: "step-2", Status: inProgress},
				},
			},
			{
				PhaseInstanceID: "phase-2",
				Status:          "in_progress",
				Steps: []models.StepInstance{
					{StepInstanceID: "step-3", Status: completed},
				},
			},
		},
	}

	cases := []struct {
		name          string
		allow         bool
		allowErr      error
		actorClientID *string
		clientLookup  error
		getResult     models.OnboardingInstance
		getErr        error
		wantErrIs     error
	}{
		{
			name:      "forbidden when actor lacks role",
			allow:     false,
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "invalid when instance id is blank",
			allow:     true,
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "not found bubbles up",
			allow:     true,
			getErr:    models.ErrNotFound,
			wantErrIs: models.ErrNotFound,
		},
		{
			name:          "client-scoped user can access own instance",
			allow:         false,
			actorClientID: ptrString("client-1"),
			getResult:     inst,
		},
		{
			name:          "client-scoped user blocked from other client instance",
			allow:         false,
			actorClientID: ptrString("client-2"),
			getResult:     inst,
			wantErrIs:     models.ErrForbidden,
		},
		{
			name:      "returns instance with computed progress",
			allow:     true,
			getResult: inst,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockOnboardingInstanceRepository)
			repo.On("CanManageOnboardingInstances", ctx, actor).Return(tc.allow, tc.allowErr)

			inputInstanceID := instanceID
			if tc.name == "invalid when instance id is blank" {
				inputInstanceID = "   "
			}
			if !tc.allow && tc.allowErr == nil && strings.TrimSpace(inputInstanceID) != "" {
				repo.On("GetActorClientID", ctx, actor).Return(tc.actorClientID, tc.clientLookup)
			}
			if tc.allow && strings.TrimSpace(inputInstanceID) != "" {
				repo.On("GetInstance", ctx, actor, instanceID).Return(tc.getResult, tc.getErr)
			}
			if !tc.allow && tc.allowErr == nil && tc.actorClientID != nil && strings.TrimSpace(inputInstanceID) != "" {
				repo.On("GetInstance", ctx, actor, instanceID).Return(tc.getResult, tc.getErr)
			}

			svc := NewOnboardingInstanceService(repo)
			out, err := svc.GetOnboardingInstance(ctx, actor, inputInstanceID)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
				return
			}

			require.NoError(t, err)
			require.Equal(t, instanceID, out.OnboardingInstance.InstanceID)
			require.Equal(t, 3, out.Progress.TotalTasks)
			require.Equal(t, 2, out.Progress.CompletedTasks)
			require.Equal(t, 2, out.Progress.TotalPhases)
			require.Equal(t, 1, out.Progress.CompletedPhases)
			require.InDelta(t, 66.666, out.Progress.TaskCompletionPercent, 0.1)
			require.False(t, out.Progress.IsComplete)
		})
	}
}

func TestOnboardingInstanceService_ListOnboardingInstances(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(MockOnboardingInstanceRepository)

	repo.On("CanManageOnboardingInstances", ctx, actor).Return(true, nil)
	repo.On("ListInstances", ctx, actor, 50, 0).Return([]data_access.OnboardingInstanceListItem{
		{
			InstanceID:      "inst-1",
			ClientID:        "client-1",
			TemplateID:      "template-1",
			OnboardingName:  "Default Onboarding",
			Status:          "active",
			StartDate:       time.Now(),
			TotalTasks:      3,
			CompletedTasks:  2,
			TotalPhases:     2,
			CompletedPhases: 1,
		},
	}, nil)

	svc := NewOnboardingInstanceService(repo)
	out, err := svc.ListOnboardingInstances(ctx, actor, ListOnboardingInstancesInput{})
	require.NoError(t, err)
	require.Len(t, out.Instances, 1)
	require.Equal(t, "Default Onboarding", out.Instances[0].OnboardingName)
	require.InDelta(t, 66.666, out.Instances[0].Progress.TaskCompletionPercent, 0.1)
	require.False(t, out.Instances[0].Progress.IsComplete)
}

func TestOnboardingInstanceService_ListOnboardingInstances_ClientScoped(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(MockOnboardingInstanceRepository)

	repo.On("CanManageOnboardingInstances", ctx, actor).Return(false, nil)
	repo.On("GetActorClientID", ctx, actor).Return(ptrString("client-1"), nil)
	repo.On("ListInstancesByClient", ctx, "client-1", 50, 0).Return([]data_access.OnboardingInstanceListItem{
		{
			InstanceID:      "inst-1",
			ClientID:        "client-1",
			TemplateID:      "template-1",
			OnboardingName:  "Client Scoped Onboarding",
			Status:          "active",
			StartDate:       time.Now(),
			TotalTasks:      5,
			CompletedTasks:  3,
			TotalPhases:     2,
			CompletedPhases: 1,
		},
	}, nil)

	svc := NewOnboardingInstanceService(repo)
	out, err := svc.ListOnboardingInstances(ctx, actor, ListOnboardingInstancesInput{})
	require.NoError(t, err)
	require.Len(t, out.Instances, 1)
	require.Equal(t, "client-1", out.Instances[0].ClientID)
}

func TestOnboardingInstanceService_ListOnboardingInstances_ForbiddenWithoutClientScope(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	repo := new(MockOnboardingInstanceRepository)

	repo.On("CanManageOnboardingInstances", ctx, actor).Return(false, nil)
	repo.On("GetActorClientID", ctx, actor).Return((*string)(nil), nil)

	svc := NewOnboardingInstanceService(repo)
	_, err := svc.ListOnboardingInstances(ctx, actor, ListOnboardingInstancesInput{})
	require.ErrorIs(t, err, models.ErrForbidden)
}
