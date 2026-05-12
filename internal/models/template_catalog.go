package models

type PhaseTemplateCatalogItem struct {
	PhaseTemplateID   string  `json:"phase_template_id"`
	TemplatePhaseID   string  `json:"template_phase_id"`
	PhaseDefinitionID string  `json:"phase_definition_id"`
	TemplateID        string  `json:"template_id"`
	TemplateName      string  `json:"template_name"`
	TemplateVersion   int     `json:"template_version"`
	PhaseOrder        int     `json:"phase_order"`
	Name              string  `json:"name"`
	Description       *string `json:"description,omitempty"`
	StepCount         int     `json:"step_count"`
	UsageCount        int     `json:"usage_count"`
}

type StepTemplateCatalogItem struct {
	StepTemplateID     string  `json:"step_template_id"`
	PhaseStepID        string  `json:"phase_step_id"`
	StepDefinitionID   string  `json:"step_definition_id"`
	PhaseTemplateID    string  `json:"phase_template_id"`
	TemplatePhaseID    string  `json:"template_phase_id"`
	PhaseDefinitionID  string  `json:"phase_definition_id"`
	TemplateID         string  `json:"template_id"`
	TemplateName       string  `json:"template_name"`
	TemplateVersion    int     `json:"template_version"`
	PhaseName          string  `json:"phase_name"`
	StepOrder          int     `json:"step_order"`
	Name               string  `json:"name"`
	Description        *string `json:"description,omitempty"`
	IsMandatory        bool    `json:"is_mandatory"`
	RequiresApproval   bool    `json:"requires_approval"`
	RequiresAttachment bool    `json:"requires_attachment"`
	UsageCount         int     `json:"usage_count"`
}
