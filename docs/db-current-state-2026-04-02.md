# Database Current State Report

Snapshot date: April 2, 2026

This report is based on the live PostgreSQL database currently running in Docker (`onboarding-db`), not just the SQL files in the repo.

## Method

- Live DB checked with `docker compose exec -T db psql -U onboarding -d onboarding ...`
- Bootstrap SQL source in repo:
  - `dev/db/initial_schema.sql`
  - `dev/db/z_seed_users.sql`
  - `dev/db/zz_custom_step_support.sql`
  - `dev/db/zzz_onboarding_template_status_constraint.sql`
  - `dev/db/zzzz_phase_completion_support.sql`
  - `dev/db/zzzzz_seed_demo_data.sql`
- Startup behavior:
  - `initial_schema.sql` is skipped after the base schema already exists
  - later `z*` / `zz*` scripts are reapplied on every API start
- Docker services observed as running at snapshot time:
  - `onboarding-db`
  - `onboarding-api`

## Global Snapshot

- Extensions enabled:
  - `citext`
  - `pgcrypto`
  - `plpgsql`
- Public tables: 16
- Public columns: 119
- Public constraints: 72
- Public indexes: 51

### Row Counts

| Table | Rows |
|---|---:|
| `app_user` | 4 |
| `client` | 6 |
| `onboarding_instance` | 7 |
| `onboarding_template` | 5 |
| `onboarding_template_assignment_audit` | 7 |
| `phase_instance` | 20 |
| `phase_instance_audit` | 5 |
| `phase_template` | 14 |
| `role` | 4 |
| `step_blocker` | 0 |
| `step_blocker_audit` | 0 |
| `step_instance` | 51 |
| `step_owner_assignment_audit` | 4 |
| `step_status_change_audit` | 16 |
| `step_template` | 35 |
| `user_role` | 4 |

### Current Status Distributions

- Clients: `active=2`, `draft=4`
- Onboarding instances: `active=4`, `cancelled=1`, `completed=1`, `not_started=1`
- Phase instances: `completed=5`, `in_progress=1`, `not_started=14`
- Step instances: `completed=15`, `in_progress=1`, `not_started=35`
- Templates: `published=3`, `draft=2`
- Step responsibility values currently present: `client=24`, `internal_team=27`
- Custom client-specific phases: `1`
- Custom client-specific steps: `2`
- Rows currently using blockers: `0`
- Rows currently in blocker audit: `0`
- Soft-deleted phases (`deleted_at IS NOT NULL`): `0`
- Closed steps (`closed_at IS NOT NULL`): `15`
- Owned steps (`owner_user_id IS NOT NULL`): `12`
- Completed phases (`completed_at IS NOT NULL`): `5`

### Active/Recent Non-Seed Data

The live DB is not just the seed baseline anymore. Compared with the demo seed scripts, the current DB also contains:

- one extra client: `[DEBUG]-name`
- two extra templates: `Debug Template v1` and `Debug Template v2`
- one extra phase template on `Seed SMB Onboarding v2`: `New phase test dummy`
- two extra step templates under that extra phase
- three extra onboarding instances:
  - `Seed Harbor Foods` active instance on April 1, 2026
  - `Seed Solstice Advisors` active instance on April 1, 2026
  - `[DEBUG]-name` active instance on April 1, 2026

## Relationship Map

