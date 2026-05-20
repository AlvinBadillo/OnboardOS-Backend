-- Demo recording setup for STARTUP_SEED_MODE=demo.
--
-- This seed is intentionally opt-in. It creates the accounts and client used
-- for the capstone recording without creating a template or live onboarding
-- instance, so those actions can be shown during the demo.

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;
CREATE EXTENSION IF NOT EXISTS citext;

-- Demo users
-- Password for all demo users: DemoUser123!
WITH demo_users(name, email, client_id) AS (
  VALUES
    ('Demo Medido Admin', 'demo.admin@demo.onboardos.example', NULL::uuid),
    ('Demo Medido Onboarding Manager', 'demo.manager@demo.onboardos.example', NULL::uuid)
)
INSERT INTO app_user (user_id, name, email, is_active, client_id, password_hash)
SELECT
  CASE email
    WHEN 'demo.admin@demo.onboardos.example' THEN '90000000-0000-0000-0000-000000000101'::uuid
    WHEN 'demo.manager@demo.onboardos.example' THEN '90000000-0000-0000-0000-000000000102'::uuid
  END,
  name,
  email,
  true,
  client_id,
  crypt('DemoUser123!', gen_salt('bf'))
FROM demo_users
ON CONFLICT (user_id) DO UPDATE
SET
  name = EXCLUDED.name,
  email = EXCLUDED.email,
  is_active = true,
  client_id = EXCLUDED.client_id,
  password_hash = EXCLUDED.password_hash,
  deleted_at = NULL;

WITH role_assignments(email, role_name) AS (
  VALUES
    ('demo.admin@demo.onboardos.example', 'medido_admin'),
    ('demo.manager@demo.onboardos.example', 'medido_onboarding_manager')
)
INSERT INTO user_role (user_id, role_id)
SELECT u.user_id, r.role_id
FROM role_assignments ra
JOIN app_user u ON u.email = ra.email
JOIN role r ON r.name = ra.role_name
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Demo client
INSERT INTO client (
  client_id,
  name,
  business_email,
  primary_contact_name,
  primary_contact_email,
  phone_number,
  country_region,
  secondary_contact_name,
  secondary_contact_email,
  time_zone,
  billing_address,
  notes,
  status,
  onboarding_manager_user_id,
  created_by_user_id,
  created_at,
  updated_at
)
VALUES (
  '90000000-0000-0000-0000-000000000001',
  'Demo Northstar Clinic',
  'demo.northstar@demo.onboardos.example',
  'Jordan Rivera',
  'jordan.rivera@demo.onboardos.example',
  '+1 787 555 0200',
  'PR',
  'Camila Torres',
  'camila.torres@demo.onboardos.example',
  'America/Puerto_Rico',
  '101 Demo Health Plaza, San Juan, PR',
  'Manual demo client for final OnboardOS recording.',
  'draft',
  (SELECT user_id FROM app_user WHERE email = 'demo.manager@demo.onboardos.example'),
  (SELECT user_id FROM app_user WHERE email = 'demo.admin@demo.onboardos.example'),
  now(),
  now()
)
ON CONFLICT (client_id) DO UPDATE
SET
  name = EXCLUDED.name,
  business_email = EXCLUDED.business_email,
  primary_contact_name = EXCLUDED.primary_contact_name,
  primary_contact_email = EXCLUDED.primary_contact_email,
  phone_number = EXCLUDED.phone_number,
  country_region = EXCLUDED.country_region,
  secondary_contact_name = EXCLUDED.secondary_contact_name,
  secondary_contact_email = EXCLUDED.secondary_contact_email,
  time_zone = EXCLUDED.time_zone,
  billing_address = EXCLUDED.billing_address,
  notes = EXCLUDED.notes,
  status = EXCLUDED.status,
  onboarding_manager_user_id = EXCLUDED.onboarding_manager_user_id,
  created_by_user_id = EXCLUDED.created_by_user_id,
  updated_at = now();

WITH demo_client_users(name, email, client_id) AS (
  VALUES
    ('Demo Client Admin', 'demo.client.admin@demo.onboardos.example', '90000000-0000-0000-0000-000000000001'::uuid),
    ('Demo Client Member', 'demo.client.member@demo.onboardos.example', '90000000-0000-0000-0000-000000000001'::uuid)
)
INSERT INTO app_user (user_id, name, email, is_active, client_id, password_hash)
SELECT
  CASE email
    WHEN 'demo.client.admin@demo.onboardos.example' THEN '90000000-0000-0000-0000-000000000103'::uuid
    WHEN 'demo.client.member@demo.onboardos.example' THEN '90000000-0000-0000-0000-000000000104'::uuid
  END,
  name,
  email,
  true,
  client_id,
  crypt('DemoUser123!', gen_salt('bf'))
FROM demo_client_users
ON CONFLICT (user_id) DO UPDATE
SET
  name = EXCLUDED.name,
  email = EXCLUDED.email,
  is_active = true,
  client_id = EXCLUDED.client_id,
  password_hash = EXCLUDED.password_hash,
  deleted_at = NULL;

WITH role_assignments(email, role_name) AS (
  VALUES
    ('demo.client.admin@demo.onboardos.example', 'client_admin'),
    ('demo.client.member@demo.onboardos.example', 'client_member')
)
INSERT INTO user_role (user_id, role_id)
SELECT u.user_id, r.role_id
FROM role_assignments ra
JOIN app_user u ON u.email = ra.email
JOIN role r ON r.name = ra.role_name
ON CONFLICT (user_id, role_id) DO NOTHING;

COMMIT;

SELECT 'demo_setup_complete' AS status;
