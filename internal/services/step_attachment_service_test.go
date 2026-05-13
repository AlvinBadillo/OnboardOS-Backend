package services

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"onboarding-backend/internal/data_access"
	"onboarding-backend/internal/models"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type fakeAttachmentStorage struct {
	saveCount int
	deleteKey string
	saveErr   error
	openErr   error
	content   []byte
}

func (s *fakeAttachmentStorage) Save(ctx context.Context, key string, r io.Reader) error {
	s.saveCount++
	_, err := io.ReadAll(r)
	if s.saveErr != nil {
		return s.saveErr
	}
	return err
}

func (s *fakeAttachmentStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if s.openErr != nil {
		return nil, s.openErr
	}
	content := s.content
	if content == nil {
		content = []byte("attachment")
	}
	return io.NopCloser(bytes.NewReader(content)), nil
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

func TestStepAttachmentService_CreateStepAttachment_ValidationAndAccess(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name       string
		actor      string
		in         CreateStepAttachmentInput
		allow      bool
		allowErr   error
		requires   bool
		requireErr error
		wantErrIs  error
	}{
		{
			name:      "missing step id",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: " ", FileName: "evidence.txt", Bytes: []byte("hello")},
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "missing filename",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: " ", Bytes: []byte("hello")},
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "forbidden when actor cannot access step",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: "evidence.txt", Bytes: []byte("hello")},
			allow:     false,
			wantErrIs: models.ErrForbidden,
		},
		{
			name:      "access check error bubbles up",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: "evidence.txt", Bytes: []byte("hello")},
			allowErr:  assert.AnError,
			wantErrIs: assert.AnError,
		},
		{
			name:       "requires attachment check error bubbles up",
			actor:      "client-member-1",
			in:         CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: "evidence.txt", Bytes: []byte("hello")},
			allow:      true,
			requireErr: assert.AnError,
			wantErrIs:  assert.AnError,
		},
		{
			name:      "empty file rejected",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: "evidence.txt", Bytes: []byte{}},
			allow:     true,
			requires:  true,
			wantErrIs: models.ErrValidation,
		},
		{
			name:      "unsupported content rejected",
			actor:     "client-member-1",
			in:        CreateStepAttachmentInput{StepInstanceID: "step-1", FileName: "malware.bin", Bytes: []byte{0, 1, 2, 3, 4}},
			allow:     true,
			requires:  true,
			wantErrIs: models.ErrValidation,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			repo := new(MockStepInstanceRepository)
			storage := &fakeAttachmentStorage{}
			svc := NewStepAttachmentService(repo, storage)

			if strings.TrimSpace(tc.in.StepInstanceID) != "" && strings.TrimSpace(tc.in.FileName) != "" {
				repo.On("CanAccessStepAttachments", ctx, tc.actor, strings.TrimSpace(tc.in.StepInstanceID)).Return(tc.allow, tc.allowErr)
				if tc.allowErr == nil && tc.allow {
					repo.On("StepRequiresAttachment", ctx, strings.TrimSpace(tc.in.StepInstanceID)).Return(tc.requires, tc.requireErr)
				}
			}

			_, err := svc.CreateStepAttachment(ctx, tc.actor, tc.in)

			require.Error(t, err)
			require.ErrorIs(t, err, tc.wantErrIs)
			require.Equal(t, 0, storage.saveCount)
			repo.AssertNotCalled(t, "CreateStepAttachment")
		})
	}
}

func TestStepAttachmentService_CreateStepAttachment_StorageAndRepositoryErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("storage save error bubbles up before record creation", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		storage := &fakeAttachmentStorage{saveErr: assert.AnError}
		svc := NewStepAttachmentService(repo, storage)

		repo.On("CanAccessStepAttachments", ctx, "client-member-1", "step-1").Return(true, nil)
		repo.On("StepRequiresAttachment", ctx, "step-1").Return(true, nil)

		_, err := svc.CreateStepAttachment(ctx, "client-member-1", CreateStepAttachmentInput{
			StepInstanceID: "step-1",
			FileName:       "evidence.txt",
			Bytes:          []byte("hello"),
		})

		require.ErrorIs(t, err, assert.AnError)
		require.Equal(t, 1, storage.saveCount)
		repo.AssertNotCalled(t, "CreateStepAttachment")
	})

	t.Run("repository create error bubbles up after storage save", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		storage := &fakeAttachmentStorage{}
		svc := NewStepAttachmentService(repo, storage)

		repo.On("CanAccessStepAttachments", ctx, "client-member-1", "step-1").Return(true, nil)
		repo.On("StepRequiresAttachment", ctx, "step-1").Return(true, nil)
		repo.On("CreateStepAttachment", ctx, mock.Anything).Return(models.StepAttachment{}, assert.AnError)

		_, err := svc.CreateStepAttachment(ctx, "client-member-1", CreateStepAttachmentInput{
			StepInstanceID: "step-1",
			FileName:       "../evidence.txt",
			Bytes:          []byte("hello"),
		})

		require.ErrorIs(t, err, assert.AnError)
		require.Equal(t, 1, storage.saveCount)
		repo.AssertCalled(t, "CreateStepAttachment", ctx, mock.MatchedBy(func(p data_access.CreateStepAttachmentParams) bool {
			return p.FileName == "evidence.txt"
		}))
	})
}

func TestStepAttachmentService_GetAndListStepAttachments(t *testing.T) {
	ctx := context.Background()

	t.Run("list enforces access and returns items", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		storage := &fakeAttachmentStorage{}
		svc := NewStepAttachmentService(repo, storage)
		items := []models.StepAttachment{{AttachmentID: "att-1", StepInstanceID: "step-1", FileName: "evidence.txt"}}

		repo.On("CanAccessStepAttachments", ctx, "client-member-1", "step-1").Return(true, nil)
		repo.On("ListStepAttachments", ctx, "step-1").Return(items, nil)

		out, err := svc.ListStepAttachments(ctx, "client-member-1", " step-1 ")

		require.NoError(t, err)
		require.Equal(t, items, out.Attachments)
	})

	t.Run("get opens stored content after access check", func(t *testing.T) {
		repo := new(MockStepInstanceRepository)
		storage := &fakeAttachmentStorage{content: []byte("hello")}
		svc := NewStepAttachmentService(repo, storage)
		attachment := models.StepAttachment{AttachmentID: "att-1", StoragePath: "step_attachments/step-1/evidence.txt"}

		repo.On("CanAccessStepAttachment", ctx, "client-member-1", "att-1").Return(true, nil)
		repo.On("GetStepAttachment", ctx, "att-1").Return(attachment, nil)

		out, err := svc.GetStepAttachment(ctx, "client-member-1", " att-1 ")

		require.NoError(t, err)
		require.Equal(t, attachment, out.Attachment)
		require.Equal(t, []byte("hello"), out.Content)
	})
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
