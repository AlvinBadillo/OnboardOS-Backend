-- Needed for gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE IF NOT EXISTS app_user (
    user_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL,
    email text NOT NULL UNIQUE,
    password_hash text NULL,
    is_active boolean NOT NULL DEFAULT true,
    client_id uuid NULL,
    deleted_at timestamptz NULL
);

ALTER TABLE app_user ADD COLUMN IF NOT EXISTS password_hash text NULL;
ALTER TABLE app_user ADD COLUMN IF NOT EXISTS deleted_at timestamptz NULL;

CREATE TABLE IF NOT EXISTS client (
    client_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL,
    business_email citext NOT NULL,
    primary_contact_name text NOT NULL,
    primary_contact_email citext NOT NULL,
    phone_number text NOT NULL,
    country_region text NOT NULL,
    secondary_contact_name text NULL,
    secondary_contact_email citext NULL,
    time_zone text NULL,
    billing_address text NULL,
    notes text NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'active')),
    onboarding_manager_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    created_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT client_name_not_blank CHECK (length(trim(name)) > 0),
    CONSTRAINT client_phone_not_blank CHECK (
        length(trim(phone_number)) > 0
    ),
    CONSTRAINT client_country_not_blank CHECK (
        length(trim(country_region)) > 0
    )
);

-- Uniqueness + duplicate detection
CREATE UNIQUE INDEX IF NOT EXISTS uq_client_name_ci ON client (lower(name));

CREATE UNIQUE INDEX IF NOT EXISTS uq_client_business_email ON client (business_email);
CREATE INDEX IF NOT EXISTS idx_client_onboarding_manager_user_id ON client (onboarding_manager_user_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM pg_constraint
        WHERE conname = 'app_user_client_id_fkey'
    ) THEN
        ALTER TABLE app_user
        ADD CONSTRAINT app_user_client_id_fkey
        FOREIGN KEY (client_id) REFERENCES client (client_id) ON DELETE SET NULL;
    END IF;
END $$;

CREATE INDEX IF NOT EXISTS idx_app_user_client_id ON app_user (client_id);
CREATE INDEX IF NOT EXISTS idx_app_user_deleted_at ON app_user (deleted_at);

CREATE TABLE IF NOT EXISTS role (
    role_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT role_name_chk CHECK (
        name IN (
            'medido_admin',
            'client_admin',
            'medido_onboarding_manager',
            'client_member'
        )
    )
);

INSERT INTO
    role (name)
