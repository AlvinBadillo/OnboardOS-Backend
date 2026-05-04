package models

import "time"

type StepAttachment struct {
	AttachmentID   string    `json:"attachment_id"`
	StepInstanceID string    `json:"step_instance_id"`
	UploaderUserID *string   `json:"uploader_user_id,omitempty"`
	FileName       string    `json:"file_name"`
	ContentType    string    `json:"content_type"`
	FileSizeBytes  int64     `json:"file_size_bytes"`
	CreatedAt      time.Time `json:"created_at"`
	StoragePath    string    `json:"-"`
}
