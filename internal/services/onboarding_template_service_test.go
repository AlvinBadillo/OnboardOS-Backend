package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOnboardingTemplateService_CreateOnboardingTemplate_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := CreateOnboardingTemplateInput{
		Name:     "Template A",
		Status:   "draft",
		Category: "general",
		Phases: []CreateOnboardingTemplatePhaseInput{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskInput{
					{Name: "Task 1", IsMandatory: true},
				},
			},
		},
	}

	expectedParamsFor := func(in CreateOnboardingTemplateInput) data_access.CreateOnboardingTemplateParams {
		phases := make([]data_access.CreateOnboardingTemplatePhaseParams, 0, len(in.Phases))
		for _, ph := range in.Phases {
			tasks := make([]data_access.CreateOnboardingTemplateTaskParams, 0, len(ph.Tasks))
			for _, tk := range ph.Tasks {
				var description *string
				if tk.Description != nil {
					trimmed := strings.TrimSpace(*tk.Description)
					if trimmed != "" {
						description = &trimmed
					}
				}
				tasks = append(tasks, data_access.CreateOnboardingTemplateTaskParams{
					Name:               strings.TrimSpace(tk.Name),
					Description:        description,
					IsMandatory:        tk.IsMandatory,
					RequiresApproval:   tk.RequiresApproval,
					RequiresAttachment: tk.RequiresAttachment,
				})
			}
			phases = append(phases, data_access.CreateOnboardingTemplatePhaseParams{
				Name:  strings.TrimSpace(ph.Name),
				Tasks: tasks,
			})
		}

		return data_access.CreateOnboardingTemplateParams{
			Name:     strings.TrimSpace(in.Name),
			Version:  1,
			Status:   in.Status,
			Category: in.Category,
			Phases:   phases,
		}
	}

	cases := []struct {
		name string

		allow    bool
		allowErr error

		exists    bool
		existsErr error

		createResult models.OnboardingTemplate
		createErr    error

		in CreateOnboardingTemplateInput

		wantErrIs        error
		expectExists     bool
		expectCreate     bool
		wantTemplateID   string
		wantTemplateName string
	}{
		{
			name:         "forbidden when user not allowed",
			allow:        false,
			in:           baseInput,
			wantErrIs:    models.ErrForbidden,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:         "permission check error bubbles up",
			allowErr:     assert.AnError,
			in:           baseInput,
			wantErrIs:    assert.AnError,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:         "invalid status",
			allow:        true,
			in:           func() CreateOnboardingTemplateInput { in := baseInput; in.Status = "nope"; return in }(),
			wantErrIs:    models.ErrValidation,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:         "validation fails for blank name",
			allow:        true,
			in:           func() CreateOnboardingTemplateInput { in := baseInput; in.Name = "  "; return in }(),
			wantErrIs:    models.ErrValidation,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:         "validation fails for no phases",
			allow:        true,
			in:           func() CreateOnboardingTemplateInput { in := baseInput; in.Phases = nil; return in }(),
			wantErrIs:    models.ErrValidation,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:  "validation fails for phase with no tasks",
			allow: true,
			in: func() CreateOnboardingTemplateInput {
				in := baseInput
				in.Phases = []CreateOnboardingTemplatePhaseInput{{Name: "Phase 1", Tasks: nil}}
				return in
			}(),
			wantErrIs:    models.ErrValidation,
			expectExists: false,
			expectCreate: false,
		},
		{
			name:         "conflict when name already exists",
			allow:        true,
			exists:       true,
			in:           baseInput,
			wantErrIs:    models.ErrConflict,
			expectExists: true,
			expectCreate: false,
		},
		{
			name:         "exists lookup error bubbles up",
			allow:        true,
			existsErr:    assert.AnError,
			in:           baseInput,
			wantErrIs:    assert.AnError,
			expectExists: true,
			expectCreate: false,
		},
		{
			name:         "create error bubbles up",
			allow:        true,
			in:           baseInput,
			exists:       false,
			createErr:    assert.AnError,
			wantErrIs:    assert.AnError,
			expectExists: true,
			expectCreate: true,
		},
		{
			name:   "created successfully (trims names)",
			allow:  true,
			exists: false,
			in: func() CreateOnboardingTemplateInput {
				in := baseInput
				in.Name = "  Template A  "
				in.Phases[0].Name = "  Phase 1  "
				in.Phases[0].Tasks[0].Name = "  Task 1  "
				return in
			}(),
			createResult: models.OnboardingTemplate{
				TemplateID: "tmpl-001",
				Name:       "Template A",
				Version:    1,
				CreatedAt:  time.Now(),
			},
			expectExists:     true,
			expectCreate:     true,
			wantTemplateID:   "tmpl-001",
			wantTemplateName: "Template A",
		},
		{
			name:   "published status allowed when valid",
			allow:  true,
			exists: false,
			in: func() CreateOnboardingTemplateInput {
				in := baseInput
				in.Status = "published"
				return in
			}(),
			createResult:     models.OnboardingTemplate{TemplateID: "tmpl-002", Name: "Template A", Version: 1, CreatedAt: time.Now()},
			expectExists:     true,
			expectCreate:     true,
			wantTemplateID:   "tmpl-002",
			wantTemplateName: "Template A",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			auth := new(MockOnboardingTemplateAuthorizer)
			repo := new(MockOnboardingTemplateRepository)

			if tc.allowErr != nil {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(false, tc.allowErr)
			} else {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(tc.allow, nil)
			}

			in := tc.in

			if tc.expectExists {
				repo.On("ExistsOnboardingTemplateNameCI", ctx, "Template A").Return(tc.exists, tc.existsErr)
			}

			if tc.expectCreate {
				repo.On("CreateOnboardingTemplate", ctx, expectedParamsFor(in)).Return(tc.createResult, tc.createErr)
			}

			svc := NewOnboardingTemplateService(auth, repo)
			out, err := svc.CreateOnboardingTemplate(ctx, actor, in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.wantTemplateID != "" {
				require.Equal(t, tc.wantTemplateID, out.OnboardingTemplate.TemplateID)
				require.Equal(t, tc.wantTemplateName, out.OnboardingTemplate.Name)
			}

			if tc.expectExists {
				repo.AssertCalled(t, "ExistsOnboardingTemplateNameCI", ctx, "Template A")
			} else {
				repo.AssertNotCalled(t, "ExistsOnboardingTemplateNameCI")
			}

			if tc.expectCreate {
				repo.AssertCalled(t, "CreateOnboardingTemplate", ctx, expectedParamsFor(in))
			} else {
				repo.AssertNotCalled(t, "CreateOnboardingTemplate")
			}
		})
	}
}

