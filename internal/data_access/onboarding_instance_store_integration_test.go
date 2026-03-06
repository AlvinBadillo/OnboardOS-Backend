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

	allowedRoles := []string{"admin", "account_manager", "onboarding_manager"}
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

			t.Run("denied_viewer", func(t *testing.T) {
				userID := insertIntegrationUser(t, ctx, pool, "viewer")
				assignRoleToUser(t, ctx, pool, userID, "viewer")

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

	got, err := instanceStore.GetInstance(ctx, created.InstanceID)
	require.NoError(t, err)
	require.Equal(t, created.InstanceID, got.InstanceID)
	require.Equal(t, clientID, got.ClientID)
	require.Equal(t, tpl.TemplateID, got.TemplateID)
	require.Equal(t, "active", got.Status)
	require.False(t, got.StartDate.IsZero())

	_, err = instanceStore.GetInstance(ctx, "00000000-0000-0000-0000-000000000000")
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
INSERT INTO phase_template (template_id, phase_order, name)
VALUES ($1::uuid, 1, $2)
RETURNING phase_template_id::text;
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
