package handlers

import "onboarding-backend/internal/data_access"

type ErrorResponse struct {
	Error string `json:"error" example:"unauthorized"`
}

type HealthResponse struct {
	Status string `json:"status" example:"ok"`
}

type DBStatusResponse struct {
	DB    string `json:"db" example:"up"`
	Error string `json:"error,omitempty" example:"database ping timeout"`
}

type StatusResponse struct {
	Status string `json:"status" example:"ok"`
}

type ClientCreateConflictResponse struct {
	Error                string                       `json:"error" example:"potential duplicate detected"`
	RequiresConfirmation bool                         `json:"requires_confirmation,omitempty" example:"true"`
	Matches              []data_access.DuplicateMatch `json:"matches,omitempty"`
}
