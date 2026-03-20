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

type StepInstanceCreator interface {
	CreateStepInstance(ctx context.Context, actorUserID string, in services.CreateStepInstanceInput) (services.CreateStepInstanceResult, error)
	CreateClientStep(ctx context.Context, actorUserID string, in services.CreateClientStepInput) (services.CreateStepInstanceResult, error)
	AssignStepOwner(ctx context.Context, actorUserID string, in services.AssignStepOwnerInput) (services.AssignStepOwnerResult, error)
	UpdateStepStatus(ctx context.Context, actorUserID string, in services.UpdateStepStatusInput) (services.UpdateStepStatusResult, error)
}

type StepInstanceHTTP struct {
	Svc StepInstanceCreator
}

type CreateStepInstanceRequest struct {
	PhaseInstanceID string  `json:"phase_instance_id" binding:"required"`
	StepTemplateID  string  `json:"step_template_id" binding:"required"`
	Status          *string `json:"status"`
	Responsibility  *string `json:"responsibility"`
	OwnerUserID     *string `json:"owner_user_id"`
}

type CreateClientStepRequest struct {
	Name           string  `json:"name" binding:"required"`
	StepOrder      *int    `json:"step_order"`
	Status         *string `json:"status"`
	Responsibility *string `json:"responsibility"`
	OwnerUserID    *string `json:"owner_user_id"`
}

type AssignStepOwnerRequest struct {
	OwnerUserID string  `json:"owner_user_id" binding:"required"`
	Reason      *string `json:"reason"`
}

type UpdateStepStatusRequest struct {
	Status           string  `json:"status" binding:"required"`
	CompletionMethod *string `json:"completion_method"`
}

func (h *StepInstanceHTTP) CreateStepInstance(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateStepInstanceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := ""
	if req.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}

	responsibility := ""
	if req.Responsibility != nil {
		responsibility = strings.ToLower(strings.TrimSpace(*req.Responsibility))
	}

	var ownerUserID *string
	if req.OwnerUserID != nil {
		owner := strings.TrimSpace(*req.OwnerUserID)
		ownerUserID = &owner
	}

	out, err := h.Svc.CreateStepInstance(c.Request.Context(), actorUserID, services.CreateStepInstanceInput{
		PhaseInstanceID: req.PhaseInstanceID,
		StepTemplateID:  req.StepTemplateID,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     ownerUserID,
	})
	if err != nil {
		log.Printf("CreateStepInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_instance payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "step_instance already exists"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase instance or step template not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create step_instance"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.StepInstance)
}

func (h *StepInstanceHTTP) AssignStepOwner(c *gin.Context) {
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

	var req AssignStepOwnerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ownerUserID := strings.TrimSpace(req.OwnerUserID)
	reason := (*string)(nil)
	if req.Reason != nil {
		trimmed := strings.TrimSpace(*req.Reason)
		reason = &trimmed
	}

	out, err := h.Svc.AssignStepOwner(c.Request.Context(), actorUserID, services.AssignStepOwnerInput{
		StepInstanceID: stepInstanceID,
		OwnerUserID:    ownerUserID,
		Reason:         reason,
	})
	if err != nil {
		log.Printf("AssignStepOwner error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid owner assignment"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign step owner"})
		}
		return
	}

	c.JSON(http.StatusOK, out.StepInstance)
}

func (h *StepInstanceHTTP) CreateClientStep(c *gin.Context) {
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

	var req CreateClientStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := ""
	if req.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}

	responsibility := ""
	if req.Responsibility != nil {
		responsibility = strings.ToLower(strings.TrimSpace(*req.Responsibility))
	}

	var ownerUserID *string
	if req.OwnerUserID != nil {
		owner := strings.TrimSpace(*req.OwnerUserID)
		ownerUserID = &owner
	}

	out, err := h.Svc.CreateClientStep(c.Request.Context(), actorUserID, services.CreateClientStepInput{
		PhaseInstanceID: phaseInstanceID,
		Name:            strings.TrimSpace(req.Name),
		StepOrder:       req.StepOrder,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     ownerUserID,
	})
	if err != nil {
		log.Printf("CreateClientStep error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid client step payload"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create client step"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.StepInstance)
}

func (h *StepInstanceHTTP) UpdateStepStatus(c *gin.Context) {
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

	var req UpdateStepStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := strings.ToLower(strings.TrimSpace(req.Status))
	completionMethod := ""
	if req.CompletionMethod != nil {
		completionMethod = strings.ToLower(strings.TrimSpace(*req.CompletionMethod))
	}

	out, err := h.Svc.UpdateStepStatus(c.Request.Context(), actorUserID, services.UpdateStepStatusInput{
		StepInstanceID:   stepInstanceID,
		Status:           status,
		CompletionMethod: completionMethod,
	})
	if err != nil {
		log.Printf("UpdateStepStatus error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid status transition"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "step status conflict"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update step status"})
		}
		return
	}

	c.JSON(http.StatusOK, out)
}
