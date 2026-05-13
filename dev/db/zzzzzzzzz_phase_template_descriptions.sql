BEGIN;

ALTER TABLE phase_definition
  ADD COLUMN IF NOT EXISTS description text NULL;

COMMIT;