VALUES ('medido_admin'),
    ('client_admin'),
    ('medido_onboarding_manager'),
    ('client_member') ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS user_role (
    user_id uuid NOT NULL REFERENCES app_user (user_id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES role (role_id) ON DELETE RESTRICT,
    assigned_at timestamptz NOT NULL DEFAULT now(),
    assigned_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    PRIMARY KEY (user_id, role_id)
);

CREATE INDEX IF NOT EXISTS idx_user_role_user_id ON user_role (user_id);

CREATE INDEX IF NOT EXISTS idx_user_role_role_id ON user_role (role_id);

CREATE TABLE IF NOT EXISTS user_admin_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    target_user_id uuid NOT NULL REFERENCES app_user (user_id) ON DELETE CASCADE,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    action text NOT NULL CHECK (
        action IN (
            'roles_updated',
            'user_deactivated',
            'user_reactivated',
            'work_transferred'
        )
    ),
    previous_roles text[] NULL,
    new_roles text[] NULL,
    previous_is_active boolean NULL,
    new_is_active boolean NULL,
    transfer_to_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    active_tasks_transferred int NOT NULL DEFAULT 0,
    pending_approvals_transferred int NOT NULL DEFAULT 0,
    reason text NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_user_admin_audit_target ON user_admin_audit (target_user_id);
CREATE INDEX IF NOT EXISTS idx_user_admin_audit_changed_by ON user_admin_audit (changed_by_user_id);

CREATE TABLE IF NOT EXISTS onboarding_template (
    template_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL,
    version int NOT NULL,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
    category text NOT NULL DEFAULT 'general',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (name, version)
);

CREATE TABLE IF NOT EXISTS phase_definition (
    phase_definition_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL,
    description text NULL,
    archived_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS step_definition (
    step_definition_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    name text NOT NULL,
    description text NULL,
    is_mandatory boolean NOT NULL DEFAULT true,
    requires_approval boolean NOT NULL DEFAULT false,
    requires_attachment boolean NOT NULL DEFAULT false,
    archived_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS template_phase (
    template_phase_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    template_id uuid NOT NULL REFERENCES onboarding_template (template_id) ON DELETE CASCADE,
    phase_definition_id uuid NOT NULL REFERENCES phase_definition (phase_definition_id) ON DELETE RESTRICT,
    phase_order int NOT NULL,
    snapshot_name text NULL,
    snapshot_description text NULL,
    snapshot_captured_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_id, phase_order)
);

CREATE INDEX IF NOT EXISTS idx_template_phase_template ON template_phase (template_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_definition ON template_phase (phase_definition_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_order ON template_phase (template_id, phase_order);

CREATE TABLE IF NOT EXISTS phase_step (
    phase_step_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    phase_definition_id uuid NOT NULL REFERENCES phase_definition (phase_definition_id) ON DELETE CASCADE,
    step_definition_id uuid NOT NULL REFERENCES step_definition (step_definition_id) ON DELETE RESTRICT,
    step_order int NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (phase_definition_id, step_order)
);

CREATE INDEX IF NOT EXISTS idx_phase_step_phase_definition ON phase_step (phase_definition_id);
CREATE INDEX IF NOT EXISTS idx_phase_step_step_definition ON phase_step (step_definition_id);
CREATE INDEX IF NOT EXISTS idx_phase_step_order ON phase_step (phase_definition_id, step_order);

CREATE TABLE IF NOT EXISTS template_phase_step_snapshot (
    template_phase_step_snapshot_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    template_phase_id uuid NOT NULL REFERENCES template_phase (template_phase_id) ON DELETE CASCADE,
    phase_step_id uuid NULL REFERENCES phase_step (phase_step_id) ON DELETE SET NULL,
    step_definition_id uuid NULL REFERENCES step_definition (step_definition_id) ON DELETE SET NULL,
    step_order int NOT NULL,
    name text NOT NULL,
    description text NULL,
    is_mandatory boolean NOT NULL DEFAULT true,
    requires_approval boolean NOT NULL DEFAULT false,
    requires_attachment boolean NOT NULL DEFAULT false,
    captured_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_phase_id, step_order)
);

CREATE INDEX IF NOT EXISTS idx_template_phase_step_snapshot_phase ON template_phase_step_snapshot (template_phase_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_step_snapshot_definition ON template_phase_step_snapshot (step_definition_id);

CREATE TABLE IF NOT EXISTS onboarding_instance (
    instance_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    client_id uuid NOT NULL REFERENCES client (client_id) ON DELETE RESTRICT,
    template_id uuid NOT NULL REFERENCES onboarding_template (template_id) ON DELETE RESTRICT,
    status text NOT NULL,
    start_date timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT onboarding_instance_status_chk CHECK (
        status IN (
            'active',
            'not_started',
            'completed',
            'cancelled'
        )
    )
);

CREATE INDEX IF NOT EXISTS idx_onboarding_instance_client ON onboarding_instance (client_id);

CREATE INDEX IF NOT EXISTS idx_onboarding_instance_template ON onboarding_instance (template_id);

CREATE TABLE IF NOT EXISTS phase_instance (
    phase_instance_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    instance_id uuid NOT NULL REFERENCES onboarding_instance (instance_id) ON DELETE CASCADE,
    phase_template_id uuid NULL REFERENCES template_phase (template_phase_id) ON DELETE RESTRICT,
    phase_order int NOT NULL DEFAULT 1,
    name text NOT NULL DEFAULT '',
    description text NULL,
    target_duration_days int NULL,
    internal_notes text NULL,
    is_client_specific boolean NOT NULL DEFAULT false,
    deleted_at timestamptz NULL,
    status text NOT NULL,
    completed_at timestamptz NULL,
    completed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    CONSTRAINT phase_instance_status_chk CHECK (
        status IN (
            'not_started',
            'in_progress',
            'completed',
            'blocked',
            'skipped'
        )
    ),
    UNIQUE (
        instance_id,
        phase_template_id
    )
);

CREATE INDEX IF NOT EXISTS idx_phase_instance_instance ON phase_instance (instance_id);

CREATE INDEX IF NOT EXISTS idx_phase_instance_template ON phase_instance (phase_template_id);
CREATE INDEX IF NOT EXISTS idx_phase_instance_order ON phase_instance (instance_id, phase_order);
CREATE INDEX IF NOT EXISTS idx_phase_instance_completed_by ON phase_instance (completed_by_user_id);

CREATE TABLE IF NOT EXISTS step_instance (
    step_instance_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    phase_instance_id uuid NOT NULL REFERENCES phase_instance (phase_instance_id) ON DELETE CASCADE,
    step_template_id uuid NULL REFERENCES phase_step (phase_step_id) ON DELETE SET NULL,
    name text NOT NULL DEFAULT '',
    description text NULL,
    notes text NULL,
    step_order int NOT NULL DEFAULT 1,
    status text NOT NULL,
    responsibility text NOT NULL,
    owner_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    opened_at timestamptz NOT NULL DEFAULT now(),
    closed_at timestamptz NULL,
    CONSTRAINT step_instance_status_chk CHECK (
        status IN (
            'not_started',
            'in_progress',
            'submitted',
            'completed',
            'skipped',
            'blocked'
        )
    ),
    UNIQUE (
        phase_instance_id,
        step_template_id
    )
);

CREATE INDEX IF NOT EXISTS idx_step_instance_phase ON step_instance (phase_instance_id);

CREATE INDEX IF NOT EXISTS idx_step_instance_template ON step_instance (step_template_id);

CREATE INDEX IF NOT EXISTS idx_step_instance_owner ON step_instance (owner_user_id);
ALTER TABLE step_instance
    ADD COLUMN IF NOT EXISTS requires_approval boolean NOT NULL DEFAULT false;
ALTER TABLE step_instance
    ADD COLUMN IF NOT EXISTS requires_attachment boolean NOT NULL DEFAULT false;
ALTER TABLE step_instance
    ADD COLUMN IF NOT EXISTS approver_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_step_instance_approver ON step_instance (approver_user_id);

CREATE TABLE IF NOT EXISTS step_instance_notes_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    previous_notes text NULL,
    new_notes text NULL,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_instance_notes_audit_step ON step_instance_notes_audit (step_instance_id);

CREATE INDEX idx_onboarding_instance_status ON onboarding_instance (status);

CREATE INDEX idx_phase_instance_status ON phase_instance (status);

CREATE INDEX idx_step_instance_status ON step_instance (status);
CREATE INDEX IF NOT EXISTS idx_onboarding_template_status ON onboarding_template (status);

CREATE TABLE IF NOT EXISTS step_owner_assignment_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    previous_owner_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    new_owner_user_id uuid NOT NULL REFERENCES app_user (user_id) ON DELETE RESTRICT,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_owner_assignment_audit_step ON step_owner_assignment_audit (step_instance_id);

CREATE TABLE IF NOT EXISTS step_blocker (
    blocker_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    title text NOT NULL,
    description text NULL,
    status text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'in_progress', 'resolved')),
    resolution_notes text NULL,
    created_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz NULL,
    CONSTRAINT step_blocker_title_not_blank CHECK (length(trim(title)) > 0),
    CONSTRAINT step_blocker_resolved_at_chk CHECK (
        (status IN ('open', 'in_progress') AND resolved_at IS NULL)
        OR (status = 'resolved' AND resolved_at IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_step_blocker_step_instance ON step_blocker (step_instance_id);
CREATE INDEX IF NOT EXISTS idx_step_blocker_status ON step_blocker (status);

CREATE TABLE IF NOT EXISTS step_blocker_audit (
    blocker_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    blocker_id uuid NOT NULL REFERENCES step_blocker (blocker_id) ON DELETE CASCADE,
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    action text NOT NULL CHECK (action IN ('created', 'updated', 'resolved', 'reopened', 'closed')),
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_blocker_audit_blocker ON step_blocker_audit (blocker_id);
CREATE INDEX IF NOT EXISTS idx_step_blocker_audit_step ON step_blocker_audit (step_instance_id);

CREATE TABLE IF NOT EXISTS onboarding_template_assignment_audit (
    assignment_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    client_id uuid NOT NULL REFERENCES client (client_id) ON DELETE RESTRICT,
    template_id uuid NOT NULL REFERENCES onboarding_template (template_id) ON DELETE RESTRICT,
    instance_id uuid NOT NULL REFERENCES onboarding_instance (instance_id) ON DELETE CASCADE,
    assigned_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    override_used boolean NOT NULL DEFAULT false,
    action text NOT NULL DEFAULT 'onboarding_created' CHECK (action IN ('onboarding_created', 'onboarding_override_cancelled')),
    override_reason text NULL,
    replaced_instance_id uuid NULL REFERENCES onboarding_instance (instance_id) ON DELETE SET NULL,
    assigned_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_onboarding_assignment_audit_client ON onboarding_template_assignment_audit (client_id);

CREATE TABLE IF NOT EXISTS phase_instance_audit (
    phase_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    phase_instance_id uuid NOT NULL REFERENCES phase_instance (phase_instance_id) ON DELETE CASCADE,
    instance_id uuid NOT NULL REFERENCES onboarding_instance (instance_id) ON DELETE CASCADE,
    action text NOT NULL CHECK (action IN ('created', 'updated', 'deleted')),
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    override_used boolean NOT NULL DEFAULT false,
    incomplete_task_count int NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_phase_instance_audit_phase ON phase_instance_audit (phase_instance_id);

CREATE TABLE IF NOT EXISTS step_status_change_audit (
    audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    previous_status text NOT NULL,
    new_status text NOT NULL,
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    completion_method text NULL CHECK (
        completion_method IS NULL
        OR completion_method IN ('manual', 'system')
    ),
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_status_audit_step ON step_status_change_audit (step_instance_id);

CREATE TABLE IF NOT EXISTS step_attachment (
    attachment_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    uploader_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    file_name text NOT NULL,
    content_type text NOT NULL,
    file_size_bytes bigint NOT NULL CHECK (file_size_bytes > 0),
    storage_path text NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_attachment_step ON step_attachment (step_instance_id);

CREATE TABLE IF NOT EXISTS step_approval_request (
    request_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    approver_user_id uuid NOT NULL REFERENCES app_user (user_id) ON DELETE RESTRICT,
    submitted_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    submitted_at timestamptz NOT NULL DEFAULT now(),
    status text NOT NULL CHECK (status IN ('pending', 'approved', 'rejected')),
    decided_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    decided_at timestamptz NULL,
    rejection_reason text NULL
);

CREATE INDEX IF NOT EXISTS idx_step_approval_request_step ON step_approval_request (step_instance_id);
CREATE INDEX IF NOT EXISTS idx_step_approval_request_step_pending ON step_approval_request (step_instance_id, status);

CREATE TABLE IF NOT EXISTS step_approval_audit (
    approval_audit_id uuid PRIMARY KEY DEFAULT gen_random_uuid (),
    step_instance_id uuid NOT NULL REFERENCES step_instance (step_instance_id) ON DELETE CASCADE,
    request_id uuid NULL REFERENCES step_approval_request (request_id) ON DELETE SET NULL,
    action text NOT NULL CHECK (action IN ('step_submitted', 'step_approved', 'step_rejected', 'approver_changed')),
    changed_by_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    approver_user_id uuid NULL REFERENCES app_user (user_id) ON DELETE SET NULL,
    reason text NULL,
    changed_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_step_approval_audit_step ON step_approval_audit (step_instance_id);
