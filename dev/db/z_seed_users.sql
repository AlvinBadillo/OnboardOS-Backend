BEGIN;

-- Seed a fuller pool of users across roles for assignment/testing.
-- Re-runnable thanks to ON CONFLICT clauses.
-- All seeded accounts share the same local-dev password:
--   SeedUser123!
WITH seed_users(role_name, name, email) AS (
  VALUES
    ('medido_admin',              'Seed Medido Admin',                      'seed.admin@local.dev'),
    ('medido_admin',              'Seed Medido Admin Two',                  'seed.admin.2@local.dev'),
    ('medido_admin',              'Seed Medido Admin Three',                'seed.admin.3@local.dev'),
    ('client_admin',    'Seed Client Admin',            'seed.account.manager@local.dev'),
    ('client_admin',    'Seed Client Admin Two',        'seed.account.manager.2@local.dev'),
    ('client_admin',    'Seed Client Admin Three',      'seed.account.manager.3@local.dev'),
    ('client_admin',    'Seed Client Admin Four',       'seed.account.manager.4@local.dev'),
    ('client_admin',    'Seed Client Admin Five',       'seed.account.manager.5@local.dev'),
    ('medido_onboarding_manager', 'Seed Medido Onboarding Manager',         'seed.onboarding.manager@local.dev'),
    ('medido_onboarding_manager', 'Seed Medido Onboarding Manager Two',     'seed.onboarding.manager.2@local.dev'),
    ('medido_onboarding_manager', 'Seed Medido Onboarding Manager Three',   'seed.onboarding.manager.3@local.dev'),
    ('medido_onboarding_manager', 'Seed Medido Onboarding Manager Four',    'seed.onboarding.manager.4@local.dev'),
    ('medido_onboarding_manager', 'Seed Medido Onboarding Manager Five',    'seed.onboarding.manager.5@local.dev'),
    ('client_member',             'Seed Client Member',                     'seed.viewer@local.dev'),
    ('client_member',             'Seed Client Member Two',                 'seed.viewer.2@local.dev'),
    ('client_member',             'Seed Client Member Three',               'seed.viewer.3@local.dev'),
    ('client_member',             'Seed Client Member Four',                'seed.viewer.4@local.dev'),
    ('client_member',             'Seed Client Member Five',                'seed.viewer.5@local.dev'),
    ('client_member',             'Seed Client Member Six',                 'seed.viewer.6@local.dev'),
    ('client_member',             'Seed Client Member Seven',               'seed.viewer.7@local.dev'),
    ('client_member',             'Seed Client Member Eight',               'seed.viewer.8@local.dev')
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
    ('medido_admin',              'seed.admin@local.dev'),
    ('medido_admin',              'seed.admin.2@local.dev'),
    ('medido_admin',              'seed.admin.3@local.dev'),
    ('client_admin',    'seed.account.manager@local.dev'),
    ('client_admin',    'seed.account.manager.2@local.dev'),
    ('client_admin',    'seed.account.manager.3@local.dev'),
    ('client_admin',    'seed.account.manager.4@local.dev'),
    ('client_admin',    'seed.account.manager.5@local.dev'),
    ('medido_onboarding_manager', 'seed.onboarding.manager@local.dev'),
    ('medido_onboarding_manager', 'seed.onboarding.manager.2@local.dev'),
    ('medido_onboarding_manager', 'seed.onboarding.manager.3@local.dev'),
    ('medido_onboarding_manager', 'seed.onboarding.manager.4@local.dev'),
    ('medido_onboarding_manager', 'seed.onboarding.manager.5@local.dev'),
    ('client_member',             'seed.viewer@local.dev'),
    ('client_member',             'seed.viewer.2@local.dev'),
    ('client_member',             'seed.viewer.3@local.dev'),
    ('client_member',             'seed.viewer.4@local.dev'),
    ('client_member',             'seed.viewer.5@local.dev'),
    ('client_member',             'seed.viewer.6@local.dev'),
    ('client_member',             'seed.viewer.7@local.dev'),
    ('client_member',             'seed.viewer.8@local.dev')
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
