package handlers

import (
	"net/http"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func setupClientRouter(h *ClientHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()

	group := r.Group("/")
	if withUser {
		group.Use(testkit.AttachUser("user-123"))
	}
	group.POST("/clients", h.CreateClient)
	group.GET("/clients", h.ListClients)
	group.GET("/clients/:client_id", h.GetClientByID)
	group.PATCH("/clients/:client_id", h.UpdateClient)

	return r
}

func TestCreateClient_Unauthorized_NoUserID(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}

	r := setupClientRouter(h, false) // no middleware setting user_id

	body := testkit.MustJSON(t, map[string]any{
		"name":                  "Acme",
		"business_email":        "biz@acme.com",
		"primary_contact_name":  "Jane",
		"primary_contact_email": "jane@acme.com",
		"phone_number":          "+1 787 555 1234",
		"country_region":        "PR",
		"confirm_duplicate":     true,
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/clients", body)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateClient_BadRequest_InvalidBusinessEmail(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}

	r := setupClientRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{
		"name":                  "Acme",
		"business_email":        "not-an-email",
		"primary_contact_name":  "Jane",
		"primary_contact_email": "jane@acme.com",
		"phone_number":          "+1 787 555 1234",
		"country_region":        "PR",
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/clients", body)
	require.Equal(t, http.StatusBadRequest, w.Code)

	// Service should never be called if validation fails
	mockSvc.AssertNotCalled(t, "CreateClient")
}

func TestCreateClient_Conflict_DuplicateNeedsConfirm(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	// Arrange: service returns warnings + ErrDuplicateNeedsConfirm
	mockSvc.
		On("CreateClient", mock.Anything, "user-123", mock.AnythingOfType("services.CreateClientInput")).
		Return(services.CreateClientResult{
			Warnings: []data_access.DuplicateMatch{
				// You can fill realistic fields later; we only need it to marshal.
			},
		}, models.ErrDuplicateNeedsConfirm)

	body := testkit.MustJSON(t, map[string]any{
		"name":                  "Acme",
		"business_email":        "biz@acme.com",
		"primary_contact_name":  "Jane",
		"primary_contact_email": "jane@acme.com",
		"phone_number":          "+1 787 555 1234",
		"country_region":        "PR",
		"confirm_duplicate":     false,
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/clients", body)
	require.Equal(t, http.StatusConflict, w.Code)

	// Assert response has the expected flags
	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "potential duplicate detected", resp["error"])
	require.Equal(t, true, resp["requires_confirmation"])
	require.NotNil(t, resp["matches"])
}

func TestCreateClient_Created_201(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	created := data_access.CreatedClient{
		ClientID: "client-001",
		Name:     "Acme",
		Status:   "draft",
		// CreatedAt can be omitted if your CreatedClient type has it; marshal will handle zero-time too.
	}

	mockSvc.
		On("CreateClient", mock.Anything, "user-123", mock.AnythingOfType("services.CreateClientInput")).
		Return(services.CreateClientResult{Client: created}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":                  "Acme",
		"business_email":        "biz@acme.com",
		"primary_contact_name":  "Jane",
		"primary_contact_email": "jane@acme.com",
		"phone_number":          "+1 787 555 1234",
		"country_region":        "PR",
		"confirm_duplicate":     true,
	})

	w := testkit.DoJSON(t, r, http.MethodPost, "/clients", body)
	require.Equal(t, http.StatusCreated, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "client-001", resp["client_id"])
	require.Equal(t, "Acme", resp["name"])
	require.Equal(t, "draft", resp["status"])
}

func TestListClients_OK(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	mockSvc.
		On("ListClients", mock.Anything, "user-123", services.ListClientsInput{Search: "ac", Assignment: "", Limit: 10, Offset: 0}).
		Return(services.ListClientsResult{
			Clients: []data_access.CreatedClient{{ClientID: "client-001", Name: "Acme", Status: "draft"}},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/clients?search=ac&limit=10&offset=0", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "client-001", resp[0]["client_id"])
}

func TestGetClientByID_NotFound(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	mockSvc.
		On("GetClientByID", mock.Anything, "user-123", "missing-id").
		Return(services.GetClientByIDResult{}, models.ErrNotFound)

	w := testkit.DoJSON(t, r, http.MethodGet, "/clients/missing-id", nil)
	require.Equal(t, http.StatusNotFound, w.Code)
}

func TestGetClientByID_OK_IncludesOnboardingInstanceMetadata(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	instanceID := "instance-001"
	templateID := "template-001"
	onboardingStatus := "active"

	mockSvc.
		On("GetClientByID", mock.Anything, "user-123", "client-001").
		Return(services.GetClientByIDResult{
			Client: data_access.ClientDetails{
				ClientID:             "client-001",
				Name:                 "Acme",
				OnboardingInstanceID: &instanceID,
				OnboardingTemplateID: &templateID,
				OnboardingStatus:     &onboardingStatus,
			},
		}, nil)

	w := testkit.DoJSON(t, r, http.MethodGet, "/clients/client-001", nil)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "instance-001", resp["onboarding_instance_id"])
	require.Equal(t, "template-001", resp["onboarding_template_id"])
	require.Equal(t, "active", resp["onboarding_status"])
}

func TestUpdateClient_OK(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	mockSvc.
		On("UpdateClient", mock.Anything, "user-123", mock.MatchedBy(func(in services.UpdateClientInput) bool {
			return in.ClientID == "client-001" &&
				in.OnboardingManagerUserID != nil &&
				*in.OnboardingManagerUserID == "manager-123"
		})).
		Return(services.UpdateClientResult{
			Client: data_access.ClientDetails{
				ClientID:                "client-001",
				Name:                    "Acme Updated",
				Status:                  "active",
				OnboardingManagerUserID: ptrString("manager-123"),
			},
		}, nil)

	body := testkit.MustJSON(t, map[string]any{
		"name":                       "Acme Updated",
		"business_email":             "updated@acme.com",
		"primary_contact_name":       "Jane Updated",
		"primary_contact_email":      "jane.updated@acme.com",
		"phone_number":               "+1 787 555 9999",
		"country_region":             "US",
		"secondary_contact_name":     "",
		"status":                     "active",
		"onboarding_manager_user_id": " manager-123 ",
	})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/clients/client-001", body)
	require.Equal(t, http.StatusOK, w.Code)

	resp := testkit.MustUnmarshal[map[string]any](t, testkit.MustBytes(t, w))
	require.Equal(t, "Acme Updated", resp["name"])
	require.Equal(t, "active", resp["status"])
	require.Equal(t, "manager-123", resp["onboarding_manager_user_id"])
}

func TestUpdateClient_BadRequest_InvalidStatus(t *testing.T) {
	mockSvc := new(MockClientCreator)
	h := &ClientHTTP{Svc: mockSvc}
	r := setupClientRouter(h, true)

	body := testkit.MustJSON(t, map[string]any{
		"status": "paused",
	})

	w := testkit.DoJSON(t, r, http.MethodPatch, "/clients/client-001", body)
	require.Equal(t, http.StatusBadRequest, w.Code)
	mockSvc.AssertNotCalled(t, "UpdateClient")
}

func ptrString(v string) *string {
	return &v
}
