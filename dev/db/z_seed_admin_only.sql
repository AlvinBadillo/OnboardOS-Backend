BEGIN;

-- Minimal blank-canvas admin. Full seed mode also applies this harmlessly before
-- the larger user seed updates the same account.
INSERT INTO app_user (name, email, is_active, password_hash)
VALUES (
  'Seed Medido Admin',
  'seed.admin@local.dev',
  true,
  crypt('SeedUser123!', gen_salt('bf'))
)
ON CONFLICT (email) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = true,
  password_hash = EXCLUDED.password_hash;

INSERT INTO user_role (user_id, role_id)
SELECT u.user_id, r.role_id
FROM app_user u
JOIN role r ON r.name = 'medido_admin'
WHERE u.email = 'seed.admin@local.dev'
ON CONFLICT (user_id, role_id) DO NOTHING;

COMMIT;
