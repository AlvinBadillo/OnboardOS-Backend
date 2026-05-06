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
	UpdateStepNotes(ctx context.Context, actorUserID string, in services.UpdateStepNotesInput) (services.UpdateStepNotesResult, error)
	UpdateStepStatus(ctx context.Context, actorUserID string, in services.UpdateStepStatusInput) (services.UpdateStepStatusResult, error)
	AssignStepApprover(ctx context.Context, actorUserID string, in services.AssignStepApproverInput) (services.AssignStepApproverResult, error)
	SubmitStepForApproval(ctx context.Context, actorUserID string, in services.SubmitStepForApprovalInput) (services.SubmitStepForApprovalResult, error)
	ApproveSubmittedStep(ctx context.Context, actorUserID string, in services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error)
	RejectSubmittedStep(ctx context.Context, actorUserID string, in services.DecideStepApprovalInput) (services.DecideStepApprovalResult, error)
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
	Notes           *string `json:"notes"`
}

type CreateClientStepRequest struct {
	Name           string  `json:"name" binding:"required"`
	Description    *string `json:"description"`
	StepOrder      *int    `json:"step_order"`
	Status         *string `json:"status"`
	Responsibility *string `json:"responsibility"`
	OwnerUserID    *string `json:"owner_user_id"`
	Notes          *string `json:"notes"`
}

type AssignStepOwnerRequest struct {
	OwnerUserID string  `json:"owner_user_id" binding:"required"`
	Reason      *string `json:"reason"`
}

type UpdateStepStatusRequest struct {
	Status           string  `json:"status" binding:"required"`
	CompletionMethod *string `json:"completion_method"`
}

type UpdateStepNotesRequest struct {
	Notes *string `json:"notes"`
}

type AssignStepApproverRequest struct {
	ApproverUserID string  `json:"approver_user_id" binding:"required"`
	Reason         *string `json:"reason"`
}

type RejectSubmittedStepRequest struct {
	Reason string `json:"reason" binding:"required"`
}

// CreateStepInstance godoc
// @Summary Create step instance
// @Description Adds a template-backed step instance to a phase instance.
// @Tags Step Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body CreateStepInstanceRequest true "Step instance payload"
// @Success 201 {object} models.StepInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-instances [post]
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
		Notes:           req.Notes,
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

// AssignStepOwner godoc
// @Summary Assign step owner
// @Description Assigns or reassigns the owner of a step instance.
// @Tags Step Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param step_instance_id path string true "Step instance ID"
// @Param request body AssignStepOwnerRequest true "Owner assignment payload"
// @Success 200 {object} models.StepInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-instances/{step_instance_id}/owner [patch]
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

// CreateClientStep godoc
// @Summary Create client-specific step
// @Description Adds a client-specific step to a phase instance.
// @Tags Step Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param phase_instance_id path string true "Phase instance ID"
// @Param request body CreateClientStepRequest true "Client step payload"
// @Success 201 {object} models.StepInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /phase-instances/{phase_instance_id}/steps [post]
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
		Description:     req.Description,
		StepOrder:       req.StepOrder,
		Status:          status,
		Responsibility:  responsibility,
		OwnerUserID:     ownerUserID,
		Notes:           req.Notes,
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

// UpdateStepNotes godoc
// @Summary Update step notes
// @Description Updates runtime notes for a step instance without changing its template description snapshot.
// @Tags Step Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param step_instance_id path string true "Step instance ID"
// @Param request body UpdateStepNotesRequest true "Step notes payload"
// @Success 200 {object} models.StepInstance
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-instances/{step_instance_id}/notes [patch]
func (h *StepInstanceHTTP) UpdateStepNotes(c *gin.Context) {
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

	var req UpdateStepNotesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	out, err := h.Svc.UpdateStepNotes(c.Request.Context(), actorUserID, services.UpdateStepNotesInput{
		StepInstanceID: stepInstanceID,
		Notes:          req.Notes,
	})
	if err != nil {
		log.Printf("UpdateStepNotes error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step notes payload"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update step notes"})
		}
		return
	}

	c.JSON(http.StatusOK, out.StepInstance)
}

// UpdateStepStatus godoc
// @Summary Update step status
// @Description Updates the status of a step instance and reports automatic phase transitions.
// @Tags Step Instances
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param step_instance_id path string true "Step instance ID"
// @Param request body UpdateStepStatusRequest true "Step status payload"
// @Success 200 {object} services.UpdateStepStatusResult
// @Failure 400 {object} ErrorResponse
// @Failure 401 {object} ErrorResponse
// @Failure 403 {object} ErrorResponse
// @Failure 404 {object} ErrorResponse
// @Failure 409 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /step-instances/{step_instance_id}/status [patch]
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
		case models.ErrAttachmentRequired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "attachment required before progression"})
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

func (h *StepInstanceHTTP) AssignStepApprover(c *gin.Context) {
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
	var req AssignStepApproverRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	approverUserID := strings.TrimSpace(req.ApproverUserID)
	reason := (*string)(nil)
	if req.Reason != nil {
		trimmed := strings.TrimSpace(*req.Reason)
		reason = &trimmed
	}
	out, err := h.Svc.AssignStepApprover(c.Request.Context(), actorUserID, services.AssignStepApproverInput{
		StepInstanceID: stepInstanceID,
		ApproverUserID: approverUserID,
		Reason:         reason,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid approver assignment"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to assign step approver"})
		}
		return
	}
	c.JSON(http.StatusOK, out.StepInstance)
}

func (h *StepInstanceHTTP) SubmitStepForApproval(c *gin.Context) {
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
	out, err := h.Svc.SubmitStepForApproval(c.Request.Context(), actorUserID, services.SubmitStepForApprovalInput{
		StepInstanceID: stepInstanceID,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrAttachmentRequired:
			c.JSON(http.StatusBadRequest, gin.H{"error": "attachment required before progression"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid submit transition"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to submit step for approval"})
		}
		return
	}
	c.JSON(http.StatusOK, out.StepInstance)
}

func (h *StepInstanceHTTP) ApproveSubmittedStep(c *gin.Context) {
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
	out, err := h.Svc.ApproveSubmittedStep(c.Request.Context(), actorUserID, services.DecideStepApprovalInput{
		StepInstanceID: stepInstanceID,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid approval transition"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to approve submitted step"})
		}
		return
	}
	c.JSON(http.StatusOK, out.StepInstance)
}

func (h *StepInstanceHTTP) RejectSubmittedStep(c *gin.Context) {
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
	var req RejectSubmittedStepRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	out, err := h.Svc.RejectSubmittedStep(c.Request.Context(), actorUserID, services.DecideStepApprovalInput{
		StepInstanceID: stepInstanceID,
		Reason:         &reason,
	})
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid rejection transition"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to reject submitted step"})
		}
		return
	}
	c.JSON(http.StatusOK, out.StepInstance)
}
