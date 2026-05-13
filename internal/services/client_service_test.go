package services

import (
	"context"
	"testing"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientService_CreateClient_TableDriven(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"

	secondaryName := "Bob Secondary"
	secondaryEmail := "bob@acme.com"
	tz := "America/Puerto_Rico"
	addr := "123 Main St"
	notes := "Important client"

	baseInput := CreateClientInput{
		Name:                "Acme",
		BusinessEmail:       "biz@acme.com",
		PrimaryContactName:  "Jane",
		PrimaryContactEmail: "jane@acme.com",
		PhoneNumber:         "+1 787 555 1234",
		CountryRegion:       "PR",

		SecondaryContactName:  &secondaryName,
		SecondaryContactEmail: &secondaryEmail,
		TimeZone:              &tz,
		BillingAddress:        &addr,
		Notes:                 &notes,

		Status:           "draft",
		ConfirmDuplicate: false,
	}

	mkExpectedParams := func(in CreateClientInput) data_access.CreateClientParams {
		return data_access.CreateClientParams{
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
			CreatedByUserID:       &actor,
		}
	}

	dups := []data_access.DuplicateMatch{
		{ClientID: "c-1", Name: "Acme", BusinessEmail: "biz@acme.com", CreatedAt: time.Now()},
	}

	cases := []struct {
		name string

		// Arrange behavior
		allowCreate bool
		allowErr    error

		dups       []data_access.DuplicateMatch
		dupsErr    error
		confirmDup bool

		createResult data_access.CreatedClient
		createErr    error

		// Expectations
		wantErrIs          error
		wantClientID       string
		wantWarningsLen    int
		expectCreateCalled bool
		expectDupsCalled   bool
	}{
		{
			name:               "forbidden when user not allowed",
			allowCreate:        false,
			expectDupsCalled:   false,
			expectCreateCalled: false,
			wantErrIs:          models.ErrForbidden,
		},
		{
			name:               "role check error bubbles up",
			allowErr:           assert.AnError,
			expectDupsCalled:   false,
			expectCreateCalled: false,
			wantErrIs:          assert.AnError,
		},
		{
			name:               "duplicates found and confirm=false -> ErrDuplicateNeedsConfirm",
			allowCreate:        true,
			dups:               dups,
			confirmDup:         false,
			expectDupsCalled:   true,
			expectCreateCalled: false,
			wantErrIs:          models.ErrDuplicateNeedsConfirm,
			wantWarningsLen:    1,
		},
		{
			name:               "duplicates found and confirm=true -> proceed to create",
			allowCreate:        true,
			dups:               dups,
			confirmDup:         true,
			expectDupsCalled:   true,
			expectCreateCalled: true,
			createResult: data_access.CreatedClient{
				ClientID:  "client-001",
				Name:      "Acme",
				Status:    "draft",
				CreatedAt: time.Now(),
			},
			wantClientID: "client-001",
		},
		{
			name:               "no duplicates -> create",
			allowCreate:        true,
			dups:               []data_access.DuplicateMatch{},
			confirmDup:         false,
			expectDupsCalled:   true,
			expectCreateCalled: true,
			createResult: data_access.CreatedClient{
				ClientID:  "client-002",
				Name:      "Acme",
				Status:    "draft",
				CreatedAt: time.Now(),
			},
			wantClientID:    "client-002",
			wantWarningsLen: 0,
		},
		{
			name:               "duplicate lookup error bubbles up",
			allowCreate:        true,
			dupsErr:            assert.AnError,
			expectDupsCalled:   true,
			expectCreateCalled: false,
			wantErrIs:          assert.AnError,
		},
		{
			name:               "create error bubbles up (ErrConflict)",
			allowCreate:        true,
			dups:               []data_access.DuplicateMatch{},
			expectDupsCalled:   true,
			expectCreateCalled: true,
			createErr:          models.ErrConflict,
			wantErrIs:          models.ErrConflict,
		},
	}

	for _, tc := range cases {
		tc := tc // capture range var
		t.Run(tc.name, func(t *testing.T) {
			users := new(MockUserAuthorizer)
			clients := new(MockClientRepository)

			// Arrange: permission check
			if tc.allowErr != nil {
				users.On("CanCreateClient", ctx, actor).Return(false, tc.allowErr)
			} else {
				users.On("CanCreateClient", ctx, actor).Return(tc.allowCreate, nil)
			}

			// Prepare input
			in := baseInput
			in.ConfirmDuplicate = tc.confirmDup

			// Arrange: duplicates
			if tc.expectDupsCalled {
				ret := tc.dups
				if ret == nil && tc.dupsErr == nil {
					ret = []data_access.DuplicateMatch{}
				}
				clients.On("FindPotentialDuplicates", ctx, in.Name, in.BusinessEmail).
					Return(ret, tc.dupsErr)
			}

			// Arrange: create
			if tc.expectCreateCalled {
				expectedParams := mkExpectedParams(in)
				clients.On("CreateClient", ctx, expectedParams).
					Return(tc.createResult, tc.createErr)
			}

			svc := NewClientService(users, clients)

			out, err := svc.CreateClient(ctx, actor, in)

			// Assertions
			if tc.wantErrIs != nil {
				require.Error(t, err)
				require.ErrorIs(t, err, tc.wantErrIs)
			} else {
				require.NoError(t, err)
			}

			if tc.wantClientID != "" {
				require.Equal(t, tc.wantClientID, out.Client.ClientID)
			}

			// Warnings (only meaningful for dup-confirm case)
			if tc.wantWarningsLen != 0 || tc.wantErrIs == models.ErrDuplicateNeedsConfirm {
				require.Len(t, out.Warnings, tc.wantWarningsLen)
			}

			// Verify calls (helps ensure logic didn’t silently change)
			if tc.expectDupsCalled {
				clients.AssertCalled(t, "FindPotentialDuplicates", ctx, in.Name, in.BusinessEmail)
			} else {
				clients.AssertNotCalled(t, "FindPotentialDuplicates")
			}

			if tc.expectCreateCalled {
				clients.AssertCalled(t, "CreateClient", ctx, mkExpectedParams(in))
			} else {
				clients.AssertNotCalled(t, "CreateClient")
			}
		})
	}
}

func TestClientService_ListClients(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	users := new(MockUserAuthorizer)
	clients := new(MockClientRepository)

	users.On("CanCreateClient", ctx, actor).Return(true, nil)
	clients.On("ListClients", ctx, actor, "ac", "all", 50, 0).Return([]data_access.CreatedClient{
		{ClientID: "client-001", Name: "Acme", Status: "draft"},
	}, nil)

	svc := NewClientService(users, clients)
	out, err := svc.ListClients(ctx, actor, ListClientsInput{Search: "ac"})
	require.NoError(t, err)
	require.Len(t, out.Clients, 1)
	require.Equal(t, "client-001", out.Clients[0].ClientID)
}

func TestClientService_GetClientByID(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	users := new(MockUserAuthorizer)
	clients := new(MockClientRepository)

	users.On("CanViewClient", ctx, actor, "client-001").Return(true, nil)
	clients.On("GetClientByID", ctx, actor, "client-001").Return(data_access.ClientDetails{
		ClientID: "client-001",
		Name:     "Acme",
		Status:   "draft",
	}, nil)

	svc := NewClientService(users, clients)
	out, err := svc.GetClientByID(ctx, actor, "client-001")
	require.NoError(t, err)
	require.Equal(t, "client-001", out.Client.ClientID)
}

func TestClientService_UpdateClient(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	users := new(MockUserAuthorizer)
	clients := new(MockClientRepository)

	name := "Acme Updated"
	status := "active"

	users.On("CanCreateClient", ctx, actor).Return(true, nil)
	clients.On("GetClientByID", ctx, actor, "client-001").Return(data_access.ClientDetails{
		ClientID:            "client-001",
		Name:                "Acme",
		BusinessEmail:       "biz@acme.com",
		PrimaryContactName:  "Jane",
		PrimaryContactEmail: "jane@acme.com",
		PhoneNumber:         "+1 787 555 1234",
		CountryRegion:       "PR",
		Status:              "draft",
	}, nil)
	clients.On("UpdateClient", ctx, actor, data_access.UpdateClientParams{
		ClientID:                "client-001",
		Name:                    "Acme Updated",
		BusinessEmail:           "biz@acme.com",
		PrimaryContactName:      "Jane",
		PrimaryContactEmail:     "jane@acme.com",
		PhoneNumber:             "+1 787 555 1234",
		CountryRegion:           "PR",
		SecondaryContactName:    nil,
		SecondaryContactEmail:   nil,
		TimeZone:                nil,
		BillingAddress:          nil,
		Notes:                   nil,
		Status:                  "active",
		OnboardingManagerUserID: nil,
	}).Return(data_access.ClientDetails{
		ClientID: "client-001",
		Name:     "Acme Updated",
		Status:   "active",
	}, nil)

	svc := NewClientService(users, clients)
	out, err := svc.UpdateClient(ctx, actor, UpdateClientInput{
		ClientID: "client-001",
		Name:     &name,
		Status:   &status,
	})
	require.NoError(t, err)
	require.Equal(t, "Acme Updated", out.Client.Name)
	require.Equal(t, "active", out.Client.Status)
}

func TestClientService_UpdateClient_AssignsOnboardingManager(t *testing.T) {
	ctx := context.Background()
	actor := "user-123"
	managerID := "manager-123"
	users := new(MockUserAuthorizer)
	clients := new(MockClientRepository)

	users.On("CanCreateClient", ctx, actor).Return(true, nil)
	clients.On("GetClientByID", ctx, actor, "client-001").Return(data_access.ClientDetails{
		ClientID:            "client-001",
		Name:                "Acme",
		BusinessEmail:       "biz@acme.com",
		PrimaryContactName:  "Jane",
		PrimaryContactEmail: "jane@acme.com",
		PhoneNumber:         "+1 787 555 1234",
		CountryRegion:       "PR",
		Status:              "active",
	}, nil)
	clients.On("UpdateClient", ctx, actor, data_access.UpdateClientParams{
		ClientID:                "client-001",
		Name:                    "Acme",
		BusinessEmail:           "biz@acme.com",
		PrimaryContactName:      "Jane",
		PrimaryContactEmail:     "jane@acme.com",
		PhoneNumber:             "+1 787 555 1234",
		CountryRegion:           "PR",
		Status:                  "active",
		OnboardingManagerUserID: &managerID,
	}).Return(data_access.ClientDetails{
		ClientID:                "client-001",
		Name:                    "Acme",
		Status:                  "active",
		OnboardingManagerUserID: &managerID,
	}, nil)

	svc := NewClientService(users, clients)
	out, err := svc.UpdateClient(ctx, actor, UpdateClientInput{
		ClientID:                "client-001",
		OnboardingManagerUserID: &managerID,
	})

	require.NoError(t, err)
	require.Equal(t, &managerID, out.Client.OnboardingManagerUserID)
}
