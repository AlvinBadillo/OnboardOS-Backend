package services

import (
	"context"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStepTemplateService_AddStepToPhaseTemplate_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	order := 2
	description := "Collect the signed kickoff acknowledgement."

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in AddStepToPhaseTemplateInput

		repoResult models.OnboardingTemplateStep
		repoErr    error

		wantErrIs    error
		expectCreate bool
	}{
		{
			name:         "forbidden when user not allowed",
			allow:        false,
			in:           AddStepToPhaseTemplateInput{PhaseTemplateID: "phase-1", Name: "Task A"},
			wantErrIs:    models.ErrForbidden,
			expectCreate: false,
		},
		{
			name:         "invalid payload",
			allow:        true,
			in:           AddStepToPhaseTemplateInput{PhaseTemplateID: " ", Name: " "},
			wantErrIs:    models.ErrValidation,
			expectCreate: false,
		},
		{
			name:         "success",
			allow:        true,
			in:           AddStepToPhaseTemplateInput{PhaseTemplateID: "phase-1", Name: "Task A", Description: &description, StepOrder: &order, IsMandatory: true},
			expectCreate: true,
			repoResult:   models.OnboardingTemplateStep{StepTemplateID: "step-001", StepOrder: 2, Name: "Task A", Description: &description},
		},
		{
			name:         "repo error bubbles up",
			allow:        true,
			in:           AddStepToPhaseTemplateInput{PhaseTemplateID: "phase-1", Name: "Task A"},
			expectCreate: true,
			repoErr:      assert.AnError,
			wantErrIs:    assert.AnError,
		},
		{
			name:      "permission error bubbles up",
			allowErr:  assert.AnError,
			in:        AddStepToPhaseTemplateInput{PhaseTemplateID: "phase-1", Name: "Task A"},
			wantErrIs: assert.AnError,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			auth := new(MockStepTemplateAuthorizer)
			repo := new(MockStepTemplateRepository)
			if tc.allowErr != nil {
				auth.On("CanManageStepTemplates", ctx, actor).Return(false, tc.allowErr)
			} else {
				auth.On("CanManageStepTemplates", ctx, actor).Return(tc.allow, nil)
			}

			expected := data_access.AddStepToPhaseTemplateParams{
				PhaseTemplateID:    "phase-1",
				Name:               "Task A",
				Description:        tc.in.Description,
				StepOrder:          tc.in.StepOrder,
				IsMandatory:        tc.in.IsMandatory,
				RequiresApproval:   tc.in.RequiresApproval,
				RequiresAttachment: tc.in.RequiresAttachment,
			}
			if tc.expectCreate {
				repo.On("AddStepToPhaseTemplate", ctx, expected).Return(tc.repoResult, tc.repoErr)
			}

			svc := NewStepTemplateService(auth, repo)
			out, err := svc.AddStepToPhaseTemplate(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.repoResult.StepTemplateID != "" {
				require.Equal(t, tc.repoResult.StepTemplateID, out.Step.StepTemplateID)
			}
		})
	}
}

func TestStepTemplateService_ReuseStepToPhaseTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	order := 3

	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)
	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)
	repo.On("ReuseStepToPhaseTemplate", ctx, data_access.ReuseStepToPhaseTemplateParams{
		PhaseTemplateID:      "phase-1",
		SourceStepTemplateID: "step-src-1",
		StepOrder:            &order,
	}).Return(models.OnboardingTemplateStep{StepTemplateID: "step-new-1", StepOrder: 3}, nil)

	svc := NewStepTemplateService(auth, repo)
	out, err := svc.ReuseStepToPhaseTemplate(ctx, actor, ReuseStepToPhaseTemplateInput{
		PhaseTemplateID:      "phase-1",
		SourceStepTemplateID: "step-src-1",
		StepOrder:            &order,
	})
	require.NoError(t, err)
	require.Equal(t, "step-new-1", out.Step.StepTemplateID)
}

