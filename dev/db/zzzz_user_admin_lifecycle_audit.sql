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
