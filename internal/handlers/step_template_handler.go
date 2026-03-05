package handlers

import (
	"context"
	"net/http"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type StepTemplateCreator interface {
	AddStepToPhaseTemplate(ctx context.Context, actorUserID string, in services.AddStepToPhaseTemplateInput) (services.AddStepToPhaseTemplateResult, error)
	ReuseStepToPhaseTemplate(ctx context.Context, actorUserID string, in services.ReuseStepToPhaseTemplateInput) (services.ReuseStepToPhaseTemplateResult, error)
	ListStepTemplates(ctx context.Context, actorUserID string) (services.ListStepTemplatesResult, error)
}

type StepTemplateHTTP struct {
	Svc StepTemplateCreator
}

type AddStepToPhaseTemplateRequest struct {
	Name               string `json:"name" binding:"required"`
	StepOrder          *int   `json:"step_order"`
	IsMandatory        *bool  `json:"is_mandatory"`
	RequiresApproval   bool   `json:"requires_approval"`
	RequiresAttachment bool   `json:"requires_attachment"`
}

type ReuseStepToPhaseTemplateRequest struct {
	SourceStepTemplateID string `json:"source_step_template_id" binding:"required"`
	StepOrder            *int   `json:"step_order"`
}

func (h *StepTemplateHTTP) AddStepToPhaseTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	phaseTemplateID := strings.TrimSpace(c.Param("phase_template_id"))
	if phaseTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template_id"})
		return
	}

	var req AddStepToPhaseTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	isMandatory := true
	if req.IsMandatory != nil {
		isMandatory = *req.IsMandatory
	}

	out, err := h.Svc.AddStepToPhaseTemplate(c.Request.Context(), actorUserID, services.AddStepToPhaseTemplateInput{
		PhaseTemplateID:    phaseTemplateID,
		Name:               req.Name,
		StepOrder:          req.StepOrder,
		IsMandatory:        isMandatory,
		RequiresApproval:   req.RequiresApproval,
		RequiresAttachment: req.RequiresAttachment,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase_template not found"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "failed to place step at requested order"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to add step_template"})
			return
		}
	}
	c.JSON(http.StatusCreated, out.Step)
}

func (h *StepTemplateHTTP) ReuseStepToPhaseTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	phaseTemplateID := strings.TrimSpace(c.Param("phase_template_id"))
	if phaseTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template_id"})
		return
	}

	var req ReuseStepToPhaseTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.ReuseStepToPhaseTemplate(c.Request.Context(), actorUserID, services.ReuseStepToPhaseTemplateInput{
		PhaseTemplateID:      phaseTemplateID,
		SourceStepTemplateID: req.SourceStepTemplateID,
		StepOrder:            req.StepOrder,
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
			c.JSON(http.StatusConflict, gin.H{"error": "failed to place step at requested order"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template reuse payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reuse step_template"})
			return
		}
	}
	c.JSON(http.StatusCreated, out.Step)
}

func (h *StepTemplateHTTP) ListStepTemplates(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	out, err := h.Svc.ListStepTemplates(c.Request.Context(), actorUserID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list step_templates"})
			return
		}
	}
	c.JSON(http.StatusOK, out.Steps)
}
