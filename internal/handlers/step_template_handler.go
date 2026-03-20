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
	GetStepTemplateByID(ctx context.Context, actorUserID string, stepTemplateID string) (services.GetStepTemplateByIDResult, error)
	UpdateStepTemplate(ctx context.Context, actorUserID string, in services.UpdateStepTemplateInput) (services.UpdateStepTemplateResult, error)
	DeleteStepTemplate(ctx context.Context, actorUserID string, stepTemplateID string) error
	ReorderStepsInPhase(ctx context.Context, actorUserID string, in services.ReorderStepsInPhaseInput) error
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

type UpdateStepTemplateRequest struct {
	Name               *string `json:"name"`
	IsMandatory        *bool   `json:"is_mandatory"`
	RequiresApproval   *bool   `json:"requires_approval"`
	RequiresAttachment *bool   `json:"requires_attachment"`
}

type ReorderStepsInPhaseRequest struct {
	StepTemplateIDs []string `json:"step_template_ids" binding:"required"`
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

func (h *StepTemplateHTTP) GetStepTemplateByID(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	stepTemplateID := strings.TrimSpace(c.Param("step_template_id"))
	if stepTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template_id"})
		return
	}

	out, err := h.Svc.GetStepTemplateByID(c.Request.Context(), actorUserID, stepTemplateID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template_id"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get step_template"})
			return
		}
	}
	c.JSON(http.StatusOK, out.Step)
}

func (h *StepTemplateHTTP) UpdateStepTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	stepTemplateID := strings.TrimSpace(c.Param("step_template_id"))
	if stepTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template_id"})
		return
	}

	var req UpdateStepTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.UpdateStepTemplate(c.Request.Context(), actorUserID, services.UpdateStepTemplateInput{
		StepTemplateID:     stepTemplateID,
		Name:               req.Name,
		IsMandatory:        req.IsMandatory,
		RequiresApproval:   req.RequiresApproval,
		RequiresAttachment: req.RequiresAttachment,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template update payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update step_template"})
			return
		}
	}
	c.JSON(http.StatusOK, out.Step)
}

func (h *StepTemplateHTTP) DeleteStepTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	stepTemplateID := strings.TrimSpace(c.Param("step_template_id"))
	if stepTemplateID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template_id"})
		return
	}

	if err := h.Svc.DeleteStepTemplate(c.Request.Context(), actorUserID, stepTemplateID); err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_template_id"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete step_template"})
			return
		}
	}
	c.Status(http.StatusNoContent)
}

func (h *StepTemplateHTTP) ReorderStepsInPhase(c *gin.Context) {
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

	var req ReorderStepsInPhaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Svc.ReorderStepsInPhase(c.Request.Context(), actorUserID, services.ReorderStepsInPhaseInput{
		PhaseTemplateID: phaseTemplateID,
		StepTemplateIDs: req.StepTemplateIDs,
	}); err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step reorder payload: provide all step_template_ids for this phase exactly once"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "step reorder conflict: refresh template data and retry"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reorder step_templates due to an unexpected server error"})
			return
		}
	}
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
