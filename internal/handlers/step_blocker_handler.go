package handlers

import (
	"context"
	"log"
	"net/http"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type StepBlockerCreator interface {
	CreateStepBlocker(ctx context.Context, actorUserID string, in services.CreateStepBlockerInput) (services.CreateStepBlockerResult, error)
	UpdateStepBlockerStatus(ctx context.Context, actorUserID string, in services.UpdateStepBlockerStatusInput) (services.UpdateStepBlockerStatusResult, error)
	CloseStepBlocker(ctx context.Context, actorUserID string, in services.CloseStepBlockerInput) (services.CloseStepBlockerResult, error)
}

type StepBlockerHTTP struct {
	Svc StepBlockerCreator
}

type CreateStepBlockerRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
}

type UpdateStepBlockerStatusRequest struct {
	Status          string  `json:"status" binding:"required"`
	ResolutionNotes *string `json:"resolution_notes"`
	Reason          *string `json:"reason"`
}

type CloseStepBlockerRequest struct {
	ResolutionNotes string  `json:"resolution_notes" binding:"required"`
	Reason          *string `json:"reason"`
}

// CreateStepBlocker godoc
// @Summary Create step blocker
// @Description Creates a blocker for a step instance.
// @Tags Step Blockers
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param step_instance_id path string true "Step instance ID"
// @Param request body CreateStepBlockerRequest true "Step blocker payload"
// @Success 201 {object} models.StepBlocker
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-instances/{step_instance_id}/blockers [post]
func (h *StepBlockerHTTP) CreateStepBlocker(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	stepInstanceID := strings.TrimSpace(c.Param("step_instance_id"))
	if stepInstanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_instance_id"})
		return
	}

	var req CreateStepBlockerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.CreateStepBlocker(c.Request.Context(), actorUserID, services.CreateStepBlockerInput{
		StepInstanceID: stepInstanceID,
		Title:          strings.TrimSpace(req.Title),
		Description:    req.Description,
	})
	if err != nil {
		log.Printf("CreateStepBlocker error: %v", err)
		h.mapBlockerError(c, err, "step instance not found", "invalid blocker payload", "failed to create blocker")
		return
	}

	c.JSON(http.StatusCreated, out.Blocker)
}

// UpdateStepBlockerStatus godoc
// @Summary Update step blocker status
// @Description Updates the status of an existing step blocker.
// @Tags Step Blockers
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param blocker_id path string true "Blocker ID"
// @Param request body UpdateStepBlockerStatusRequest true "Step blocker status payload"
// @Success 200 {object} models.StepBlocker
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-blockers/{blocker_id}/status [patch]
func (h *StepBlockerHTTP) UpdateStepBlockerStatus(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	blockerID := strings.TrimSpace(c.Param("blocker_id"))
	if blockerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid blocker_id"})
		return
	}

	var req UpdateStepBlockerStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.UpdateStepBlockerStatus(c.Request.Context(), actorUserID, services.UpdateStepBlockerStatusInput{
		BlockerID:       blockerID,
		Status:          strings.TrimSpace(req.Status),
		ResolutionNotes: req.ResolutionNotes,
		Reason:          req.Reason,
	})
	if err != nil {
		log.Printf("UpdateStepBlockerStatus error: %v", err)
		h.mapBlockerError(c, err, "blocker not found", "invalid blocker status update", "failed to update blocker status")
		return
	}

	c.JSON(http.StatusOK, out.Blocker)
}

// CloseStepBlocker godoc
// @Summary Close step blocker
// @Description Resolves a step blocker with required resolution notes.
// @Tags Step Blockers
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param blocker_id path string true "Blocker ID"
// @Param request body CloseStepBlockerRequest true "Step blocker close payload"
// @Success 200 {object} models.StepBlocker
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-blockers/{blocker_id}/close [post]
func (h *StepBlockerHTTP) CloseStepBlocker(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	blockerID := strings.TrimSpace(c.Param("blocker_id"))
	if blockerID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid blocker_id"})
		return
	}

	var req CloseStepBlockerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.CloseStepBlocker(c.Request.Context(), actorUserID, services.CloseStepBlockerInput{
		BlockerID:       blockerID,
		ResolutionNotes: strings.TrimSpace(req.ResolutionNotes),
		Reason:          req.Reason,
	})
	if err != nil {
		log.Printf("CloseStepBlocker error: %v", err)
		h.mapBlockerError(c, err, "blocker not found", "invalid blocker close payload", "failed to close blocker")
		return
	}

	c.JSON(http.StatusOK, out.Blocker)
}

func (h *StepBlockerHTTP) mapBlockerError(c *gin.Context, err error, notFoundMsg, validationMsg, internalMsg string) {
	switch err {
	case models.ErrForbidden:
		c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
	case models.ErrValidation:
		c.JSON(http.StatusBadRequest, gin.H{"error": validationMsg})
	case models.ErrNotFound:
		c.JSON(http.StatusNotFound, gin.H{"error": notFoundMsg})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": internalMsg})
	}
}
