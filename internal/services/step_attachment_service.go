package services

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"
	"onboarding-backend/internal/storage"
)

const maxAttachmentBytes int64 = 10 * 1024 * 1024

type StepAttachmentRepository interface {
	CanAccessStepAttachments(ctx context.Context, userID string, stepInstanceID string) (bool, error)
	CanAccessStepAttachment(ctx context.Context, userID string, attachmentID string) (bool, error)
	StepRequiresAttachment(ctx context.Context, stepInstanceID string) (bool, error)
	CreateStepAttachment(ctx context.Context, p data_access.CreateStepAttachmentParams) (models.StepAttachment, error)
	ListStepAttachments(ctx context.Context, stepInstanceID string) ([]models.StepAttachment, error)
	GetStepAttachment(ctx context.Context, attachmentID string) (models.StepAttachment, error)
	DeleteStepAttachment(ctx context.Context, attachmentID string) error
}

type StepAttachmentService struct {
	Steps   StepAttachmentRepository
	Storage storage.AttachmentStorage
}

type CreateStepAttachmentInput struct {
	StepInstanceID string
	FileName       string
	Bytes          []byte
}

type CreateStepAttachmentResult struct {
	Attachment models.StepAttachment `json:"attachment"`
}

type ListStepAttachmentsResult struct {
	Attachments []models.StepAttachment `json:"attachments"`
}

type GetStepAttachmentResult struct {
	Attachment models.StepAttachment
	Content    []byte
}

type DeleteStepAttachmentResult struct {
	Attachment models.StepAttachment `json:"attachment"`
}

func NewStepAttachmentService(steps StepAttachmentRepository, st storage.AttachmentStorage) *StepAttachmentService {
	return &StepAttachmentService{Steps: steps, Storage: st}
}

func allowedContentType(ct string) bool {
	baseCT, _, err := mime.ParseMediaType(ct)
	if err == nil {
		ct = baseCT
	}
	switch ct {
	case "application/pdf", "image/png", "image/jpeg", "text/plain", "text/csv", "application/json", "application/zip", "application/vnd.ms-excel":
		return true
	default:
		return false
	}
}

func allowedAttachmentByNameAndType(name, ct string) bool {
	baseCT, _, err := mime.ParseMediaType(ct)
	if err == nil {
		ct = baseCT
	}
	if allowedContentType(ct) {
		return true
	}
	ext := strings.ToLower(filepath.Ext(name))
	switch ext {
	case ".csv":
		// Some clients upload CSV as octet-stream or generic plain text.
		return ct == "application/octet-stream" || ct == "text/plain"
	default:
		return false
	}
}

func (s *StepAttachmentService) CreateStepAttachment(ctx context.Context, actorUserID string, in CreateStepAttachmentInput) (CreateStepAttachmentResult, error) {
	stepInstanceID := strings.TrimSpace(in.StepInstanceID)
	rawName := strings.TrimSpace(in.FileName)
	if stepInstanceID == "" || rawName == "" {
		return CreateStepAttachmentResult{}, models.ErrValidation
	}
	name := filepath.Base(rawName)
	if name == "." || name == string(filepath.Separator) {
		return CreateStepAttachmentResult{}, models.ErrValidation
	}

	allowed, err := s.Steps.CanAccessStepAttachments(ctx, actorUserID, stepInstanceID)
	if err != nil {
		return CreateStepAttachmentResult{}, err
	}
	if !allowed {
		return CreateStepAttachmentResult{}, models.ErrForbidden
	}

	requiresAttachment, err := s.Steps.StepRequiresAttachment(ctx, stepInstanceID)
	if err != nil {
		return CreateStepAttachmentResult{}, err
	}
	if !requiresAttachment {
		return CreateStepAttachmentResult{}, models.ErrValidation
	}

	sz := int64(len(in.Bytes))
	if sz <= 0 || sz > maxAttachmentBytes {
		return CreateStepAttachmentResult{}, models.ErrValidation
	}
	contentType := http.DetectContentType(in.Bytes)
	if !allowedAttachmentByNameAndType(name, contentType) {
		return CreateStepAttachmentResult{}, models.ErrValidation
	}
	storageKey := fmt.Sprintf("step_attachments/%s/%d_%s", stepInstanceID, time.Now().UnixNano(), name)
	if err := s.Storage.Save(ctx, storageKey, bytes.NewReader(in.Bytes)); err != nil {
		return CreateStepAttachmentResult{}, err
	}
	attachment, err := s.Steps.CreateStepAttachment(ctx, data_access.CreateStepAttachmentParams{
		StepInstanceID: stepInstanceID,
		UploaderUserID: strings.TrimSpace(actorUserID),
		FileName:       name,
		ContentType:    contentType,
		FileSizeBytes:  sz,
		StoragePath:    storageKey,
	})
	if err != nil {
		return CreateStepAttachmentResult{}, err
	}
	return CreateStepAttachmentResult{Attachment: attachment}, nil
}

