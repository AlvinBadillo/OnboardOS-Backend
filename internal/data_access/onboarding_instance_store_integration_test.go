//go:build integration

package data_access

import (
	"context"
	"fmt"
	"testing"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

func TestCanManageOnboardingAndInstanceStores_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	onboardingStore := NewOnboardingInstanceStore(pool)
	phaseStore := NewPhaseInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)

	type checker struct {
		name string
		fn   func(context.Context, string) (bool, error)
	}

	checkers := []checker{
		{name: "onboarding instance", fn: onboardingStore.CanManageOnboardingInstances},
		{name: "phase instance", fn: phaseStore.CanManagePhaseInstances},
		{name: "step instance", fn: stepStore.CanManageStepInstances},
	}

	allowedRoles := []string{"medido_admin", "client_admin", "medido_onboarding_manager"}
	for _, ch := range checkers {
		ch := ch
		t.Run(ch.name, func(t *testing.T) {
			for _, role := range allowedRoles {
				role := role
				t.Run("allowed_"+role, func(t *testing.T) {
					userID := insertIntegrationUser(t, ctx, pool, "allowed-"+role)
					assignRoleToUser(t, ctx, pool, userID, role)

					ok, err := ch.fn(ctx, userID)
					require.NoError(t, err)
					require.True(t, ok)
				})
			}

			t.Run("denied_client_member", func(t *testing.T) {
				userID := insertIntegrationUser(t, ctx, pool, "client_member")
				assignRoleToUser(t, ctx, pool, userID, "client_member")

				ok, err := ch.fn(ctx, userID)
				require.NoError(t, err)
				require.False(t, ok)
			})

			t.Run("denied_no_roles", func(t *testing.T) {
				userID := insertIntegrationUser(t, ctx, pool, "no-role")

				ok, err := ch.fn(ctx, userID)
				require.NoError(t, err)
				require.False(t, ok)
			})
		})
	}
}

func TestOnboardingInstanceStore_GetInstance_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Get Instance Integration",
		Version: 1,
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Phase One",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Step One",
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	created, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)

	got, err := instanceStore.GetInstance(ctx, "", created.InstanceID)
	require.NoError(t, err)
	require.Equal(t, created.InstanceID, got.InstanceID)
	require.Equal(t, clientID, got.ClientID)
	require.Equal(t, tpl.TemplateID, got.TemplateID)
	require.Equal(t, "active", got.Status)
	require.False(t, got.StartDate.IsZero())

	_, err = instanceStore.GetInstance(ctx, "", "00000000-0000-0000-0000-000000000000")
	require.Error(t, err)
}

func TestOnboardingInstanceStore_CreateFromTemplate_ValidationRollback_Integration(t *testing.T) {
	t.Run("no phases returns validation and rolls back", func(t *testing.T) {
		ctx := context.Background()
		pool := integrationPool(t).Pool
		store := NewOnboardingInstanceStore(pool)

		templateID := insertBareTemplate(t, ctx, pool, "No Phases Template")
		clientID := insertIntegrationClient(t, ctx, pool)

		_, err := store.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
			ClientID:       clientID,
			TemplateID:     templateID,
			Status:         "active",
			StartDate:      time.Now(),
			Responsibility: "client",
		})
		require.ErrorIs(t, err, models.ErrValidation)
		require.Equal(t, 0, countOnboardingInstances(t, ctx, pool))
	})

	t.Run("phase without steps returns validation and rolls back", func(t *testing.T) {
		ctx := context.Background()
		pool := integrationPool(t).Pool
		store := NewOnboardingInstanceStore(pool)

		templateID := insertBareTemplate(t, ctx, pool, "No Steps Template")
		insertPhaseTemplateWithoutSteps(t, ctx, pool, templateID, "Lonely Phase")
		clientID := insertIntegrationClient(t, ctx, pool)

		_, err := store.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
			ClientID:       clientID,
			TemplateID:     templateID,
			Status:         "active",
			StartDate:      time.Now(),
			Responsibility: "client",
		})
		require.ErrorIs(t, err, models.ErrValidation)
		require.Equal(t, 0, countOnboardingInstances(t, ctx, pool))
	})
}

