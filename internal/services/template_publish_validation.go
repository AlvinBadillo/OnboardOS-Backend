package services

import (
	"errors"
	"fmt"
	"strings"

	"onboarding-backend/internal/models"
)

type TemplatePublishValidationIssue struct {
	Code    string `json:"code"`
	Field   string `json:"field"`
	Message string `json:"message"`
}

type TemplatePublishValidationError struct {
	Issues []TemplatePublishValidationIssue `json:"validation_errors"`
}

func (e TemplatePublishValidationError) Error() string {
	return "template publish validation failed"
}

func (e TemplatePublishValidationError) Is(target error) bool {
	return errors.Is(target, models.ErrValidation)
}

type templatePublishValidationCheck func(models.OnboardingTemplate) []TemplatePublishValidationIssue

var templatePublishValidationChecks = []templatePublishValidationCheck{
	validateTemplatePublishStructure,
	validateTemplatePublishFutureReferences,
}

func validateTemplateForPublish(template models.OnboardingTemplate) []TemplatePublishValidationIssue {
	issues := []TemplatePublishValidationIssue{}
	for _, check := range templatePublishValidationChecks {
		issues = append(issues, check(template)...)
	}
	return issues
}

func validateTemplatePublishStructure(template models.OnboardingTemplate) []TemplatePublishValidationIssue {
	issues := []TemplatePublishValidationIssue{}
	if len(template.Phases) == 0 {
		return append(issues, TemplatePublishValidationIssue{
			Code:    "template.phases.required",
			Field:   "phases",
			Message: "Template must include at least one phase before publishing.",
		})
	}

	seenPhaseOrders := make(map[int]bool, len(template.Phases))
	for phaseIndex, phase := range template.Phases {
		phaseField := fmt.Sprintf("phases[%d]", phaseIndex)
		if strings.TrimSpace(phase.Name) == "" {
			issues = append(issues, TemplatePublishValidationIssue{
				Code:    "phase.name.required",
				Field:   phaseField + ".name",
				Message: fmt.Sprintf("Phase %d must have a non-empty name.", phaseIndex+1),
			})
		}
		if phase.PhaseOrder < 1 || phase.PhaseOrder > len(template.Phases) || seenPhaseOrders[phase.PhaseOrder] {
			issues = append(issues, TemplatePublishValidationIssue{
				Code:    "phase.order.contiguous",
				Field:   phaseField + ".phase_order",
				Message: "Phase order must be unique and contiguous starting at 1.",
			})
		}
		seenPhaseOrders[phase.PhaseOrder] = true

		if len(phase.Tasks) == 0 {
			issues = append(issues, TemplatePublishValidationIssue{
				Code:    "phase.steps.required",
				Field:   phaseField + ".tasks",
				Message: fmt.Sprintf("Phase %d must include at least one step.", phaseIndex+1),
			})
			continue
		}

		seenStepOrders := make(map[int]bool, len(phase.Tasks))
		for stepIndex, step := range phase.Tasks {
			stepField := fmt.Sprintf("%s.tasks[%d]", phaseField, stepIndex)
			if strings.TrimSpace(step.Name) == "" {
				issues = append(issues, TemplatePublishValidationIssue{
					Code:    "step.name.required",
					Field:   stepField + ".name",
					Message: fmt.Sprintf("Step %d in phase %d must have a non-empty name.", stepIndex+1, phaseIndex+1),
				})
			}
			if step.StepOrder < 1 || step.StepOrder > len(phase.Tasks) || seenStepOrders[step.StepOrder] {
				issues = append(issues, TemplatePublishValidationIssue{
					Code:    "step.order.contiguous",
					Field:   stepField + ".step_order",
					Message: fmt.Sprintf("Step order in phase %d must be unique and contiguous starting at 1.", phaseIndex+1),
				})
			}
			seenStepOrders[step.StepOrder] = true
		}
	}

	return issues
}

func validateTemplatePublishFutureReferences(template models.OnboardingTemplate) []TemplatePublishValidationIssue {
	return nil
}
