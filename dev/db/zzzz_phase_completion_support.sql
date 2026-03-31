BEGIN;

ALTER TABLE phase_instance
  ADD COLUMN IF NOT EXISTS completed_at timestamptz NULL;

ALTER TABLE phase_instance
  ADD COLUMN IF NOT EXISTS completed_by_user_id uuid NULL;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1
    FROM pg_constraint
    WHERE conname = 'phase_instance_completed_by_user_id_fkey'
  ) THEN
    ALTER TABLE phase_instance
      ADD CONSTRAINT phase_instance_completed_by_user_id_fkey
      FOREIGN KEY (completed_by_user_id)
      REFERENCES app_user(user_id)
      ON DELETE SET NULL;
  END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_phase_instance_completed_by ON phase_instance (completed_by_user_id);

CREATE TABLE IF NOT EXISTS phase_instance_audit (
    phase_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    phase_instance_id uuid NOT NULL REFERENCES phase_instance (phase_instance_id) ON DELETE CASCADE,
    instance_id uuid NOT NULL REFERENCES onboarding_instance (instance_id) ON DELETE CASCADE,
    action text NOT NULL CHECK (action IN ('created', 'updated', 'deleted')),
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    override_used boolean NOT NULL DEFAULT false,
    incomplete_task_count int NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

ALTER TABLE phase_instance_audit
  ADD COLUMN IF NOT EXISTS override_used boolean NOT NULL DEFAULT false;

ALTER TABLE phase_instance_audit
  ADD COLUMN IF NOT EXISTS incomplete_task_count int NULL;

CREATE INDEX IF NOT EXISTS idx_phase_instance_audit_phase ON phase_instance_audit (phase_instance_id);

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