func TestOnboardingTemplateService_ListOnboardingTemplates(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	auth := new(MockOnboardingTemplateAuthorizer)
	repo := new(MockOnboardingTemplateRepository)

	auth.On("CanManageOnboardingTemplates", ctx, actor).Return(true, nil)
	repo.On("ListOnboardingTemplates", ctx, "ent", 50, 0).Return([]models.OnboardingTemplate{
		{TemplateID: "tmpl-001", Name: "Enterprise", Version: 1},
	}, nil)

	svc := NewOnboardingTemplateService(auth, repo)
	out, err := svc.ListOnboardingTemplates(ctx, actor, ListOnboardingTemplatesInput{Search: "ent"})
	require.NoError(t, err)
	require.Len(t, out.OnboardingTemplates, 1)
	require.Equal(t, "tmpl-001", out.OnboardingTemplates[0].TemplateID)
}

func TestOnboardingTemplateService_GetOnboardingTemplateByID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	auth := new(MockOnboardingTemplateAuthorizer)
	repo := new(MockOnboardingTemplateRepository)

	auth.On("CanManageOnboardingTemplates", ctx, actor).Return(true, nil)
	repo.On("GetOnboardingTemplateByID", ctx, "tmpl-001").Return(models.OnboardingTemplate{
		TemplateID: "tmpl-001",
		Name:       "Enterprise",
		Version:    1,
	}, nil)

	svc := NewOnboardingTemplateService(auth, repo)
	out, err := svc.GetOnboardingTemplateByID(ctx, actor, "tmpl-001")
	require.NoError(t, err)
	require.Equal(t, "tmpl-001", out.OnboardingTemplate.TemplateID)
}