func TestOnboardingInstanceStore_CreateFromTemplate_ActiveStartsFirstPhaseInProgress_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Active First Phase Integration",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Step One", IsMandatory: true}}},
			{Name: "Phase Two", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Step Two", IsMandatory: true}}},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	created, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, created.Phases, 2)
	require.Equal(t, "in_progress", created.Phases[0].Status)
	require.Equal(t, "not_started", created.Phases[1].Status)
}

func TestOnboardingInstanceStore_CreateFromTemplate_NotStartedKeepsAllPhasesNotStarted_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Not Started Phase Integration",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Step One", IsMandatory: true}}},
			{Name: "Phase Two", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Step Two", IsMandatory: true}}},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	created, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "not_started",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, created.Phases, 2)
	require.Equal(t, "not_started", created.Phases[0].Status)
	require.Equal(t, "not_started", created.Phases[1].Status)
}

func TestOnboardingInstanceStore_CreateFromTemplate_WritesCreationAudit_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Creation Audit Integration",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Phase One",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Step One",
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	actorUserID := insertIntegrationUser(t, ctx, pool, "assignment-audit")
	assignRoleToUser(t, ctx, pool, actorUserID, "medido_admin")

	created, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:         clientID,
		TemplateID:       tpl.TemplateID,
		Status:           "active",
		StartDate:        time.Now(),
		Responsibility:   "client",
		AssignedByUserID: actorUserID,
		OverrideUsed:     false,
	})
	require.NoError(t, err)

	audits := listOnboardingAssignmentAuditsForInstance(t, ctx, pool, created.InstanceID)
	require.Len(t, audits, 1)
	require.Equal(t, "onboarding_created", audits[0].Action)
	require.False(t, audits[0].OverrideUsed)
	require.Equal(t, "", audits[0].OverrideReason)
	require.Nil(t, audits[0].ReplacedInstanceID)
}

func TestOnboardingInstanceStore_CreateFromTemplate_OverrideAuditIncludesReasonAndOldHandling_Integration(t *testing.T) {
	for _, originalStatus := range []string{"active", "not_started"} {
		originalStatus := originalStatus
		t.Run(originalStatus, func(t *testing.T) {
			ctx := context.Background()
			pool := integrationPool(t).Pool

			templateStore := NewOnboardingTemplateStore(pool)
			instanceStore := NewOnboardingInstanceStore(pool)

			tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
				Name:    fmt.Sprintf("Override Audit Integration %s", originalStatus),
				Version: 1,
				Status:  "published",
				Phases: []CreateOnboardingTemplatePhaseParams{{
					Name: "Phase One",
					Tasks: []CreateOnboardingTemplateTaskParams{{
						Name:        "Step One",
						IsMandatory: true,
					}},
				}},
			})
			require.NoError(t, err)

			clientID := insertIntegrationClient(t, ctx, pool)
			actorUserID := insertIntegrationUser(t, ctx, pool, "override-audit-"+originalStatus)
			assignRoleToUser(t, ctx, pool, actorUserID, "medido_admin")

			original, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
				ClientID:         clientID,
				TemplateID:       tpl.TemplateID,
				Status:           originalStatus,
				StartDate:        time.Now(),
				Responsibility:   "client",
				AssignedByUserID: actorUserID,
			})
			require.NoError(t, err)

			reason := "customer contract reset"
			replacement, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
				ClientID:         clientID,
				TemplateID:       tpl.TemplateID,
				Status:           "active",
				StartDate:        time.Now(),
				Responsibility:   "client",
				AssignedByUserID: actorUserID,
				OverrideUsed:     true,
				OverrideReason:   reason,
			})
			require.NoError(t, err)
			require.NotEqual(t, original.InstanceID, replacement.InstanceID)

			var gotOriginalStatus string
			require.NoError(t, pool.QueryRow(ctx, `SELECT status::text FROM onboarding_instance WHERE instance_id = $1::uuid`, original.InstanceID).Scan(&gotOriginalStatus))
			require.Equal(t, "cancelled", gotOriginalStatus)

			createdAudits := listOnboardingAssignmentAuditsForInstance(t, ctx, pool, replacement.InstanceID)
			require.Len(t, createdAudits, 1)
			require.Equal(t, "onboarding_created", createdAudits[0].Action)
			require.True(t, createdAudits[0].OverrideUsed)
			require.Equal(t, reason, createdAudits[0].OverrideReason)

			originalAudits := listOnboardingAssignmentAuditsForInstance(t, ctx, pool, original.InstanceID)
			require.Len(t, originalAudits, 2)
			latest := originalAudits[1]
			require.Equal(t, "onboarding_override_cancelled", latest.Action)
			require.True(t, latest.OverrideUsed)
			require.Equal(t, reason, latest.OverrideReason)
			require.NotNil(t, latest.ReplacedInstanceID)
			require.Equal(t, replacement.InstanceID, *latest.ReplacedInstanceID)
		})
	}
}

