package models

import "time"

type OnboardingTemplateStep struct {
	StepTemplateID     string  `json:"step_template_id"`
	PhaseStepID        string  `json:"phase_step_id"`
	StepDefinitionID   string  `json:"step_definition_id"`
	StepOrder          int     `json:"step_order"`
	Name               string  `json:"name"`
	Description        *string `json:"description,omitempty"`
	IsMandatory        bool    `json:"is_mandatory"`
	RequiresApproval   bool    `json:"requires_approval"`
	RequiresAttachment bool    `json:"requires_attachment"`
}

type OnboardingTemplatePhase struct {
	PhaseTemplateID   string                   `json:"phase_template_id"`
	TemplatePhaseID   string                   `json:"template_phase_id"`
	PhaseDefinitionID string                   `json:"phase_definition_id"`
	PhaseOrder        int                      `json:"phase_order"`
	Name              string                   `json:"name"`
	Description       *string                  `json:"description,omitempty"`
	Tasks             []OnboardingTemplateStep `json:"tasks"`
}

type OnboardingTemplate struct {
	TemplateID string                    `json:"template_id"`
	Name       string                    `json:"name"`
	Version    int                       `json:"version"`
	Status     string                    `json:"status"`
	Category   string                    `json:"category"`
	CreatedAt  time.Time                 `json:"created_at"`
	Phases     []OnboardingTemplatePhase `json:"phases"`
}
