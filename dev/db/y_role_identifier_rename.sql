BEGIN;

ALTER TABLE role DROP CONSTRAINT IF EXISTS role_name_chk;

ALTER TABLE role
  ADD CONSTRAINT role_name_chk CHECK (
    name IN (
      'admin',
      'account_manager',
      'onboarding_manager',
      'viewer',
      'medido_admin',
      'client_admin',
      'medido_onboarding_manager',
      'client_member'
    )
  );

CREATE TEMP TABLE role_identifier_rename_map (
  old_name text PRIMARY KEY,
  new_name text NOT NULL UNIQUE
) ON COMMIT DROP;

INSERT INTO role_identifier_rename_map (old_name, new_name)
VALUES
  ('admin', 'medido_admin'),
  ('account_manager', 'client_admin'),
  ('onboarding_manager', 'medido_onboarding_manager'),
  ('viewer', 'client_member')
ON CONFLICT (old_name) DO NOTHING;

DO $$
DECLARE
  mapping record;
  old_role_id uuid;
  new_role_id uuid;
BEGIN
  FOR mapping IN SELECT old_name, new_name FROM role_identifier_rename_map LOOP
    SELECT role_id INTO old_role_id FROM role WHERE name = mapping.old_name;
    SELECT role_id INTO new_role_id FROM role WHERE name = mapping.new_name;

    IF old_role_id IS NOT NULL AND new_role_id IS NULL THEN
      UPDATE role
      SET name = mapping.new_name
      WHERE role_id = old_role_id;
    ELSIF old_role_id IS NOT NULL AND new_role_id IS NOT NULL AND old_role_id <> new_role_id THEN
      DELETE FROM user_role ur
      WHERE ur.role_id = old_role_id
        AND EXISTS (
          SELECT 1
          FROM user_role existing
          WHERE existing.user_id = ur.user_id
            AND existing.role_id = new_role_id
        );

      UPDATE user_role
      SET role_id = new_role_id
      WHERE role_id = old_role_id;

      DELETE FROM role
      WHERE role_id = old_role_id;
    END IF;
  END LOOP;
END $$;

INSERT INTO role (name)
VALUES
  ('medido_admin'),
  ('client_admin'),
  ('medido_onboarding_manager'),
  ('client_member')
ON CONFLICT (name) DO NOTHING;

ALTER TABLE role DROP CONSTRAINT IF EXISTS role_name_chk;

ALTER TABLE role
  ADD CONSTRAINT role_name_chk CHECK (
    name IN (
      'medido_admin',
      'client_admin',
      'medido_onboarding_manager',
      'client_member'
    )
  );

COMMIT;