func TestOnboardingTemplateService_UpdateOnboardingTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	baseInput := UpdateOnboardingTemplateInput{
		TemplateID: "tmpl-001",
	}

	renamed := "  Updated Template  "
	blankCategory := "   "
	expectedRenamed := "Updated Template"
	expectedGeneral := "general"

	cases := []struct {
		name string

		allow    bool
		allowErr error

		in UpdateOnboardingTemplateInput

		updateResult models.OnboardingTemplate
		updateErr    error

		wantErrIs    error
		expectUpdate bool
		expected     data_access.UpdateOnboardingTemplateParams
	}{
		{
			name:         "forbidden when user not allowed",
			allow:        false,
			in:           UpdateOnboardingTemplateInput{TemplateID: baseInput.TemplateID, Name: &renamed},
			wantErrIs:    models.ErrForbidden,
			expected:     data_access.UpdateOnboardingTemplateParams{},
			updateErr:    nil,
			expectUpdate: false,
		},
		{
			name:         "validation fails for blank template id",
			allow:        true,
			in:           UpdateOnboardingTemplateInput{TemplateID: "   ", Name: &renamed},
			wantErrIs:    models.ErrValidation,
			expectUpdate: false,
		},
		{
			name:         "validation fails when no fields provided",
			allow:        true,
			in:           baseInput,
			wantErrIs:    models.ErrValidation,
			expectUpdate: false,
		},
		{
			name:         "validation fails for blank name",
			allow:        true,
			in:           UpdateOnboardingTemplateInput{TemplateID: baseInput.TemplateID, Name: &blankCategory},
			wantErrIs:    models.ErrValidation,
			expectUpdate: false,
		},
		{
			name:         "permission check error bubbles up",
			allowErr:     assert.AnError,
			in:           UpdateOnboardingTemplateInput{TemplateID: baseInput.TemplateID, Name: &renamed},
			wantErrIs:    assert.AnError,
			expectUpdate: false,
		},
		{
			name:         "repo conflict bubbles up",
			allow:        true,
			in:           UpdateOnboardingTemplateInput{TemplateID: baseInput.TemplateID, Name: &renamed},
			updateErr:    models.ErrConflict,
			wantErrIs:    models.ErrConflict,
			expectUpdate: true,
			expected: data_access.UpdateOnboardingTemplateParams{
				TemplateID: "tmpl-001",
				Name:       &expectedRenamed,
			},
		},
		{
			name:         "update succeeds with trimmed metadata",
			allow:        true,
			in:           UpdateOnboardingTemplateInput{TemplateID: baseInput.TemplateID, Name: &renamed, Category: &blankCategory},
			updateResult: models.OnboardingTemplate{TemplateID: "tmpl-001", Name: expectedRenamed, Category: expectedGeneral, Version: 1},
			expectUpdate: true,
			expected: data_access.UpdateOnboardingTemplateParams{
				TemplateID: "tmpl-001",
				Name:       &expectedRenamed,
				Category:   &expectedGeneral,
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			auth := new(MockOnboardingTemplateAuthorizer)
			repo := new(MockOnboardingTemplateRepository)

			if tc.allowErr != nil {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(false, tc.allowErr)
			} else {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectUpdate {
				repo.
					On("UpdateOnboardingTemplate", ctx, tc.expected).
					Return(tc.updateResult, tc.updateErr)
			}

			svc := NewOnboardingTemplateService(auth, repo)
			out, err := svc.UpdateOnboardingTemplate(ctx, actor, tc.in)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
				require.Equal(t, tc.updateResult.TemplateID, out.OnboardingTemplate.TemplateID)
				require.Equal(t, tc.updateResult.Name, out.OnboardingTemplate.Name)
				require.Equal(t, tc.updateResult.Category, out.OnboardingTemplate.Category)
			}

			if tc.expectUpdate {
				repo.AssertCalled(t, "UpdateOnboardingTemplate", ctx, tc.expected)
			} else {
				repo.AssertNotCalled(t, "UpdateOnboardingTemplate")
			}
		})
	}
}