- `app_user.client_id -> client.client_id` (`ON DELETE SET NULL`)
- `client.created_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `user_role.user_id -> app_user.user_id` (`ON DELETE CASCADE`)
- `user_role.role_id -> role.role_id` (`ON DELETE RESTRICT`)
- `user_role.assigned_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `phase_template.template_id -> onboarding_template.template_id` (`ON DELETE CASCADE`)
- `step_template.phase_template_id -> phase_template.phase_template_id` (`ON DELETE CASCADE`)
- `onboarding_instance.client_id -> client.client_id` (`ON DELETE RESTRICT`)
- `onboarding_instance.template_id -> onboarding_template.template_id` (`ON DELETE RESTRICT`)
- `phase_instance.instance_id -> onboarding_instance.instance_id` (`ON DELETE CASCADE`)
- `phase_instance.phase_template_id -> phase_template.phase_template_id` (`ON DELETE RESTRICT`, nullable for custom phases)
- `phase_instance.completed_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_instance.phase_instance_id -> phase_instance.phase_instance_id` (`ON DELETE CASCADE`)
- `step_instance.step_template_id -> step_template.step_template_id` (`ON DELETE SET NULL`, nullable for custom steps)
- `step_instance.owner_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_owner_assignment_audit.step_instance_id -> step_instance.step_instance_id` (`ON DELETE CASCADE`)
- `step_owner_assignment_audit.previous_owner_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_owner_assignment_audit.new_owner_user_id -> app_user.user_id` (`ON DELETE RESTRICT`)
- `step_owner_assignment_audit.changed_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_blocker.step_instance_id -> step_instance.step_instance_id` (`ON DELETE CASCADE`)
- `step_blocker.created_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_blocker_audit.blocker_id -> step_blocker.blocker_id` (`ON DELETE CASCADE`)
- `step_blocker_audit.step_instance_id -> step_instance.step_instance_id` (`ON DELETE CASCADE`)
- `step_blocker_audit.changed_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `onboarding_template_assignment_audit.client_id -> client.client_id` (`ON DELETE RESTRICT`)
- `onboarding_template_assignment_audit.template_id -> onboarding_template.template_id` (`ON DELETE RESTRICT`)
- `onboarding_template_assignment_audit.instance_id -> onboarding_instance.instance_id` (`ON DELETE CASCADE`)
- `onboarding_template_assignment_audit.assigned_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `phase_instance_audit.phase_instance_id -> phase_instance.phase_instance_id` (`ON DELETE CASCADE`)
- `phase_instance_audit.instance_id -> onboarding_instance.instance_id` (`ON DELETE CASCADE`)
- `phase_instance_audit.changed_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)
- `step_status_change_audit.step_instance_id -> step_instance.step_instance_id` (`ON DELETE CASCADE`)
- `step_status_change_audit.changed_by_user_id -> app_user.user_id` (`ON DELETE SET NULL`)

## Table-by-Table Report

### `app_user`

- Purpose: application users
- Row count: `4`
- Columns:
  - `user_id uuid not null default gen_random_uuid()`
  - `name text not null`
  - `email text not null`
  - `is_active boolean not null default true`
  - `client_id uuid null`
- Constraints:
  - PK: `app_user_pkey` on `user_id`
  - UNIQUE: `app_user_email_key` on `email`
  - FK: `app_user_client_id_fkey` on `client_id -> client.client_id ON DELETE SET NULL`
- Indexes:
  - `app_user_pkey`
  - `app_user_email_key`
  - `idx_app_user_client_id`
- Current data:
  - `Seed Client Admin`, `seed.account.manager@local.dev`, active, role `client_admin`, no `client_id`
  - `Seed Medido Admin`, `seed.admin@local.dev`, active, role `medido_admin`, no `client_id`
  - `Seed Medido Onboarding Manager`, `seed.onboarding.manager@local.dev`, active, role `medido_onboarding_manager`, no `client_id`
  - `Seed Client Member`, `seed.viewer@local.dev`, active, role `client_member`, no `client_id`

### `client`

- Purpose: client organizations
- Row count: `6`
- Columns:
  - `client_id uuid not null default gen_random_uuid()`
  - `name text not null`
  - `business_email citext not null`
  - `primary_contact_name text not null`
  - `primary_contact_email citext not null`
  - `phone_number text not null`
  - `country_region text not null`
  - `secondary_contact_name text null`
  - `secondary_contact_email citext null`
  - `time_zone text null`
  - `billing_address text null`
  - `notes text null`
  - `status text not null default 'draft'`
  - `created_by_user_id uuid null`
  - `created_at timestamptz not null default now()`
  - `updated_at timestamptz not null default now()`
- Constraints:
  - PK: `client_pkey` on `client_id`
  - CHECK: `client_country_not_blank`
  - CHECK: `client_name_not_blank`
  - CHECK: `client_phone_not_blank`
  - CHECK: `client_status_check` allows `draft`, `active`
  - FK: `client_created_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `client_pkey`
  - `uq_client_business_email`
  - `uq_client_name_ci` on `lower(name)`
