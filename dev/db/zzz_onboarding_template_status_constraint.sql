BEGIN;

ALTER TABLE onboarding_template
  DROP CONSTRAINT IF EXISTS onboarding_template_status_chk;

ALTER TABLE onboarding_template
  ADD CONSTRAINT onboarding_template_status_chk
  CHECK (status IN ('draft', 'published'));

COMMIT;
