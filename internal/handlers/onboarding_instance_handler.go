package handlers

import (
	"log"
	"net/http"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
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
}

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
	})
	if err != nil {
		log.Printf("CreateOnboardingInstance error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid onboarding_instance payload"})
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "conflict"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create onboarding_instance"})
		}
		return
	}

	c.JSON(http.StatusCreated, out.OnboardingInstance)
}
