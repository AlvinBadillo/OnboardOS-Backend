package data_access

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"onboarding-backend/internal/models"

	"github.com/jackc/pgx/v5"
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
	ClientID                string    `json:"client_id"`
	Name                    string    `json:"name"`
	Status                  string    `json:"status"`
	OnboardingManagerUserID *string   `json:"onboarding_manager_user_id,omitempty"`
	AssignmentLabel         string    `json:"assignment_label"`
	CreatedAt               time.Time `json:"created_at"`
}

type ClientDetails struct {
	ClientID                string    `json:"client_id"`
	Name                    string    `json:"name"`
	BusinessEmail           string    `json:"business_email"`
	PrimaryContactName      string    `json:"primary_contact_name"`
	PrimaryContactEmail     string    `json:"primary_contact_email"`
	PhoneNumber             string    `json:"phone_number"`
	CountryRegion           string    `json:"country_region"`
	SecondaryContactName    *string   `json:"secondary_contact_name"`
	SecondaryContactEmail   *string   `json:"secondary_contact_email"`
	TimeZone                *string   `json:"time_zone"`
	BillingAddress          *string   `json:"billing_address"`
	Notes                   *string   `json:"notes"`
	Status                  string    `json:"status"`
	OnboardingManagerUserID *string   `json:"onboarding_manager_user_id,omitempty"`
	CreatedByUserID         *string   `json:"created_by_user_id"`
	OnboardingInstanceID    *string   `json:"onboarding_instance_id,omitempty"`
	OnboardingTemplateID    *string   `json:"onboarding_template_id,omitempty"`
	OnboardingStatus        *string   `json:"onboarding_status,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
	UpdatedAt               time.Time `json:"updated_at"`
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

type UpdateClientParams struct {
	ClientID                string
	Name                    string
	BusinessEmail           string
	PrimaryContactName      string
	PrimaryContactEmail     string
	PhoneNumber             string
	CountryRegion           string
	SecondaryContactName    *string
	SecondaryContactEmail   *string
	TimeZone                *string
	BillingAddress          *string
	Notes                   *string
	Status                  string
	OnboardingManagerUserID *string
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
RETURNING client_id::text, name, status::text, onboarding_manager_user_id::text, created_at;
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
	).Scan(&out.ClientID, &out.Name, &out.Status, &out.OnboardingManagerUserID, &out.CreatedAt)

	if err != nil {
		// Unique violation
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return CreatedClient{}, models.ErrConflict
		}
		return CreatedClient{}, fmt.Errorf("insert client: %w", err)
	}

	return out, nil
}

func (s *ClientStore) ListClients(ctx context.Context, actorUserID string, search string, assignment string, limit int, offset int) ([]CreatedClient, error) {
	const q = `
SELECT
  c.client_id::text,
  c.name,
  c.status::text,
  c.onboarding_manager_user_id::text,
  CASE
    WHEN c.onboarding_manager_user_id IS NULL THEN 'unassigned'
    WHEN c.onboarding_manager_user_id = NULLIF($1,'')::uuid THEN 'assigned_to_me'
    ELSE 'assigned_to_other'
  END AS assignment_label,
  c.created_at
FROM client c
WHERE
  ($2 = '' OR lower(c.name) LIKE '%' || lower($2) || '%')
  AND (
    $3 = 'all'
    OR ($3 = 'assigned' AND c.onboarding_manager_user_id IS NOT NULL)
    OR ($3 = 'unassigned' AND c.onboarding_manager_user_id IS NULL)
  )
  AND (
    EXISTS (
      SELECT 1
      FROM user_role ur
      JOIN role r ON r.role_id = ur.role_id
      WHERE ur.user_id = NULLIF($1,'')::uuid
        AND r.name IN ('medido_admin', 'client_admin')
    )
    OR
    NOT EXISTS (
      SELECT 1
      FROM user_role ur
      JOIN role r ON r.role_id = ur.role_id
      WHERE ur.user_id = NULLIF($1,'')::uuid
        AND r.name = 'medido_onboarding_manager'
    )
    OR c.onboarding_manager_user_id IS NULL
    OR c.onboarding_manager_user_id = NULLIF($1,'')::uuid
  )
ORDER BY created_at DESC
LIMIT $4 OFFSET $5;
`
	rows, err := s.DB.Query(ctx, q, strings.TrimSpace(actorUserID), search, assignment, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("list clients: %w", err)
	}
	defer rows.Close()

	out := make([]CreatedClient, 0)
	for rows.Next() {
		var c CreatedClient
		if err := rows.Scan(&c.ClientID, &c.Name, &c.Status, &c.OnboardingManagerUserID, &c.AssignmentLabel, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan client list row: %w", err)
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *ClientStore) GetClientByID(ctx context.Context, actorUserID string, clientID string) (ClientDetails, error) {
	const q = `
SELECT
  c.client_id::text,
  c.name,
  c.business_email::text,
  c.primary_contact_name,
  c.primary_contact_email::text,
  c.phone_number,
  c.country_region,
  c.secondary_contact_name,
  c.secondary_contact_email::text,
  c.time_zone,
  c.billing_address,
  c.notes,
  c.status::text,
  c.onboarding_manager_user_id::text,
  c.created_by_user_id::text,
  oi.instance_id,
  oi.template_id,
  oi.instance_status,
  c.created_at,
  c.updated_at
FROM client c
LEFT JOIN LATERAL (
  SELECT
    instance_id::text AS instance_id,
    template_id::text AS template_id,
    status::text AS instance_status
  FROM onboarding_instance
  WHERE client_id = c.client_id
  ORDER BY start_date DESC, instance_id DESC
  LIMIT 1
) oi ON true
WHERE c.client_id = $1::uuid
AND (
  NULLIF($2,'')::uuid IS NULL
  OR
  EXISTS (
    SELECT 1
    FROM user_role ur
    JOIN role r ON r.role_id = ur.role_id
    WHERE ur.user_id = NULLIF($2,'')::uuid
      AND r.name IN ('medido_admin', 'client_admin')
  )
  OR
  (
    EXISTS (
      SELECT 1
      FROM user_role ur
      JOIN role r ON r.role_id = ur.role_id
      WHERE ur.user_id = NULLIF($2,'')::uuid
        AND r.name = 'medido_onboarding_manager'
    )
    AND (c.onboarding_manager_user_id IS NULL OR c.onboarding_manager_user_id = NULLIF($2,'')::uuid)
  )
  OR
  EXISTS (
    SELECT 1
    FROM app_user u
    WHERE u.user_id = NULLIF($2,'')::uuid
      AND u.client_id = c.client_id
  )
);
`
	var out ClientDetails
	if err := s.DB.QueryRow(ctx, q, clientID, strings.TrimSpace(actorUserID)).Scan(
		&out.ClientID,
		&out.Name,
		&out.BusinessEmail,
		&out.PrimaryContactName,
		&out.PrimaryContactEmail,
		&out.PhoneNumber,
		&out.CountryRegion,
		&out.SecondaryContactName,
		&out.SecondaryContactEmail,
		&out.TimeZone,
		&out.BillingAddress,
		&out.Notes,
		&out.Status,
		&out.OnboardingManagerUserID,
		&out.CreatedByUserID,
		&out.OnboardingInstanceID,
		&out.OnboardingTemplateID,
		&out.OnboardingStatus,
		&out.CreatedAt,
		&out.UpdatedAt,
	); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ClientDetails{}, models.ErrNotFound
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return ClientDetails{}, models.ErrValidation
		}
		return ClientDetails{}, fmt.Errorf("get client by id: %w", err)
	}
	return out, nil
}

func (s *ClientStore) UpdateClient(ctx context.Context, actorUserID string, p UpdateClientParams) (ClientDetails, error) {
	const q = `
UPDATE client
SET
  name = $2,
  business_email = $3,
  primary_contact_name = $4,
  primary_contact_email = $5,
  phone_number = $6,
  country_region = $7,
  secondary_contact_name = $8,
  secondary_contact_email = $9,
  time_zone = $10,
  billing_address = $11,
  notes = $12,
  status = $13,
  onboarding_manager_user_id = COALESCE(NULLIF($14,'')::uuid, onboarding_manager_user_id),
  updated_at = now()
WHERE client_id = $1::uuid;
`

	tag, err := s.DB.Exec(
		ctx, q,
		p.ClientID,
		p.Name,
		p.BusinessEmail,
		p.PrimaryContactName,
		p.PrimaryContactEmail,
		p.PhoneNumber,
		p.CountryRegion,
		p.SecondaryContactName,
		p.SecondaryContactEmail,
		p.TimeZone,
		p.BillingAddress,
		p.Notes,
		p.Status,
		optionalStringValue(p.OnboardingManagerUserID),
	)
	if err != nil {
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
			return ClientDetails{}, models.ErrConflict
		}
		if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "22P02" {
			return ClientDetails{}, models.ErrValidation
		}
		return ClientDetails{}, fmt.Errorf("update client: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ClientDetails{}, models.ErrNotFound
	}

	return s.GetClientByID(ctx, actorUserID, p.ClientID)
}

func optionalStringValue(v *string) string {
	if v == nil {
		return ""
	}
	return strings.TrimSpace(*v)
}
