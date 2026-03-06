package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PhaseInstanceStore struct {
	DB *pgxpool.Pool
}

func NewPhaseInstanceStore(db *pgxpool.Pool) *PhaseInstanceStore {
	return &PhaseInstanceStore{DB: db}
}

func (s *PhaseInstanceStore) CanManagePhaseInstances(ctx context.Context, userID string) (bool, error) {
	const q = `
SELECT EXISTS (
  SELECT 1
  FROM user_role ur
  JOIN role r ON r.role_id = ur.role_id
  WHERE ur.user_id = $1
    AND r.name IN ('admin','account_manager','onboarding_manager')
);
`
	var ok bool
	if err := s.DB.QueryRow(ctx, q, userID).Scan(&ok); err != nil {
		return false, fmt.Errorf("phase instance role check: %w", err)
	}
	return ok, nil
}

type CreatePhaseInstanceParams struct {
	InstanceID      string
	PhaseTemplateID string
	Status          string
}

func (s *PhaseInstanceStore) CreatePhaseInstance(ctx context.Context, p CreatePhaseInstanceParams) (models.PhaseInstance, error) {
	p.InstanceID = strings.TrimSpace(p.InstanceID)
	p.PhaseTemplateID = strings.TrimSpace(p.PhaseTemplateID)
	p.Status = strings.TrimSpace(p.Status)

	const insertQ = `
INSERT INTO phase_instance (instance_id, phase_template_id, status)
SELECT oi.instance_id, pt.phase_template_id, $3
FROM onboarding_instance oi
JOIN phase_template pt
  ON pt.phase_template_id = $2::uuid
 AND pt.template_id = oi.template_id
WHERE oi.instance_id = $1::uuid
RETURNING phase_instance_id::text, phase_template_id::text, status::text;
`

	var out models.PhaseInstance
	if err := s.DB.QueryRow(ctx, insertQ, p.InstanceID, p.PhaseTemplateID, p.Status).Scan(&out.PhaseInstanceID, &out.PhaseTemplateID, &out.Status); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.PhaseInstance{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return models.PhaseInstance{}, models.ErrConflict
		}
		return models.PhaseInstance{}, fmt.Errorf("insert phase_instance: %w", err)
	}

	const phaseTemplateQ = `
SELECT name, phase_order
FROM phase_template
WHERE phase_template_id = $1::uuid;
`
	if err := s.DB.QueryRow(ctx, phaseTemplateQ, out.PhaseTemplateID).Scan(&out.Name, &out.PhaseOrder); err != nil {
		return models.PhaseInstance{}, fmt.Errorf("select phase template: %w", err)
	}

	out.Steps = []models.StepInstance{}
	return out, nil
}
