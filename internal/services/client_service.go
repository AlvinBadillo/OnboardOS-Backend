package services

import (
	"context"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type UserAuthorizer interface {
	CanCreateClient(ctx context.Context, userID string) (bool, error)
}

type ClientRepository interface {
	FindPotentialDuplicates(ctx context.Context, name string, businessEmail string) ([]data_access.DuplicateMatch, error)
	CreateClient(ctx context.Context, p data_access.CreateClientParams) (data_access.CreatedClient, error)
}

type ClientService struct {
	Users   UserAuthorizer
	Clients ClientRepository
}

func NewClientService(users UserAuthorizer, clients ClientRepository) *ClientService {
	return &ClientService{Users: users, Clients: clients}
}

type CreateClientInput struct {
	Name                string
	BusinessEmail       string
	PrimaryContactName  string
	PrimaryContactEmail string
	PhoneNumber         string
	CountryRegion       string

	SecondaryContactName  *string
	SecondaryContactEmail *string
	TimeZone              *string
	BillingAddress        *string
	Notes                 *string

	Status           string
	ConfirmDuplicate bool
}

type CreateClientResult struct {
	Client   data_access.CreatedClient
	Warnings []data_access.DuplicateMatch
}

func (s *ClientService) CreateClient(ctx context.Context, actorUserID string, in CreateClientInput) (CreateClientResult, error) {
	allowed, err := s.Users.CanCreateClient(ctx, actorUserID)
	if err != nil {
		return CreateClientResult{}, err
	}
	if !allowed {
		return CreateClientResult{}, models.ErrForbidden
	}

	dups, err := s.Clients.FindPotentialDuplicates(ctx, in.Name, in.BusinessEmail)
	if err != nil {
		return CreateClientResult{}, err
	}

	if len(dups) > 0 && !in.ConfirmDuplicate {
		// Return warnings so caller can show the user and require confirmation
		return CreateClientResult{Warnings: dups}, models.ErrDuplicateNeedsConfirm
	}

	created, err := s.Clients.CreateClient(ctx, data_access.CreateClientParams{
		Name:                  in.Name,
		BusinessEmail:         in.BusinessEmail,
		PrimaryContactName:    in.PrimaryContactName,
		PrimaryContactEmail:   in.PrimaryContactEmail,
		PhoneNumber:           in.PhoneNumber,
		CountryRegion:         in.CountryRegion,
		SecondaryContactName:  in.SecondaryContactName,
		SecondaryContactEmail: in.SecondaryContactEmail,
		TimeZone:              in.TimeZone,
		BillingAddress:        in.BillingAddress,
		Notes:                 in.Notes,
		Status:                in.Status,
		CreatedByUserID:       &actorUserID,
	})
	if err != nil {
		return CreateClientResult{}, err
	}

	return CreateClientResult{Client: created}, nil
}
