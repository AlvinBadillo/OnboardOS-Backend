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
	PhaseInstanceID    string         `json:"phase_instance_id"`
	PhaseTemplateID    *string        `json:"phase_template_id,omitempty"`
	Name               string         `json:"name"`
	Description        *string        `json:"description,omitempty"`
	PhaseOrder         int            `json:"phase_order"`
	TargetDurationDays *int           `json:"target_duration_days,omitempty"`
	InternalNotes      *string        `json:"internal_notes,omitempty"`
	IsClientSpecific   bool           `json:"is_client_specific"`
	Status             string         `json:"status"`
	CompletedAt        *time.Time     `json:"completed_at,omitempty"`
	CompletedByUserID  *string        `json:"completed_by_user_id,omitempty"`
	Steps              []StepInstance `json:"steps,omitempty"`
}

type StepInstance struct {
	StepInstanceID     string        `json:"step_instance_id"`
	StepTemplateID     string        `json:"step_template_id"`
	Name               string        `json:"name"`
	Description        *string       `json:"description,omitempty"`
	Notes              *string       `json:"notes,omitempty"`
	StepOrder          int           `json:"step_order"`
	Status             string        `json:"status"`
	RequiresApproval   bool          `json:"requires_approval"`
	RequiresAttachment bool          `json:"requires_attachment"`
	Responsibility     string        `json:"responsibility"`
	OwnerUserID        *string       `json:"owner_user_id,omitempty"`
	ApproverUserID     *string       `json:"approver_user_id,omitempty"`
	OpenedAt           time.Time     `json:"opened_at"`
	ClosedAt           *time.Time    `json:"closed_at,omitempty"`
	Blockers           []StepBlocker `json:"blockers,omitempty"`
}

type StepBlocker struct {
	BlockerID       string     `json:"blocker_id"`
	StepInstanceID  string     `json:"step_instance_id"`
	Title           string     `json:"title"`
	Description     *string    `json:"description,omitempty"`
	Status          string     `json:"status"`
	ResolutionNotes *string    `json:"resolution_notes,omitempty"`
	CreatedByUserID *string    `json:"created_by_user_id,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	ResolvedAt      *time.Time `json:"resolved_at,omitempty"`
	AgeSeconds      int64      `json:"age_seconds"`
}
