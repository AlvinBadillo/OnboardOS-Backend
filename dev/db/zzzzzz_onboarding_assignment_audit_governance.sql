ALTER TABLE onboarding_template_assignment_audit
  ADD COLUMN IF NOT EXISTS action text NOT NULL DEFAULT 'onboarding_created';

ALTER TABLE onboarding_template_assignment_audit
  DROP CONSTRAINT IF EXISTS onboarding_template_assignment_audit_action_check;

ALTER TABLE onboarding_template_assignment_audit
  ADD CONSTRAINT onboarding_template_assignment_audit_action_check
  CHECK (action IN ('onboarding_created', 'onboarding_override_cancelled'));

ALTER TABLE onboarding_template_assignment_audit
  ADD COLUMN IF NOT EXISTS override_reason text NULL;

ALTER TABLE onboarding_template_assignment_audit
  ADD COLUMN IF NOT EXISTS replaced_instance_id uuid NULL REFERENCES onboarding_instance(instance_id) ON DELETE SET NULL;
