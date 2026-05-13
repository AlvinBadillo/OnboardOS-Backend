ALTER TABLE step_instance
  DROP CONSTRAINT IF EXISTS step_instance_status_chk;

ALTER TABLE step_instance
  ADD CONSTRAINT step_instance_status_chk CHECK (
    status IN ('not_started','in_progress','submitted','completed','skipped','blocked')
  );

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS requires_approval boolean NOT NULL DEFAULT false;

UPDATE step_instance si
SET requires_approval = sd.requires_approval
FROM phase_step ps
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE si.step_template_id = ps.phase_step_id
  AND si.requires_approval IS DISTINCT FROM sd.requires_approval;

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS approver_user_id uuid NULL REFERENCES app_user(user_id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_step_instance_approver ON step_instance (approver_user_id);

CREATE TABLE IF NOT EXISTS step_approval_request (
    request_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    approver_user_id uuid NOT NULL REFERENCES app_user (user_id) ON DELETE RESTRICT,
    submitted_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    submitted_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    decided_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    decided_at timestamptz NULL,
    rejection_reason text NULL
);

CREATE INDEX IF NOT EXISTS idx_step_approval_request_step ON step_approval_request (step_instance_id);
CREATE INDEX IF NOT EXISTS idx_step_approval_request_step_pending ON step_approval_request (step_instance_id, status);

CREATE TABLE IF NOT EXISTS step_approval_audit (
    approval_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    request_id uuid NULL REFERENCES step_approval_request (request_id) ON DELETE SET NULL,
    action text NOT NULL CHECK (action IN ('step_submitted', 'step_approved', 'step_rejected', 'approver_changed')),
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    approver_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_approval_audit_step ON step_approval_audit (step_instance_id);
