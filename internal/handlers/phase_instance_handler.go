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
}

type PhaseInstanceHTTP struct {
	Svc PhaseInstanceCreator
}

type CreatePhaseInstanceRequest struct {
	InstanceID      string  `json:"instance_id" binding:"required"`
	PhaseTemplateID string  `json:"phase_template_id" binding:"required"`
	Status          *string `json:"status"`
}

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
