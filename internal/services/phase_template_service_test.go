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

func trimOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func TestPhaseTemplateService_AddPhaseToOnboardingTemplate_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := AddPhaseToOnboardingTemplateInput{
		TemplateID: "11111111-1111-1111-1111-111111111111",
		Name:       "New Phase",
		Tasks: []CreateOnboardingTemplateTaskInput{
			{Name: "Task 1", IsMandatory: true},
		},
	}

	cloneInput := func() AddPhaseToOnboardingTemplateInput {
		in := AddPhaseToOnboardingTemplateInput{
			TemplateID: baseInput.TemplateID,
			Name:       baseInput.Name,
			PhaseOrder: baseInput.PhaseOrder,
			Tasks:      make([]CreateOnboardingTemplateTaskInput, 0, len(baseInput.Tasks)),
		}
		for _, task := range baseInput.Tasks {
			in.Tasks = append(in.Tasks, task)
		}
		return in
	}

	expectedParamsFor := func(in AddPhaseToOnboardingTemplateInput) data_access.AddPhaseToOnboardingTemplateParams {
		tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(in.Tasks))
		for _, task := range in.Tasks {
			var description *string
			if task.Description != nil {
				trimmed := strings.TrimSpace(*task.Description)
				if trimmed != "" {
					description = &trimmed
				}
			}
			tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
				Name:               strings.TrimSpace(task.Name),
				Description:        description,
				IsMandatory:        task.IsMandatory,
				RequiresApproval:   task.RequiresApproval,
				RequiresAttachment: task.RequiresAttachment,
			})
		}

		return data_access.AddPhaseToOnboardingTemplateParams{
			TemplateID:  strings.TrimSpace(in.TemplateID),
			Name:        strings.TrimSpace(in.Name),
			Description: trimOptionalString(in.Description),
			PhaseOrder:  in.PhaseOrder,
			Tasks:       tasks,
		}
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		repoResult models.OnboardingTemplatePhase
		repoErr    error

		in AddPhaseToOnboardingTemplateInput

		wantErrIs      error
		expectRepoCall bool
		wantPhaseID    string
		wantPhaseOrder int
	}{
		{
			name:           "forbidden when user not allowed",
			allow:          false,
			in:             cloneInput(),
			wantErrIs:      models.ErrForbidden,
			expectRepoCall: false,
		},
		{
			name:           "permission check error bubbles up",
			allowErr:       assert.AnError,
			in:             cloneInput(),
			wantErrIs:      assert.AnError,
			expectRepoCall: false,
		},
		{
			name:           "validation fails for blank template id",
			allow:          true,
			in:             func() AddPhaseToOnboardingTemplateInput { in := cloneInput(); in.TemplateID = " "; return in }(),
			wantErrIs:      models.ErrValidation,
			expectRepoCall: false,
		},
		{
			name:           "validation fails for blank name",
			allow:          true,
			in:             func() AddPhaseToOnboardingTemplateInput { in := cloneInput(); in.Name = " "; return in }(),
			wantErrIs:      models.ErrValidation,
			expectRepoCall: false,
		},
		{
			name:           "validation fails for empty tasks",
			allow:          true,
			in:             func() AddPhaseToOnboardingTemplateInput { in := cloneInput(); in.Tasks = nil; return in }(),
			wantErrIs:      models.ErrValidation,
			expectRepoCall: false,
		},
		{
			name:  "validation fails for invalid phase order",
			allow: true,
			in: func() AddPhaseToOnboardingTemplateInput {
				in := cloneInput()
				zero := 0
				in.PhaseOrder = &zero
				return in
			}(),
			wantErrIs: models.ErrValidation,
		},
		{
			name:           "validation fails for blank task name",
			allow:          true,
			in:             func() AddPhaseToOnboardingTemplateInput { in := cloneInput(); in.Tasks[0].Name = "  "; return in }(),
			wantErrIs:      models.ErrValidation,
			expectRepoCall: false,
		},
		{
			name:           "repo not found bubbles up",
			allow:          true,
			in:             cloneInput(),
			repoErr:        models.ErrNotFound,
			wantErrIs:      models.ErrNotFound,
			expectRepoCall: true,
		},
		{
			name:           "repo validation error bubbles up",
			allow:          true,
			in:             cloneInput(),
			repoErr:        models.ErrValidation,
			wantErrIs:      models.ErrValidation,
			expectRepoCall: true,
		},
		{
			name:  "success trims values and returns phase",
			allow: true,
			in: func() AddPhaseToOnboardingTemplateInput {
				in := cloneInput()
				in.Name = "  New Phase  "
				description := "  Phase instructions  "
				in.Description = &description
				in.Tasks[0].Name = "  Task 1  "
				return in
			}(),
			expectRepoCall: true,
			repoResult: models.OnboardingTemplatePhase{
				PhaseTemplateID: "phase-001",
				PhaseOrder:      3,
				Name:            "New Phase",
			},
			wantPhaseID:    "phase-001",
			wantPhaseOrder: 3,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			auth := new(MockPhaseTemplateAuthorizer)
			repo := new(MockPhaseTemplateRepository)

			if tc.allowErr != nil {
				auth.On("CanManagePhaseTemplates", ctx, actor).Return(false, tc.allowErr)
			} else {
				auth.On("CanManagePhaseTemplates", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectRepoCall {
				repo.On("AddPhaseToOnboardingTemplate", ctx, expectedParamsFor(tc.in)).Return(tc.repoResult, tc.repoErr)
			}

			svc := NewPhaseTemplateService(auth, repo)
			out, err := svc.AddPhaseToOnboardingTemplate(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.wantPhaseID != "" {
				require.Equal(t, tc.wantPhaseID, out.Phase.PhaseTemplateID)
				require.Equal(t, tc.wantPhaseOrder, out.Phase.PhaseOrder)
			}

			if tc.expectRepoCall {
				repo.AssertCalled(t, "AddPhaseToOnboardingTemplate", ctx, expectedParamsFor(tc.in))
			} else {
				repo.AssertNotCalled(t, "AddPhaseToOnboardingTemplate")
			}
		})
	}
}

func TestPhaseTemplateService_ReusePhaseToOnboardingTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	order := 2

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)
	repo.On("ReusePhaseToOnboardingTemplate", ctx, data_access.ReusePhaseToOnboardingTemplateParams{
		TemplateID:            "tmpl-001",
		SourcePhaseTemplateID: "phase-src-001",
		PhaseOrder:            &order,
	}).Return(models.OnboardingTemplatePhase{
		PhaseTemplateID: "phase-new-001",
		PhaseOrder:      2,
		Name:            "Copied Phase",
	}, nil)

	svc := NewPhaseTemplateService(auth, repo)
	out, err := svc.ReusePhaseToOnboardingTemplate(ctx, actor, ReusePhaseToOnboardingTemplateInput{
		TemplateID:            "tmpl-001",
		SourcePhaseTemplateID: "phase-src-001",
		PhaseOrder:            &order,
	})
	require.NoError(t, err)
	require.Equal(t, "phase-new-001", out.Phase.PhaseTemplateID)
	repo.AssertCalled(t, "ReusePhaseToOnboardingTemplate", ctx, data_access.ReusePhaseToOnboardingTemplateParams{
		TemplateID:            "tmpl-001",
		SourcePhaseTemplateID: "phase-src-001",
		PhaseOrder:            &order,
	})
}

