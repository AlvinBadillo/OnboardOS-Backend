//go:build integration

package data_access

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/require"
)

type runtimeScopeFixture struct {
	pool               *pgxpool.Pool
	adminUserID        string
	clientMemberUserID string
	assignedManagerID  string
	otherManagerID     string
	clientAInstanceID  string
	clientAPhaseID     string
	clientAStepID      string
	clientABlockerID   string
	clientBInstanceID  string
	clientBPhaseID     string
	clientBStepID      string
	clientBBlockerID   string
}

func setupRuntimeScopeFixture(t *testing.T) runtimeScopeFixture {
	t.Helper()
	ctx := context.Background()
	pool := integrationPool(t).Pool

	adminUserID := insertIntegrationUser(t, ctx, pool, "runtime-admin")
	assignedManagerID := insertIntegrationUser(t, ctx, pool, "runtime-manager-a")
	otherManagerID := insertIntegrationUser(t, ctx, pool, "runtime-manager-b")
	clientMemberUserID := insertIntegrationUser(t, ctx, pool, "runtime-client-member")
	assignRoleToUser(t, ctx, pool, adminUserID, "medido_admin")
	assignRoleToUser(t, ctx, pool, assignedManagerID, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, otherManagerID, "medido_onboarding_manager")
	assignRoleToUser(t, ctx, pool, clientMemberUserID, "client_member")

	templateStore := NewOnboardingTemplateStore(pool)
	instanceStore := NewOnboardingInstanceStore(pool)
	stepStore := NewStepInstanceStore(pool)

	tpl, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    "Runtime Scope Fixture",
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Phase 1",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Step 1", IsMandatory: true},
				},
			},
		},
	})
	require.NoError(t, err)

	clientA := insertRuntimeScopeClient(t, ctx, pool, "a")
	clientB := insertRuntimeScopeClient(t, ctx, pool, "b")
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientA, assignedManagerID)
	require.NoError(t, err)
	_, err = pool.Exec(ctx, `UPDATE client SET onboarding_manager_user_id = $2::uuid WHERE client_id = $1::uuid`, clientB, otherManagerID)
	require.NoError(t, err)

	instA, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientA,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)
	instB, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientB,
		TemplateID:     tpl.TemplateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	require.NoError(t, err)

	blockerA, err := stepStore.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  instA.Phases[0].Steps[0].StepInstanceID,
		Title:           "A blocker",
		CreatedByUserID: adminUserID,
	})
	require.NoError(t, err)
	blockerB, err := stepStore.CreateStepBlocker(ctx, CreateStepBlockerParams{
		StepInstanceID:  instB.Phases[0].Steps[0].StepInstanceID,
		Title:           "B blocker",
		CreatedByUserID: adminUserID,
	})
	require.NoError(t, err)

	return runtimeScopeFixture{
		pool:               pool,
		adminUserID:        adminUserID,
		clientMemberUserID: clientMemberUserID,
		assignedManagerID:  assignedManagerID,
		otherManagerID:     otherManagerID,
		clientAInstanceID:  instA.InstanceID,
		clientAPhaseID:     instA.Phases[0].PhaseInstanceID,
		clientAStepID:      instA.Phases[0].Steps[0].StepInstanceID,
		clientABlockerID:   blockerA.BlockerID,
		clientBInstanceID:  instB.InstanceID,
		clientBPhaseID:     instB.Phases[0].PhaseInstanceID,
		clientBStepID:      instB.Phases[0].Steps[0].StepInstanceID,
		clientBBlockerID:   blockerB.BlockerID,
	}
}

func insertRuntimeScopeClient(t *testing.T, ctx context.Context, pool *pgxpool.Pool, suffix string) string {
	t.Helper()
	const q = `
INSERT INTO client (
  name,
  business_email,
  primary_contact_name,
  primary_contact_email,
  phone_number,
  country_region,
  status
)
VALUES ($1, $2, 'Primary Contact', $3, '+1 787 555 1212', 'PR', 'draft')
RETURNING client_id::text;
`
	nonce := time.Now().UnixNano()
	name := fmt.Sprintf("Runtime Scope Client %s %d", suffix, nonce)
	email := fmt.Sprintf("runtime-scope-%s-%d@example.com", suffix, nonce)
	primaryEmail := fmt.Sprintf("runtime-scope-primary-%s-%d@example.com", suffix, nonce)
	var clientID string
	err := pool.QueryRow(ctx, q, name, email, primaryEmail).Scan(&clientID)
	require.NoError(t, err)
	return clientID
}

func assertScopeAllowedForAllRuntimeTargets(t *testing.T, actorUserID string, f runtimeScopeFixture, expected bool) {
	t.Helper()
	ctx := context.Background()
	onboardingStore := NewOnboardingInstanceStore(f.pool)
	phaseStore := NewPhaseInstanceStore(f.pool)
	stepStore := NewStepInstanceStore(f.pool)

	ok, err := onboardingStore.CanMutateOnboardingInstanceRuntime(ctx, actorUserID, f.clientAInstanceID)
	require.NoError(t, err)
	require.Equal(t, expected, ok)

	ok, err = phaseStore.CanMutatePhaseInstanceRuntime(ctx, actorUserID, f.clientAPhaseID)
	require.NoError(t, err)
	require.Equal(t, expected, ok)

	ok, err = stepStore.CanMutateStepInstanceRuntime(ctx, actorUserID, f.clientAStepID)
	require.NoError(t, err)
	require.Equal(t, expected, ok)

	ok, err = stepStore.CanMutateStepBlockerRuntime(ctx, actorUserID, f.clientABlockerID)
	require.NoError(t, err)
	require.Equal(t, expected, ok)
}

func TestRuntimeScopeMutation_TargetResourceScoping_Integration(t *testing.T) {
	f := setupRuntimeScopeFixture(t)

	t.Run("allowed admin mutation", func(t *testing.T) {
		assertScopeAllowedForAllRuntimeTargets(t, f.adminUserID, f, true)
	})

	t.Run("allowed assigned medido_onboarding_manager mutation", func(t *testing.T) {
		assertScopeAllowedForAllRuntimeTargets(t, f.assignedManagerID, f, true)
	})

	t.Run("blocked cross-client medido_onboarding_manager mutation", func(t *testing.T) {
		ctx := context.Background()
		onboardingStore := NewOnboardingInstanceStore(f.pool)
		phaseStore := NewPhaseInstanceStore(f.pool)
		stepStore := NewStepInstanceStore(f.pool)

		ok, err := onboardingStore.CanMutateOnboardingInstanceRuntime(ctx, f.assignedManagerID, f.clientBInstanceID)
		require.NoError(t, err)
		require.False(t, ok)

		ok, err = phaseStore.CanMutatePhaseInstanceRuntime(ctx, f.assignedManagerID, f.clientBPhaseID)
		require.NoError(t, err)
		require.False(t, ok)

		ok, err = stepStore.CanMutateStepInstanceRuntime(ctx, f.assignedManagerID, f.clientBStepID)
		require.NoError(t, err)
		require.False(t, ok)

		ok, err = stepStore.CanMutateStepBlockerRuntime(ctx, f.assignedManagerID, f.clientBBlockerID)
		require.NoError(t, err)
		require.False(t, ok)
	})

	t.Run("blocked client_member mutation", func(t *testing.T) {
		assertScopeAllowedForAllRuntimeTargets(t, f.clientMemberUserID, f, false)
	})
}
