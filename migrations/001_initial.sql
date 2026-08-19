CREATE TABLE IF NOT EXISTS conservators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('manuscript_conservator', 'condition_record_conservator', 'quality_reviewer', 'safety_supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS conservation_projects (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'active', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES conservators(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS manuscripts (
    id uuid PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES conservation_projects(id) ON DELETE CASCADE,
    code text NOT NULL,
    room_label text NOT NULL,
    required_tasks integer NOT NULL CHECK (required_tasks > 0),
    completed_tasks integer NOT NULL DEFAULT 0 CHECK (completed_tasks >= 0),
    UNIQUE (project_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES conservation_projects(id) ON DELETE CASCADE,
    manuscript_id uuid NOT NULL REFERENCES manuscripts(id) ON DELETE CASCADE,
    conservator_id uuid NOT NULL REFERENCES conservators(id),
    status text NOT NULL CHECK (status IN ('queued','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (manuscript_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS treatment_tasks (
    id uuid PRIMARY KEY,
    project_id uuid NOT NULL REFERENCES conservation_projects(id),
    manuscript_id uuid NOT NULL REFERENCES manuscripts(id),
    task_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'completed', 'custody_transfer_pending', 'accepted', 'in_progress', 'verified', 'rejected', 'archived')),
    completed_at timestamptz,
    accepted_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS custody_events (
    id uuid PRIMARY KEY,
    treatment_task_id uuid NOT NULL REFERENCES treatment_tasks(id) ON DELETE CASCADE,
    from_conservator uuid REFERENCES conservators(id),
    to_conservator uuid NOT NULL REFERENCES conservators(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS treatment_batches (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS treatment_batch_items (
    treatment_batch_id uuid NOT NULL REFERENCES treatment_batches(id) ON DELETE CASCADE,
    treatment_task_id uuid NOT NULL REFERENCES treatment_tasks(id),
    PRIMARY KEY (treatment_batch_id, treatment_task_id)
);

CREATE TABLE IF NOT EXISTS condition_observations (
    id uuid PRIMARY KEY,
    treatment_task_id uuid NOT NULL REFERENCES treatment_tasks(id),
    treatment_batch_id uuid NOT NULL REFERENCES treatment_batches(id),
    recorded_by uuid NOT NULL REFERENCES conservators(id),
    status text NOT NULL CHECK (status IN ('pending', 'verified', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (treatment_task_id, treatment_batch_id)
);

CREATE TABLE IF NOT EXISTS preservation_alerts (
    id uuid PRIMARY KEY,
    treatment_task_id uuid NOT NULL REFERENCES treatment_tasks(id),
    kind text NOT NULL CHECK (kind IN ('retask', 'repeat_manuscript', 'safety_adjustment', 'close_record')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (treatment_task_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    conservator_id uuid REFERENCES conservators(id),
    object_type text NOT NULL,
    object_id uuid NOT NULL,
    action text NOT NULL,
    outcome text NOT NULL,
    detail jsonb NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS idempotency_keys (
    key text PRIMARY KEY,
    request_hash text NOT NULL,
    response_code integer NOT NULL,
    response_body jsonb NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS treatment_tasks_project_status_idx ON treatment_tasks(project_id, status);
CREATE INDEX IF NOT EXISTS treatment_tasks_expiry_idx ON treatment_tasks(status, expires_at);
CREATE INDEX IF NOT EXISTS custody_transfer_task_time_idx ON custody_events(treatment_task_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS condition_observations_status_idx ON condition_observations(status, measured_at);
CREATE INDEX IF NOT EXISTS preservation_alerts_due_idx ON preservation_alerts(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