- Current data:
  - `Seed Meridian Retail`, status `draft`, created by `seed.onboarding.manager@local.dev`, `1` onboarding
  - `Seed Acme Logistics`, status `draft`, created by `seed.account.manager@local.dev`, `0` onboardings
  - `Seed Nimbus Health`, status `draft`, created by `seed.account.manager@local.dev`, `2` onboardings
  - `Seed Harbor Foods`, status `draft`, created by `seed.account.manager@local.dev`, `2` onboardings
  - `Seed Solstice Advisors`, status `active`, created by `seed.admin@local.dev`, `1` onboarding
  - `[DEBUG]-name`, status `active`, created by `seed.admin@local.dev`, `1` onboarding
- Notable live values:
  - only `client.business_email` and contact emails use `citext`
  - there is one obvious debug client row created on April 1, 2026

### `role`

- Purpose: role catalog
- Row count: `4`
- Columns:
  - `role_id uuid not null default gen_random_uuid()`
  - `name text not null`
  - `created_at timestamptz not null default now()`
- Constraints:
  - PK: `role_pkey`
  - UNIQUE: `role_name_key`
  - CHECK: `role_name_chk` allows `medido_admin`, `client_admin`, `medido_onboarding_manager`, `client_member`
- Indexes:
  - `role_pkey`
  - `role_name_key`
- Current data:
  - `medido_admin`
  - `client_admin`
  - `medido_onboarding_manager`
  - `client_member`

### `user_role`

- Purpose: user-role join table
- Row count: `4`
- Columns:
  - `user_id uuid not null`
  - `role_id uuid not null`
  - `assigned_at timestamptz not null default now()`
  - `assigned_by_user_id uuid null`
