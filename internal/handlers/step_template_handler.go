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
	Name               string  `json:"name" binding:"required"`
	Description        *string `json:"description"`
	StepOrder          *int    `json:"step_order"`
	IsMandatory        *bool   `json:"is_mandatory"`
	RequiresApproval   bool    `json:"requires_approval"`
	RequiresAttachment bool    `json:"requires_attachment"`
}

type ReuseStepToPhaseTemplateRequest struct {
	SourceStepTemplateID   string `json:"source_step_template_id"`
	SourceStepDefinitionID string `json:"source_step_definition_id"`
	StepOrder              *int   `json:"step_order"`
}

type UpdateStepTemplateRequest struct {
	Name               *string `json:"name"`
	Description        *string `json:"description"`
	IsMandatory        *bool   `json:"is_mandatory"`
	RequiresApproval   *bool   `json:"requires_approval"`
	RequiresAttachment *bool   `json:"requires_attachment"`
}

type ReorderStepsInPhaseRequest struct {
	StepTemplateIDs []string `json:"step_template_ids" binding:"required"`
}

// AddStepToPhaseTemplate godoc
// @Summary Add step template to phase template
// @Description Creates a new step template under a phase template.
// @Tags Step Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Param request body AddStepToPhaseTemplateRequest true "Step template payload"
// @Success 201 {object} models.OnboardingTemplateStep
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id}/steps [post]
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
		Description:        req.Description,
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

// ReuseStepToPhaseTemplate godoc
// @Summary Reuse step template
// @Description Reuses an existing step template inside another phase template.
// @Tags Step Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Param request body ReuseStepToPhaseTemplateRequest true "Step template reuse payload"
// @Success 201 {object} models.OnboardingTemplateStep
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id}/steps/reuse [post]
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
		PhaseTemplateID:        phaseTemplateID,
		SourceStepTemplateID:   req.SourceStepTemplateID,
		SourceStepDefinitionID: req.SourceStepDefinitionID,
		StepOrder:              req.StepOrder,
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

// ListStepTemplates godoc
// @Summary List step templates
// @Description Returns the step template catalog across phase templates.
// @Tags Step Templates
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.StepTemplateCatalogItem
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-templates [get]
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

// GetStepTemplateByID godoc
// @Summary Get step template by ID
// @Description Returns a single step template catalog entry.
// @Tags Step Templates
// @Produce json
// @Security BearerAuth
// @Param step_template_id path string true "Step template ID"
// @Success 200 {object} models.StepTemplateCatalogItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-templates/{step_template_id} [get]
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

// UpdateStepTemplate godoc
// @Summary Update step template
// @Description Updates the editable fields of a step template.
// @Tags Step Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param step_template_id path string true "Step template ID"
// @Param request body UpdateStepTemplateRequest true "Step template update payload"
// @Success 200 {object} models.OnboardingTemplateStep
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-templates/{step_template_id} [patch]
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
		Description:        req.Description,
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

// DeleteStepTemplate godoc
// @Summary Delete step template
// @Description Deletes a step template by ID.
// @Tags Step Templates
// @Produce json
// @Security BearerAuth
// @Param step_template_id path string true "Step template ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-templates/{step_template_id} [delete]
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

// ReorderStepsInPhase godoc
// @Summary Reorder step templates
// @Description Reorders all step templates inside a phase template.
// @Tags Step Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Param request body ReorderStepsInPhaseRequest true "Step reorder payload"
// @Success 200 {object} StatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id}/steps/reorder [post]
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