func TestStepTemplateService_ListStepTemplates(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)

	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)
	repo.On("ListStepTemplates", ctx).Return([]models.StepTemplateCatalogItem{
		{StepTemplateID: "step-1", Name: "Task A"},
	}, nil)

	svc := NewStepTemplateService(auth, repo)
	out, err := svc.ListStepTemplates(ctx, actor)
	require.NoError(t, err)
	require.Len(t, out.Steps, 1)
	require.Equal(t, "step-1", out.Steps[0].StepTemplateID)
}

func TestStepTemplateService_UpdateStepTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	name := "Updated Task"
	description := "Updated task instructions"
	required := false

	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)
	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)
	repo.On("UpdateStepTemplate", ctx, data_access.UpdateStepTemplateParams{
		StepTemplateID: "step-1",
		Name:           &name,
		Description:    &description,
		DescriptionSet: true,
		IsMandatory:    &required,
	}).Return(models.OnboardingTemplateStep{
		StepTemplateID: "step-1",
		Name:           "Updated Task",
		Description:    &description,
		StepOrder:      1,
	}, nil)

	svc := NewStepTemplateService(auth, repo)
	out, err := svc.UpdateStepTemplate(ctx, actor, UpdateStepTemplateInput{
		StepTemplateID: "step-1",
		Name:           &name,
		Description:    &description,
		IsMandatory:    &required,
	})
	require.NoError(t, err)
	require.Equal(t, "step-1", out.Step.StepTemplateID)
}

func TestStepTemplateService_DeleteStepTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)
	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)
	repo.On("DeleteStepTemplate", ctx, "step-1").Return(nil)

	svc := NewStepTemplateService(auth, repo)
	err := svc.DeleteStepTemplate(ctx, actor, "step-1")
	require.NoError(t, err)
}

func TestStepTemplateService_ReorderStepsInPhase(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)
	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)
	repo.On("ReorderStepsInPhase", ctx, data_access.ReorderStepsInPhaseParams{
		PhaseTemplateID: "phase-1",
		StepTemplateIDs: []string{"step-2", "step-1"},
	}).Return(nil)

	svc := NewStepTemplateService(auth, repo)
	err := svc.ReorderStepsInPhase(ctx, actor, ReorderStepsInPhaseInput{
		PhaseTemplateID: "phase-1",
		StepTemplateIDs: []string{"step-2", "step-1"},
	})
	require.NoError(t, err)
}

func TestStepTemplateService_UpdateStepTemplate_ValidationAndAuth(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	name := "Updated"

	t.Run("forbidden when not allowed", func(t *testing.T) {
		auth := new(MockStepTemplateAuthorizer)
		repo := new(MockStepTemplateRepository)
		auth.On("CanManageStepTemplates", ctx, actor).Return(false, nil)

		svc := NewStepTemplateService(auth, repo)
		_, err := svc.UpdateStepTemplate(ctx, actor, UpdateStepTemplateInput{
			StepTemplateID: "step-1",
			Name:           &name,
		})
		require.ErrorIs(t, err, models.ErrForbidden)
		repo.AssertNotCalled(t, "UpdateStepTemplate")
	})

	t.Run("invalid when no fields to update", func(t *testing.T) {
		auth := new(MockStepTemplateAuthorizer)
		repo := new(MockStepTemplateRepository)
		auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)

		svc := NewStepTemplateService(auth, repo)
		_, err := svc.UpdateStepTemplate(ctx, actor, UpdateStepTemplateInput{
			StepTemplateID: "step-1",
		})
		require.ErrorIs(t, err, models.ErrValidation)
		repo.AssertNotCalled(t, "UpdateStepTemplate")
	})
}

func TestStepTemplateService_ReorderStepsInPhase_Validation(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockStepTemplateAuthorizer)
	repo := new(MockStepTemplateRepository)
	auth.On("CanManageStepTemplates", ctx, actor).Return(true, nil)

	svc := NewStepTemplateService(auth, repo)
	err := svc.ReorderStepsInPhase(ctx, actor, ReorderStepsInPhaseInput{
		PhaseTemplateID: "phase-1",
		StepTemplateIDs: []string{"step-2", "step-2"},
	})
	require.ErrorIs(t, err, models.ErrValidation)
	repo.AssertNotCalled(t, "ReorderStepsInPhase")
}