func TestPhaseTemplateService_ListPhaseTemplates(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)
	repo.On("ListPhaseTemplates", ctx).Return([]models.PhaseTemplateCatalogItem{
		{
			PhaseTemplateID: "phase-001",
			TemplateID:      "tmpl-001",
			TemplateName:    "Template A",
			PhaseOrder:      1,
			Name:            "Kickoff",
			StepCount:       2,
		},
	}, nil)

	svc := NewPhaseTemplateService(auth, repo)
	out, err := svc.ListPhaseTemplates(ctx, actor)
	require.NoError(t, err)
	require.Len(t, out.Phases, 1)
	require.Equal(t, "phase-001", out.Phases[0].PhaseTemplateID)
}

func TestPhaseTemplateService_UpdatePhaseTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	name := "Renamed Phase"
	description := " Updated phase description "
	trimmedDescription := "Updated phase description"
	order := 2

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)
	repo.On("UpdatePhaseTemplate", ctx, data_access.UpdatePhaseTemplateParams{
		PhaseTemplateID: "phase-1",
		Name:            &name,
		Description:     &trimmedDescription,
		DescriptionSet:  true,
		PhaseOrder:      &order,
	}).Return(models.OnboardingTemplatePhase{
		PhaseTemplateID: "phase-1",
		Name:            "Renamed Phase",
		Description:     &trimmedDescription,
		PhaseOrder:      2,
	}, nil)

	svc := NewPhaseTemplateService(auth, repo)
	out, err := svc.UpdatePhaseTemplate(ctx, actor, UpdatePhaseTemplateInput{
		PhaseTemplateID: "phase-1",
		Name:            &name,
		Description:     &description,
		PhaseOrder:      &order,
	})
	require.NoError(t, err)
	require.Equal(t, "phase-1", out.Phase.PhaseTemplateID)
}

