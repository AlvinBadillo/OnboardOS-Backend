package handlers

import (
	"context"
	"net/http"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ClientCreator interface {
	CreateClient(ctx context.Context, actorUserID string, in services.CreateClientInput) (services.CreateClientResult, error)
	ListClients(ctx context.Context, actorUserID string, in services.ListClientsInput) (services.ListClientsResult, error)
	GetClientByID(ctx context.Context, actorUserID string, clientID string) (services.GetClientByIDResult, error)
	UpdateClient(ctx context.Context, actorUserID string, in services.UpdateClientInput) (services.UpdateClientResult, error)
}

type ClientHTTP struct {
	Svc ClientCreator
}

type CreateClientRequest struct {
	Name                string `json:"name" binding:"required"`
	BusinessEmail       string `json:"business_email" binding:"required"`
	PrimaryContactName  string `json:"primary_contact_name" binding:"required"`
	PrimaryContactEmail string `json:"primary_contact_email" binding:"required"`
	PhoneNumber         string `json:"phone_number" binding:"required"`
	CountryRegion       string `json:"country_region" binding:"required"`

	SecondaryContactName  *string `json:"secondary_contact_name"`
	SecondaryContactEmail *string `json:"secondary_contact_email"`
	TimeZone              *string `json:"time_zone"`
	BillingAddress        *string `json:"billing_address"`
	Notes                 *string `json:"notes"`

	Status           *string `json:"status"`
	ConfirmDuplicate bool    `json:"confirm_duplicate"`
}

type UpdateClientRequest struct {
	Name                *string `json:"name"`
	BusinessEmail       *string `json:"business_email"`
	PrimaryContactName  *string `json:"primary_contact_name"`
	PrimaryContactEmail *string `json:"primary_contact_email"`
	PhoneNumber         *string `json:"phone_number"`
	CountryRegion       *string `json:"country_region"`

	SecondaryContactName  *string `json:"secondary_contact_name"`
	SecondaryContactEmail *string `json:"secondary_contact_email"`
	TimeZone              *string `json:"time_zone"`
	BillingAddress        *string `json:"billing_address"`
	Notes                 *string `json:"notes"`

	Status                  *string `json:"status"`
	OnboardingManagerUserID *string `json:"onboarding_manager_user_id"`
}

var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
var phoneRe = regexp.MustCompile(`^\+?[0-9][0-9 \-\(\)]{6,}$`)

// CreateClient godoc
// @Summary Create client
// @Description Creates a client. Potential duplicate matches return a 409 response unless confirm_duplicate is true.
// @Tags Clients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateClientRequest true "Client payload"
// @Success 201 {object} data_access.CreatedClient
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ClientCreateConflictResponse
// @Failure 500 {object} ErrorResponse
// @Router /clients [post]
func (h *ClientHTTP) CreateClient(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if !emailRe.MatchString(strings.TrimSpace(req.BusinessEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid business_email"})
		return
	}
	if !emailRe.MatchString(strings.TrimSpace(req.PrimaryContactEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid primary_contact_email"})
		return
	}
	if req.SecondaryContactEmail != nil && strings.TrimSpace(*req.SecondaryContactEmail) != "" &&
		!emailRe.MatchString(strings.TrimSpace(*req.SecondaryContactEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid secondary_contact_email"})
		return
	}
	if !phoneRe.MatchString(strings.TrimSpace(req.PhoneNumber)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phone_number"})
		return
	}

	status := "draft"
	if req.Status != nil && (*req.Status == "draft" || *req.Status == "active") {
		status = *req.Status
	}

	out, err := h.Svc.CreateClient(c.Request.Context(), actorUserID, services.CreateClientInput{
		Name:                  req.Name,
		BusinessEmail:         req.BusinessEmail,
		PrimaryContactName:    req.PrimaryContactName,
		PrimaryContactEmail:   req.PrimaryContactEmail,
		PhoneNumber:           req.PhoneNumber,
		CountryRegion:         req.CountryRegion,
		SecondaryContactName:  req.SecondaryContactName,
		SecondaryContactEmail: req.SecondaryContactEmail,
		TimeZone:              req.TimeZone,
		BillingAddress:        req.BillingAddress,
		Notes:                 req.Notes,
		Status:                status,
		ConfirmDuplicate:      req.ConfirmDuplicate,
	})

	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrDuplicateNeedsConfirm:
			c.JSON(http.StatusConflict, gin.H{
				"error":                 "potential duplicate detected",
				"requires_confirmation": true,
				"matches":               out.Warnings,
			})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "client already exists"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create client"})
			return
		}
	}

	c.JSON(http.StatusCreated, out.Client)
}

// ListClients godoc
// @Summary List clients
// @Description Returns clients with optional search and pagination. medido_admin and client_admin actors can list all clients; medido_onboarding_manager actors can list unassigned clients and clients assigned to them.
// @Tags Clients
// @Produce json
// @Security BearerAuth
// @Param search query string false "Filter by client name"
// @Param limit query int false "Maximum number of records to return"
// @Param offset query int false "Number of records to skip"
// @Success 200 {array} data_access.CreatedClient
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /clients [get]
func (h *ClientHTTP) ListClients(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit := 50
	offset := 0
	var err error
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
	}

	out, svcErr := h.Svc.ListClients(c.Request.Context(), actorUserID, services.ListClientsInput{
		Search:     strings.TrimSpace(c.Query("search")),
		Assignment: strings.TrimSpace(strings.ToLower(c.Query("assignment"))),
		Limit:      limit,
		Offset:     offset,
	})
	if svcErr != nil {
		switch svcErr {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query parameters"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list clients"})
		}
		return
	}
	c.JSON(http.StatusOK, out.Clients)
}

