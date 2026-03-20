BEGIN;

ALTER TABLE step_instance
  ALTER COLUMN step_template_id DROP NOT NULL;

ALTER TABLE step_instance
  DROP CONSTRAINT IF EXISTS step_instance_step_template_id_fkey;

ALTER TABLE step_instance
  ADD CONSTRAINT step_instance_step_template_id_fkey
  FOREIGN KEY (step_template_id)
  REFERENCES step_template(step_template_id)
  ON DELETE SET NULL;

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS name text;

ALTER TABLE step_instance
  ADD COLUMN IF NOT EXISTS step_order int;

UPDATE step_instance si
SET
  name = st.name,
  step_order = st.step_order
FROM step_template st
WHERE si.step_template_id = st.step_template_id
  AND (si.name IS NULL OR si.name = '' OR si.step_order IS NULL);

UPDATE step_instance
SET name = COALESCE(NULLIF(name, ''), 'Custom Step')
WHERE name IS NULL OR name = '';

UPDATE step_instance
SET step_order = 1
WHERE step_order IS NULL;

ALTER TABLE step_instance
  ALTER COLUMN name SET NOT NULL;

ALTER TABLE step_instance
  ALTER COLUMN name SET DEFAULT '';

ALTER TABLE step_instance
  ALTER COLUMN step_order SET NOT NULL;

ALTER TABLE step_instance
  ALTER COLUMN step_order SET DEFAULT 1;

COMMIT;
