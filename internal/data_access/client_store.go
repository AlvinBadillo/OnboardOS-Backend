package data_access

import (
	"context"
	"fmt"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ClientStore struct {
	DB *pgxpool.Pool
}

func NewClientStore(db *pgxpool.Pool) *ClientStore {
	return &ClientStore{DB: db}
}

type DuplicateMatch struct {
	ClientID      string    `json:"client_id"`
	Name          string    `json:"name"`
	BusinessEmail string    `json:"business_email"`
	CreatedAt     time.Time `json:"created_at"`
}

func (s *ClientStore) FindPotentialDuplicates(ctx context.Context, name string, businessEmail string) ([]DuplicateMatch, error) {
	const q = `
SELECT client_id::text, name, business_email::text, created_at
FROM client
WHERE lower(name) = lower($1) OR business_email = $2
ORDER BY created_at DESC
LIMIT 10;
`
	rows, err := s.DB.Query(ctx, q, name, businessEmail)
	if err != nil {
		return nil, fmt.Errorf("duplicate query: %w", err)
	}
	defer rows.Close()

	out := []DuplicateMatch{}
	for rows.Next() {
		var m DuplicateMatch
		if err := rows.Scan(&m.ClientID, &m.Name, &m.BusinessEmail, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("duplicate scan: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type CreatedClient struct {
	ClientID  string    `json:"client_id"`
	Name      string    `json:"name"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateClientParams struct {
	Name                  string
	BusinessEmail         string
	PrimaryContactName    string
	PrimaryContactEmail   string
	PhoneNumber           string
	CountryRegion         string
	SecondaryContactName  *string
	SecondaryContactEmail *string
	TimeZone              *string
	BillingAddress        *string
	Notes                 *string
	Status                string
	CreatedByUserID       *string
}

func (s *ClientStore) CreateClient(ctx context.Context, p CreateClientParams) (CreatedClient, error) {
	const q = `
INSERT INTO client (
  name, business_email,
  primary_contact_name, primary_contact_email,
  phone_number, country_region,
  secondary_contact_name, secondary_contact_email,
  time_zone, billing_address, notes,
  status, created_by_user_id
)
VALUES (
  $1, $2,
  $3, $4,
  $5, $6,
  $7, $8,
  $9, $10, $11,
  $12, NULLIF($13,'')::uuid
)
RETURNING client_id::text, name, status::text, created_at;
`

	createdBy := ""
	if p.CreatedByUserID != nil {
		createdBy = *p.CreatedByUserID
	}

	var out CreatedClient
	err := s.DB.QueryRow(
		ctx, q,
		p.Name, p.BusinessEmail,
		p.PrimaryContactName, p.PrimaryContactEmail,
		p.PhoneNumber, p.CountryRegion,
		p.SecondaryContactName, p.SecondaryContactEmail,
		p.TimeZone, p.BillingAddress, p.Notes,
		p.Status, createdBy,
	).Scan(&out.ClientID, &out.Name, &out.Status, &out.CreatedAt)

	if err != nil {
		// Unique violation
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return CreatedClient{}, models.ErrConflict
		}
		return CreatedClient{}, fmt.Errorf("insert client: %w", err)
	}

	return out, nil
}
