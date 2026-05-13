package handlers

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type OnboardingTemplateCreator interface {
	CreateOnboardingTemplate(ctx context.Context, actorUserID string, in services.CreateOnboardingTemplateInput) (services.CreateOnboardingTemplateResult, error)
	ListOnboardingTemplates(ctx context.Context, actorUserID string, in services.ListOnboardingTemplatesInput) (services.ListOnboardingTemplatesResult, error)
	GetOnboardingTemplateByID(ctx context.Context, actorUserID string, templateID string) (services.GetOnboardingTemplateByIDResult, error)
	UpdateOnboardingTemplate(ctx context.Context, actorUserID string, in services.UpdateOnboardingTemplateInput) (services.UpdateOnboardingTemplateResult, error)
	PublishOnboardingTemplate(ctx context.Context, actorUserID string, templateID string) (services.PublishOnboardingTemplateResult, error)
}

type OnboardingTemplateHTTP struct {
	Svc OnboardingTemplateCreator
}

type CreateOnboardingTemplateTaskRequest struct {
	Name                   string  `json:"name"`
	Description            *string `json:"description"`
	IsMandatory            *bool   `json:"is_mandatory"`
	RequiresApproval       bool    `json:"requires_approval"`
	RequiresAttachment     bool    `json:"requires_attachment"`
	SourceStepDefinitionID string  `json:"source_step_definition_id"`
}

type CreateOnboardingTemplatePhaseRequest struct {
	Name                    string                                `json:"name"`
	Description             *string                               `json:"description"`
	Tasks                   []CreateOnboardingTemplateTaskRequest `json:"tasks"`
	SourcePhaseDefinitionID string                                `json:"source_phase_definition_id"`
}

type CreateOnboardingTemplateRequest struct {
	Name     string                                 `json:"name" binding:"required"`
	Status   *string                                `json:"status"`
	Category *string                                `json:"category"`
	Phases   []CreateOnboardingTemplatePhaseRequest `json:"phases" binding:"required"`
}

type UpdateOnboardingTemplateRequest struct {
	Name     *string `json:"name"`
	Category *string `json:"category"`
}

// CreateOnboardingTemplate godoc
// @Summary Create onboarding template
// @Description Creates an onboarding template with nested phases and tasks.
// @Tags Onboarding Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateOnboardingTemplateRequest true "Onboarding template payload"
// @Success 201 {object} models.OnboardingTemplate
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates [post]
func (h *OnboardingTemplateHTTP) CreateOnboardingTemplate(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req CreateOnboardingTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	status := "draft"
	if req.Status != nil {
		status = strings.ToLower(strings.TrimSpace(*req.Status))
	}
	category := ""
	if req.Category != nil {
		category = strings.TrimSpace(*req.Category)
	}

	phases := make([]services.CreateOnboardingTemplatePhaseInput, 0, len(req.Phases))
	for _, phase := range req.Phases {
		tasks := make([]services.CreateOnboardingTemplateTaskInput, 0, len(phase.Tasks))
		for _, task := range phase.Tasks {
			isMandatory := true
			if task.IsMandatory != nil {
				isMandatory = *task.IsMandatory
			}
			tasks = append(tasks, services.CreateOnboardingTemplateTaskInput{
				Name:                   task.Name,
				Description:            task.Description,
				IsMandatory:            isMandatory,
				RequiresApproval:       task.RequiresApproval,
				RequiresAttachment:     task.RequiresAttachment,
				SourceStepDefinitionID: task.SourceStepDefinitionID,
			})
		}
		phases = append(phases, services.CreateOnboardingTemplatePhaseInput{
			Name:                    phase.Name,
			Description:             phase.Description,
			Tasks:                   tasks,
			SourcePhaseDefinitionID: phase.SourcePhaseDefinitionID,
		})
	}

	out, err := h.Svc.CreateOnboardingTemplate(c.Request.Context(), actorUserID, services.CreateOnboardingTemplateInput{
		Name:     req.Name,
		Status:   status,
		Category: category,
		Phases:   phases,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
			return
		case models.ErrConflict:
			c.JSON(http.StatusConflict, gin.H{"error": "onboarding_template name already exists"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid onboarding_template payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create onboarding_template"})
			return
		}
	}

	c.JSON(http.StatusCreated, out.OnboardingTemplate)
}

// ListOnboardingTemplates godoc
// @Summary List onboarding templates
// @Description Returns onboarding templates with optional search and pagination.
// @Tags Onboarding Templates
// @Produce json
// @Security BearerAuth
// @Param search query string false "Filter by template name"
// @Param limit query int false "Maximum number of records to return"
// @Param offset query int false "Number of records to skip"
// @Success 200 {array} models.OnboardingTemplate
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates [get]
func (h *OnboardingTemplateHTTP) ListOnboardingTemplates(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	limit := 50
	offset := 0
	var err error
	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid limit"})
			return
		}
	}
	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		offset, err = strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid offset"})
			return
		}
	}

	out, svcErr := h.Svc.ListOnboardingTemplates(c.Request.Context(), actorUserID, services.ListOnboardingTemplatesInput{
		Search: strings.TrimSpace(c.Query("search")),
		Limit:  limit,
		Offset: offset,
	})
	if svcErr != nil {
		switch svcErr {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid query parameters"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list onboarding_templates"})
		}
		return
	}
	c.JSON(http.StatusOK, out.OnboardingTemplates)
}