func (s *StepAttachmentService) ListStepAttachments(ctx context.Context, actorUserID string, stepInstanceID string) (ListStepAttachmentsResult, error) {
	stepInstanceID = strings.TrimSpace(stepInstanceID)
	if stepInstanceID == "" {
		return ListStepAttachmentsResult{}, models.ErrValidation
	}

	allowed, err := s.Steps.CanAccessStepAttachments(ctx, actorUserID, stepInstanceID)
	if err != nil {
		return ListStepAttachmentsResult{}, err
	}
	if !allowed {
		return ListStepAttachmentsResult{}, models.ErrForbidden
	}

	items, err := s.Steps.ListStepAttachments(ctx, stepInstanceID)
	if err != nil {
		return ListStepAttachmentsResult{}, err
	}
	return ListStepAttachmentsResult{Attachments: items}, nil
}

func (s *StepAttachmentService) GetStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (GetStepAttachmentResult, error) {
	attachmentID = strings.TrimSpace(attachmentID)
	if attachmentID == "" {
		return GetStepAttachmentResult{}, models.ErrValidation
	}

	allowed, err := s.Steps.CanAccessStepAttachment(ctx, actorUserID, attachmentID)
	if err != nil {
		return GetStepAttachmentResult{}, err
	}
	if !allowed {
		return GetStepAttachmentResult{}, models.ErrForbidden
	}

	att, err := s.Steps.GetStepAttachment(ctx, attachmentID)
	if err != nil {
		return GetStepAttachmentResult{}, err
	}
	r, err := s.Storage.Open(ctx, att.StoragePath)
	if err != nil {
		return GetStepAttachmentResult{}, err
	}
	defer r.Close()
	buf, err := io.ReadAll(r)
	if err != nil {
		return GetStepAttachmentResult{}, err
	}
	return GetStepAttachmentResult{Attachment: att, Content: buf}, nil
}

func (s *StepAttachmentService) DeleteStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (DeleteStepAttachmentResult, error) {
	attachmentID = strings.TrimSpace(attachmentID)
	if attachmentID == "" {
		return DeleteStepAttachmentResult{}, models.ErrValidation
	}

	allowed, err := s.Steps.CanAccessStepAttachment(ctx, actorUserID, attachmentID)
	if err != nil {
		return DeleteStepAttachmentResult{}, err
	}
	if !allowed {
		return DeleteStepAttachmentResult{}, models.ErrForbidden
	}

	att, err := s.Steps.GetStepAttachment(ctx, attachmentID)
	if err != nil {
		return DeleteStepAttachmentResult{}, err
	}
	if err := s.Steps.DeleteStepAttachment(ctx, attachmentID); err != nil {
		return DeleteStepAttachmentResult{}, err
	}
	if err := s.Storage.Delete(ctx, att.StoragePath); err != nil {
		return DeleteStepAttachmentResult{}, err
	}
	return DeleteStepAttachmentResult{Attachment: att}, nil
}
