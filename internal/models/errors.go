package models

import "errors"

var (
	ErrForbidden             = errors.New("forbidden")
	ErrUnauthorized          = errors.New("unauthorized")
	ErrDuplicateNeedsConfirm = errors.New("duplicate needs confirmation")
	ErrConflict              = errors.New("conflict")
	ErrNotFound              = errors.New("not found")
	ErrValidation            = errors.New("validation")
	ErrAttachmentRequired    = errors.New("attachment required")
)
