BEGIN;

-- Step status change audit
CREATE TABLE IF NOT EXISTS step_status_change_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    previous_status text NOT NULL,
    new_status text NOT NULL,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    completion_method text NULL CHECK (
        completion_method IS NULL
        OR completion_method IN ('manual', 'system')
    ),
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_status_audit_step ON step_status_change_audit (step_instance_id);

-- Phase completion support: tracking columns and 'skipped' status
ALTER TABLE phase_instance
  ADD COLUMN IF NOT EXISTS completed_at timestamptz NULL,
  ADD COLUMN IF NOT EXISTS completed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_phase_instance_completed_by ON phase_instance (completed_by_user_id);

ALTER TABLE phase_instance DROP CONSTRAINT IF EXISTS phase_instance_status_chk;
ALTER TABLE phase_instance ADD CONSTRAINT phase_instance_status_chk CHECK (
  status IN ('not_started', 'in_progress', 'completed', 'blocked', 'skipped')
);

ALTER TABLE phase_instance_audit
  ADD COLUMN IF NOT EXISTS override_used boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS incomplete_task_count int NULL;

COMMIT;