func TestOnboardingInstanceStore_CancelActiveOnboardingForClient_CancelsAllLiveStatuses_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Cancel Live Onboarding Integration",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{{
			Name: "Phase One",
			Tasks: []CreateOnboardingTemplateTaskParams{{
				Name:        "Step One",
				IsMandatory: true,
			}},
		}},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	active, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	notStarted, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "not_started",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)

	hasLive, err := instanceStore.HasActiveOnboarding(ctx, clientID)
	require.NoError(t, err)
	require.True(t, hasLive)

	require.NoError(t, instanceStore.CancelActiveOnboardingForClient(ctx, clientID))

	statuses := map[string]string{}
	rows, err := pool.Query(ctx, `SELECT instance_id::text, status::text FROM onboarding_instance WHERE instance_id IN ($1::uuid, $2::uuid)`, active.InstanceID, notStarted.InstanceID)
	require.NoError(t, err)
	defer rows.Close()
	for rows.Next() {
		var instanceID string
		var status string
		require.NoError(t, rows.Scan(&instanceID, &status))
		statuses[instanceID] = status
	}
	require.NoError(t, rows.Err())
	require.Equal(t, "cancelled", statuses[active.InstanceID])
	require.Equal(t, "cancelled", statuses[notStarted.InstanceID])

	hasLive, err = instanceStore.HasActiveOnboarding(ctx, clientID)
	require.NoError(t, err)
	require.False(t, hasLive)
}