- Constraints:
  - PK: `user_role_pkey` on `(user_id, role_id)`
  - FK: `user_role_user_id_fkey -> app_user.user_id ON DELETE CASCADE`
  - FK: `user_role_role_id_fkey -> role.role_id ON DELETE RESTRICT`
  - FK: `user_role_assigned_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `user_role_pkey`
  - `idx_user_role_user_id`
  - `idx_user_role_role_id`
- Current data:
  - exactly one role assigned to each of the four seed users
  - all current assignments are seed-generated

### `onboarding_template`

- Purpose: top-level onboarding templates
- Row count: `5`
- Columns:
  - `template_id uuid not null default gen_random_uuid()`
  - `name text not null`
  - `version integer not null`
  - `status text not null default 'draft'`
  - `category text not null default 'general'`
  - `created_at timestamptz not null default now()`
- Constraints:
  - PK: `onboarding_template_pkey`
  - UNIQUE: `onboarding_template_name_version_key` on `(name, version)`
  - CHECK: `onboarding_template_status_check` allows `draft`, `published`
  - CHECK: `onboarding_template_status_chk` allows `draft`, `published`
- Indexes:
  - `onboarding_template_pkey`
  - `onboarding_template_name_version_key`
  - `idx_onboarding_template_status`
- Current data:
  - `Debug Template v1`, `published`, `general`, `2` phases, `2` steps
  - `Debug Template v2`, `draft`, `general`, `2` phases, `3` steps
  - `Seed Enterprise Rollout v1`, `published`, `enterprise`, `3` phases, `9` steps
  - `Seed SMB Onboarding v1`, `published`, `smb`, `3` phases, `9` steps
  - `Seed SMB Onboarding v2`, `draft`, `smb`, `4` phases, `12` steps
- Notable live finding:
  - the live DB currently has two status check constraints on this table; that duplication is real in the catalog

### `phase_template`

- Purpose: template phases under an onboarding template
- Row count: `14`
- Columns:
  - `phase_template_id uuid not null default gen_random_uuid()`
  - `template_id uuid not null`
  - `phase_order integer not null`
  - `name text not null`
- Constraints:
  - PK: `phase_template_pkey`
  - UNIQUE: `phase_template_template_id_phase_order_key` on `(template_id, phase_order)`
  - FK: `phase_template_template_id_fkey -> onboarding_template.template_id ON DELETE CASCADE`
- Indexes:
  - `phase_template_pkey`
  - `phase_template_template_id_phase_order_key`
  - `idx_phase_template_template`
- Current data breakdown:
  - `Debug Template v1`: `Debug phase 1`, `Debug phase 2`
  - `Debug Template v2`: `Debug phase 1`, `Debug phase 2`
  - `Seed Enterprise Rollout v1`: `Commercial Alignment`, `Technical Deployment`, `Launch Governance`
  - `Seed SMB Onboarding v1`: `Discovery`, `Workspace Setup`, `Go-Live`
  - `Seed SMB Onboarding v2`: `Discovery`, `Workspace Setup`, `Go-Live`, `New phase test dummy`

### `step_template`

- Purpose: template steps under each template phase
- Row count: `35`
- Columns:
  - `step_template_id uuid not null default gen_random_uuid()`
  - `phase_template_id uuid not null`
  - `step_order integer not null`
  - `name text not null`
  - `is_mandatory boolean not null default true`
  - `requires_approval boolean not null default false`
  - `requires_attachment boolean not null default false`
- Constraints:
  - PK: `step_template_pkey`
  - UNIQUE: `step_template_phase_template_id_step_order_key` on `(phase_template_id, step_order)`
  - FK: `step_template_phase_template_id_fkey -> phase_template.phase_template_id ON DELETE CASCADE`
- Indexes:
  - `step_template_pkey`
  - `step_template_phase_template_id_step_order_key`
  - `idx_step_template_phase_template`
- Current data breakdown:
  - `Debug Template v1`: `2` steps
  - `Debug Template v2`: `3` steps
  - `Seed Enterprise Rollout v1`: `9` steps
  - `Seed SMB Onboarding v1`: `9` steps
  - `Seed SMB Onboarding v2`: `12` steps
- Notable live rows:
  - `Debug Template v2` phase 2 has extra step `Debug task b.2`
  - `Seed SMB Onboarding v2` extra phase `New phase test dummy` has:
    - `Test dummy task 1`
    - `Test dummy task 2`

### `onboarding_instance`

- Purpose: template assignment to a client
- Row count: `7`
- Columns:
  - `instance_id uuid not null default gen_random_uuid()`
  - `client_id uuid not null`
  - `template_id uuid not null`
  - `status text not null`
  - `start_date timestamptz not null default now()`
- Constraints:
  - PK: `onboarding_instance_pkey`
  - CHECK: `onboarding_instance_status_chk` allows `active`, `not_started`, `completed`, `cancelled`
  - FK: `onboarding_instance_client_id_fkey -> client.client_id ON DELETE RESTRICT`
  - FK: `onboarding_instance_template_id_fkey -> onboarding_template.template_id ON DELETE RESTRICT`
- Indexes:
  - `onboarding_instance_pkey`
  - `idx_onboarding_instance_client`
  - `idx_onboarding_instance_status`
  - `idx_onboarding_instance_template`
- Current data:
  - `Seed Nimbus Health`, `Seed SMB Onboarding v1`, `cancelled`, start `2026-01-15`, `3` phases, `9` steps, `33.33%` completed
  - `Seed Meridian Retail`, `Seed Enterprise Rollout v1`, `completed`, start `2026-02-10`, `3` phases, `9` steps, `100%` completed
  - `Seed Nimbus Health`, `Seed SMB Onboarding v1`, `active`, start `2026-03-12`, `4` phases, `11` steps, `27.27%` completed
  - `Seed Harbor Foods`, `Seed Enterprise Rollout v1`, `not_started`, start `2026-03-20`, `3` phases, `9` steps, `0%` completed
  - `Seed Harbor Foods`, `Seed Enterprise Rollout v1`, `active`, start `2026-04-01`, `3` phases, `9` steps, `0%` completed
  - `Seed Solstice Advisors`, `Debug Template v1`, `active`, start `2026-04-01`, `2` phases, `2` steps, `0%` completed
  - `[DEBUG]-name`, `Debug Template v1`, `active`, start `2026-04-01`, `2` phases, `2` steps, `0%` completed

### `phase_instance`

- Purpose: actual phases within an onboarding instance
- Row count: `20`
- Columns:
  - `phase_instance_id uuid not null default gen_random_uuid()`
  - `instance_id uuid not null`
  - `phase_template_id uuid null`
  - `phase_order integer not null default 1`
  - `name text not null default ''`
  - `description text null`
  - `target_duration_days integer null`
  - `internal_notes text null`
  - `is_client_specific boolean not null default false`
  - `deleted_at timestamptz null`
  - `status text not null`
  - `completed_at timestamptz null`
  - `completed_by_user_id uuid null`
- Constraints:
  - PK: `phase_instance_pkey`
  - UNIQUE: `phase_instance_instance_id_phase_template_id_key` on `(instance_id, phase_template_id)`
  - CHECK: `phase_instance_status_chk` allows `not_started`, `in_progress`, `completed`, `blocked`, `skipped`
  - FK: `phase_instance_instance_id_fkey -> onboarding_instance.instance_id ON DELETE CASCADE`
  - FK: `phase_instance_phase_template_id_fkey -> phase_template.phase_template_id ON DELETE RESTRICT`
  - FK: `phase_instance_completed_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `phase_instance_pkey`
  - `phase_instance_instance_id_phase_template_id_key`
  - `idx_phase_instance_instance`
  - `idx_phase_instance_template`
  - `idx_phase_instance_order`
  - `idx_phase_instance_completed_by`
  - `idx_phase_instance_status`
