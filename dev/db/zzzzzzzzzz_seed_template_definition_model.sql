CREATE TABLE IF NOT EXISTS phase_definition (
    phase_definition_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL,
    description text NULL,
    archived_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS step_definition (
    step_definition_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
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
    template_phase_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    template_id uuid NOT NULL REFERENCES onboarding_template(template_id) ON DELETE CASCADE,
    phase_definition_id uuid NOT NULL REFERENCES phase_definition(phase_definition_id) ON DELETE RESTRICT,
    phase_order int NOT NULL,
    snapshot_name text NULL,
    snapshot_description text NULL,
    snapshot_captured_at timestamptz NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_id, phase_order)
);

CREATE TABLE IF NOT EXISTS phase_step (
    phase_step_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    phase_definition_id uuid NOT NULL REFERENCES phase_definition(phase_definition_id) ON DELETE CASCADE,
    step_definition_id uuid NOT NULL REFERENCES step_definition(step_definition_id) ON DELETE RESTRICT,
    step_order int NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (phase_definition_id, step_order)
);

CREATE TABLE IF NOT EXISTS template_phase_step_snapshot (
    template_phase_step_snapshot_id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    template_phase_id uuid NOT NULL REFERENCES template_phase(template_phase_id) ON DELETE CASCADE,
    phase_step_id uuid NULL REFERENCES phase_step(phase_step_id) ON DELETE SET NULL,
    step_definition_id uuid NULL REFERENCES step_definition(step_definition_id) ON DELETE SET NULL,
    step_order int NOT NULL,
    name text NOT NULL,
    description text NULL,
    is_mandatory boolean NOT NULL DEFAULT true,
    requires_approval boolean NOT NULL DEFAULT false,
    requires_attachment boolean NOT NULL DEFAULT false,
    captured_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (template_phase_id, step_order)
);

CREATE INDEX IF NOT EXISTS idx_template_phase_template ON template_phase(template_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_definition ON template_phase(phase_definition_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_order ON template_phase(template_id, phase_order);
CREATE INDEX IF NOT EXISTS idx_phase_step_phase_definition ON phase_step(phase_definition_id);
CREATE INDEX IF NOT EXISTS idx_phase_step_step_definition ON phase_step(step_definition_id);
CREATE INDEX IF NOT EXISTS idx_phase_step_order ON phase_step(phase_definition_id, step_order);
CREATE INDEX IF NOT EXISTS idx_template_phase_step_snapshot_phase ON template_phase_step_snapshot(template_phase_id);
CREATE INDEX IF NOT EXISTS idx_template_phase_step_snapshot_definition ON template_phase_step_snapshot(step_definition_id);

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM information_schema.tables
    WHERE table_schema = 'public'
      AND table_name = 'phase_template'
  ) THEN
    INSERT INTO phase_definition (phase_definition_id, name, description, created_at, updated_at)
    SELECT pt.phase_template_id, pt.name, pt.description, now(), now()
    FROM phase_template pt
    ON CONFLICT (phase_definition_id) DO UPDATE
    SET name = EXCLUDED.name,
        description = EXCLUDED.description,
        updated_at = now()
    WHERE phase_definition.archived_at IS NULL;

    INSERT INTO template_phase (template_phase_id, template_id, phase_definition_id, phase_order)
    SELECT pt.phase_template_id, pt.template_id, pt.phase_template_id, pt.phase_order
    FROM phase_template pt
    ON CONFLICT (template_phase_id) DO UPDATE
    SET template_id = EXCLUDED.template_id,
        phase_definition_id = EXCLUDED.phase_definition_id,
        phase_order = EXCLUDED.phase_order;
  END IF;
END $$;

DO $$
BEGIN
  IF EXISTS (
    SELECT 1
    FROM information_schema.tables
    WHERE table_schema = 'public'
      AND table_name = 'step_template'
  ) THEN
    INSERT INTO step_definition (
      step_definition_id,
      name,
      description,
      is_mandatory,
      requires_approval,
      requires_attachment,
      created_at,
      updated_at
    )
    SELECT
      st.step_template_id,
      st.name,
      st.description,
      st.is_mandatory,
      st.requires_approval,
      st.requires_attachment,
      now(),
      now()
    FROM step_template st
    ON CONFLICT (step_definition_id) DO UPDATE
    SET name = EXCLUDED.name,
        description = EXCLUDED.description,
        is_mandatory = EXCLUDED.is_mandatory,
        requires_approval = EXCLUDED.requires_approval,
        requires_attachment = EXCLUDED.requires_attachment,
        updated_at = now()
    WHERE step_definition.archived_at IS NULL;

    INSERT INTO phase_step (phase_step_id, phase_definition_id, step_definition_id, step_order)
    SELECT st.step_template_id, st.phase_template_id, st.step_template_id, st.step_order
    FROM step_template st
    ON CONFLICT (phase_step_id) DO UPDATE
    SET phase_definition_id = EXCLUDED.phase_definition_id,
        step_definition_id = EXCLUDED.step_definition_id,
        step_order = EXCLUDED.step_order;
  END IF;
END $$;

UPDATE template_phase tp
SET snapshot_name = pd.name,
    snapshot_description = pd.description,
    snapshot_captured_at = COALESCE(tp.snapshot_captured_at, now())
FROM phase_definition pd, onboarding_template ot
WHERE pd.phase_definition_id = tp.phase_definition_id
  AND ot.template_id = tp.template_id
  AND ot.status = 'published'
  AND tp.snapshot_name IS NULL;

INSERT INTO template_phase_step_snapshot (
  template_phase_id,
  phase_step_id,
  step_definition_id,
  step_order,
  name,
  description,
  is_mandatory,
  requires_approval,
  requires_attachment
)
SELECT
  tp.template_phase_id,
  ps.phase_step_id,
  sd.step_definition_id,
  ps.step_order,
  sd.name,
  sd.description,
  sd.is_mandatory,
  sd.requires_approval,
  sd.requires_attachment
FROM template_phase tp
JOIN onboarding_template ot ON ot.template_id = tp.template_id
JOIN phase_step ps ON ps.phase_definition_id = tp.phase_definition_id
JOIN step_definition sd ON sd.step_definition_id = ps.step_definition_id
WHERE ot.status = 'published'
ON CONFLICT (template_phase_id, step_order) DO NOTHING;

ALTER TABLE phase_instance
  DROP CONSTRAINT IF EXISTS phase_instance_phase_template_id_fkey;

ALTER TABLE phase_instance
  ADD CONSTRAINT phase_instance_phase_template_id_fkey
  FOREIGN KEY (phase_template_id)
  REFERENCES template_phase(template_phase_id)
  ON DELETE RESTRICT;

ALTER TABLE step_instance
  DROP CONSTRAINT IF EXISTS step_instance_step_template_id_fkey;

ALTER TABLE step_instance
  ADD CONSTRAINT step_instance_step_template_id_fkey
  FOREIGN KEY (step_template_id)
  REFERENCES phase_step(phase_step_id)
  ON DELETE SET NULL;

DROP TABLE IF EXISTS step_template;
DROP TABLE IF EXISTS phase_template;
