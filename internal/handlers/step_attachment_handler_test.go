package handlers

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"onboarding-backend/internal/models"
	"onboarding-backend/internal/services"
	"onboarding-backend/testing/testkit"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type mockStepAttachmentCreator struct{ mock.Mock }

func (m *mockStepAttachmentCreator) CreateStepAttachment(ctx context.Context, actorUserID string, in services.CreateStepAttachmentInput) (services.CreateStepAttachmentResult, error) {
	args := m.Called(ctx, actorUserID, in)
	return args.Get(0).(services.CreateStepAttachmentResult), args.Error(1)
}
func (m *mockStepAttachmentCreator) ListStepAttachments(ctx context.Context, actorUserID string, stepInstanceID string) (services.ListStepAttachmentsResult, error) {
	args := m.Called(ctx, actorUserID, stepInstanceID)
	return args.Get(0).(services.ListStepAttachmentsResult), args.Error(1)
}
func (m *mockStepAttachmentCreator) GetStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (services.GetStepAttachmentResult, error) {
	args := m.Called(ctx, actorUserID, attachmentID)
	return args.Get(0).(services.GetStepAttachmentResult), args.Error(1)
}
func (m *mockStepAttachmentCreator) DeleteStepAttachment(ctx context.Context, actorUserID string, attachmentID string) (services.DeleteStepAttachmentResult, error) {
	args := m.Called(ctx, actorUserID, attachmentID)
	return args.Get(0).(services.DeleteStepAttachmentResult), args.Error(1)
}

func setupStepAttachmentRouter(h *StepAttachmentHTTP, withUser bool) *gin.Engine {
	r := testkit.NewTestRouter()
	g := r.Group("/")
	if withUser {
		g.Use(testkit.AttachUser("user-123"))
	}
	g.POST("/step-instances/:step_instance_id/attachments", h.UploadStepAttachment)
	g.DELETE("/step-attachments/:attachment_id", h.DeleteStepAttachment)
	return r
}

func multipartBody(t *testing.T, field, filename string, content []byte) (*bytes.Buffer, string) {
	t.Helper()
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	fw, err := w.CreateFormFile(field, filename)
	require.NoError(t, err)
	_, err = fw.Write(content)
	require.NoError(t, err)
	require.NoError(t, w.Close())
	return &b, w.FormDataContentType()
}

func TestUploadStepAttachment_Unauthorized(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, false)
	body, ct := multipartBody(t, "file", "a.txt", []byte("hello"))
	req := httptest.NewRequest(http.MethodPost, "/step-instances/step-1/attachments", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestUploadStepAttachment_InvalidFileRejected(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)
	m.On("CreateStepAttachment", mock.Anything, "user-123", mock.Anything).Return(services.CreateStepAttachmentResult{}, models.ErrValidation)
	body, ct := multipartBody(t, "file", "malware.bin", []byte{0, 1, 2, 3, 4})
	req := httptest.NewRequest(http.MethodPost, "/step-instances/step-1/attachments", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)
}

func TestUploadStepAttachment_Success(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)
	m.On("CreateStepAttachment", mock.Anything, "user-123", mock.Anything).Return(services.CreateStepAttachmentResult{Attachment: models.StepAttachment{AttachmentID: "att-1", StepInstanceID: "step-1", FileName: "doc.txt", ContentType: "text/plain", FileSizeBytes: 5, CreatedAt: time.Now()}}, nil)
	body, ct := multipartBody(t, "file", "doc.txt", []byte("hello"))
	req := httptest.NewRequest(http.MethodPost, "/step-instances/step-1/attachments", body)
	req.Header.Set("Content-Type", ct)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	require.Equal(t, http.StatusCreated, w.Code)
}

func TestDeleteStepAttachment_Success(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)

	m.On("DeleteStepAttachment", mock.Anything, "user-123", "att-1").
		Return(services.DeleteStepAttachmentResult{Attachment: models.StepAttachment{AttachmentID: "att-1"}}, nil)

	req := httptest.NewRequest(http.MethodDelete, "/step-attachments/att-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNoContent, w.Code)
}

func TestDeleteStepAttachment_NotFound(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)

	m.On("DeleteStepAttachment", mock.Anything, "user-123", "missing").
		Return(services.DeleteStepAttachmentResult{}, models.ErrNotFound)

	req := httptest.NewRequest(http.MethodDelete, "/step-attachments/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusNotFound, w.Code)
}
