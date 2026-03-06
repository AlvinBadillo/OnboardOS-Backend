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
	keepDB := os.Getenv("KEEP_TEST_DB") == "1"

	// Prevent Testcontainers' reaper from auto-removing the container when debugging.
	if keepDB {
		if err := os.Setenv("TESTCONTAINERS_RYUK_DISABLED", "true"); err != nil {
			log.Printf("set TESTCONTAINERS_RYUK_DISABLED: %v", err)
		}
	}

	h, err := integrationtest.StartPostgres(ctx)
	if err != nil {
		log.Printf("start integration postgres: %v", err)
		os.Exit(1)
	}
	integrationHarness = h

	code := m.Run()

	if keepDB {
		host, port, dbName, user, pass, err := integrationHarness.ConnectionDetails(ctx)
		if err != nil {
			log.Printf("resolve kept test db connection details: %v", err)
		} else {
			log.Printf("KEEP_TEST_DB=1 set. Integration Postgres left running for inspection.")
			log.Printf("DataGrip connection -> host=%s port=%s db=%s user=%s password=%s", host, port, dbName, user, pass)
		}
	} else {
		if err := integrationHarness.Close(context.Background()); err != nil {
			log.Printf("close integration postgres: %v", err)
		}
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