// GetClientByID godoc
// @Summary Get client by ID
// @Description Returns full client details for a single client, including latest onboarding metadata when available. medido_admin and client_admin actors can open any client; medido_onboarding_manager actors can open unassigned clients and clients assigned to them.
// @Tags Clients
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Success 200 {object} data_access.ClientDetails
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /clients/{client_id} [get]
func (h *ClientHTTP) GetClientByID(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	clientID := strings.TrimSpace(c.Param("client_id"))
	if clientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client_id"})
		return
	}

	out, err := h.Svc.GetClientByID(c.Request.Context(), actorUserID, clientID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load client"})
		}
		return
	}

	c.JSON(http.StatusOK, out.Client)
}

// UpdateClient godoc
// @Summary Update client
// @Description Updates editable client fields including contact information and status. Uses the same client visibility scoping as GET /clients/{client_id}.
// @Tags Clients
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param client_id path string true "Client ID"
// @Param request body UpdateClientRequest true "Client patch payload"
// @Success 200 {object} data_access.ClientDetails
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /clients/{client_id} [patch]
func (h *ClientHTTP) UpdateClient(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	clientID := strings.TrimSpace(c.Param("client_id"))
	if clientID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client_id"})
		return
	}

	var req UpdateClientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.BusinessEmail != nil && strings.TrimSpace(*req.BusinessEmail) != "" && !emailRe.MatchString(strings.TrimSpace(*req.BusinessEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid business_email"})
		return
	}
	if req.PrimaryContactEmail != nil && strings.TrimSpace(*req.PrimaryContactEmail) != "" && !emailRe.MatchString(strings.TrimSpace(*req.PrimaryContactEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid primary_contact_email"})
		return
	}
	if req.SecondaryContactEmail != nil && strings.TrimSpace(*req.SecondaryContactEmail) != "" && !emailRe.MatchString(strings.TrimSpace(*req.SecondaryContactEmail)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid secondary_contact_email"})
		return
	}
	if req.PhoneNumber != nil && strings.TrimSpace(*req.PhoneNumber) != "" && !phoneRe.MatchString(strings.TrimSpace(*req.PhoneNumber)) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phone_number"})
		return
	}
	if req.Status != nil && *req.Status != "draft" && *req.Status != "active" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status"})
		return
	}

	out, err := h.Svc.UpdateClient(c.Request.Context(), actorUserID, services.UpdateClientInput{
		ClientID:                clientID,
		Name:                    trimOptionalString(req.Name),
		BusinessEmail:           trimOptionalString(req.BusinessEmail),
		PrimaryContactName:      trimOptionalString(req.PrimaryContactName),
		PrimaryContactEmail:     trimOptionalString(req.PrimaryContactEmail),
		PhoneNumber:             trimOptionalString(req.PhoneNumber),
		CountryRegion:           trimOptionalString(req.CountryRegion),
		SecondaryContactName:    trimOptionalString(req.SecondaryContactName),
		SecondaryContactEmail:   trimOptionalString(req.SecondaryContactEmail),
		TimeZone:                trimOptionalString(req.TimeZone),
		BillingAddress:          trimOptionalString(req.BillingAddress),
		Notes:                   trimOptionalString(req.Notes),
		Status:                  trimOptionalString(req.Status),
		OnboardingManagerUserID: trimOptionalString(req.OnboardingManagerUserID),
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "client already exists"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "client not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update client"})
		}
		return
	}

	c.JSON(http.StatusOK, out.Client)
}

func trimOptionalString(value *string) *string {
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	return &trimmed
}
