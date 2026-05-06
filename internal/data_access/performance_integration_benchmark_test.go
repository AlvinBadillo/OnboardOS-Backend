//go:build integration

package data_access

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func BenchmarkIntegrationStorePerformance(b *testing.B) {
	ctx := context.Background()
	pool := integrationBenchmarkPool(b)

	b.Run("create_onboarding_instance_from_template", func(b *testing.B) {
		templateID := benchmarkTemplate(b, ctx, pool, "Create Instance Template")
		instanceStore := NewOnboardingInstanceStore(pool)

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			clientID := benchmarkClient(b, ctx, pool, fmt.Sprintf("instance-create-%d", i))
			b.StartTimer()

			_, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
				ClientID:       clientID,
				TemplateID:     templateID,
				Status:         "active",
				StartDate:      time.Now(),
				Responsibility: "client",
			})
			if err != nil {
				b.Fatalf("create onboarding instance: %v", err)
			}
		}
	})

	b.Run("update_step_status_completed", func(b *testing.B) {
		stepStore := NewStepInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "step-status-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("step-status-%d", i))
			b.StartTimer()

			_, err := stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{
				StepInstanceID:   fixture.Step1ID,
				NewStatus:        "completed",
				ChangedByUserID:  actorID,
				CompletionMethod: "manual",
			})
			if err != nil {
				b.Fatalf("update step status: %v", err)
			}
		}
	})

	b.Run("complete_phase", func(b *testing.B) {
		phaseStore := NewPhaseInstanceStore(pool)
		stepStore := NewStepInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "phase-complete-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("phase-complete-%d", i))
			_, err := stepStore.UpdateStepStatus(ctx, UpdateStepStatusParams{
				StepInstanceID:   fixture.Step1ID,
				NewStatus:        "completed",
				ChangedByUserID:  actorID,
				CompletionMethod: "manual",
			})
			if err != nil {
				b.Fatalf("complete prerequisite step 1: %v", err)
			}
			b.StartTimer()

			_, err = phaseStore.CompletePhase(ctx, CompletePhaseParams{
				PhaseInstanceID: fixture.Phase1ID,
				ChangedByUserID: actorID,
				Reason:          "benchmark completion",
				Override:        true,
			})
			if err != nil {
				b.Fatalf("complete phase: %v", err)
			}
		}
	})

	b.Run("create_step_blocker", func(b *testing.B) {
		stepStore := NewStepInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "blocker-create-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("blocker-create-%d", i))
			description := fmt.Sprintf("Benchmark blocker description %d", i)
			b.StartTimer()

			_, err := stepStore.CreateStepBlocker(ctx, CreateStepBlockerParams{
				StepInstanceID:  fixture.Step1ID,
				Title:           fmt.Sprintf("Benchmark blocker %d", i),
				Description:     &description,
				CreatedByUserID: actorID,
			})
			if err != nil {
				b.Fatalf("create step blocker: %v", err)
			}
		}
	})

	b.Run("create_client_phase", func(b *testing.B) {
		phaseStore := NewPhaseInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "client-phase-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("client-phase-%d", i))
			b.StartTimer()

			_, err := phaseStore.CreateClientPhase(ctx, CreateClientPhaseParams{
				InstanceID:       fixture.InstanceID,
				Name:             fmt.Sprintf("Benchmark Client Phase %d", i),
				SequencePosition: 2,
				ChangedByUserID:  actorID,
			})
			if err != nil {
				b.Fatalf("create client phase: %v", err)
			}
		}
	})

	b.Run("create_client_step", func(b *testing.B) {
		phaseStore := NewPhaseInstanceStore(pool)
		stepStore := NewStepInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "client-step-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("client-step-%d", i))
			clientPhase, err := phaseStore.CreateClientPhase(ctx, CreateClientPhaseParams{
				InstanceID:       fixture.InstanceID,
				Name:             fmt.Sprintf("Client Steps Phase %d", i),
				SequencePosition: 2,
				ChangedByUserID:  actorID,
			})
			if err != nil {
				b.Fatalf("seed client phase: %v", err)
			}
			b.StartTimer()

			_, err = stepStore.CreateClientStep(ctx, CreateClientStepParams{
				PhaseInstanceID: clientPhase.PhaseInstanceID,
				Name:            fmt.Sprintf("Benchmark Client Step %d", i),
				Status:          "not_started",
				Responsibility:  "client",
			})
			if err != nil {
				b.Fatalf("create client step: %v", err)
			}
		}
	})

	b.Run("resolve_step_blocker", func(b *testing.B) {
		stepStore := NewStepInstanceStore(pool)
		actorID := benchmarkActor(b, ctx, pool, "blocker-resolve-actor")

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("blocker-resolve-%d", i))
			description := fmt.Sprintf("Resolve blocker description %d", i)
			blocker, err := stepStore.CreateStepBlocker(ctx, CreateStepBlockerParams{
				StepInstanceID:  fixture.Step1ID,
				Title:           fmt.Sprintf("Resolve blocker %d", i),
				Description:     &description,
				CreatedByUserID: actorID,
			})
			if err != nil {
				b.Fatalf("seed blocker: %v", err)
			}
			resolution := fmt.Sprintf("Resolved during benchmark run %d", i)
			reason := "benchmark resolution"
			b.StartTimer()

			_, err = stepStore.UpdateStepBlockerStatus(ctx, UpdateStepBlockerStatusParams{
				BlockerID:       blocker.BlockerID,
				NewStatus:       "resolved",
				ResolutionNotes: &resolution,
				Reason:          &reason,
				ChangedByUserID: actorID,
			})
			if err != nil {
				b.Fatalf("resolve blocker: %v", err)
			}
		}
	})

	b.Run("assign_step_owner", func(b *testing.B) {
		stepStore := NewStepInstanceStore(pool)
		managerID := benchmarkActor(b, ctx, pool, "assign-owner-manager")
		newOwnerID := benchmarkActor(b, ctx, pool, "assign-owner-target")
		reason := "benchmark ownership assignment"

		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			b.StopTimer()
			fixture := benchmarkWorkflowFixture(b, ctx, pool, fmt.Sprintf("assign-owner-%d", i))
			b.StartTimer()

			_, err := stepStore.AssignStepOwner(ctx, AssignStepOwnerParams{
				StepInstanceID:  fixture.Step1ID,
				NewOwnerUserID:  newOwnerID,
				ChangedByUserID: managerID,
				Reason:          &reason,
			})
			if err != nil {
				b.Fatalf("assign step owner: %v", err)
			}
		}
	})
}

