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

type PhaseInstanceCreator interface {
	CreatePhaseInstance(ctx context.Context, actorUserID string, in services.CreatePhaseInstanceInput) (services.CreatePhaseInstanceResult, error)
	CreateClientPhase(ctx context.Context, actorUserID string, in services.CreateClientPhaseInput) (services.CreateClientPhaseResult, error)
	UpdateClientPhase(ctx context.Context, actorUserID string, in services.UpdateClientPhaseInput) (services.UpdateClientPhaseResult, error)
	DeleteClientPhase(ctx context.Context, actorUserID string, in services.DeleteClientPhaseInput) error
	CompletePhase(ctx context.Context, actorUserID string, in services.CompletePhaseInput) (services.CompletePhaseResult, error)
}

type PhaseInstanceHTTP struct {
	Svc PhaseInstanceCreator
}

type CreatePhaseInstanceRequest struct {
	InstanceID      string  `json:"instance_id" binding:"required"`
	PhaseTemplateID string  `json:"phase_template_id" binding:"required"`
	Status          *string `json:"status"`
}

type CreateClientPhaseRequest struct {
	Name               string  `json:"name" binding:"required"`
	Description        *string `json:"description"`
	SequencePosition   int     `json:"sequence_position"`
	TargetDurationDays *int    `json:"target_duration_days"`
	InternalNotes      *string `json:"internal_notes"`
}

type UpdateClientPhaseRequest struct {
	Name               string  `json:"name" binding:"required"`
	Description        *string `json:"description"`
	TargetDurationDays *int    `json:"target_duration_days"`
	InternalNotes      *string `json:"internal_notes"`
}

type DeleteClientPhaseRequest struct {
	Reason *string `json:"reason"`
}

type CompletePhaseRequest struct {
	Reason   string `json:"reason"`
	Override bool   `json:"override"`
}

// CreatePhaseInstance godoc
// @Summary Create phase instance
// @Description Adds a template-backed phase instance to an onboarding instance.
// @Tags Phase Instances
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param request body CreatePhaseInstanceRequest true "Phase instance payload"
// @Success 201 {object} models.PhaseInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-instances [post]
func (h *PhaseInstanceHTTP) CreatePhaseInstance(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreatePhaseInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := ""
	if req.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}

	out, err := h.Svc.CreatePhaseInstance(c.Request.Context(), actorUserID, services.CreatePhaseInstanceInput{
		InstanceID:      req.InstanceID,
		PhaseTemplateID: req.PhaseTemplateID,
		Status:          status,
	})
	if err != nil {
		log.Printf("CreatePhaseInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_instance payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "phase_instance already exists"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding instance or phase template not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create phase_instance"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.PhaseInstance)
}

// CreateClientPhase godoc
// @Summary Create client-specific phase
// @Description Adds a client-specific phase to an onboarding instance.
// @Tags Phase Instances
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param instance_id path string true "Onboarding instance ID"
// @Param request body CreateClientPhaseRequest true "Client phase payload"
// @Success 201 {object} models.PhaseInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-instances/{instance_id}/phases [post]
func (h *PhaseInstanceHTTP) CreateClientPhase(c *gin.Context) {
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

	var req CreateClientPhaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.CreateClientPhase(c.Request.Context(), actorUserID, services.CreateClientPhaseInput{
		InstanceID:         instanceID,
		Name:               req.Name,
		Description:        req.Description,
		SequencePosition:   req.SequencePosition,
		TargetDurationDays: req.TargetDurationDays,
		InternalNotes:      req.InternalNotes,
	})
	if err != nil {
		log.Printf("CreateClientPhase error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client phase payload"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create client phase"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.PhaseInstance)
}

// UpdateClientPhase godoc
// @Summary Update client-specific phase
// @Description Updates a client-specific phase instance.
// @Tags Phase Instances
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param phase_instance_id path string true "Phase instance ID"
// @Param request body UpdateClientPhaseRequest true "Client phase update payload"
// @Success 200 {object} models.PhaseInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-instances/{phase_instance_id}/client [patch]
func (h *PhaseInstanceHTTP) UpdateClientPhase(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	phaseInstanceID := strings.TrimSpace(c.Param("phase_instance_id"))
	if phaseInstanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_instance_id"})
		return
	}

	var req UpdateClientPhaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.UpdateClientPhase(c.Request.Context(), actorUserID, services.UpdateClientPhaseInput{
		PhaseInstanceID:    phaseInstanceID,
		Name:               req.Name,
		Description:        req.Description,
		TargetDurationDays: req.TargetDurationDays,
		InternalNotes:      req.InternalNotes,
	})
	if err != nil {
		log.Printf("UpdateClientPhase error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client phase payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "completed phases cannot be edited"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update client phase"})
		}
		return
	}

	c.JSON(http.StatusOK, out.PhaseInstance)
}

// DeleteClientPhase godoc
// @Summary Delete client-specific phase
// @Description Deletes a client-specific phase instance when business rules allow it.
// @Tags Phase Instances
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param phase_instance_id path string true "Phase instance ID"
// @Param request body DeleteClientPhaseRequest false "Optional deletion reason"
// @Success 200 {object} StatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-instances/{phase_instance_id}/client [delete]
func (h *PhaseInstanceHTTP) DeleteClientPhase(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	phaseInstanceID := strings.TrimSpace(c.Param("phase_instance_id"))
	if phaseInstanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_instance_id"})
		return
	}

	var req DeleteClientPhaseRequest
	_ = c.ShouldBindJSON(&req)

	if err := h.Svc.DeleteClientPhase(c.Request.Context(), actorUserID, services.DeleteClientPhaseInput{
		PhaseInstanceID: phaseInstanceID,
		Reason:          req.Reason,
	}); err != nil {
		log.Printf("DeleteClientPhase error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client phase"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "completed phases cannot be deleted"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete client phase"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "deleted"})
}

// CompletePhase godoc
// @Summary Complete phase
// @Description Marks a phase instance as completed and reports whether downstream phase activation or onboarding completion occurred.
// @Tags Phase Instances
// @Accept json
// @Produce json
// @Security DevUserIDAuth
// @Param phase_instance_id path string true "Phase instance ID"
// @Param request body CompletePhaseRequest false "Phase completion payload"
// @Success 200 {object} services.CompletePhaseResult
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-instances/{phase_instance_id}/complete [patch]
func (h *PhaseInstanceHTTP) CompletePhase(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	phaseInstanceID := strings.TrimSpace(c.Param("phase_instance_id"))
	if phaseInstanceID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_instance_id"})
		return
	}

	var req CompletePhaseRequest
	_ = c.ShouldBindJSON(&req)

	out, err := h.Svc.CompletePhase(c.Request.Context(), actorUserID, services.CompletePhaseInput{
		PhaseInstanceID: phaseInstanceID,
		Reason:          strings.TrimSpace(req.Reason),
		Override:        req.Override,
	})
	if err != nil {
		log.Printf("CompletePhase error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "phase has incomplete tasks or invalid request"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "phase is already completed"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to complete phase"})
		}
		return
	}

	c.JSON(http.StatusOK, out)
}
