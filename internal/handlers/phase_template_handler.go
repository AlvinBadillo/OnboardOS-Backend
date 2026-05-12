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
	GetPhaseTemplateByID(ctx context.Context, actorUserID string, phaseTemplateID string) (services.GetPhaseTemplateByIDResult, error)
	UpdatePhaseTemplate(ctx context.Context, actorUserID string, in services.UpdatePhaseTemplateInput) (services.UpdatePhaseTemplateResult, error)
	DeletePhaseTemplate(ctx context.Context, actorUserID string, phaseTemplateID string) error
	ReorderPhasesInTemplate(ctx context.Context, actorUserID string, in services.ReorderPhasesInTemplateInput) error
}

type PhaseTemplateHTTP struct {
	Svc PhaseTemplateCreator
}

type AddPhaseToOnboardingTemplateRequest struct {
	Name        string                                `json:"name" binding:"required"`
	Description *string                               `json:"description"`
	PhaseOrder  *int                                  `json:"phase_order"`
	Tasks       []CreateOnboardingTemplateTaskRequest `json:"tasks" binding:"required"`
}

type ReusePhaseToOnboardingTemplateRequest struct {
	SourcePhaseTemplateID   string `json:"source_phase_template_id"`
	SourcePhaseDefinitionID string `json:"source_phase_definition_id"`
	PhaseOrder              *int   `json:"phase_order"`
}

type UpdatePhaseTemplateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	PhaseOrder  *int    `json:"phase_order"`
}

type ReorderPhasesInTemplateRequest struct {
	PhaseTemplateIDs []string `json:"phase_template_ids" binding:"required"`
}

// AddPhaseToOnboardingTemplate godoc
// @Summary Add phase template to onboarding template
// @Description Creates a new phase template under an onboarding template.
// @Tags Phase Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Param request body AddPhaseToOnboardingTemplateRequest true "Phase template payload"
// @Success 201 {object} models.OnboardingTemplatePhase
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id}/phases [post]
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
			Description:        task.Description,
			IsMandatory:        isMandatory,
			RequiresApproval:   task.RequiresApproval,
			RequiresAttachment: task.RequiresAttachment,
		})
	}

	out, err := h.Svc.AddPhaseToOnboardingTemplate(c.Request.Context(), actorUserID, services.AddPhaseToOnboardingTemplateInput{
		TemplateID:  templateID,
		Name:        req.Name,
		Description: req.Description,
		PhaseOrder:  req.PhaseOrder,
		Tasks:       tasks,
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

// ReusePhaseToOnboardingTemplate godoc
// @Summary Reuse phase template
// @Description Reuses an existing phase template inside another onboarding template.
// @Tags Phase Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Param request body ReusePhaseToOnboardingTemplateRequest true "Phase template reuse payload"
// @Success 201 {object} models.OnboardingTemplatePhase
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id}/phases/reuse [post]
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
		TemplateID:              templateID,
		SourcePhaseTemplateID:   req.SourcePhaseTemplateID,
		SourcePhaseDefinitionID: req.SourcePhaseDefinitionID,
		PhaseOrder:              req.PhaseOrder,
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

// ListPhaseTemplates godoc
// @Summary List phase templates
// @Description Returns the phase template catalog across onboarding templates.
// @Tags Phase Templates
// @Produce json
// @Security BearerAuth
// @Success 200 {array} models.PhaseTemplateCatalogItem
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates [get]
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

// GetPhaseTemplateByID godoc
// @Summary Get phase template by ID
// @Description Returns a single phase template catalog entry.
// @Tags Phase Templates
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Success 200 {object} models.PhaseTemplateCatalogItem
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id} [get]
func (h *PhaseTemplateHTTP) GetPhaseTemplateByID(c *gin.Context) {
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

	out, err := h.Svc.GetPhaseTemplateByID(c.Request.Context(), actorUserID, phaseTemplateID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template_id"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get phase_template"})
			return
		}
	}
	c.JSON(http.StatusOK, out.Phase)
}

// UpdatePhaseTemplate godoc
// @Summary Update phase template
// @Description Updates the name or order of a phase template.
// @Tags Phase Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Param request body UpdatePhaseTemplateRequest true "Phase template update payload"
// @Success 200 {object} models.OnboardingTemplatePhase
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id} [patch]
func (h *PhaseTemplateHTTP) UpdatePhaseTemplate(c *gin.Context) {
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

	var req UpdatePhaseTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.UpdatePhaseTemplate(c.Request.Context(), actorUserID, services.UpdatePhaseTemplateInput{
		PhaseTemplateID: phaseTemplateID,
		Name:            req.Name,
		Description:     req.Description,
		PhaseOrder:      req.PhaseOrder,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template update payload"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "failed to place phase at requested order"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update phase_template"})
			return
		}
	}

	c.JSON(http.StatusOK, out.Phase)
}

// DeletePhaseTemplate godoc
// @Summary Delete phase template
// @Description Deletes a phase template by ID.
// @Tags Phase Templates
// @Produce json
// @Security BearerAuth
// @Param phase_template_id path string true "Phase template ID"
// @Success 204 {string} string "No Content"
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-templates/{phase_template_id} [delete]
func (h *PhaseTemplateHTTP) DeletePhaseTemplate(c *gin.Context) {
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

	if err := h.Svc.DeletePhaseTemplate(c.Request.Context(), actorUserID, phaseTemplateID); err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "phase_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase_template_id"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete phase_template"})
			return
		}
	}
	c.Status(http.StatusNoContent)
}

// ReorderPhasesInTemplate godoc
// @Summary Reorder phase templates
// @Description Reorders all phase templates inside an onboarding template.
// @Tags Phase Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Param request body ReorderPhasesInTemplateRequest true "Phase reorder payload"
// @Success 200 {object} StatusResponse
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id}/phases/reorder [post]
func (h *PhaseTemplateHTTP) ReorderPhasesInTemplate(c *gin.Context) {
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

	var req ReorderPhasesInTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.Svc.ReorderPhasesInTemplate(c.Request.Context(), actorUserID, services.ReorderPhasesInTemplateInput{
		TemplateID:       templateID,
		PhaseTemplateIDs: req.PhaseTemplateIDs,
	}); err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_template not found"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid phase reorder payload: provide all phase_template_ids for this template exactly once"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "phase reorder conflict: refresh template data and retry"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reorder phase_templates due to an unexpected server error"})
			return
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}
