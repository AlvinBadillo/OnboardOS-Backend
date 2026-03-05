//go:build integration

package data_access

import (
	"context"
	"log"
	"os"
	"testing"

	integrationtest "onboarding-backend/testing/testkit/integration"
)

var integrationHarness *integrationtest.PostgresHarness

func TestMain(m *testing.M) {
	ctx := context.Background()

	h, err := integrationtest.StartPostgres(ctx)
	if err != nil {
		log.Printf("start integration postgres: %v", err)
		os.Exit(1)
	}
	integrationHarness = h

	code := m.Run()

	if err := integrationHarness.Close(context.Background()); err != nil {
		log.Printf("close integration postgres: %v", err)
	}

	os.Exit(code)
}

func integrationPool(t *testing.T) *integrationtest.PostgresHarness {
	t.Helper()
	if integrationHarness == nil {
		t.Fatal("integration harness is not initialized")
	}
	if err := integrationHarness.ResetSchema(context.Background()); err != nil {
		t.Fatalf("reset integration schema: %v", err)
	}
	return integrationHarness
}
