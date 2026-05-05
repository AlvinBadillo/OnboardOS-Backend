BEGIN;

-- Seed a fuller pool of users across roles for assignment/testing.
-- Re-runnable thanks to ON CONFLICT clauses.
-- All seeded accounts share the same local-dev password:
--   SeedUser123!
WITH seed_users(role_name, name, email) AS (
  VALUES
    ('admin',              'Seed Admin',                      'seed.admin@local.dev'),
    ('admin',              'Seed Admin Two',                  'seed.admin.2@local.dev'),
    ('admin',              'Seed Admin Three',                'seed.admin.3@local.dev'),
    ('account_manager',    'Seed Account Manager',            'seed.account.manager@local.dev'),
    ('account_manager',    'Seed Account Manager Two',        'seed.account.manager.2@local.dev'),
    ('account_manager',    'Seed Account Manager Three',      'seed.account.manager.3@local.dev'),
    ('account_manager',    'Seed Account Manager Four',       'seed.account.manager.4@local.dev'),
    ('account_manager',    'Seed Account Manager Five',       'seed.account.manager.5@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager',         'seed.onboarding.manager@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager Two',     'seed.onboarding.manager.2@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager Three',   'seed.onboarding.manager.3@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager Four',    'seed.onboarding.manager.4@local.dev'),
    ('onboarding_manager', 'Seed Onboarding Manager Five',    'seed.onboarding.manager.5@local.dev'),
    ('viewer',             'Seed Viewer',                     'seed.viewer@local.dev'),
    ('viewer',             'Seed Viewer Two',                 'seed.viewer.2@local.dev'),
    ('viewer',             'Seed Viewer Three',               'seed.viewer.3@local.dev'),
    ('viewer',             'Seed Viewer Four',                'seed.viewer.4@local.dev'),
    ('viewer',             'Seed Viewer Five',                'seed.viewer.5@local.dev'),
    ('viewer',             'Seed Viewer Six',                 'seed.viewer.6@local.dev'),
    ('viewer',             'Seed Viewer Seven',               'seed.viewer.7@local.dev'),
    ('viewer',             'Seed Viewer Eight',               'seed.viewer.8@local.dev')
)
INSERT INTO app_user (name, email, is_active)
SELECT su.name, su.email, true
FROM seed_users su
ON CONFLICT (email) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = true,
  password_hash = crypt('SeedUser123!', gen_salt('bf'));

WITH seed_users(role_name, email) AS (
  VALUES
    ('admin',              'seed.admin@local.dev'),
    ('admin',              'seed.admin.2@local.dev'),
    ('admin',              'seed.admin.3@local.dev'),
    ('account_manager',    'seed.account.manager@local.dev'),
    ('account_manager',    'seed.account.manager.2@local.dev'),
    ('account_manager',    'seed.account.manager.3@local.dev'),
    ('account_manager',    'seed.account.manager.4@local.dev'),
    ('account_manager',    'seed.account.manager.5@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager.2@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager.3@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager.4@local.dev'),
    ('onboarding_manager', 'seed.onboarding.manager.5@local.dev'),
    ('viewer',             'seed.viewer@local.dev'),
    ('viewer',             'seed.viewer.2@local.dev'),
    ('viewer',             'seed.viewer.3@local.dev'),
    ('viewer',             'seed.viewer.4@local.dev'),
    ('viewer',             'seed.viewer.5@local.dev'),
    ('viewer',             'seed.viewer.6@local.dev'),
    ('viewer',             'seed.viewer.7@local.dev'),
    ('viewer',             'seed.viewer.8@local.dev')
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
