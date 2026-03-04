package handlers

import (
	"context"
	"net/http"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type OnboardingTemplateCreator interface {
	CreateOnboardingTemplate(ctx context.Context, actorUserID string, in services.CreateOnboardingTemplateInput) (services.CreateOnboardingTemplateResult, error)
}

type OnboardingTemplateHTTP struct {
	Svc OnboardingTemplateCreator
}

type CreateOnboardingTemplateTaskRequest struct {
	Name               string `json:"name" binding:"required"`
	IsMandatory        *bool  `json:"is_mandatory"`
	RequiresApproval   bool   `json:"requires_approval"`
	RequiresAttachment bool   `json:"requires_attachment"`
}

type CreateOnboardingTemplatePhaseRequest struct {
	Name  string                                `json:"name" binding:"required"`
	Tasks []CreateOnboardingTemplateTaskRequest `json:"tasks" binding:"required"`
}

type CreateOnboardingTemplateRequest struct {
	Name   string                                 `json:"name" binding:"required"`
	Status *string                                `json:"status"`
	Phases []CreateOnboardingTemplatePhaseRequest `json:"phases" binding:"required"`
}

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

	phases := make([]services.CreateOnboardingTemplatePhaseInput, 0, len(req.Phases))
	for _, phase := range req.Phases {
		tasks := make([]services.CreateOnboardingTemplateTaskInput, 0, len(phase.Tasks))
		for _, task := range phase.Tasks {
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
		phases = append(phases, services.CreateOnboardingTemplatePhaseInput{
			Name:  phase.Name,
			Tasks: tasks,
		})
	}

	out, err := h.Svc.CreateOnboardingTemplate(c.Request.Context(), actorUserID, services.CreateOnboardingTemplateInput{
		Name:   req.Name,
		Status: status,
		Phases: phases,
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