- Current data summary:
  - `19` template-backed phase instances
  - `1` custom client-specific phase
  - `5` completed phases
  - `1` in-progress phase
  - `14` not-started phases
  - `0` blocked phases
  - `0` skipped phases
  - `0` soft-deleted phases
- Current custom phase:
  - `Seed Nimbus Health` active onboarding has custom phase `Security Review Addendum`
  - `phase_template_id` is `NULL`
  - `description`: `Client-specific compliance work inserted after discovery.`
  - `target_duration_days=3`
  - `internal_notes`: `Added for a tenant-specific procurement path.`
  - `status=in_progress`

### `step_instance`

- Purpose: actual steps within a phase instance
- Row count: `51`
- Columns:
  - `step_instance_id uuid not null default gen_random_uuid()`
  - `phase_instance_id uuid not null`
  - `step_template_id uuid null`
  - `name text not null default ''`
  - `step_order integer not null default 1`
  - `status text not null`
  - `responsibility text not null`
  - `owner_user_id uuid null`
  - `opened_at timestamptz not null default now()`
  - `closed_at timestamptz null`
- Constraints:
  - PK: `step_instance_pkey`
  - UNIQUE: `step_instance_phase_instance_id_step_template_id_key` on `(phase_instance_id, step_template_id)`
  - CHECK: `step_instance_status_chk` allows `not_started`, `in_progress`, `completed`, `skipped`, `blocked`
  - FK: `step_instance_phase_instance_id_fkey -> phase_instance.phase_instance_id ON DELETE CASCADE`
  - FK: `step_instance_step_template_id_fkey -> step_template.step_template_id ON DELETE SET NULL`
  - FK: `step_instance_owner_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `step_instance_pkey`
  - `step_instance_phase_instance_id_step_template_id_key`
  - `idx_step_instance_phase`
  - `idx_step_instance_template`
  - `idx_step_instance_owner`
  - `idx_step_instance_status`
- Current data summary:
  - `49` template-backed steps
  - `2` custom steps
  - `15` completed
  - `1` in progress
  - `35` not started
  - `0` blocked
  - `0` skipped
  - `24` with `responsibility=client`
  - `27` with `responsibility=internal_team`
  - `12` owned by a user
  - `15` closed
- Current custom steps:
  - `Seed Nimbus Health` / `Security Review Addendum` / `Provide insurance certificate`
    - `step_template_id=NULL`
    - `step_order=1`
    - `status=in_progress`
    - `responsibility=client`
    - owner `seed.account.manager@local.dev`
  - `Seed Nimbus Health` / `Security Review Addendum` / `Review custom procurement checklist`
    - `step_template_id=NULL`
    - `step_order=2`
    - `status=not_started`
    - `responsibility=internal_team`
    - no owner
- Important live observation:
  - `responsibility` is not database-enforced by a check constraint; the current DB just happens to contain only `client` and `internal_team`

### `step_owner_assignment_audit`

- Purpose: audit trail for owner assignments
- Row count: `4`
- Columns:
  - `audit_id uuid not null default gen_random_uuid()`
  - `step_instance_id uuid not null`
  - `previous_owner_user_id uuid null`
  - `new_owner_user_id uuid not null`
  - `changed_by_user_id uuid null`
  - `reason text null`
  - `changed_at timestamptz not null default now()`
- Constraints:
  - PK: `step_owner_assignment_audit_pkey`
  - FK: `step_owner_assignment_audit_step_instance_id_fkey -> step_instance.step_instance_id ON DELETE CASCADE`
  - FK: `step_owner_assignment_audit_previous_owner_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
  - FK: `step_owner_assignment_audit_new_owner_user_id_fkey -> app_user.user_id ON DELETE RESTRICT`
  - FK: `step_owner_assignment_audit_changed_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `step_owner_assignment_audit_pkey`
  - `idx_step_owner_assignment_audit_step`
- Current data:
  - `Seed Meridian Retail` / `MSA and order form verified` -> new owner `seed.onboarding.manager@local.dev`
  - `Seed Meridian Retail` / `SSO configured` -> new owner `seed.account.manager@local.dev`
  - `Seed Nimbus Health` / `Provide insurance certificate` -> new owner `seed.account.manager@local.dev`
  - `Seed Nimbus Health` / `Security questionnaire reviewed` -> new owner `seed.admin@local.dev`

### `step_blocker`

- Purpose: blockers attached to step instances
- Row count: `0`
- Columns:
  - `blocker_id uuid not null default gen_random_uuid()`
  - `step_instance_id uuid not null`
  - `title text not null`
  - `description text null`
  - `status text not null default 'open'`
  - `resolution_notes text null`
  - `created_by_user_id uuid null`
  - `created_at timestamptz not null default now()`
  - `resolved_at timestamptz null`
- Constraints:
  - PK: `step_blocker_pkey`
  - CHECK: `step_blocker_status_check` allows `open`, `in_progress`, `resolved`
  - CHECK: `step_blocker_title_not_blank`
  - CHECK: `step_blocker_resolved_at_chk`
  - FK: `step_blocker_step_instance_id_fkey -> step_instance.step_instance_id ON DELETE CASCADE`
  - FK: `step_blocker_created_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `step_blocker_pkey`
  - `idx_step_blocker_step_instance`
  - `idx_step_blocker_status`
