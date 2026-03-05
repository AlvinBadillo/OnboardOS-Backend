package models

import "time"

type OnboardingInstance struct {
	InstanceID string          `json:"instance_id"`
	ClientID   string          `json:"client_id"`
	TemplateID string          `json:"template_id"`
	Status     string          `json:"status"`
	StartDate  time.Time       `json:"start_date"`
	Phases     []PhaseInstance `json:"phases,omitempty"`
}

type PhaseInstance struct {
	PhaseInstanceID string         `json:"phase_instance_id"`
	PhaseTemplateID string         `json:"phase_template_id"`
	Name            string         `json:"name"`
	PhaseOrder      int            `json:"phase_order"`
	Status          string         `json:"status"`
	Steps           []StepInstance `json:"steps,omitempty"`
}

type StepInstance struct {
	StepInstanceID string     `json:"step_instance_id"`
	StepTemplateID string     `json:"step_template_id"`
	Name           string     `json:"name"`
	StepOrder      int        `json:"step_order"`
	Status         string     `json:"status"`
	Responsibility string     `json:"responsibility"`
	OwnerUserID    *string    `json:"owner_user_id,omitempty"`
	OpenedAt       time.Time  `json:"opened_at"`
	ClosedAt       *time.Time `json:"closed_at,omitempty"`
}
