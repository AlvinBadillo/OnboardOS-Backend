package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

func hasBaseSchema(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, `SELECT to_regclass('public.app_user') IS NOT NULL`).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// ApplyStartupSQLFiles reruns the repo's idempotent SQL bootstrap files on every
// API start so older local Docker volumes pick up new schema changes.
func ApplyStartupSQLFiles(ctx context.Context, db *pgxpool.Pool, dir string) error {
	baseSchemaExists, err := hasBaseSchema(ctx, db)
	if err != nil {
		return fmt.Errorf("detect base schema: %w", err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read startup sql dir: %w", err)
	}

	fileNames := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		fileNames = append(fileNames, entry.Name())
	}
	sort.Strings(fileNames)

	for _, name := range fileNames {
		if name == "initial_schema.sql" && baseSchemaExists {
			continue
		}

		path := filepath.Join(dir, name)
		sqlBytes, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read startup sql %s: %w", name, err)
		}

		if _, err := db.Exec(ctx, string(sqlBytes)); err != nil {
			return fmt.Errorf("apply startup sql %s: %w", name, err)
		}
	}

	return nil
}
