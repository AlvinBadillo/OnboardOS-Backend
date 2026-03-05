package handlers

import (
	"context"
	"net/http"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type PhaseTemplateCreator interface {
	AddPhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in services.AddPhaseToOnboardingTemplateInput) (services.AddPhaseToOnboardingTemplateResult, error)
	ReusePhaseToOnboardingTemplate(ctx context.Context, actorUserID string, in services.ReusePhaseToOnboardingTemplateInput) (services.ReusePhaseToOnboardingTemplateResult, error)
	ListPhaseTemplates(ctx context.Context, actorUserID string) (services.ListPhaseTemplatesResult, error)
}

type PhaseTemplateHTTP struct {
	Svc PhaseTemplateCreator
}

type AddPhaseToOnboardingTemplateRequest struct {
	Name       string                                `json:"name" binding:"required"`
	PhaseOrder *int                                  `json:"phase_order"`
	Tasks      []CreateOnboardingTemplateTaskRequest `json:"tasks" binding:"required"`
}

type ReusePhaseToOnboardingTemplateRequest struct {
	SourcePhaseTemplateID string `json:"source_phase_template_id" binding:"required"`
	PhaseOrder            *int   `json:"phase_order"`
}

func (h *PhaseTemplateHTTP) AddPhaseToOnboardingTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	templateID := strings.TrimSpace(c.Param("template_id"))
	if templateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		return
	}

	var req AddPhaseToOnboardingTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	tasks := make([]services.CreateOnboardingTemplateTaskInput, 0, len(req.Tasks))
	for _, task := range req.Tasks {
		isMandatory := true
		if task.IsMandatory != nil {
			isMandatory = *task.IsMandatory
		}
		tasks = append(tasks, services.CreateOnboardingTemplateTaskInput{
			Name:               task.Name,
			IsMandatory:        isMandatory,
			RequiresApproval:   task.RequiresApproval,
			RequiresAttachment: task.RequiresAttachment,
		})
	}

	out, err := h.Svc.AddPhaseToOnboardingTemplate(c.Request.Context(), actorUserID, services.AddPhaseToOnboardingTemplateInput{
		TemplateID: templateID,
		Name:       req.Name,
		PhaseOrder: req.PhaseOrder,
		Tasks:      tasks,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_template not found"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "failed to place phase at requested order"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add phase to onboarding_template"})
			return
		}
	}

	c.JSON(http.StatusCreated, out.Phase)
}

func (h *PhaseTemplateHTTP) ReusePhaseToOnboardingTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	templateID := strings.TrimSpace(c.Param("template_id"))
	if templateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		return
	}

	var req ReusePhaseToOnboardingTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.ReusePhaseToOnboardingTemplate(c.Request.Context(), actorUserID, services.ReusePhaseToOnboardingTemplateInput{
		TemplateID:            templateID,
		SourcePhaseTemplateID: req.SourcePhaseTemplateID,
		PhaseOrder:            req.PhaseOrder,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "resource not found"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "failed to place phase at requested order"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template reuse payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reuse phase_template"})
			return
		}
	}

	c.JSON(http.StatusCreated, out.Phase)
}

func (h *PhaseTemplateHTTP) ListPhaseTemplates(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	out, err := h.Svc.ListPhaseTemplates(c.Request.Context(), actorUserID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list phase_templates"})
			return
		}
	}
	c.JSON(http.StatusOK, out.Phases)
}