func TestStepInstanceStore_AssignStepOwner_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Assign Owner Integration",
		Version: 1,
		Phases:  []CreateOnboardingTemplatePhaseParams{{Name: "Phase One", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Step One", IsMandatory: true}}}},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, inst.Phases, 1)
	require.Len(t, inst.Phases[0].Steps, 1)

	stepInstanceID := inst.Phases[0].Steps[0].StepInstanceID
	actorUserID := insertIntegrationUser(t, ctx, pool, "actor")
	adminActorID := insertIntegrationUser(t, ctx, pool, "admin-actor")
	ownerOneID := insertIntegrationUser(t, ctx, pool, "owner-one")
	ownerTwoID := insertIntegrationUser(t, ctx, pool, "owner-two")
	ownerClientMemberID := insertIntegrationUser(t, ctx, pool, "owner-client-member")
	otherClientMemberID := insertIntegrationUser(t, ctx, pool, "owner-other-client-member")
	unlinkedInternalID := insertIntegrationUser(t, ctx, pool, "owner-unlinked-internal")
	ownerNoRoleID := insertIntegrationUser(t, ctx, pool, "owner-no-role")
	var otherClientID string
	err = pool.QueryRow(ctx, `
INSERT INTO client (
  name,
  business_email,
  primary_contact_name,
  primary_contact_email,
  phone_number,
  country_region,
  status
)
VALUES (
  'Other Integration Client ' || gen_random_uuid()::text,
  gen_random_uuid()::text || '@example.com',
  'Other Contact',
  gen_random_uuid()::text || '@example.com',
  '+1 787 555 1313',
  'PR',
  'draft'
)
RETURNING client_id::text;
`).Scan(&otherClientID)
	require.NoError(t, err)
	assignRoleToUser(t, ctx, pool, actorUserID, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, adminActorID, "medido_admin")
	assignRoleToUser(t, ctx, pool, ownerOneID, "client_admin")
	assignRoleToUser(t, ctx, pool, ownerTwoID, "client_member")
	assignRoleToUser(t, ctx, pool, ownerClientMemberID, "client_member")
	assignRoleToUser(t, ctx, pool, otherClientMemberID, "client_member")
	assignRoleToUser(t, ctx, pool, unlinkedInternalID, "medido_onboarding_manager")
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, ownerOneID, clientID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, ownerTwoID, clientID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, ownerClientMemberID, clientID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE app_user SET client_id = $2::uuid WHERE user_id = $1::uuid`, otherClientMemberID, otherClientID)
	require.NoError(t, err)

	assignable, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, ownerOneID, actorUserID)
	require.NoError(t, err)
	require.True(t, assignable)

	assignableClientMember, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, ownerClientMemberID, actorUserID)
	require.NoError(t, err)
	require.True(t, assignableClientMember)

	assignableOtherClientMember, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, otherClientMemberID, actorUserID)
	require.NoError(t, err)
	require.False(t, assignableOtherClientMember)

	assignableUnlinkedInternal, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, unlinkedInternalID, actorUserID)
	require.NoError(t, err)
	require.True(t, assignableUnlinkedInternal)

	assignableSelf, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, actorUserID, actorUserID)
	require.NoError(t, err)
	require.True(t, assignableSelf)

	assignableUnlinkedInternalForAdmin, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, unlinkedInternalID, adminActorID)
	require.NoError(t, err)
	require.True(t, assignableUnlinkedInternalForAdmin)

	assignableNoRole, err := stepStore.IsAssignableStepOwner(ctx, stepInstanceID, ownerNoRoleID, actorUserID)
	require.NoError(t, err)
	require.False(t, assignableNoRole)

	reason := "initial assignment"
	updated, err := stepStore.AssignStepOwner(ctx, AssignStepOwnerParams{
		StepInstanceID:  stepInstanceID,
		NewOwnerUserID:  ownerOneID,
		ChangedByUserID: actorUserID,
		Reason:          &reason,
	})
	require.NoError(t, err)
	require.NotNil(t, updated.OwnerUserID)
	require.Equal(t, ownerOneID, *updated.OwnerUserID)

	reassigned, err := stepStore.AssignStepOwner(ctx, AssignStepOwnerParams{
		StepInstanceID:  stepInstanceID,
		NewOwnerUserID:  ownerTwoID,
		ChangedByUserID: actorUserID,
		Reason:          nil,
	})
	require.NoError(t, err)
	require.NotNil(t, reassigned.OwnerUserID)
	require.Equal(t, ownerTwoID, *reassigned.OwnerUserID)

	audits := listStepOwnerAudits(t, ctx, pool, stepInstanceID)
	require.Len(t, audits, 2)
	require.Nil(t, audits[0].PreviousOwner)
	require.Equal(t, ownerOneID, audits[0].NewOwner)
	require.Equal(t, "initial assignment", audits[0].Reason)
	require.NotNil(t, audits[1].PreviousOwner)
	require.Equal(t, ownerOneID, *audits[1].PreviousOwner)
	require.Equal(t, ownerTwoID, audits[1].NewOwner)
	require.Equal(t, "", audits[1].Reason)
}

func TestPhaseInstanceStore_ClientPhaseLifecycle_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	phaseStore := NewPhaseInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Client Phase Lifecycle",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{Name: "Phase A", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Task A", IsMandatory: true}}},
			{Name: "Phase B", Tasks: []CreateOnboardingTemplateTaskParams{{Name: "Task B", IsMandatory: true}}},
		},
	})
	require.NoError(t, err)

	clientID := insertIntegrationClient(t, ctx, pool)
	inst, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	require.Len(t, inst.Phases, 2)

	actor := insertIntegrationUser(t, ctx, pool, "phase-actor")
	assignRoleToUser(t, ctx, pool, actor, "medido_onboarding_manager")

	description := "client-specific requirement"
	custom, err := phaseStore.CreateClientPhase(ctx, CreateClientPhaseParams{
		InstanceID:       inst.InstanceID,
		Name:             "Custom Middle",
		Description:      &description,
		SequencePosition: 2,
		ChangedByUserID:  actor,
	})
	require.NoError(t, err)
	require.Equal(t, 2, custom.PhaseOrder)
	require.True(t, custom.IsClientSpecific)

	phases := listActivePhasesForInstance(t, ctx, pool, inst.InstanceID)
	require.Len(t, phases, 3)
	require.Equal(t, "Phase A", phases[0].name)
	require.Equal(t, 1, phases[0].order)
	require.Equal(t, "Custom Middle", phases[1].name)
	require.Equal(t, 2, phases[1].order)
	require.Equal(t, "Phase B", phases[2].name)
	require.Equal(t, 3, phases[2].order)

	templatePhaseCount := countTemplatePhases(t, ctx, pool, tpl.TemplateID)
	require.Equal(t, 2, templatePhaseCount)

	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='completed' WHERE phase_instance_id = $1::uuid`, custom.PhaseInstanceID)
	require.NoError(t, err)
	err = phaseStore.DeleteClientPhase(ctx, DeleteClientPhaseParams{
		PhaseInstanceID: custom.PhaseInstanceID,
		ChangedByUserID: actor,
	})
	require.ErrorIs(t, err, models.ErrConflict)

	_, err = pool.Exec(ctx, `UPDATE phase_instance SET status='not_started' WHERE phase_instance_id = $1::uuid`, custom.PhaseInstanceID)
	require.NoError(t, err)
	reason := "cleanup"
	err = phaseStore.DeleteClientPhase(ctx, DeleteClientPhaseParams{
		PhaseInstanceID: custom.PhaseInstanceID,
		ChangedByUserID: actor,
		Reason:          &reason,
	})
	require.NoError(t, err)

	phases = listActivePhasesForInstance(t, ctx, pool, inst.InstanceID)
	require.Len(t, phases, 2)
	require.Equal(t, "Phase A", phases[0].name)
	require.Equal(t, 1, phases[0].order)
	require.Equal(t, "Phase B", phases[1].name)
	require.Equal(t, 2, phases[1].order)

	require.Equal(t, 1, countPhaseAuditActions(t, ctx, pool, custom.PhaseInstanceID, "deleted"))
}

func insertIntegrationUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, suffix string) string {
	t.Helper()
	const q = `
INSERT INTO app_user (name, email)
VALUES ($1, $2)
RETURNING user_id::text;
`

	email := fmt.Sprintf("user-%s-%d@example.com", suffix, time.Now().UnixNano())
	var userID string
	err := pool.QueryRow(ctx, q, "Integration User "+suffix, email).Scan(&userID)
	require.NoError(t, err)
	return userID
}

func assignRoleToUser(t *testing.T, ctx context.Context, pool *pgxpool.Pool, userID, roleName string) {
	t.Helper()
	const q = `
INSERT INTO user_role (user_id, role_id)
SELECT $1::uuid, role_id
FROM role
WHERE name = $2;
`

	ct, err := pool.Exec(ctx, q, userID, roleName)
	require.NoError(t, err)
	require.Equal(t, int64(1), ct.RowsAffected())
}

func insertBareTemplate(t *testing.T, ctx context.Context, pool *pgxpool.Pool, name string) string {
	t.Helper()
	const q = `
INSERT INTO onboarding_template (name, version)
VALUES ($1, 1)
RETURNING template_id::text;
`

	var templateID string
	err := pool.QueryRow(ctx, q, fmt.Sprintf("%s-%d", name, time.Now().UnixNano())).Scan(&templateID)
	require.NoError(t, err)
	return templateID
}

func insertPhaseTemplateWithoutSteps(t *testing.T, ctx context.Context, pool *pgxpool.Pool, templateID, phaseName string) string {
	t.Helper()
	const q = `
WITH pd AS (
  INSERT INTO phase_definition (name)
  VALUES ($2)
  RETURNING phase_definition_id
)
INSERT INTO template_phase (template_id, phase_definition_id, phase_order)
SELECT $1::uuid, phase_definition_id, 1
FROM pd
RETURNING template_phase_id::text;
`

	var phaseTemplateID string
	err := pool.QueryRow(ctx, q, templateID, phaseName).Scan(&phaseTemplateID)
	require.NoError(t, err)
	return phaseTemplateID
}

