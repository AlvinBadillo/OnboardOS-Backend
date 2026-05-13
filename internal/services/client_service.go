package services

import (
	"context"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
)

type UserAuthorizer interface {
	CanCreateClient(ctx context.Context, userID string) (bool, error)
	CanViewClient(ctx context.Context, userID string, clientID string) (bool, error)
}

type ClientRepository interface {
	FindPotentialDuplicates(ctx context.Context, name string, businessEmail string) ([]data_access.DuplicateMatch, error)
	CreateClient(ctx context.Context, p data_access.CreateClientParams) (data_access.CreatedClient, error)
	ListClients(ctx context.Context, actorUserID string, search string, assignment string, limit int, offset int) ([]data_access.CreatedClient, error)
	GetClientByID(ctx context.Context, actorUserID string, clientID string) (data_access.ClientDetails, error)
	UpdateClient(ctx context.Context, actorUserID string, p data_access.UpdateClientParams) (data_access.ClientDetails, error)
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
	Search     string
	Assignment string
	Limit      int
	Offset     int
}

type ListClientsResult struct {
	Clients []data_access.CreatedClient
}

type GetClientByIDResult struct {
	Client data_access.ClientDetails
}

type UpdateClientInput struct {
	ClientID string

	Name                *string
	BusinessEmail       *string
	PrimaryContactName  *string
	PrimaryContactEmail *string
	PhoneNumber         *string
	CountryRegion       *string

	SecondaryContactName  *string
	SecondaryContactEmail *string
	TimeZone              *string
	BillingAddress        *string
	Notes                 *string

	Status                  *string
	OnboardingManagerUserID *string
}

type UpdateClientResult struct {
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
	assignment := in.Assignment
	switch assignment {
	case "", "all":
		assignment = "all"
	case "assigned", "unassigned":
	default:
		return ListClientsResult{}, models.ErrValidation
	}

	clients, err := s.Clients.ListClients(ctx, actorUserID, in.Search, assignment, limit, offset)
	if err != nil {
		return ListClientsResult{}, err
	}
	return ListClientsResult{Clients: clients}, nil
}

func (s *ClientService) GetClientByID(ctx context.Context, actorUserID string, clientID string) (GetClientByIDResult, error) {
	allowed, err := s.Users.CanViewClient(ctx, actorUserID, clientID)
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

func (s *ClientService) UpdateClient(ctx context.Context, actorUserID string, in UpdateClientInput) (UpdateClientResult, error) {
	allowed, err := s.Users.CanCreateClient(ctx, actorUserID)
	if err != nil {
		return UpdateClientResult{}, err
	}
	if !allowed {
		return UpdateClientResult{}, models.ErrForbidden
	}

	if in.ClientID == "" {
		return UpdateClientResult{}, models.ErrValidation
	}

	current, err := s.Clients.GetClientByID(ctx, actorUserID, in.ClientID)
	if err != nil {
		return UpdateClientResult{}, err
	}

	name := mergeRequiredString(current.Name, in.Name)
	businessEmail := mergeRequiredString(current.BusinessEmail, in.BusinessEmail)
	primaryContactName := mergeRequiredString(current.PrimaryContactName, in.PrimaryContactName)
	primaryContactEmail := mergeRequiredString(current.PrimaryContactEmail, in.PrimaryContactEmail)
	phoneNumber := mergeRequiredString(current.PhoneNumber, in.PhoneNumber)
	countryRegion := mergeRequiredString(current.CountryRegion, in.CountryRegion)

	if name == "" || businessEmail == "" || primaryContactName == "" || primaryContactEmail == "" || phoneNumber == "" || countryRegion == "" {
		return UpdateClientResult{}, models.ErrValidation
	}

	status := current.Status
	if in.Status != nil {
		status = *in.Status
	}
	onboardingManagerUserID := mergeOptionalString(current.OnboardingManagerUserID, in.OnboardingManagerUserID)

	updated, err := s.Clients.UpdateClient(ctx, actorUserID, data_access.UpdateClientParams{
		ClientID:                in.ClientID,
		Name:                    name,
		BusinessEmail:           businessEmail,
		PrimaryContactName:      primaryContactName,
		PrimaryContactEmail:     primaryContactEmail,
		PhoneNumber:             phoneNumber,
		CountryRegion:           countryRegion,
		SecondaryContactName:    mergeOptionalString(current.SecondaryContactName, in.SecondaryContactName),
		SecondaryContactEmail:   mergeOptionalString(current.SecondaryContactEmail, in.SecondaryContactEmail),
		TimeZone:                mergeOptionalString(current.TimeZone, in.TimeZone),
		BillingAddress:          mergeOptionalString(current.BillingAddress, in.BillingAddress),
		Notes:                   mergeOptionalString(current.Notes, in.Notes),
		Status:                  status,
		OnboardingManagerUserID: onboardingManagerUserID,
	})
	if err != nil {
		return UpdateClientResult{}, err
	}

	return UpdateClientResult{Client: updated}, nil
}

func mergeRequiredString(current string, next *string) string {
	if next == nil {
		return current
	}
	return *next
}

func mergeOptionalString(current *string, next *string) *string {
	if next == nil {
		return current
	}
	if *next == "" {
		return nil
	}
	return next
}
