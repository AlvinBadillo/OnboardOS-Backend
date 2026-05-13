package handlers

import (
	"context"
	"io"
	"log"
	"net/http"
	"strings"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type StepAttachmentCreator interface {
	CreateStepAttachment(ctx context.Context, actorUserID string, in services.CreateStepAttachmentInput) (services.CreateStepAttachmentResult, error)
	ListStepAttachments(ctx context.Context, actorUserID string, stepInstanceID string) (services.ListStepAttachmentsResult, error)
	GetStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (services.GetStepAttachmentResult, error)
	DeleteStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (services.DeleteStepAttachmentResult, error)
}

type StepAttachmentHTTP struct {
	Svc StepAttachmentCreator
}

func (h *StepAttachmentHTTP) UploadStepAttachment(c *gin.Context) {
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
	f, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "missing file"})
		return
	}
	opened, err := f.Open()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file"})
		return
	}
	defer opened.Close()
	buf, err := io.ReadAll(opened)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid file"})
		return
	}
	out, err := h.Svc.CreateStepAttachment(c.Request.Context(), actorUserID, services.CreateStepAttachmentInput{
		StepInstanceID: stepInstanceID,
		FileName:       f.Filename,
		Bytes:          buf,
	})
	if err != nil {
		log.Printf("UploadStepAttachment error: %v", err)
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "step instance not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to upload attachment"})
		}
		return
	}
	c.JSON(http.StatusCreated, out.Attachment)
}

func (h *StepAttachmentHTTP) ListStepAttachments(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	stepInstanceID := strings.TrimSpace(c.Param("step_instance_id"))
	out, err := h.Svc.ListStepAttachments(c.Request.Context(), actorUserID, stepInstanceID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid step_instance_id"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list attachments"})
		}
		return
	}
	c.JSON(http.StatusOK, out.Attachments)
}

func (h *StepAttachmentHTTP) GetStepAttachment(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	attachmentID := strings.TrimSpace(c.Param("attachment_id"))
	out, err := h.Svc.GetStepAttachment(c.Request.Context(), actorUserID, attachmentID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve attachment"})
		}
		return
	}
	c.Header("Content-Type", out.Attachment.ContentType)
	c.Header("Content-Disposition", "attachment; filename=\""+out.Attachment.FileName+"\"")
	c.Data(http.StatusOK, out.Attachment.ContentType, out.Content)
}

func (h *StepAttachmentHTTP) DeleteStepAttachment(c *gin.Context) {
	actorUserID := c.GetString("user_id")
	if actorUserID == "" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	attachmentID := strings.TrimSpace(c.Param("attachment_id"))
	_, err := h.Svc.DeleteStepAttachment(c.Request.Context(), actorUserID, attachmentID)
	if err != nil {
		switch err {
		case models.ErrForbidden:
			c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
		case models.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid attachment_id"})
		case models.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"error": "attachment not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete attachment"})
		}
		return
	}
	c.Status(http.StatusNoContent)
}
