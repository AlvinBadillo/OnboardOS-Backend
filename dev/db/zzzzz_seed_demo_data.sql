BEGIN;

-- Demo clients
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
VALUES
  (
    '10000000-0000-0000-0000-000000000001',
    'Seed Acme Logistics',
    'seed.client.acme@local.dev',
    'Ariana Rivera',
    'ariana.rivera@acme-seed.local.dev',
    '+1 787 555 0101',
    'PR',
    'Luis Vega',
    'luis.vega@acme-seed.local.dev',
    'America/Puerto_Rico',
    '100 Logistics Park, San Juan, PR',
    'Draft client with no onboarding assigned yet.',
    'draft',
    NULL,
    (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'),
    '2026-03-01T09:00:00Z',
    '2026-03-01T09:00:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000002',
    'Seed Nimbus Health',
    'seed.client.nimbus@local.dev',
    'Paola Santos',
    'paola.santos@nimbus-seed.local.dev',
    '+1 787 555 0102',
    'PR',
    'Eric Molina',
    'eric.molina@nimbus-seed.local.dev',
    'America/Puerto_Rico',
    '22 Health District, Ponce, PR',
    'Draft client with a cancelled historical onboarding and a current active onboarding.',
    'draft',
    (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'),
    (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'),
    '2026-03-02T10:15:00Z',
    '2026-03-20T12:00:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000003',
    'Seed Meridian Retail',
    'seed.client.meridian@local.dev',
    'Helena Ortiz',
    'helena.ortiz@meridian-seed.local.dev',
    '+1 787 555 0103',
    'US',
    NULL,
    NULL,
    'America/New_York',
    '450 Commerce Ave, Miami, FL',
    'Draft client with a completed onboarding instance.',
    'draft',
    NULL,
    (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'),
    '2026-02-05T13:00:00Z',
    '2026-03-15T16:30:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000004',
    'Seed Harbor Foods',
    'seed.client.harbor@local.dev',
    'Javier Cruz',
    'javier.cruz@harbor-seed.local.dev',
    '+1 787 555 0104',
    'DO',
    'Mia Duarte',
    'mia.duarte@harbor-seed.local.dev',
    'America/Santo_Domingo',
    '17 Distribution Rd, Santo Domingo, DO',
    'Draft client with a not-started onboarding instance.',
    'draft',
    NULL,
    (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'),
    '2026-03-10T08:45:00Z',
    '2026-03-21T09:30:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000005',
    'Seed Solstice Advisors',
    'seed.client.solstice@local.dev',
    'Camila Perez',
    'camila.perez@solstice-seed.local.dev',
    '+1 787 555 0105',
    'US',
    NULL,
    NULL,
    'America/New_York',
    '77 Market St, New York, NY',
    'Active client to exercise the service rule that onboarding assignment requires a draft client.',
    'active',
    NULL,
    (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'),
    '2026-03-12T11:20:00Z',
    '2026-03-12T11:20:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000006',
    'Seed Atlas Manufacturing',
    'seed.client.atlas@local.dev',
    'Nadia Lopez',
    'nadia.lopez@atlas-seed.local.dev',
    '+1 787 555 0106',
    'US',
    'Marco Dunn',
    'marco.dunn@atlas-seed.local.dev',
    'America/Chicago',
    '88 Industrial Way, Austin, TX',
    'Draft client with an active onboarding and pending approvals.',
    'draft',
    (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager.2@local.dev'),
    (SELECT user_id FROM app_user WHERE email = 'seed.account.manager.2@local.dev'),
    '2026-03-18T10:00:00Z',
    '2026-03-28T12:00:00Z'
  ),
  (
    '10000000-0000-0000-0000-000000000007',
    'Seed Borealis Energy',
    'seed.client.borealis@local.dev',
    'Rene Velez',
    'rene.velez@borealis-seed.local.dev',
    '+1 787 555 0107',
    'CA',
    NULL,
    NULL,
    'America/Toronto',
    '11 Grid Ave, Toronto, ON',
    'Draft client with a not-started onboarding for status transition testing.',
    'draft',
    (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager.3@local.dev'),
    (SELECT user_id FROM app_user WHERE email = 'seed.account.manager.3@local.dev'),
    '2026-03-19T09:30:00Z',
    '2026-03-29T09:30:00Z'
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
  created_at = EXCLUDED.created_at,
  updated_at = EXCLUDED.updated_at;

-- Demo client-linked users (users tied to seeded client companies)
WITH seed_client_users(role_name, name, email, client_id) AS (
  VALUES
    ('client_admin',              'Seed Client Admin',                      'seed.account.manager@local.dev',             '10000000-0000-0000-0000-000000000001'),
    ('client_admin',              'Seed Client Admin Two',                  'seed.account.manager.2@local.dev',           '10000000-0000-0000-0000-000000000002'),
    ('client_admin',              'Seed Client Admin Three',                'seed.account.manager.3@local.dev',           '10000000-0000-0000-0000-000000000003'),
    ('client_admin',              'Seed Client Admin Four',                 'seed.account.manager.4@local.dev',           '10000000-0000-0000-0000-000000000004'),
    ('client_admin',              'Seed Client Admin Five',                 'seed.account.manager.5@local.dev',           '10000000-0000-0000-0000-000000000005'),
    ('client_member',             'Seed Client Member',                     'seed.viewer@local.dev',                      '10000000-0000-0000-0000-000000000001'),
    ('client_member',             'Seed Client Member Two',                 'seed.viewer.2@local.dev',                    '10000000-0000-0000-0000-000000000002'),
    ('client_member',             'Seed Client Member Three',               'seed.viewer.3@local.dev',                    '10000000-0000-0000-0000-000000000003'),
    ('client_member',             'Seed Client Member Four',                'seed.viewer.4@local.dev',                    '10000000-0000-0000-0000-000000000004'),
    ('client_member',             'Seed Client Member Five',                'seed.viewer.5@local.dev',                    '10000000-0000-0000-0000-000000000005'),
    ('client_member',             'Seed Client Member Six',                 'seed.viewer.6@local.dev',                    '10000000-0000-0000-0000-000000000006'),
    ('client_member',             'Seed Client Member Seven',               'seed.viewer.7@local.dev',                    '10000000-0000-0000-0000-000000000007'),
    ('client_member',             'Seed Client Member Eight',               'seed.viewer.8@local.dev',                    '10000000-0000-0000-0000-000000000007'),
    ('client_member',             'Seed Acme Ops Client Member',             'seed.client.user.acme.ops@local.dev',        '10000000-0000-0000-0000-000000000001'),
    ('medido_onboarding_manager', 'Seed Acme Onboarding Lead',        'seed.client.user.acme.onboarding@local.dev', '10000000-0000-0000-0000-000000000001'),
    ('client_member',             'Seed Nimbus Finance Client Member',       'seed.client.user.nimbus.finance@local.dev',  '10000000-0000-0000-0000-000000000002'),
    ('client_admin',    'Seed Nimbus Success Manager',      'seed.client.user.nimbus.cs@local.dev',       '10000000-0000-0000-0000-000000000002'),
    ('client_member',             'Seed Meridian Ops Client Member',         'seed.client.user.meridian.ops@local.dev',    '10000000-0000-0000-0000-000000000003'),
    ('medido_onboarding_manager', 'Seed Meridian IT Lead',            'seed.client.user.meridian.it@local.dev',     '10000000-0000-0000-0000-000000000003'),
    ('client_member',             'Seed Harbor Compliance Client Member',    'seed.client.user.harbor.compliance@local.dev','10000000-0000-0000-0000-000000000004'),
    ('client_admin',    'Seed Harbor Partner Manager',      'seed.client.user.harbor.partner@local.dev',  '10000000-0000-0000-0000-000000000004'),
    ('client_member',             'Seed Solstice Executive Client Member',   'seed.client.user.solstice.exec@local.dev',   '10000000-0000-0000-0000-000000000005'),
    ('medido_admin',              'Seed Solstice Program Owner',      'seed.client.user.solstice.owner@local.dev',  '10000000-0000-0000-0000-000000000005'),
    ('client_member',             'Seed Atlas Ops Client Member',            'seed.client.user.atlas.ops@local.dev',       '10000000-0000-0000-0000-000000000006'),
    ('client_admin',    'Seed Atlas Partner Manager',       'seed.client.user.atlas.partner@local.dev',   '10000000-0000-0000-0000-000000000006'),
    ('client_member',             'Seed Borealis Ops Client Member',         'seed.client.user.borealis.ops@local.dev',    '10000000-0000-0000-0000-000000000007'),
    ('medido_onboarding_manager', 'Seed Borealis Onboarding Lead',    'seed.client.user.borealis.onboarding@local.dev', '10000000-0000-0000-0000-000000000007')
)
INSERT INTO app_user (name, email, is_active, client_id, password_hash)
SELECT su.name, su.email, true, su.client_id::uuid
  , crypt('SeedUser123!', gen_salt('bf'))
FROM seed_client_users su
ON CONFLICT (email) DO UPDATE
SET
  name = EXCLUDED.name,
  is_active = true,
  client_id = EXCLUDED.client_id,
  password_hash = crypt('SeedUser123!', gen_salt('bf'));

WITH seed_client_users(role_name, email) AS (
  VALUES
    ('client_admin',              'seed.account.manager@local.dev'),
    ('client_admin',              'seed.account.manager.2@local.dev'),
    ('client_admin',              'seed.account.manager.3@local.dev'),
    ('client_admin',              'seed.account.manager.4@local.dev'),
    ('client_admin',              'seed.account.manager.5@local.dev'),
    ('client_member',             'seed.viewer@local.dev'),
    ('client_member',             'seed.viewer.2@local.dev'),
    ('client_member',             'seed.viewer.3@local.dev'),
    ('client_member',             'seed.viewer.4@local.dev'),
    ('client_member',             'seed.viewer.5@local.dev'),
    ('client_member',             'seed.viewer.6@local.dev'),
    ('client_member',             'seed.viewer.7@local.dev'),
    ('client_member',             'seed.viewer.8@local.dev'),
    ('client_member',             'seed.client.user.acme.ops@local.dev'),
    ('medido_onboarding_manager', 'seed.client.user.acme.onboarding@local.dev'),
    ('client_member',             'seed.client.user.nimbus.finance@local.dev'),
    ('client_admin',    'seed.client.user.nimbus.cs@local.dev'),
    ('client_member',             'seed.client.user.meridian.ops@local.dev'),
    ('medido_onboarding_manager', 'seed.client.user.meridian.it@local.dev'),
    ('client_member',             'seed.client.user.harbor.compliance@local.dev'),
    ('client_admin',    'seed.client.user.harbor.partner@local.dev'),
    ('client_member',             'seed.client.user.solstice.exec@local.dev'),
    ('medido_admin',              'seed.client.user.solstice.owner@local.dev'),
    ('client_member',             'seed.client.user.atlas.ops@local.dev'),
    ('client_admin',    'seed.client.user.atlas.partner@local.dev'),
    ('client_member',             'seed.client.user.borealis.ops@local.dev'),
    ('medido_onboarding_manager', 'seed.client.user.borealis.onboarding@local.dev')
)
INSERT INTO user_role (user_id, role_id)
SELECT u.user_id, r.role_id
FROM seed_client_users su
JOIN app_user u ON u.email = su.email
JOIN role r ON r.name = su.role_name
ON CONFLICT (user_id, role_id) DO NOTHING;

-- Demo onboarding templates
INSERT INTO onboarding_template (template_id, name, version, status, category, created_at)
VALUES
  ('20000000-0000-0000-0000-000000000001', 'Seed SMB Onboarding', 1, 'published', 'smb', '2026-01-05T09:00:00Z'),
  ('20000000-0000-0000-0000-000000000002', 'Seed Enterprise Rollout', 1, 'published', 'enterprise', '2026-01-08T09:00:00Z'),
  ('20000000-0000-0000-0000-000000000003', 'Seed SMB Onboarding', 2, 'draft', 'smb', '2026-03-22T09:00:00Z')
ON CONFLICT (template_id) DO UPDATE
SET
  name = EXCLUDED.name,
  version = EXCLUDED.version,
  status = EXCLUDED.status,
  category = EXCLUDED.category,
  created_at = EXCLUDED.created_at;

INSERT INTO phase_definition (phase_definition_id, name)
VALUES
  ('21100000-0000-0000-0000-000000000001', 'Discovery'),
  ('21100000-0000-0000-0000-000000000002', 'Workspace Setup'),
  ('21100000-0000-0000-0000-000000000003', 'Go-Live'),
  ('21100000-0000-0000-0000-000000000011', 'Commercial Alignment'),
  ('21100000-0000-0000-0000-000000000012', 'Technical Deployment'),
  ('21100000-0000-0000-0000-000000000013', 'Launch Governance'),
  ('21100000-0000-0000-0000-000000000021', 'Discovery')
ON CONFLICT (phase_definition_id) DO UPDATE
SET
  name = EXCLUDED.name;

INSERT INTO template_phase (template_phase_id, template_id, phase_definition_id, phase_order)
VALUES
  ('21000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', '21100000-0000-0000-0000-000000000001', 1),
  ('21000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', '21100000-0000-0000-0000-000000000002', 2),
  ('21000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000001', '21100000-0000-0000-0000-000000000003', 3),
  ('21000000-0000-0000-0000-000000000011', '20000000-0000-0000-0000-000000000002', '21100000-0000-0000-0000-000000000011', 1),
  ('21000000-0000-0000-0000-000000000012', '20000000-0000-0000-0000-000000000002', '21100000-0000-0000-0000-000000000012', 2),
  ('21000000-0000-0000-0000-000000000013', '20000000-0000-0000-0000-000000000002', '21100000-0000-0000-0000-000000000013', 3),
  ('21000000-0000-0000-0000-000000000021', '20000000-0000-0000-0000-000000000003', '21100000-0000-0000-0000-000000000021', 1),
  ('21000000-0000-0000-0000-000000000022', '20000000-0000-0000-0000-000000000003', '21100000-0000-0000-0000-000000000002', 2),
  ('21000000-0000-0000-0000-000000000023', '20000000-0000-0000-0000-000000000003', '21100000-0000-0000-0000-000000000003', 3)
ON CONFLICT (template_phase_id) DO UPDATE
SET
  template_id = EXCLUDED.template_id,
  phase_definition_id = EXCLUDED.phase_definition_id,
  phase_order = EXCLUDED.phase_order;

INSERT INTO step_definition (
  step_definition_id,
  name,
  is_mandatory,
  requires_approval,
  requires_attachment
)
VALUES
  ('22100000-0000-0000-0000-000000000001', 'Kickoff call scheduled', true, false, false),
  ('22100000-0000-0000-0000-000000000002', 'Requirements worksheet received', true, false, true),
  ('22100000-0000-0000-0000-000000000003', 'Primary contacts validated', true, false, false),
  ('22100000-0000-0000-0000-000000000004', 'Access roles confirmed', true, false, false),
  ('22100000-0000-0000-0000-000000000005', 'Security questionnaire reviewed', true, true, true),
  ('22100000-0000-0000-0000-000000000006', 'Data import package uploaded', false, false, true),
  ('22100000-0000-0000-0000-000000000007', 'Training session delivered', true, false, false),
  ('22100000-0000-0000-0000-000000000008', 'Launch checklist approved', true, true, false),
  ('22100000-0000-0000-0000-000000000009', 'Handoff completed', true, false, false),
  ('22100000-0000-0000-0000-000000000011', 'MSA and order form verified', true, false, true),
  ('22100000-0000-0000-0000-000000000012', 'Security review approved', true, true, true),
  ('22100000-0000-0000-0000-000000000013', 'Procurement contacts confirmed', true, false, false),
  ('22100000-0000-0000-0000-000000000014', 'SSO configured', true, false, false),
  ('22100000-0000-0000-0000-000000000015', 'Sandbox validated', true, false, false),
  ('22100000-0000-0000-0000-000000000016', 'Integration smoke test passed', true, false, true),
  ('22100000-0000-0000-0000-000000000017', 'Executive sign-off recorded', true, true, false),
  ('22100000-0000-0000-0000-000000000018', 'Production cutover completed', true, false, false),
  ('22100000-0000-0000-0000-000000000019', 'Hypercare check-in logged', false, false, false),
  ('22100000-0000-0000-0000-000000000023', 'Branding assets received', false, false, true)
ON CONFLICT (step_definition_id) DO UPDATE
SET
  name = EXCLUDED.name,
  is_mandatory = EXCLUDED.is_mandatory,
  requires_approval = EXCLUDED.requires_approval,
  requires_attachment = EXCLUDED.requires_attachment;

UPDATE step_definition
SET description = 'Task instructions: ' || name || '. Complete this reusable onboarding task according to the phase workflow.'
WHERE step_definition_id IN (
  '22100000-0000-0000-0000-000000000001',
  '22100000-0000-0000-0000-000000000002',
  '22100000-0000-0000-0000-000000000003',
  '22100000-0000-0000-0000-000000000004',
  '22100000-0000-0000-0000-000000000005',
  '22100000-0000-0000-0000-000000000006',
  '22100000-0000-0000-0000-000000000007',
  '22100000-0000-0000-0000-000000000008',
  '22100000-0000-0000-0000-000000000009',
  '22100000-0000-0000-0000-000000000011',
  '22100000-0000-0000-0000-000000000012',
  '22100000-0000-0000-0000-000000000013',
  '22100000-0000-0000-0000-000000000014',
  '22100000-0000-0000-0000-000000000015',
  '22100000-0000-0000-0000-000000000016',
  '22100000-0000-0000-0000-000000000017',
  '22100000-0000-0000-0000-000000000018',
  '22100000-0000-0000-0000-000000000019',
  '22100000-0000-0000-0000-000000000023'
);

INSERT INTO phase_step (
  phase_step_id,
  phase_definition_id,
  step_definition_id,
  step_order
)
VALUES
  ('22000000-0000-0000-0000-000000000001', '21100000-0000-0000-0000-000000000001', '22100000-0000-0000-0000-000000000001', 1),
  ('22000000-0000-0000-0000-000000000002', '21100000-0000-0000-0000-000000000001', '22100000-0000-0000-0000-000000000002', 2),
  ('22000000-0000-0000-0000-000000000003', '21100000-0000-0000-0000-000000000001', '22100000-0000-0000-0000-000000000003', 3),
  ('22000000-0000-0000-0000-000000000004', '21100000-0000-0000-0000-000000000002', '22100000-0000-0000-0000-000000000004', 1),
  ('22000000-0000-0000-0000-000000000005', '21100000-0000-0000-0000-000000000002', '22100000-0000-0000-0000-000000000005', 2),
  ('22000000-0000-0000-0000-000000000006', '21100000-0000-0000-0000-000000000002', '22100000-0000-0000-0000-000000000006', 3),
  ('22000000-0000-0000-0000-000000000007', '21100000-0000-0000-0000-000000000003', '22100000-0000-0000-0000-000000000007', 1),
  ('22000000-0000-0000-0000-000000000008', '21100000-0000-0000-0000-000000000003', '22100000-0000-0000-0000-000000000008', 2),
  ('22000000-0000-0000-0000-000000000009', '21100000-0000-0000-0000-000000000003', '22100000-0000-0000-0000-000000000009', 3),
  ('22000000-0000-0000-0000-000000000011', '21100000-0000-0000-0000-000000000011', '22100000-0000-0000-0000-000000000011', 1),
  ('22000000-0000-0000-0000-000000000012', '21100000-0000-0000-0000-000000000011', '22100000-0000-0000-0000-000000000012', 2),
  ('22000000-0000-0000-0000-000000000013', '21100000-0000-0000-0000-000000000011', '22100000-0000-0000-0000-000000000013', 3),
  ('22000000-0000-0000-0000-000000000014', '21100000-0000-0000-0000-000000000012', '22100000-0000-0000-0000-000000000014', 1),
  ('22000000-0000-0000-0000-000000000015', '21100000-0000-0000-0000-000000000012', '22100000-0000-0000-0000-000000000015', 2),
  ('22000000-0000-0000-0000-000000000016', '21100000-0000-0000-0000-000000000012', '22100000-0000-0000-0000-000000000016', 3),
  ('22000000-0000-0000-0000-000000000017', '21100000-0000-0000-0000-000000000013', '22100000-0000-0000-0000-000000000017', 1),
  ('22000000-0000-0000-0000-000000000018', '21100000-0000-0000-0000-000000000013', '22100000-0000-0000-0000-000000000018', 2),
  ('22000000-0000-0000-0000-000000000019', '21100000-0000-0000-0000-000000000013', '22100000-0000-0000-0000-000000000019', 3),
  ('22000000-0000-0000-0000-000000000021', '21100000-0000-0000-0000-000000000021', '22100000-0000-0000-0000-000000000001', 1),
  ('22000000-0000-0000-0000-000000000022', '21100000-0000-0000-0000-000000000021', '22100000-0000-0000-0000-000000000002', 2),
  ('22000000-0000-0000-0000-000000000023', '21100000-0000-0000-0000-000000000021', '22100000-0000-0000-0000-000000000023', 3),
  ('22000000-0000-0000-0000-000000000024', '21100000-0000-0000-0000-000000000021', '22100000-0000-0000-0000-000000000003', 4)
ON CONFLICT (phase_step_id) DO UPDATE
SET
  phase_definition_id = EXCLUDED.phase_definition_id,
  step_definition_id = EXCLUDED.step_definition_id,
  step_order = EXCLUDED.step_order;

-- Onboarding instances across statuses
INSERT INTO onboarding_instance (instance_id, client_id, template_id, status, start_date)
VALUES
  ('30000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'cancelled', '2026-01-15T09:30:00Z'),
  ('30000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', 'active', '2026-03-12T14:00:00Z'),
  ('30000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000002', 'completed', '2026-02-10T10:00:00Z'),
  ('30000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000004', '20000000-0000-0000-0000-000000000002', 'not_started', '2026-03-20T09:00:00Z'),
  ('30000000-0000-0000-0000-000000000005', '10000000-0000-0000-0000-000000000006', '20000000-0000-0000-0000-000000000002', 'active', '2026-03-25T09:00:00Z'),
  ('30000000-0000-0000-0000-000000000006', '10000000-0000-0000-0000-000000000007', '20000000-0000-0000-0000-000000000001', 'not_started', '2026-03-26T09:00:00Z')
ON CONFLICT (instance_id) DO UPDATE
SET
  client_id = EXCLUDED.client_id,
  template_id = EXCLUDED.template_id,
  status = EXCLUDED.status,
  start_date = EXCLUDED.start_date;

INSERT INTO phase_instance (
  phase_instance_id,
  instance_id,
  phase_template_id,
  phase_order,
  name,
  description,
  target_duration_days,
  internal_notes,
  is_client_specific,
  deleted_at,
  status,
  completed_at,
  completed_by_user_id
)
VALUES
  ('31000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', '21000000-0000-0000-0000-000000000001', 1, 'Discovery', NULL, 5, NULL, false, NULL, 'completed', '2026-01-18T12:00:00Z', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev')),
  ('31000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000001', '21000000-0000-0000-0000-000000000002', 2, 'Workspace Setup', NULL, 7, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000003', '30000000-0000-0000-0000-000000000001', '21000000-0000-0000-0000-000000000003', 3, 'Go-Live', NULL, 5, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000011', '30000000-0000-0000-0000-000000000002', '21000000-0000-0000-0000-000000000001', 1, 'Discovery', NULL, 5, NULL, false, NULL, 'completed', '2026-03-13T15:00:00Z', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev')),
  ('31000000-0000-0000-0000-000000000012', '30000000-0000-0000-0000-000000000002', NULL, 2, 'Security Review Addendum', 'Client-specific compliance work inserted after discovery.', 3, 'Added for a tenant-specific procurement path.', true, NULL, 'in_progress', NULL, NULL),
  ('31000000-0000-0000-0000-000000000013', '30000000-0000-0000-0000-000000000002', '21000000-0000-0000-0000-000000000002', 3, 'Workspace Setup', NULL, 7, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000014', '30000000-0000-0000-0000-000000000002', '21000000-0000-0000-0000-000000000003', 4, 'Go-Live', NULL, 5, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000021', '30000000-0000-0000-0000-000000000003', '21000000-0000-0000-0000-000000000011', 1, 'Commercial Alignment', NULL, 5, NULL, false, NULL, 'completed', '2026-02-12T11:00:00Z', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev')),
  ('31000000-0000-0000-0000-000000000022', '30000000-0000-0000-0000-000000000003', '21000000-0000-0000-0000-000000000012', 2, 'Technical Deployment', NULL, 8, NULL, false, NULL, 'completed', '2026-02-18T17:00:00Z', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev')),
  ('31000000-0000-0000-0000-000000000023', '30000000-0000-0000-0000-000000000003', '21000000-0000-0000-0000-000000000013', 3, 'Launch Governance', NULL, 4, NULL, false, NULL, 'completed', '2026-02-22T15:30:00Z', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev')),
  ('31000000-0000-0000-0000-000000000031', '30000000-0000-0000-0000-000000000004', '21000000-0000-0000-0000-000000000011', 1, 'Commercial Alignment', NULL, 5, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000032', '30000000-0000-0000-0000-000000000004', '21000000-0000-0000-0000-000000000012', 2, 'Technical Deployment', NULL, 8, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000033', '30000000-0000-0000-0000-000000000004', '21000000-0000-0000-0000-000000000013', 3, 'Launch Governance', NULL, 4, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000041', '30000000-0000-0000-0000-000000000005', '21000000-0000-0000-0000-000000000011', 1, 'Commercial Alignment', NULL, 5, NULL, false, NULL, 'in_progress', NULL, NULL),
  ('31000000-0000-0000-0000-000000000042', '30000000-0000-0000-0000-000000000005', '21000000-0000-0000-0000-000000000012', 2, 'Technical Deployment', NULL, 8, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000043', '30000000-0000-0000-0000-000000000005', '21000000-0000-0000-0000-000000000013', 3, 'Launch Governance', NULL, 4, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000051', '30000000-0000-0000-0000-000000000006', '21000000-0000-0000-0000-000000000001', 1, 'Discovery', NULL, 5, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000052', '30000000-0000-0000-0000-000000000006', '21000000-0000-0000-0000-000000000002', 2, 'Workspace Setup', NULL, 7, NULL, false, NULL, 'not_started', NULL, NULL),
  ('31000000-0000-0000-0000-000000000053', '30000000-0000-0000-0000-000000000006', '21000000-0000-0000-0000-000000000003', 3, 'Go-Live', NULL, 5, NULL, false, NULL, 'not_started', NULL, NULL)
ON CONFLICT (phase_instance_id) DO UPDATE
SET
  instance_id = EXCLUDED.instance_id,
  phase_template_id = EXCLUDED.phase_template_id,
  phase_order = EXCLUDED.phase_order,
  name = EXCLUDED.name,
  description = EXCLUDED.description,
  target_duration_days = EXCLUDED.target_duration_days,
  internal_notes = EXCLUDED.internal_notes,
  is_client_specific = EXCLUDED.is_client_specific,
  deleted_at = EXCLUDED.deleted_at,
  status = EXCLUDED.status,
  completed_at = EXCLUDED.completed_at,
  completed_by_user_id = EXCLUDED.completed_by_user_id;

INSERT INTO step_instance (
  step_instance_id,
  phase_instance_id,
  step_template_id,
  name,
  step_order,
  status,
  responsibility,
  owner_user_id,
  opened_at,
  closed_at
)
VALUES
  ('32000000-0000-0000-0000-000000000001', '31000000-0000-0000-0000-000000000001', '22000000-0000-0000-0000-000000000001', 'Kickoff call scheduled', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), '2026-01-15T09:30:00Z', '2026-01-15T10:00:00Z'),
  ('32000000-0000-0000-0000-000000000002', '31000000-0000-0000-0000-000000000001', '22000000-0000-0000-0000-000000000002', 'Requirements worksheet received', 2, 'completed', 'client', NULL, '2026-01-15T09:30:00Z', '2026-01-16T11:00:00Z'),
  ('32000000-0000-0000-0000-000000000003', '31000000-0000-0000-0000-000000000001', '22000000-0000-0000-0000-000000000003', 'Primary contacts validated', 3, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), '2026-01-15T09:30:00Z', '2026-01-17T13:30:00Z'),
  ('32000000-0000-0000-0000-000000000004', '31000000-0000-0000-0000-000000000002', '22000000-0000-0000-0000-000000000004', 'Access roles confirmed', 1, 'not_started', 'client', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000005', '31000000-0000-0000-0000-000000000002', '22000000-0000-0000-0000-000000000005', 'Security questionnaire reviewed', 2, 'not_started', 'internal_team', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000006', '31000000-0000-0000-0000-000000000002', '22000000-0000-0000-0000-000000000006', 'Data import package uploaded', 3, 'not_started', 'client', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000007', '31000000-0000-0000-0000-000000000003', '22000000-0000-0000-0000-000000000007', 'Training session delivered', 1, 'not_started', 'internal_team', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000008', '31000000-0000-0000-0000-000000000003', '22000000-0000-0000-0000-000000000008', 'Launch checklist approved', 2, 'not_started', 'client', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000009', '31000000-0000-0000-0000-000000000003', '22000000-0000-0000-0000-000000000009', 'Handoff completed', 3, 'not_started', 'internal_team', NULL, '2026-01-15T09:30:00Z', NULL),
  ('32000000-0000-0000-0000-000000000011', '31000000-0000-0000-0000-000000000011', '22000000-0000-0000-0000-000000000001', 'Kickoff call scheduled', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), '2026-03-12T14:00:00Z', '2026-03-12T15:00:00Z'),
  ('32000000-0000-0000-0000-000000000012', '31000000-0000-0000-0000-000000000011', '22000000-0000-0000-0000-000000000002', 'Requirements worksheet received', 2, 'completed', 'client', NULL, '2026-03-12T14:00:00Z', '2026-03-13T10:30:00Z'),
  ('32000000-0000-0000-0000-000000000013', '31000000-0000-0000-0000-000000000011', '22000000-0000-0000-0000-000000000003', 'Primary contacts validated', 3, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), '2026-03-12T14:00:00Z', '2026-03-13T14:40:00Z'),
  ('32000000-0000-0000-0000-000000000014', '31000000-0000-0000-0000-000000000012', NULL, 'Provide insurance certificate', 1, 'in_progress', 'client', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), '2026-03-14T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000015', '31000000-0000-0000-0000-000000000012', NULL, 'Review custom procurement checklist', 2, 'not_started', 'internal_team', NULL, '2026-03-14T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000016', '31000000-0000-0000-0000-000000000013', '22000000-0000-0000-0000-000000000004', 'Access roles confirmed', 1, 'not_started', 'client', NULL, '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000017', '31000000-0000-0000-0000-000000000013', '22000000-0000-0000-0000-000000000005', 'Security questionnaire reviewed', 2, 'not_started', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000018', '31000000-0000-0000-0000-000000000013', '22000000-0000-0000-0000-000000000006', 'Data import package uploaded', 3, 'not_started', 'client', NULL, '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000019', '31000000-0000-0000-0000-000000000014', '22000000-0000-0000-0000-000000000007', 'Training session delivered', 1, 'not_started', 'internal_team', NULL, '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000020', '31000000-0000-0000-0000-000000000014', '22000000-0000-0000-0000-000000000008', 'Launch checklist approved', 2, 'not_started', 'client', NULL, '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000021', '31000000-0000-0000-0000-000000000014', '22000000-0000-0000-0000-000000000009', 'Handoff completed', 3, 'not_started', 'internal_team', NULL, '2026-03-12T14:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000031', '31000000-0000-0000-0000-000000000021', '22000000-0000-0000-0000-000000000011', 'MSA and order form verified', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), '2026-02-10T10:00:00Z', '2026-02-10T12:00:00Z'),
  ('32000000-0000-0000-0000-000000000032', '31000000-0000-0000-0000-000000000021', '22000000-0000-0000-0000-000000000012', 'Security review approved', 2, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), '2026-02-10T10:00:00Z', '2026-02-11T16:00:00Z'),
  ('32000000-0000-0000-0000-000000000033', '31000000-0000-0000-0000-000000000021', '22000000-0000-0000-0000-000000000013', 'Procurement contacts confirmed', 3, 'completed', 'client', NULL, '2026-02-10T10:00:00Z', '2026-02-12T09:30:00Z'),
  ('32000000-0000-0000-0000-000000000034', '31000000-0000-0000-0000-000000000022', '22000000-0000-0000-0000-000000000014', 'SSO configured', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), '2026-02-12T11:15:00Z', '2026-02-15T14:00:00Z'),
  ('32000000-0000-0000-0000-000000000035', '31000000-0000-0000-0000-000000000022', '22000000-0000-0000-0000-000000000015', 'Sandbox validated', 2, 'completed', 'internal_team', NULL, '2026-02-12T11:15:00Z', '2026-02-16T17:20:00Z'),
  ('32000000-0000-0000-0000-000000000036', '31000000-0000-0000-0000-000000000022', '22000000-0000-0000-0000-000000000016', 'Integration smoke test passed', 3, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), '2026-02-12T11:15:00Z', '2026-02-18T10:15:00Z'),
  ('32000000-0000-0000-0000-000000000037', '31000000-0000-0000-0000-000000000023', '22000000-0000-0000-0000-000000000017', 'Executive sign-off recorded', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), '2026-02-18T17:10:00Z', '2026-02-19T09:45:00Z'),
  ('32000000-0000-0000-0000-000000000038', '31000000-0000-0000-0000-000000000023', '22000000-0000-0000-0000-000000000018', 'Production cutover completed', 2, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), '2026-02-18T17:10:00Z', '2026-02-21T20:00:00Z'),
  ('32000000-0000-0000-0000-000000000039', '31000000-0000-0000-0000-000000000023', '22000000-0000-0000-0000-000000000019', 'Hypercare check-in logged', 3, 'completed', 'internal_team', NULL, '2026-02-18T17:10:00Z', '2026-02-22T15:10:00Z'),
  ('32000000-0000-0000-0000-000000000041', '31000000-0000-0000-0000-000000000031', '22000000-0000-0000-0000-000000000011', 'MSA and order form verified', 1, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000042', '31000000-0000-0000-0000-000000000031', '22000000-0000-0000-0000-000000000012', 'Security review approved', 2, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000043', '31000000-0000-0000-0000-000000000031', '22000000-0000-0000-0000-000000000013', 'Procurement contacts confirmed', 3, 'not_started', 'client', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000044', '31000000-0000-0000-0000-000000000032', '22000000-0000-0000-0000-000000000014', 'SSO configured', 1, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000045', '31000000-0000-0000-0000-000000000032', '22000000-0000-0000-0000-000000000015', 'Sandbox validated', 2, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000046', '31000000-0000-0000-0000-000000000032', '22000000-0000-0000-0000-000000000016', 'Integration smoke test passed', 3, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000047', '31000000-0000-0000-0000-000000000033', '22000000-0000-0000-0000-000000000017', 'Executive sign-off recorded', 1, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000048', '31000000-0000-0000-0000-000000000033', '22000000-0000-0000-0000-000000000018', 'Production cutover completed', 2, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000049', '31000000-0000-0000-0000-000000000033', '22000000-0000-0000-0000-000000000019', 'Hypercare check-in logged', 3, 'not_started', 'internal_team', NULL, '2026-03-20T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000061', '31000000-0000-0000-0000-000000000041', '22000000-0000-0000-0000-000000000011', 'MSA and order form verified', 1, 'completed', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager.2@local.dev'), '2026-03-25T09:00:00Z', '2026-03-25T10:10:00Z'),
  ('32000000-0000-0000-0000-000000000062', '31000000-0000-0000-0000-000000000041', '22000000-0000-0000-0000-000000000012', 'Security review approved', 2, 'submitted', 'internal_team', (SELECT user_id FROM app_user WHERE email = 'seed.admin.2@local.dev'), '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000063', '31000000-0000-0000-0000-000000000041', '22000000-0000-0000-0000-000000000013', 'Procurement contacts confirmed', 3, 'not_started', 'client', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000064', '31000000-0000-0000-0000-000000000042', '22000000-0000-0000-0000-000000000014', 'SSO configured', 1, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000065', '31000000-0000-0000-0000-000000000042', '22000000-0000-0000-0000-000000000015', 'Sandbox validated', 2, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000066', '31000000-0000-0000-0000-000000000042', '22000000-0000-0000-0000-000000000016', 'Integration smoke test passed', 3, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000067', '31000000-0000-0000-0000-000000000043', '22000000-0000-0000-0000-000000000017', 'Executive sign-off recorded', 1, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000068', '31000000-0000-0000-0000-000000000043', '22000000-0000-0000-0000-000000000018', 'Production cutover completed', 2, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000069', '31000000-0000-0000-0000-000000000043', '22000000-0000-0000-0000-000000000019', 'Hypercare check-in logged', 3, 'not_started', 'internal_team', NULL, '2026-03-25T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000071', '31000000-0000-0000-0000-000000000051', '22000000-0000-0000-0000-000000000001', 'Kickoff call scheduled', 1, 'not_started', 'internal_team', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000072', '31000000-0000-0000-0000-000000000051', '22000000-0000-0000-0000-000000000002', 'Requirements worksheet received', 2, 'not_started', 'client', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000073', '31000000-0000-0000-0000-000000000051', '22000000-0000-0000-0000-000000000003', 'Primary contacts validated', 3, 'not_started', 'internal_team', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000074', '31000000-0000-0000-0000-000000000052', '22000000-0000-0000-0000-000000000004', 'Access roles confirmed', 1, 'not_started', 'client', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000075', '31000000-0000-0000-0000-000000000052', '22000000-0000-0000-0000-000000000005', 'Security questionnaire reviewed', 2, 'not_started', 'internal_team', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000076', '31000000-0000-0000-0000-000000000052', '22000000-0000-0000-0000-000000000006', 'Data import package uploaded', 3, 'not_started', 'client', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000077', '31000000-0000-0000-0000-000000000053', '22000000-0000-0000-0000-000000000007', 'Training session delivered', 1, 'not_started', 'internal_team', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000078', '31000000-0000-0000-0000-000000000053', '22000000-0000-0000-0000-000000000008', 'Launch checklist approved', 2, 'not_started', 'client', NULL, '2026-03-26T09:00:00Z', NULL),
  ('32000000-0000-0000-0000-000000000079', '31000000-0000-0000-0000-000000000053', '22000000-0000-0000-0000-000000000009', 'Handoff completed', 3, 'not_started', 'internal_team', NULL, '2026-03-26T09:00:00Z', NULL)
ON CONFLICT (step_instance_id) DO UPDATE
SET
  phase_instance_id = EXCLUDED.phase_instance_id,
  step_template_id = EXCLUDED.step_template_id,
  name = EXCLUDED.name,
  step_order = EXCLUDED.step_order,
  status = EXCLUDED.status,
  responsibility = EXCLUDED.responsibility,
  owner_user_id = EXCLUDED.owner_user_id,
  opened_at = EXCLUDED.opened_at,
  closed_at = EXCLUDED.closed_at;

-- Ensure runtime approval/attachment flags reflect reusable step definitions for seeded rows.
UPDATE step_instance si
SET
  requires_approval = sd.requires_approval,
  requires_attachment = sd.requires_attachment,
  approver_user_id = CASE
    WHEN sd.requires_approval THEN c.onboarding_manager_user_id
    ELSE si.approver_user_id
  END
FROM phase_step ps
, step_definition sd
, phase_instance pi
, onboarding_instance oi
, client c
WHERE si.step_template_id = ps.phase_step_id
  AND sd.step_definition_id = ps.step_definition_id
  AND pi.phase_instance_id = si.phase_instance_id
  AND oi.instance_id = pi.instance_id
  AND c.client_id = oi.client_id;

INSERT INTO step_attachment (
  attachment_id,
  step_instance_id,
  uploader_user_id,
  file_name,
  content_type,
  file_size_bytes,
  storage_path,
  created_at
)
VALUES
  ('37000000-0000-0000-0000-000000000001', '32000000-0000-0000-0000-000000000062', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager.2@local.dev'), 'atlas-security-questionnaire.csv', 'text/csv', 24567, 'seed/step_attachments/32000000-0000-0000-0000-000000000062/atlas-security-questionnaire.csv', '2026-03-25T11:00:00Z'),
  ('37000000-0000-0000-0000-000000000002', '32000000-0000-0000-0000-000000000005', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'nimbus-security-response.pdf', 'application/pdf', 132145, 'seed/step_attachments/32000000-0000-0000-0000-000000000005/nimbus-security-response.pdf', '2026-03-14T10:00:00Z'),
  ('37000000-0000-0000-0000-000000000003', '32000000-0000-0000-0000-000000000036', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'meridian-integration-smoke.zip', 'application/zip', 423501, 'seed/step_attachments/32000000-0000-0000-0000-000000000036/meridian-integration-smoke.zip', '2026-02-18T09:30:00Z')
ON CONFLICT (attachment_id) DO UPDATE
SET
  step_instance_id = EXCLUDED.step_instance_id,
  uploader_user_id = EXCLUDED.uploader_user_id,
  file_name = EXCLUDED.file_name,
  content_type = EXCLUDED.content_type,
  file_size_bytes = EXCLUDED.file_size_bytes,
  storage_path = EXCLUDED.storage_path,
  created_at = EXCLUDED.created_at;

INSERT INTO step_approval_request (
  request_id,
  step_instance_id,
  approver_user_id,
  submitted_by_user_id,
  submitted_at,
  status,
  decided_by_user_id,
  decided_at,
  rejection_reason
)
VALUES
  ('38000000-0000-0000-0000-000000000001', '32000000-0000-0000-0000-000000000062', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager.2@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.account.manager.2@local.dev'), '2026-03-25T11:15:00Z', 'pending', NULL, NULL, NULL),
  ('38000000-0000-0000-0000-000000000002', '32000000-0000-0000-0000-000000000017', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), '2026-03-14T10:20:00Z', 'pending', NULL, NULL, NULL)
ON CONFLICT (request_id) DO UPDATE
SET
  step_instance_id = EXCLUDED.step_instance_id,
  approver_user_id = EXCLUDED.approver_user_id,
  submitted_by_user_id = EXCLUDED.submitted_by_user_id,
  submitted_at = EXCLUDED.submitted_at,
  status = EXCLUDED.status,
  decided_by_user_id = EXCLUDED.decided_by_user_id,
  decided_at = EXCLUDED.decided_at,
  rejection_reason = EXCLUDED.rejection_reason;

INSERT INTO step_approval_audit (
  approval_audit_id,
  step_instance_id,
  request_id,
  action,
  changed_by_user_id,
  approver_user_id,
  reason,
  changed_at
)
VALUES
  ('39000000-0000-0000-0000-000000000001', '32000000-0000-0000-0000-000000000062', '38000000-0000-0000-0000-000000000001', 'step_submitted', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager.2@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager.2@local.dev'), NULL, '2026-03-25T11:15:00Z'),
  ('39000000-0000-0000-0000-000000000002', '32000000-0000-0000-0000-000000000017', '38000000-0000-0000-0000-000000000002', 'step_submitted', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), NULL, '2026-03-14T10:20:00Z')
ON CONFLICT (approval_audit_id) DO UPDATE
SET
  step_instance_id = EXCLUDED.step_instance_id,
  request_id = EXCLUDED.request_id,
  action = EXCLUDED.action,
  changed_by_user_id = EXCLUDED.changed_by_user_id,
  approver_user_id = EXCLUDED.approver_user_id,
  reason = EXCLUDED.reason,
  changed_at = EXCLUDED.changed_at;

INSERT INTO onboarding_template_assignment_audit (
  assignment_audit_id,
  client_id,
  template_id,
  instance_id,
  assigned_by_user_id,
  override_used,
  assigned_at
)
VALUES
  ('33000000-0000-0000-0000-000000000001', '10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), false, '2026-01-15T09:30:00Z'),
  ('33000000-0000-0000-0000-000000000002', '10000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000002', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), true, '2026-03-12T14:00:00Z'),
  ('33000000-0000-0000-0000-000000000003', '10000000-0000-0000-0000-000000000003', '20000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000003', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), false, '2026-02-10T10:00:00Z'),
  ('33000000-0000-0000-0000-000000000004', '10000000-0000-0000-0000-000000000004', '20000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000004', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), false, '2026-03-20T09:00:00Z')
ON CONFLICT (assignment_audit_id) DO UPDATE
SET
  client_id = EXCLUDED.client_id,
  template_id = EXCLUDED.template_id,
  instance_id = EXCLUDED.instance_id,
  assigned_by_user_id = EXCLUDED.assigned_by_user_id,
  override_used = EXCLUDED.override_used,
  assigned_at = EXCLUDED.assigned_at;

INSERT INTO phase_instance_audit (
  phase_audit_id,
  phase_instance_id,
  instance_id,
  action,
  changed_by_user_id,
  reason,
  override_used,
  incomplete_task_count,
  changed_at
)
VALUES
  ('34000000-0000-0000-0000-000000000001', '31000000-0000-0000-0000-000000000012', '30000000-0000-0000-0000-000000000002', 'created', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Seeded custom phase for client-specific procurement.', false, NULL, '2026-03-14T09:00:00Z'),
  ('34000000-0000-0000-0000-000000000002', '31000000-0000-0000-0000-000000000011', '30000000-0000-0000-0000-000000000002', 'updated', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Seeded completion history for discovery.', false, 0, '2026-03-13T15:00:00Z'),
  ('34000000-0000-0000-0000-000000000003', '31000000-0000-0000-0000-000000000021', '30000000-0000-0000-0000-000000000003', 'updated', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Seeded completion history for commercial alignment.', false, 0, '2026-02-12T11:00:00Z'),
  ('34000000-0000-0000-0000-000000000004', '31000000-0000-0000-0000-000000000022', '30000000-0000-0000-0000-000000000003', 'updated', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Seeded completion history for technical deployment.', false, 0, '2026-02-18T17:00:00Z'),
  ('34000000-0000-0000-0000-000000000005', '31000000-0000-0000-0000-000000000023', '30000000-0000-0000-0000-000000000003', 'updated', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), 'Seeded completion history for launch governance.', false, 0, '2026-02-22T15:30:00Z')
ON CONFLICT (phase_audit_id) DO UPDATE
SET
  phase_instance_id = EXCLUDED.phase_instance_id,
  instance_id = EXCLUDED.instance_id,
  action = EXCLUDED.action,
  changed_by_user_id = EXCLUDED.changed_by_user_id,
  reason = EXCLUDED.reason,
  override_used = EXCLUDED.override_used,
  incomplete_task_count = EXCLUDED.incomplete_task_count,
  changed_at = EXCLUDED.changed_at;

INSERT INTO step_owner_assignment_audit (
  audit_id,
  step_instance_id,
  previous_owner_user_id,
  new_owner_user_id,
  changed_by_user_id,
  reason,
  changed_at
)
VALUES
  ('35000000-0000-0000-0000-000000000001', '32000000-0000-0000-0000-000000000014', NULL, (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Initial owner for client-provided compliance artifact.', '2026-03-14T09:05:00Z'),
  ('35000000-0000-0000-0000-000000000002', '32000000-0000-0000-0000-000000000017', NULL, (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'Preassigned for internal security review.', '2026-03-14T09:10:00Z'),
  ('35000000-0000-0000-0000-000000000003', '32000000-0000-0000-0000-000000000031', NULL, (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), 'Seeded historic owner assignment.', '2026-02-10T10:30:00Z'),
  ('35000000-0000-0000-0000-000000000004', '32000000-0000-0000-0000-000000000034', NULL, (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), 'Seeded historic owner assignment.', '2026-02-13T09:00:00Z')
ON CONFLICT (audit_id) DO UPDATE
SET
  step_instance_id = EXCLUDED.step_instance_id,
  previous_owner_user_id = EXCLUDED.previous_owner_user_id,
  new_owner_user_id = EXCLUDED.new_owner_user_id,
  changed_by_user_id = EXCLUDED.changed_by_user_id,
  reason = EXCLUDED.reason,
  changed_at = EXCLUDED.changed_at;

INSERT INTO step_status_change_audit (
  audit_id,
  step_instance_id,
  previous_status,
  new_status,
  changed_by_user_id,
  completion_method,
  changed_at
)
VALUES
  ('36000000-0000-0000-0000-000000000001', '32000000-0000-0000-0000-000000000001', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'manual', '2026-01-15T10:00:00Z'),
  ('36000000-0000-0000-0000-000000000002', '32000000-0000-0000-0000-000000000002', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-01-16T11:00:00Z'),
  ('36000000-0000-0000-0000-000000000003', '32000000-0000-0000-0000-000000000003', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-01-17T13:30:00Z'),
  ('36000000-0000-0000-0000-000000000004', '32000000-0000-0000-0000-000000000011', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'manual', '2026-03-12T15:00:00Z'),
  ('36000000-0000-0000-0000-000000000005', '32000000-0000-0000-0000-000000000012', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-03-13T10:30:00Z'),
  ('36000000-0000-0000-0000-000000000006', '32000000-0000-0000-0000-000000000013', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-03-13T14:40:00Z'),
  ('36000000-0000-0000-0000-000000000007', '32000000-0000-0000-0000-000000000014', 'not_started', 'in_progress', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-03-14T09:15:00Z'),
  ('36000000-0000-0000-0000-000000000008', '32000000-0000-0000-0000-000000000031', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'manual', '2026-02-10T12:00:00Z'),
  ('36000000-0000-0000-0000-000000000009', '32000000-0000-0000-0000-000000000032', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), 'manual', '2026-02-11T16:00:00Z'),
  ('36000000-0000-0000-0000-000000000010', '32000000-0000-0000-0000-000000000033', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'manual', '2026-02-12T09:30:00Z'),
  ('36000000-0000-0000-0000-000000000011', '32000000-0000-0000-0000-000000000034', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.account.manager@local.dev'), 'system', '2026-02-15T14:00:00Z'),
  ('36000000-0000-0000-0000-000000000012', '32000000-0000-0000-0000-000000000035', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'manual', '2026-02-16T17:20:00Z'),
  ('36000000-0000-0000-0000-000000000013', '32000000-0000-0000-0000-000000000036', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'system', '2026-02-18T10:15:00Z'),
  ('36000000-0000-0000-0000-000000000014', '32000000-0000-0000-0000-000000000037', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.admin@local.dev'), 'manual', '2026-02-19T09:45:00Z'),
  ('36000000-0000-0000-0000-000000000015', '32000000-0000-0000-0000-000000000038', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'system', '2026-02-21T20:00:00Z'),
  ('36000000-0000-0000-0000-000000000016', '32000000-0000-0000-0000-000000000039', 'not_started', 'completed', (SELECT user_id FROM app_user WHERE email = 'seed.onboarding.manager@local.dev'), 'manual', '2026-02-22T15:10:00Z')
ON CONFLICT (audit_id) DO UPDATE
SET
  step_instance_id = EXCLUDED.step_instance_id,
  previous_status = EXCLUDED.previous_status,
  new_status = EXCLUDED.new_status,
  changed_by_user_id = EXCLUDED.changed_by_user_id,
  completion_method = EXCLUDED.completion_method,
  changed_at = EXCLUDED.changed_at;

COMMIT;

-- Optional verification
SELECT 'seed_clients' AS seed_group, count(*)::text AS count
FROM client
WHERE business_email LIKE 'seed.client.%@local.dev'
UNION ALL
SELECT 'seed_templates', count(*)::text
FROM onboarding_template
WHERE name LIKE 'Seed %'
UNION ALL
SELECT 'seed_instances', count(*)::text
FROM onboarding_instance
WHERE instance_id::text LIKE '30000000-%'
ORDER BY seed_group;
