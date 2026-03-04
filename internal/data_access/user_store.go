package data_access

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type UserStore struct {
	DB *pgxpool.Pool
}

func NewUserStore(db *pgxpool.Pool) *UserStore {
	return &UserStore{DB: db}
}

func (s *UserStore) CanCreateClient(ctx context.Context, userID string) (bool, error) {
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
		return false, fmt.Errorf("role check: %w", err)
	}
	return ok, nil
}
