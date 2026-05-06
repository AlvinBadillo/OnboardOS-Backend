package data_access

import (
	"context"
	"fmt"
	"strings"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func canMutateRuntimeForClient(ctx context.Context, db *pgxpool.Pool, actorUserID, clientID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM client c
  WHERE c.client_id = $2::uuid
    AND (
      EXISTS (
        SELECT 1
        FROM user_role ur
        JOIN role r ON r.role_id = ur.role_id
        WHERE ur.user_id = $1::uuid
          AND r.name IN ('medido_admin', 'client_admin')
      )
      OR (
        EXISTS (
          SELECT 1
          FROM user_role ur
          JOIN role r ON r.role_id = ur.role_id
          WHERE ur.user_id = $1::uuid
            AND r.name = 'medido_onboarding_manager'
        )
        AND (c.onboarding_manager_user_id IS NULL OR c.onboarding_manager_user_id = $1::uuid)
      )
    )
);
`
	var ok bool
	if err := db.QueryRow(ctx, q, strings.TrimSpace(actorUserID), strings.TrimSpace(clientID)).Scan(&ok); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, fmt.Errorf("runtime scope check by client: %w", err)
	}
	return ok, nil
}

func (s *OnboardingInstanceStore) CanMutateClientRuntime(ctx context.Context, actorUserID, clientID string) (bool, error) {
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *OnboardingInstanceStore) CanMutateOnboardingInstanceRuntime(ctx context.Context, actorUserID, instanceID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM onboarding_instance oi
JOIN client c ON c.client_id = oi.client_id
WHERE oi.instance_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(instanceID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *PhaseInstanceStore) CanMutateOnboardingInstanceRuntime(ctx context.Context, actorUserID, instanceID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM onboarding_instance oi
JOIN client c ON c.client_id = oi.client_id
WHERE oi.instance_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(instanceID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *PhaseInstanceStore) CanMutatePhaseInstanceRuntime(ctx context.Context, actorUserID, phaseInstanceID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM phase_instance pi
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE pi.phase_instance_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(phaseInstanceID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *StepInstanceStore) CanMutatePhaseInstanceRuntime(ctx context.Context, actorUserID, phaseInstanceID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM phase_instance pi
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE pi.phase_instance_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(phaseInstanceID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *StepInstanceStore) CanMutateStepInstanceRuntime(ctx context.Context, actorUserID, stepInstanceID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM step_instance si
JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE si.step_instance_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(stepInstanceID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}

func (s *StepInstanceStore) CanMutateStepBlockerRuntime(ctx context.Context, actorUserID, blockerID string) (bool, error) {
	const q = `
SELECT c.client_id::text
FROM step_blocker sb
JOIN step_instance si ON si.step_instance_id = sb.step_instance_id
JOIN phase_instance pi ON pi.phase_instance_id = si.phase_instance_id
JOIN onboarding_instance oi ON oi.instance_id = pi.instance_id
JOIN client c ON c.client_id = oi.client_id
WHERE sb.blocker_id = $1::uuid;
`
	var clientID string
	if err := s.DB.QueryRow(ctx, q, strings.TrimSpace(blockerID)).Scan(&clientID); err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return false, models.ErrValidation
		}
		return false, nil
	}
	return canMutateRuntimeForClient(ctx, s.DB, actorUserID, clientID)
}
