package handlers

import (
	"log"
	"net/http"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type OnboardingInstanceHTTP struct {
	Svc *services.OnboardingInstanceService
}

type CreateOnboardingInstanceRequest struct {
	ClientID       string  `json:"client_id" binding:"required"`
	TemplateID     string  `json:"template_id" binding:"required"`
	Status         *string `json:"status"`
	Responsibility *string `json:"responsibility"`
	AdminOverride  bool    `json:"admin_override"`
	OverrideReason *string `json:"override_reason"`
}

type DeleteOnboardingInstanceRequest struct {
	Reason *string `json:"reason"`
}

// CreateOnboardingInstance godoc
// @Summary Create onboarding instance
// @Description Creates a live onboarding instance from a published onboarding template for an existing client.
// @Tags Onboarding Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateOnboardingInstanceRequest true "Onboarding instance payload"
// @Success 201 {object} models.OnboardingInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-instances [post]
func (h *OnboardingInstanceHTTP) CreateOnboardingInstance(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateOnboardingInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := ""
	if req.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}
	resp := ""
	if req.Responsibility != nil {
		resp = strings.ToLower(strings.TrimSpace(*req.Responsibility))
	}

	out, err := h.Svc.CreateOnboardingInstance(c.Request.Context(), actorUserID, services.CreateOnboardingInstanceInput{
		ClientID:       req.ClientID,
		TemplateID:     req.TemplateID,
		Status:         status,
		Responsibility: resp,
		AdminOverride:  req.AdminOverride,
		OverrideReason: strings.TrimSpace(derefString(req.OverrideReason)),
	})
	if err != nil {
		log.Printf("CreateOnboardingInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid onboarding_instance payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "client already has an active onboarding pipeline"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create onboarding_instance"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.OnboardingInstance)
}

func derefString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}

// GetOnboardingInstance godoc
// @Summary Get onboarding instance by ID
// @Description Returns an onboarding instance with nested phases, steps, blockers, and progress. medido_admin and client_admin actors can read any instance; medido_onboarding_manager actors are scoped to unassigned clients and clients assigned to them; client-linked users can read only their own client's instances.
// @Tags Onboarding Instances
// @Produce json
// @Security BearerAuth
// @Param instance_id path string true "Onboarding instance ID"
// @Success 200 {object} services.GetOnboardingInstanceResult
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-instances/{instance_id} [get]
func (h *OnboardingInstanceHTTP) GetOnboardingInstance(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	instanceID := strings.TrimSpace(c.Param("instance_id"))
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid instance_id"})
		return
	}

	out, err := h.Svc.GetOnboardingInstance(c.Request.Context(), actorUserID, instanceID)
	if err != nil {
		log.Printf("GetOnboardingInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid instance_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load onboarding_instance"})
		}
		return
	}

	c.JSON(http.StatusOK, out)
}

// DeleteOnboardingInstance godoc
// @Summary Delete onboarding instance
// @Description Permanently deletes an onboarding instance and all nested phase, step, blocker, and audit rows via cascading deletes. Allowed management actors: medido_admin, client_admin, medido_onboarding_manager.
// @Tags Onboarding Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param instance_id path string true "Onboarding instance ID"
// @Param request body DeleteOnboardingInstanceRequest false "Optional deletion reason placeholder"
// @Success 200 {object} StatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-instances/{instance_id} [delete]
func (h *OnboardingInstanceHTTP) DeleteOnboardingInstance(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	instanceID := strings.TrimSpace(c.Param("instance_id"))
	if instanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid instance_id"})
		return
	}

	var req DeleteOnboardingInstanceRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.Svc.DeleteOnboardingInstance(c.Request.Context(), actorUserID, instanceID); err != nil {
		log.Printf("DeleteOnboardingInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid instance_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete onboarding_instance"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// ListOnboardingInstances godoc
// @Summary List onboarding instances
// @Description Returns onboarding instances with computed progress and pagination. medido_admin and client_admin actors can list all instances; medido_onboarding_manager actors are scoped to unassigned clients and clients assigned to them; client-linked users can list only their own client's instances.
// @Tags Onboarding Instances
// @Produce json
// @Security BearerAuth
// @Param limit query int false "Maximum number of records to return"
// @Param offset query int false "Number of records to skip"
// @Success 200 {array} services.OnboardingInstanceListItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-instances [get]
func (h *OnboardingInstanceHTTP) ListOnboardingInstances(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit := 50
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
		limit = parsed
	}

	offset := 0
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
		offset = parsed
	}

	out, err := h.Svc.ListOnboardingInstances(c.Request.Context(), actorUserID, services.ListOnboardingInstancesInput{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		log.Printf("ListOnboardingInstances error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list onboarding_instances"})
		}
		return
	}

	c.JSON(http.StatusOK, out.Instances)
}
