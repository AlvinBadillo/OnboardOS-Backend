package services

import (
	"bytes"
	"context"
	"io"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type fakeAttachmentStorage struct {
	saveCount int
	deleteKey string
}

func (s *fakeAttachmentStorage) Save(ctx context.Context, key string, r io.Reader) error {
	s.saveCount++
	_, err := io.ReadAll(r)
	return err
}

func (s *fakeAttachmentStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	return io.NopCloser(bytes.NewReader([]byte("attachment"))), nil
}

func (s *fakeAttachmentStorage) Delete(ctx context.Context, key string) error {
	s.deleteKey = key
	return nil
}

func TestStepAttachmentService_CreateStepAttachment_RequiresAttachmentFlag(t *testing.T) {
	ctx := context.Background()

	repo := new(MockStepInstanceRepository)
	storage := &fakeAttachmentStorage{}
	svc := NewStepAttachmentService(repo, storage)

	repo.On("CanAccessStepAttachments", ctx, "client-member-1", "step-1").Return(true, nil)
	repo.On("StepRequiresAttachment", ctx, "step-1").Return(false, nil)

	_, err := svc.CreateStepAttachment(ctx, "client-member-1", CreateStepAttachmentInput{
		StepInstanceID: "step-1",
		FileName:       "evidence.txt",
		Bytes:          []byte("hello"),
	})

	require.ErrorIs(t, err, models.ErrValidation)
	require.Equal(t, 0, storage.saveCount)
	repo.AssertNotCalled(t, "CreateStepAttachment")
}

func TestStepAttachmentService_CreateStepAttachment_AllowsAccessibleRequiredStep(t *testing.T) {
	ctx := context.Background()

	repo := new(MockStepInstanceRepository)
	storage := &fakeAttachmentStorage{}
	svc := NewStepAttachmentService(repo, storage)

	repo.On("CanAccessStepAttachments", ctx, "client-member-1", "step-1").Return(true, nil)
	repo.On("StepRequiresAttachment", ctx, "step-1").Return(true, nil)
	repo.On("CreateStepAttachment", ctx, mock.MatchedBy(func(p data_access.CreateStepAttachmentParams) bool {
		return p.StepInstanceID == "step-1" &&
			p.UploaderUserID == "client-member-1" &&
			p.FileName == "evidence.txt" &&
			p.ContentType == "text/plain; charset=utf-8" &&
			p.FileSizeBytes == 5 &&
			p.StoragePath != ""
	})).Return(models.StepAttachment{}, nil)

	_, err := svc.CreateStepAttachment(ctx, "client-member-1", CreateStepAttachmentInput{
		StepInstanceID: "step-1",
		FileName:       "evidence.txt",
		Bytes:          []byte("hello"),
	})

	require.NoError(t, err)
	require.Equal(t, 1, storage.saveCount)
}

func TestStepAttachmentService_DeleteStepAttachment_RemovesRecordAndStoredFile(t *testing.T) {
	ctx := context.Background()

	repo := new(MockStepInstanceRepository)
	storage := &fakeAttachmentStorage{}
	svc := NewStepAttachmentService(repo, storage)
	attachment := models.StepAttachment{
		AttachmentID:   "att-1",
		StepInstanceID: "step-1",
		FileName:       "evidence.txt",
		StoragePath:    "step_attachments/step-1/evidence.txt",
	}

	repo.On("CanAccessStepAttachment", ctx, "client-member-1", "att-1").Return(true, nil)
	repo.On("GetStepAttachment", ctx, "att-1").Return(attachment, nil)
	repo.On("DeleteStepAttachment", ctx, "att-1").Return(nil)

	out, err := svc.DeleteStepAttachment(ctx, "client-member-1", "att-1")

	require.NoError(t, err)
	require.Equal(t, attachment, out.Attachment)
	require.Equal(t, attachment.StoragePath, storage.deleteKey)
}
