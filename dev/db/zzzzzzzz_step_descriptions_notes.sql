BEGIN;

ALTER TABLE step_template
  ADD COLUMN IF NOT EXISTS description text NULL;

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS description text NULL;

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS notes text NULL;

UPDATE step_instance si
SET description = st.description
FROM step_template st
WHERE si.step_template_id = st.step_template_id
  AND si.description IS NULL
  AND st.description IS NOT NULL;

CREATE TABLE IF NOT EXISTS step_instance_notes_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    previous_notes text NULL,
    new_notes text NULL,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_instance_notes_audit_step ON step_instance_notes_audit (step_instance_id);

COMMIT;
