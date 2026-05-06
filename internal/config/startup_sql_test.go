package config

import (
	"reflect"
	"testing"
)

func TestFilterStartupSQLFileNamesFullMode(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"zzzzz_seed_demo_data.sql",
		"initial_schema.sql",
		"z_seed_users.sql",
		"z_seed_admin_only.sql",
	}, false, StartupSeedModeFull)

	want := []string{
		"initial_schema.sql",
		"z_seed_admin_only.sql",
		"z_seed_users.sql",
		"zzzzz_seed_demo_data.sql",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterStartupSQLFileNamesBlankModeSkipsFullSeeds(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"zzzzz_seed_demo_data.sql",
		"initial_schema.sql",
		"z_seed_users.sql",
		"z_seed_admin_only.sql",
	}, false, StartupSeedModeBlank)

	want := []string{
		"initial_schema.sql",
		"z_seed_admin_only.sql",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterStartupSQLFileNamesSkipsInitialSchemaWhenBaseExists(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"initial_schema.sql",
		"z_seed_admin_only.sql",
	}, true, StartupSeedModeBlank)

	want := []string{"z_seed_admin_only.sql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