- Current data:
  - empty

### `step_blocker_audit`

- Purpose: blocker lifecycle audit
- Row count: `0`
- Columns:
  - `blocker_audit_id uuid not null default gen_random_uuid()`
  - `blocker_id uuid not null`
  - `step_instance_id uuid not null`
  - `action text not null`
  - `changed_by_user_id uuid null`
  - `reason text null`
  - `changed_at timestamptz not null default now()`
- Constraints:
  - PK: `step_blocker_audit_pkey`
  - CHECK: `step_blocker_audit_action_check` allows `created`, `updated`, `resolved`, `reopened`, `closed`
  - FK: `step_blocker_audit_blocker_id_fkey -> step_blocker.blocker_id ON DELETE CASCADE`
  - FK: `step_blocker_audit_step_instance_id_fkey -> step_instance.step_instance_id ON DELETE CASCADE`
  - FK: `step_blocker_audit_changed_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `step_blocker_audit_pkey`
  - `idx_step_blocker_audit_blocker`
  - `idx_step_blocker_audit_step`
- Current data:
  - empty

### `onboarding_template_assignment_audit`

- Purpose: audit trail for template assignment to clients
- Row count: `7`
- Columns:
  - `assignment_audit_id uuid not null default gen_random_uuid()`
  - `client_id uuid not null`
  - `template_id uuid not null`
  - `instance_id uuid not null`
  - `assigned_by_user_id uuid null`
  - `override_used boolean not null default false`
  - `assigned_at timestamptz not null default now()`
- Constraints:
  - PK: `onboarding_template_assignment_audit_pkey`
  - FK: `onboarding_template_assignment_audit_client_id_fkey -> client.client_id ON DELETE RESTRICT`
  - FK: `onboarding_template_assignment_audit_template_id_fkey -> onboarding_template.template_id ON DELETE RESTRICT`
  - FK: `onboarding_template_assignment_audit_instance_id_fkey -> onboarding_instance.instance_id ON DELETE CASCADE`
  - FK: `onboarding_template_assignment_audit_assigned_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `onboarding_template_assignment_audit_pkey`
  - `idx_onboarding_assignment_audit_client`
