BEGIN;

-- Seed one user per role. Re-runnable thanks to ON CONFLICT clauses.
WITH seed_users(role_name, name, email) AS (
  VALUES
    ('admin',              'Seed Admin',              'seed.admin@local.dev'),
    ('account_manager',    'Seed Account Manager',    'seed.account.manager@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager', 'seed.onboarding.manager@local.dev'),
    ('viewer',             'Seed Viewer',             'seed.viewer@local.dev')
)
INSERT INTO app_user (name, email, is_active)
SELECT su.name, su.email, true
FROM seed_users su
ON CONFLICT (email) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = true;

WITH seed_users(role_name, email) AS (
  VALUES
    ('admin',              'seed.admin@local.dev'),
    ('account_manager',    'seed.account.manager@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager@local.dev'),
    ('viewer',             'seed.viewer@local.dev')
)
INSERT INTO user_role (user_id, role_id)
SELECT u.user_id, r.role_id
FROM seed_users su
JOIN app_user u ON u.email = su.email
JOIN role r ON r.name = su.role_name
ON CONFLICT (user_id, role_id) DO NOTHING;

COMMIT;

-- Optional verification
SELECT u.email, r.name AS role
FROM app_user u
JOIN user_role ur ON ur.user_id = u.user_id
JOIN role r ON r.role_id = ur.role_id
WHERE u.email LIKE 'seed.%@local.dev'
ORDER BY r.name;