// GetOnboardingTemplateByID godoc
// @Summary Get onboarding template by ID
// @Description Returns a single onboarding template with its phases and tasks.
// @Tags Onboarding Templates
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Success 200 {object} models.OnboardingTemplate
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id} [get]
func (h *OnboardingTemplateHTTP) GetOnboardingTemplateByID(c *gin.Context) {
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

	out, err := h.Svc.GetOnboardingTemplateByID(c.Request.Context(), actorUserID, templateID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_template not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to load onboarding_template"})
		}
		return
	}

	c.JSON(http.StatusOK, out.OnboardingTemplate)
}

// UpdateOnboardingTemplate godoc
// @Summary Update onboarding template metadata
// @Description Updates editable template metadata. Published templates are cloned into a new draft version before mutation.
// @Tags Onboarding Templates
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Param request body UpdateOnboardingTemplateRequest true "Template metadata update payload"
// @Success 200 {object} models.OnboardingTemplate
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id} [patch]
func (h *OnboardingTemplateHTTP) UpdateOnboardingTemplate(c *gin.Context) {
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

	var req UpdateOnboardingTemplateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if req.Name == nil && req.Category == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "provide at least one editable template field"})
		return
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "template name is required"})
		return
	}

	out, err := h.Svc.UpdateOnboardingTemplate(c.Request.Context(), actorUserID, services.UpdateOnboardingTemplateInput{
		TemplateID: templateID,
		Name:       req.Name,
		Category:   req.Category,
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
			c.JSON(http.StatusConflict, gin.H{"error": "onboarding_template name already exists"})
			return
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid onboarding_template update payload"})
			return
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update onboarding_template"})
			return
		}
	}

	c.JSON(http.StatusOK, out.OnboardingTemplate)
}

// PublishOnboardingTemplate godoc
// @Summary Publish onboarding template
// @Description Publishes an onboarding template so it can be used to create onboarding instances.
// @Tags Onboarding Templates
// @Produce json
// @Security BearerAuth
// @Param template_id path string true "Template ID"
// @Success 200 {object} models.OnboardingTemplate
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /onboarding-templates/{template_id}/publish [patch]
func (h *OnboardingTemplateHTTP) PublishOnboardingTemplate(c *gin.Context) {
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

	out, err := h.Svc.PublishOnboardingTemplate(c.Request.Context(), actorUserID, templateID)
	if err != nil {
		log.Printf("PublishOnboardingTemplate error: %v", err)
		var validationErr services.TemplatePublishValidationError
		if errors.As(err, &validationErr) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":             "template publish validation failed",
				"validation_errors": validationErr.Issues,
			})
			return
		}
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid template_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "onboarding_template not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to publish onboarding_template"})
		}
		return
	}

	c.JSON(http.StatusOK, out.OnboardingTemplate)
}
