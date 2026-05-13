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
	g.GET("/step-instances/:step_instance_id/attachments", h.ListStepAttachments)
	g.GET("/step-attachments/:attachment_id", h.GetStepAttachment)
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

func TestListStepAttachments_Success(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)

	m.On("ListStepAttachments", mock.Anything, "user-123", "step-1").
		Return(services.ListStepAttachmentsResult{Attachments: []models.StepAttachment{
			{AttachmentID: "att-1", StepInstanceID: "step-1", FileName: "doc.txt", ContentType: "text/plain", FileSizeBytes: 5},
		}}, nil)

	req := httptest.NewRequest(http.MethodGet, "/step-instances/step-1/attachments", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	resp := testkit.MustUnmarshal[[]map[string]any](t, testkit.MustBytes(t, w))
	require.Len(t, resp, 1)
	require.Equal(t, "att-1", resp[0]["attachment_id"])
}

func TestListStepAttachments_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			m := new(mockStepAttachmentCreator)
			h := &StepAttachmentHTTP{Svc: m}
			r := setupStepAttachmentRouter(h, true)

			m.On("ListStepAttachments", mock.Anything, "user-123", "step-1").
				Return(services.ListStepAttachmentsResult{}, tc.err)

			req := httptest.NewRequest(http.MethodGet, "/step-instances/step-1/attachments", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tc.statusCode, w.Code)
		})
	}
}

func TestGetStepAttachment_Success(t *testing.T) {
	m := new(mockStepAttachmentCreator)
	h := &StepAttachmentHTTP{Svc: m}
	r := setupStepAttachmentRouter(h, true)

	m.On("GetStepAttachment", mock.Anything, "user-123", "att-1").
		Return(services.GetStepAttachmentResult{
			Attachment: models.StepAttachment{AttachmentID: "att-1", FileName: "doc.txt", ContentType: "text/plain"},
			Content:    []byte("hello"),
		}, nil)

	req := httptest.NewRequest(http.MethodGet, "/step-attachments/att-1", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "text/plain", w.Header().Get("Content-Type"))
	require.Equal(t, "attachment; filename=\"doc.txt\"", w.Header().Get("Content-Disposition"))
	require.Equal(t, "hello", w.Body.String())
}

func TestGetStepAttachment_ErrorMapping(t *testing.T) {
	cases := []struct {
		name       string
		err        error
		statusCode int
	}{
		{name: "forbidden", err: models.ErrForbidden, statusCode: http.StatusForbidden},
		{name: "validation", err: models.ErrValidation, statusCode: http.StatusBadRequest},
		{name: "not found", err: models.ErrNotFound, statusCode: http.StatusNotFound},
		{name: "internal", err: assertErr, statusCode: http.StatusInternalServerError},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			m := new(mockStepAttachmentCreator)
			h := &StepAttachmentHTTP{Svc: m}
			r := setupStepAttachmentRouter(h, true)

			m.On("GetStepAttachment", mock.Anything, "user-123", "att-1").
				Return(services.GetStepAttachmentResult{}, tc.err)

			req := httptest.NewRequest(http.MethodGet, "/step-attachments/att-1", nil)
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			require.Equal(t, tc.statusCode, w.Code)
		})
	}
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