- Current data:
  - `Seed Nimbus Health` -> `Seed SMB Onboarding v1` cancelled instance, assigned by `seed.account.manager@local.dev`, override `false`
  - `Seed Meridian Retail` -> `Seed Enterprise Rollout v1`, assigned by `seed.onboarding.manager@local.dev`, override `false`
  - `Seed Nimbus Health` -> `Seed SMB Onboarding v1` active instance, assigned by `seed.admin@local.dev`, override `true`
  - `Seed Harbor Foods` -> `Seed Enterprise Rollout v1` not-started instance, assigned by `seed.account.manager@local.dev`, override `false`
  - `Seed Harbor Foods` -> `Seed Enterprise Rollout v1` active instance, assigned by `seed.admin@local.dev`, override `false`
  - `Seed Solstice Advisors` -> `Debug Template v1`, assigned by `seed.admin@local.dev`, override `false`
  - `[DEBUG]-name` -> `Debug Template v1`, assigned by `seed.admin@local.dev`, override `false`

### `phase_instance_audit`

- Purpose: audit trail for phase create/update/delete actions
- Row count: `5`
- Columns:
  - `phase_audit_id uuid not null default gen_random_uuid()`
  - `phase_instance_id uuid not null`
  - `instance_id uuid not null`
  - `action text not null`
  - `changed_by_user_id uuid null`
  - `reason text null`
  - `override_used boolean not null default false`
  - `incomplete_task_count integer null`
  - `changed_at timestamptz not null default now()`
