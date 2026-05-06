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

func TestClientStore_UpdateClient_ReturnsScopedDetailsWithActorContext_Integration(t *testing.T) {
	ctx := context.Background()
	pool := integrationPool(t).Pool
	store := NewClientStore(pool)

	assignedManagerID := insertIntegrationUser(t, ctx, pool, "client-update-owner")
	assignRoleToUser(t, ctx, pool, assignedManagerID, "medido_onboarding_manager")
	otherManagerID := insertIntegrationUser(t, ctx, pool, "client-update-other")
	assignRoleToUser(t, ctx, pool, otherManagerID, "medido_onboarding_manager")

	clientID := insertScopedUpdateClient(t, ctx, pool, assignedManagerID)

	_, err := store.GetClientByID(ctx, otherManagerID, clientID)
	require.ErrorIs(t, err, models.ErrNotFound)

	_, err = store.UpdateClient(ctx, otherManagerID, UpdateClientParams{
		ClientID:            clientID,
		Name:                "Scoped Update Client Patched",
		BusinessEmail:       fmt.Sprintf("scoped-update-patched-%d@example.com", time.Now().UnixNano()),
		PrimaryContactName:  "Primary Contact",
		PrimaryContactEmail: "primary@example.com",
		PhoneNumber:         "+1 787 555 1212",
		CountryRegion:       "PR",
		Status:              "active",
	})
	require.ErrorIs(t, err, models.ErrNotFound)

	_, err = store.GetClientByID(ctx, otherManagerID, clientID)
	require.ErrorIs(t, err, models.ErrNotFound)
}

func insertScopedUpdateClient(t *testing.T, ctx context.Context, pool *pgxpool.Pool, managerUserID string) string {
	t.Helper()

	const q = `
INSERT INTO client (
  name,
  business_email,
  primary_contact_name,
  primary_contact_email,
  phone_number,
  country_region,
  status,
  onboarding_manager_user_id
)
VALUES (
  'Scoped Update Client',
  $1,
  'Primary Contact',
  'primary@example.com',
  '+1 787 555 1212',
  'PR',
  'draft',
  $2::uuid
)
RETURNING client_id::text;
`
	var clientID string
	err := pool.QueryRow(ctx, q, fmt.Sprintf("scoped-update-%d@example.com", time.Now().UnixNano()), managerUserID).Scan(&clientID)
	require.NoError(t, err)
	return clientID
}