func countOnboardingInstances(t *testing.T, ctx context.Context, pool *pgxpool.Pool) int {
	t.Helper()
	const q = `SELECT count(*) FROM onboarding_instance;`

	var c int
	err := pool.QueryRow(ctx, q).Scan(&c)
	require.NoError(t, err)
	return c
}

type stepOwnerAudit struct {
	PreviousOwner *string
	NewOwner      string
	Reason        string
}

type onboardingAssignmentAudit struct {
	Action             string
	OverrideUsed       bool
	OverrideReason     string
	ReplacedInstanceID *string
}

func listOnboardingAssignmentAuditsForInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, instanceID string) []onboardingAssignmentAudit {
	t.Helper()
	const q = `
SELECT action, override_used, coalesce(override_reason, ''), replaced_instance_id::text
FROM onboarding_template_assignment_audit
WHERE instance_id = $1::uuid
ORDER BY assigned_at ASC, assignment_audit_id ASC;
`

	rows, err := pool.Query(ctx, q, instanceID)
	require.NoError(t, err)
	defer rows.Close()

	out := []onboardingAssignmentAudit{}
	for rows.Next() {
		var item onboardingAssignmentAudit
		require.NoError(t, rows.Scan(&item.Action, &item.OverrideUsed, &item.OverrideReason, &item.ReplacedInstanceID))
		out = append(out, item)
	}
	require.NoError(t, rows.Err())
	return out
}

func listStepOwnerAudits(t *testing.T, ctx context.Context, pool *pgxpool.Pool, stepInstanceID string) []stepOwnerAudit {
	t.Helper()
	const q = `
SELECT previous_owner_user_id::text, new_owner_user_id::text, coalesce(reason, '')
FROM step_owner_assignment_audit
WHERE step_instance_id = $1::uuid
ORDER BY changed_at ASC, audit_id ASC;
`

	rows, err := pool.Query(ctx, q, stepInstanceID)
	require.NoError(t, err)
	defer rows.Close()

	out := []stepOwnerAudit{}
	for rows.Next() {
		var item stepOwnerAudit
		require.NoError(t, rows.Scan(&item.PreviousOwner, &item.NewOwner, &item.Reason))
		out = append(out, item)
	}
	require.NoError(t, rows.Err())
	return out
}

type phaseRow struct {
	name  string
	order int
}

func listActivePhasesForInstance(t *testing.T, ctx context.Context, pool *pgxpool.Pool, instanceID string) []phaseRow {
	t.Helper()
	const q = `
SELECT name, phase_order
FROM phase_instance
WHERE instance_id = $1::uuid
  AND deleted_at IS NULL
ORDER BY phase_order ASC;
`
	rows, err := pool.Query(ctx, q, instanceID)
	require.NoError(t, err)
	defer rows.Close()

	out := []phaseRow{}
	for rows.Next() {
		var p phaseRow
		require.NoError(t, rows.Scan(&p.name, &p.order))
		out = append(out, p)
	}
	require.NoError(t, rows.Err())
	return out
}

func countTemplatePhases(t *testing.T, ctx context.Context, pool *pgxpool.Pool, templateID string) int {
	t.Helper()
	const q = `SELECT count(*) FROM template_phase WHERE template_id = $1::uuid;`
	var c int
	require.NoError(t, pool.QueryRow(ctx, q, templateID).Scan(&c))
	return c
}

func countPhaseAuditActions(t *testing.T, ctx context.Context, pool *pgxpool.Pool, phaseInstanceID string, action string) int {
	t.Helper()
	const q = `
SELECT count(*)
FROM phase_instance_audit
WHERE phase_instance_id = $1::uuid
  AND action = $2;
`
	var c int
	require.NoError(t, pool.QueryRow(ctx, q, phaseInstanceID, action).Scan(&c))
	return c
}