- Constraints:
  - PK: `phase_instance_audit_pkey`
  - CHECK: `phase_instance_audit_action_check` allows `created`, `updated`, `deleted`
  - FK: `phase_instance_audit_phase_instance_id_fkey -> phase_instance.phase_instance_id ON DELETE CASCADE`
  - FK: `phase_instance_audit_instance_id_fkey -> onboarding_instance.instance_id ON DELETE CASCADE`
  - FK: `phase_instance_audit_changed_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `phase_instance_audit_pkey`
  - `idx_phase_instance_audit_phase`
- Current data:
  - `Seed Meridian Retail` commercial alignment update, incomplete tasks `0`
  - `Seed Meridian Retail` technical deployment update, incomplete tasks `0`
  - `Seed Meridian Retail` launch governance update, incomplete tasks `0`
  - `Seed Nimbus Health` discovery update, incomplete tasks `0`
  - `Seed Nimbus Health` custom phase create (`Security Review Addendum`)

### `step_status_change_audit`

- Purpose: audit trail for step status changes
- Row count: `16`
- Columns:
  - `audit_id uuid not null default gen_random_uuid()`
  - `step_instance_id uuid not null`
  - `previous_status text not null`
  - `new_status text not null`
  - `changed_by_user_id uuid null`
  - `completion_method text null`
  - `changed_at timestamptz not null default now()`
- Constraints:
  - PK: `step_status_change_audit_pkey`
  - CHECK: `step_status_change_audit_completion_method_check` allows `NULL`, `manual`, `system`
  - FK: `step_status_change_audit_step_instance_id_fkey -> step_instance.step_instance_id ON DELETE CASCADE`
  - FK: `step_status_change_audit_changed_by_user_id_fkey -> app_user.user_id ON DELETE SET NULL`
- Indexes:
  - `step_status_change_audit_pkey`
  - `idx_step_status_audit_step`
- Current data summary:
  - `15` transitions to `completed`
  - `1` transition to `in_progress`
  - manual completions dominate; some rows use `system`
- Current live notable row:
  - `Seed Nimbus Health` / `Provide insurance certificate`: `not_started -> in_progress`, changed by `seed.account.manager@local.dev`, method `manual`

## Operational Findings

- There are no blockers in the system right now.
- No phases are soft-deleted.
- All users are seed users; no non-seed app users exist.
- No user is currently attached to a `client_id`.
- `Seed Harbor Foods` currently has both a `not_started` instance and a newer `active` instance.
- `Seed Nimbus Health` currently has one historical `cancelled` instance and one current `active` instance.
- `Seed Meridian Retail` is the only fully completed onboarding in the current DB.
- `Seed SMB Onboarding v2` contains extra draft structure not present in version 1:
  - `Discovery` has a fourth step `Primary contacts validated`
  - extra phase `New phase test dummy`
- `Debug Template v2` exists as a draft template but is not currently assigned to any onboarding instance.

## Schema / Application Mismatches Worth Noting

- `step_instance.responsibility` is plain `text` with no DB check constraint.
  - The app defaults it to `client`.
  - Current live values are only `client` and `internal_team`.
- `phase_instance.status` in the DB allows `skipped`, but `CreatePhaseInstance` in the service layer only accepts `not_started`, `in_progress`, `completed`, `blocked`.
- `onboarding_template` currently has duplicate status check constraints in the live DB:
  - `onboarding_template_status_check`
  - `onboarding_template_status_chk`
- `client.name` uniqueness is case-insensitive because of the unique index on `lower(name)`.
- `client.business_email` and client contact emails use `citext`, so those comparisons are case-insensitive.
- `app_user.email` is `text`, not `citext`, so its uniqueness is case-sensitive.
- The unique keys for custom structures are nullable:
  - `phase_instance(instance_id, phase_template_id)` still allows multiple custom phases per instance because `phase_template_id` can be `NULL`
  - `step_instance(phase_instance_id, step_template_id)` still allows multiple custom steps per phase because `step_template_id` can be `NULL`