type benchmarkFixture struct {
	InstanceID string
	Phase1ID   string
	Step1ID    string
}

func integrationBenchmarkPool(b testing.TB) *pgxpool.Pool {
	b.Helper()
	if integrationHarness == nil {
		b.Fatal("integration harness is not initialized")
	}
	if err := integrationHarness.ResetSchema(context.Background()); err != nil {
		b.Fatalf("reset integration schema: %v", err)
	}
	return integrationHarness.Pool
}

func benchmarkActor(b testing.TB, ctx context.Context, pool *pgxpool.Pool, suffix string) string {
	b.Helper()
	userID := benchmarkUser(b, ctx, pool, suffix)
	benchmarkAssignRole(b, ctx, pool, userID, "medido_onboarding_manager")
	return userID
}

func benchmarkWorkflowFixture(b testing.TB, ctx context.Context, pool *pgxpool.Pool, suffix string) benchmarkFixture {
	b.Helper()

	templateID := benchmarkTemplate(b, ctx, pool, "Integration Perf "+suffix)
	clientID := benchmarkClient(b, ctx, pool, suffix)
	instanceStore := NewOnboardingInstanceStore(pool)

	instance, err := instanceStore.CreateFromTemplate(ctx, CreateOnboardingInstanceParams{
		ClientID:       clientID,
		TemplateID:     templateID,
		Status:         "active",
		StartDate:      time.Now(),
		Responsibility: "client",
	})
	if err != nil {
		b.Fatalf("create integration fixture instance: %v", err)
	}
	if len(instance.Phases) < 1 || len(instance.Phases[0].Steps) < 2 {
		b.Fatal("integration fixture did not create expected phase and steps")
	}

	return benchmarkFixture{
		InstanceID: instance.InstanceID,
		Phase1ID:   instance.Phases[0].PhaseInstanceID,
		Step1ID:    instance.Phases[0].Steps[0].StepInstanceID,
	}
}

func benchmarkTemplate(b testing.TB, ctx context.Context, pool *pgxpool.Pool, name string) string {
	b.Helper()

	templateStore := NewOnboardingTemplateStore(pool)
	template, err := templateStore.CreateOnboardingTemplate(ctx, CreateOnboardingTemplateParams{
		Name:    fmt.Sprintf("%s %d", name, time.Now().UnixNano()),
		Version: 1,
		Status:  "published",
		Phases: []CreateOnboardingTemplatePhaseParams{
			{
				Name: "Discovery",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Collect kickoff details", IsMandatory: true},
					{Name: "Review kickoff details", IsMandatory: true},
				},
			},
			{
				Name: "Activation",
				Tasks: []CreateOnboardingTemplateTaskParams{
					{Name: "Ship first deliverable", IsMandatory: true},
				},
			},
		},
	})
	if err != nil {
		b.Fatalf("create benchmark template: %v", err)
	}
	return template.TemplateID
}

func benchmarkClient(b testing.TB, ctx context.Context, pool *pgxpool.Pool, suffix string) string {
	b.Helper()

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
VALUES ($1, $2, $3, $4, $5, $6, 'draft')
RETURNING client_id::text;
`

	var clientID string
	emailToken := fmt.Sprintf("%s-%d", suffix, time.Now().UnixNano())
	err := pool.QueryRow(
		ctx,
		q,
		"Perf Client "+suffix,
		"biz-"+emailToken+"@example.com",
		"Primary Contact "+suffix,
		"primary-"+emailToken+"@example.com",
		"+1 787 555 1212",
		"PR",
	).Scan(&clientID)
	if err != nil {
		b.Fatalf("insert benchmark client: %v", err)
	}
	return clientID
}

func benchmarkUser(b testing.TB, ctx context.Context, pool *pgxpool.Pool, suffix string) string {
	b.Helper()

	const q = `
INSERT INTO app_user (name, email)
VALUES ($1, $2)
RETURNING user_id::text;
`

	var userID string
	email := fmt.Sprintf("bench-%s-%d@example.com", suffix, time.Now().UnixNano())
	err := pool.QueryRow(ctx, q, "Benchmark User "+suffix, email).Scan(&userID)
	if err != nil {
		b.Fatalf("insert benchmark user: %v", err)
	}
	return userID
}

func benchmarkAssignRole(b testing.TB, ctx context.Context, pool *pgxpool.Pool, userID, roleName string) {
	b.Helper()

	const q = `
INSERT INTO user_role (user_id, role_id)
SELECT $1::uuid, role_id
FROM role
WHERE name = $2;
`

	ct, err := pool.Exec(ctx, q, userID, roleName)
	if err != nil {
		b.Fatalf("assign benchmark role: %v", err)
	}
	if ct.RowsAffected() != 1 {
		b.Fatalf("assign benchmark role affected %d rows", ct.RowsAffected())
	}
}