func TestPhaseTemplateService_DeletePhaseTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)
	repo.On("DeletePhaseTemplate", ctx, "phase-1").Return(nil)

	svc := NewPhaseTemplateService(auth, repo)
	err := svc.DeletePhaseTemplate(ctx, actor, "phase-1")
	require.NoError(t, err)
}

func TestPhaseTemplateService_ReorderPhasesInTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)
	repo.On("ReorderPhasesInTemplate", ctx, data_access.ReorderPhasesInTemplateParams{
		TemplateID:       "tmpl-1",
		PhaseTemplateIDs: []string{"phase-2", "phase-1"},
	}).Return(nil)

	svc := NewPhaseTemplateService(auth, repo)
	err := svc.ReorderPhasesInTemplate(ctx, actor, ReorderPhasesInTemplateInput{
		TemplateID:       "tmpl-1",
		PhaseTemplateIDs: []string{"phase-2", "phase-1"},
	})
	require.NoError(t, err)
}

func TestPhaseTemplateService_UpdatePhaseTemplate_ValidationAndAuth(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	name := "Renamed"

	t.Run("forbidden when not allowed", func(t *testing.T) {
		auth := new(MockPhaseTemplateAuthorizer)
		repo := new(MockPhaseTemplateRepository)
		auth.On("CanManagePhaseTemplates", ctx, actor).Return(false, nil)

		svc := NewPhaseTemplateService(auth, repo)
		_, err := svc.UpdatePhaseTemplate(ctx, actor, UpdatePhaseTemplateInput{
			PhaseTemplateID: "phase-1",
			Name:            &name,
		})
		require.ErrorIs(t, err, models.ErrForbidden)
		repo.AssertNotCalled(t, "UpdatePhaseTemplate")
	})

	t.Run("invalid when no fields to update", func(t *testing.T) {
		auth := new(MockPhaseTemplateAuthorizer)
		repo := new(MockPhaseTemplateRepository)
		auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)

		svc := NewPhaseTemplateService(auth, repo)
		_, err := svc.UpdatePhaseTemplate(ctx, actor, UpdatePhaseTemplateInput{
			PhaseTemplateID: "phase-1",
		})
		require.ErrorIs(t, err, models.ErrValidation)
		repo.AssertNotCalled(t, "UpdatePhaseTemplate")
	})
}

func TestPhaseTemplateService_ReorderPhasesInTemplate_Validation(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	auth := new(MockPhaseTemplateAuthorizer)
	repo := new(MockPhaseTemplateRepository)
	auth.On("CanManagePhaseTemplates", ctx, actor).Return(true, nil)

	svc := NewPhaseTemplateService(auth, repo)
	err := svc.ReorderPhasesInTemplate(ctx, actor, ReorderPhasesInTemplateInput{
		TemplateID:       "tmpl-1",
		PhaseTemplateIDs: []string{"phase-2", "phase-2"},
	})
	require.ErrorIs(t, err, models.ErrValidation)
	repo.AssertNotCalled(t, "ReorderPhasesInTemplate")
}
