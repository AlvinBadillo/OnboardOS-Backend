BEGIN;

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

COMMIT;
