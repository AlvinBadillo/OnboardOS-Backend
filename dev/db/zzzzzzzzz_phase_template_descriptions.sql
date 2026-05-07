BEGIN;

ALTER TABLE phase_template
  ADD COLUMN IF NOT EXISTS description text NULL;

COMMIT;
