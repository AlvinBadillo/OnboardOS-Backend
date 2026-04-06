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
	ListClients(ctx context.Context, actorUserID string, search string, limit int, offset int) ([]data_access.CreatedClient, error)
	GetClientByID(ctx context.Context, actorUserID string, clientID string) (data_access.ClientDetails, error)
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

type ListClientsInput struct {
	Search string
	Limit  int
	Offset int
}

type ListClientsResult struct {
	Clients []data_access.CreatedClient
}

type GetClientByIDResult struct {
	Client data_access.ClientDetails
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

func (s *ClientService) ListClients(ctx context.Context, actorUserID string, in ListClientsInput) (ListClientsResult, error) {
	allowed, err := s.Users.CanCreateClient(ctx, actorUserID)
	if err != nil {
		return ListClientsResult{}, err
	}
	if !allowed {
		return ListClientsResult{}, models.ErrForbidden
	}

	limit := in.Limit
	if limit <= 0 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	offset := in.Offset
	if offset < 0 {
		offset = 0
	}

	clients, err := s.Clients.ListClients(ctx, actorUserID, in.Search, limit, offset)
	if err != nil {
		return ListClientsResult{}, err
	}
	return ListClientsResult{Clients: clients}, nil
}

func (s *ClientService) GetClientByID(ctx context.Context, actorUserID string, clientID string) (GetClientByIDResult, error) {
	allowed, err := s.Users.CanCreateClient(ctx, actorUserID)
	if err != nil {
		return GetClientByIDResult{}, err
	}
	if !allowed {
		return GetClientByIDResult{}, models.ErrForbidden
	}

	client, err := s.Clients.GetClientByID(ctx, actorUserID, clientID)
	if err != nil {
		return GetClientByIDResult{}, err
	}
	return GetClientByIDResult{Client: client}, nil
}
