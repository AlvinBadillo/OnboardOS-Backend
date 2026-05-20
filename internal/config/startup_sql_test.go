package config

import (
	"reflect"
	"testing"
)

func TestFilterStartupSQLFileNamesFullMode(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"zzzzzzzz_step_descriptions_notes.sql",
		"zzzzz_seed_demo_data.sql",
		"initial_schema.sql",
		"z_seed_users.sql",
		"z_seed_admin_only.sql",
		"zzzzzzzzzzzz_demo_seed_setup.sql",
	}, false, StartupSeedModeFull)

	want := []string{
		"initial_schema.sql",
		"zzzzzzzz_step_descriptions_notes.sql",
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
		"zzzzzzzz_step_descriptions_notes.sql",
		"zzzzz_seed_demo_data.sql",
		"initial_schema.sql",
		"z_seed_users.sql",
		"z_seed_admin_only.sql",
		"zzzzzzzzzzzz_demo_seed_setup.sql",
	}, false, StartupSeedModeBlank)

	want := []string{
		"initial_schema.sql",
		"zzzzzzzz_step_descriptions_notes.sql",
		"z_seed_admin_only.sql",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterStartupSQLFileNamesDemoModeAppliesDemoSeedOnly(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"zzzzzzzz_step_descriptions_notes.sql",
		"zzzzz_seed_demo_data.sql",
		"initial_schema.sql",
		"z_seed_users.sql",
		"z_seed_admin_only.sql",
		"zzzzzzzzzzzz_demo_seed_setup.sql",
	}, false, StartupSeedModeDemo)

	want := []string{
		"initial_schema.sql",
		"zzzzzzzz_step_descriptions_notes.sql",
		"z_seed_admin_only.sql",
		"zzzzzzzzzzzz_demo_seed_setup.sql",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestFilterStartupSQLFileNamesSkipsInitialSchemaWhenBaseExists(t *testing.T) {
	got := filterStartupSQLFileNames([]string{
		"initial_schema.sql",
		"z_seed_admin_only.sql",
		"zzzzzzzz_step_descriptions_notes.sql",
	}, true, StartupSeedModeBlank)

	want := []string{"zzzzzzzz_step_descriptions_notes.sql", "z_seed_admin_only.sql"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