func TestOnboardingTemplateService_PublishOnboardingTemplate(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	cases := []struct {
		name string

		allow    bool
		allowErr error

		templateID   string
		template     models.OnboardingTemplate
		getErr       error
		publishErr   error
		wantIssueLen int

		wantErrIs     error
		expectGet     bool
		expectPublish bool
	}{
		{
			name:          "forbidden when user not allowed",
			allow:         false,
			templateID:    "tmpl-001",
			wantErrIs:     models.ErrForbidden,
			expectGet:     false,
			expectPublish: false,
		},
		{
			name:          "validation fails for blank template id",
			allow:         true,
			templateID:    "   ",
			wantErrIs:     models.ErrValidation,
			expectGet:     false,
			expectPublish: false,
		},
		{
			name:          "template not found bubbles up",
			allow:         true,
			templateID:    "missing-tmpl",
			getErr:        models.ErrNotFound,
			wantErrIs:     models.ErrNotFound,
			expectGet:     true,
			expectPublish: false,
		},
		{
			name:       "empty template publish rejected",
			allow:      true,
			templateID: "tmpl-001",
			template: models.OnboardingTemplate{
				TemplateID: "tmpl-001",
				Name:       "Template A",
				Phases:     []models.OnboardingTemplatePhase{},
			},
			wantErrIs:     models.ErrValidation,
			wantIssueLen:  1,
			expectGet:     true,
			expectPublish: false,
		},
		{
			name:       "phase without steps publish rejected",
			allow:      true,
			templateID: "tmpl-001",
			template: models.OnboardingTemplate{
				TemplateID: "tmpl-001",
				Name:       "Template A",
				Phases: []models.OnboardingTemplatePhase{{
					PhaseTemplateID: "phase-1",
					PhaseOrder:      1,
					Name:            "Phase 1",
					Tasks:           []models.OnboardingTemplateStep{},
				}},
			},
			wantErrIs:     models.ErrValidation,
			wantIssueLen:  1,
			expectGet:     true,
			expectPublish: false,
		},
		{
			name:       "invalid order publish rejected",
			allow:      true,
			templateID: "tmpl-001",
			template: models.OnboardingTemplate{
				TemplateID: "tmpl-001",
				Name:       "Template A",
				Phases: []models.OnboardingTemplatePhase{
					{
						PhaseTemplateID: "phase-1",
						PhaseOrder:      2,
						Name:            "Phase 1",
						Tasks: []models.OnboardingTemplateStep{{
							StepTemplateID: "step-1",
							StepOrder:      1,
							Name:           "Step 1",
						}},
					},
					{
						PhaseTemplateID: "phase-2",
						PhaseOrder:      2,
						Name:            "Phase 2",
						Tasks: []models.OnboardingTemplateStep{
							{StepTemplateID: "step-2", StepOrder: 1, Name: "Step 1"},
							{StepTemplateID: "step-3", StepOrder: 3, Name: "Step 2"},
						},
					},
				},
			},
			wantErrIs:     models.ErrValidation,
			wantIssueLen:  2,
			expectGet:     true,
			expectPublish: false,
		},
		{
			name:          "publish succeeds",
			allow:         true,
			templateID:    "tmpl-001",
			template:      validPublishTemplate("tmpl-001"),
			expectGet:     true,
			expectPublish: true,
		},
		{
			name:          "permission check error bubbles up",
			allowErr:      assert.AnError,
			templateID:    "tmpl-001",
			wantErrIs:     assert.AnError,
			expectGet:     false,
			expectPublish: false,
		},
		{
			name:          "publish error bubbles up after validation",
			allow:         true,
			templateID:    "tmpl-001",
			template:      validPublishTemplate("tmpl-001"),
			publishErr:    assert.AnError,
			wantErrIs:     assert.AnError,
			expectGet:     true,
			expectPublish: true,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			auth := new(MockOnboardingTemplateAuthorizer)
			repo := new(MockOnboardingTemplateRepository)

			if tc.allowErr != nil {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(false, tc.allowErr)
			} else {
				auth.On("CanManageOnboardingTemplates", ctx, actor).Return(tc.allow, nil)
			}

			if tc.expectGet {
				repo.
					On("GetOnboardingTemplateByID", ctx, strings.TrimSpace(tc.templateID)).
					Return(tc.template, tc.getErr)
			}

			if tc.expectPublish {
				repo.
					On("PublishOnboardingTemplate", ctx, strings.TrimSpace(tc.templateID)).
					Return(models.OnboardingTemplate{TemplateID: "tmpl-001", Status: "published"}, tc.publishErr)
			}

			svc := NewOnboardingTemplateService(auth, repo)
			out, err := svc.PublishOnboardingTemplate(ctx, actor, tc.templateID)

			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
				if tc.wantIssueLen > 0 {
					var validationErr TemplatePublishValidationError
					require.ErrorAs(t, err, &validationErr)
					require.Len(t, validationErr.Issues, tc.wantIssueLen)
				}
			} else {
				require.NoError(t, err)
				require.Equal(t, "published", out.OnboardingTemplate.Status)
			}

			if tc.expectGet {
				repo.AssertCalled(t, "GetOnboardingTemplateByID", ctx, strings.TrimSpace(tc.templateID))
			} else {
				repo.AssertNotCalled(t, "GetOnboardingTemplateByID")
			}

			if tc.expectPublish {
				repo.AssertCalled(t, "PublishOnboardingTemplate", ctx, strings.TrimSpace(tc.templateID))
			} else {
				repo.AssertNotCalled(t, "PublishOnboardingTemplate")
			}
		})
	}
}

func validPublishTemplate(templateID string) models.OnboardingTemplate {
	return models.OnboardingTemplate{
		TemplateID: templateID,
		Name:       "Template A",
		Phases: []models.OnboardingTemplatePhase{{
			PhaseTemplateID: "phase-1",
			PhaseOrder:      1,
			Name:            "Phase 1",
			Tasks: []models.OnboardingTemplateStep{{
				StepTemplateID: "step-1",
				StepOrder:      1,
				Name:           "Step 1",
			}},
		}},
	}
}
