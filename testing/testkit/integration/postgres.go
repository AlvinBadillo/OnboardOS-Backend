//go:build integration

package integration

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

const (
	testDBName = "onboarding"
	testDBUser = "onboarding"
	testDBPass = "onboarding"
)

type PostgresHarness struct {
	Container *postgres.PostgresContainer
	Pool      *pgxpool.Pool
}

func StartPostgres(ctx context.Context) (*PostgresHarness, error) {
	container, err := postgres.Run(
		ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(testDBName),
		postgres.WithUsername(testDBUser),
		postgres.WithPassword(testDBPass),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("5432/tcp").WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		return nil, fmt.Errorf("start postgres container: %w", err)
	}

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("build postgres connection string: %w", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		_ = container.Terminate(context.Background())
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	h := &PostgresHarness{
		Container: container,
		Pool:      pool,
	}
	if err := h.ResetSchema(ctx); err != nil {
		_ = h.Close(context.Background())
		return nil, err
	}

	return h, nil
}

func SetupPostgres(t testing.TB) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	h, err := StartPostgres(ctx)
	if err != nil {
		t.Fatalf("start postgres harness: %v", err)
	}
	t.Cleanup(func() {
		_ = h.Close(context.Background())
	})

	return h.Pool
}

func (h *PostgresHarness) ResetSchema(ctx context.Context) error {
	const resetQ = `
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
GRANT ALL ON SCHEMA public TO public;
`
	if _, err := h.Pool.Exec(ctx, resetQ); err != nil {
		return fmt.Errorf("reset schema: %w", err)
	}

	if err := applyInitialSchema(ctx, h.Pool); err != nil {
		return err
	}

	return nil
}

func (h *PostgresHarness) Close(ctx context.Context) error {
	h.Pool.Close()
	return h.Container.Terminate(ctx)
}

func (h *PostgresHarness) ConnectionDetails(ctx context.Context) (host string, port string, database string, user string, password string, err error) {
	host, err = h.Container.Host(ctx)
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("resolve container host: %w", err)
	}

	mappedPort, err := h.Container.MappedPort(ctx, "5432/tcp")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("resolve container port: %w", err)
	}

	return host, mappedPort.Port(), testDBName, testDBUser, testDBPass, nil
}

func applyInitialSchema(ctx context.Context, pool *pgxpool.Pool) error {
	schemaPath, err := resolveSchemaPath()
	if err != nil {
		return err
	}

	raw, err := os.ReadFile(schemaPath)
	if err != nil {
		return fmt.Errorf("read schema file: %w", err)
	}

	for _, stmt := range splitSQLStatements(string(raw)) {
		if _, err := pool.Exec(ctx, stmt); err != nil {
			return fmt.Errorf("exec schema statement: %w", err)
		}
	}

	return nil
}

func resolveSchemaPath() (string, error) {
	_, currentFile, _, ok := runtime.Caller(0)
	if !ok {
		return "", fmt.Errorf("resolve caller path")
	}

	// testing/testkit/integration/postgres.go -> ../../.. -> repo root
	root := filepath.Clean(filepath.Join(filepath.Dir(currentFile), "..", "..", ".."))
	return filepath.Join(root, "dev", "db", "initial_schema.sql"), nil
}

func splitSQLStatements(raw string) []string {
	chunks := strings.Split(raw, ";")
	out := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		stmt := strings.TrimSpace(chunk)
		if stmt == "" {
			continue
		}
		out = append(out, stmt+";")
	}
	return out
}
