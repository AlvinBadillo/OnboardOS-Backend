package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

type StartupSeedMode string

const (
	StartupSeedModeFull  StartupSeedMode = "full"
	StartupSeedModeBlank StartupSeedMode = "blank"
)

var blankModeSkippedStartupSQLFiles = map[string]struct{}{
	"z_seed_users.sql":         {},
	"zzzzz_seed_demo_data.sql": {},
}

func parseStartupSeedMode(raw string) StartupSeedMode {
	switch StartupSeedMode(strings.ToLower(strings.TrimSpace(raw))) {
	case StartupSeedModeFull:
		return StartupSeedModeFull
	case StartupSeedModeBlank:
		return StartupSeedModeBlank
	default:
		log.Fatalf("STARTUP_SEED_MODE must be one of: %s, %s", StartupSeedModeFull, StartupSeedModeBlank)
		return StartupSeedModeFull
	}
}

func hasBaseSchema(ctx context.Context, db *pgxpool.Pool) (bool, error) {
	var exists bool
	if err := db.QueryRow(ctx, `SELECT to_regclass('public.app_user') IS NOT NULL`).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

// ApplyStartupSQLFiles reruns the repo's idempotent SQL bootstrap files on every
// API start so older local Docker volumes pick up new schema changes.
func ApplyStartupSQLFiles(ctx context.Context, db *pgxpool.Pool, dir string, seedMode StartupSeedMode) error {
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
	fileNames = filterStartupSQLFileNames(fileNames, baseSchemaExists, seedMode)

	for _, name := range fileNames {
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

func filterStartupSQLFileNames(fileNames []string, baseSchemaExists bool, seedMode StartupSeedMode) []string {
	filtered := make([]string, 0, len(fileNames))
	for _, name := range fileNames {
		if name == "initial_schema.sql" && baseSchemaExists {
			continue
		}
		if seedMode == StartupSeedModeBlank {
			if _, skip := blankModeSkippedStartupSQLFiles[name]; skip {
				continue
			}
		}
		filtered = append(filtered, name)
	}
	sort.Strings(filtered)
	sort.SliceStable(filtered, func(i, j int) bool {
		leftRank := startupSQLFileRank(filtered[i])
		rightRank := startupSQLFileRank(filtered[j])
		if leftRank != rightRank {
			return leftRank < rightRank
		}
		return filtered[i] < filtered[j]
	})
	return filtered
}

func startupSQLFileRank(name string) int {
	if name == "initial_schema.sql" {
		return 0
	}
	if strings.Contains(name, "seed") {
		return 2
	}
	return 1
}
