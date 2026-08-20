CREATE TABLE IF NOT EXISTS ground_station_operators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    role text NOT NULL CHECK (role IN ('satellite_operator', 'telemetry_reading_ground_station_operator', 'quality_reviewer', 'safety_supervisor')),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS missions (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    name text NOT NULL,
    status text NOT NULL CHECK (status IN ('draft', 'scheduled', 'active', 'closed')),
    timezone text NOT NULL,
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_by uuid NOT NULL REFERENCES ground_station_operators(id),
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS satellites (
    id uuid PRIMARY KEY,
    mission_id uuid NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
    code text NOT NULL,
    ground_station_slot text NOT NULL,
    required_passes integer NOT NULL CHECK (required_passes > 0),
    completed_passes integer NOT NULL DEFAULT 0 CHECK (completed_passes >= 0),
    UNIQUE (mission_id, code)
);

CREATE TABLE IF NOT EXISTS assignments (
    id uuid PRIMARY KEY,
    mission_id uuid NOT NULL REFERENCES missions(id) ON DELETE CASCADE,
    satellite_id uuid NOT NULL REFERENCES satellites(id) ON DELETE CASCADE,
    ground_station_operator_id uuid NOT NULL REFERENCES ground_station_operators(id),
    status text NOT NULL CHECK (status IN ('queued','active','completed','cancelled')),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (satellite_id, starts_at),
    CHECK (ends_at > starts_at)
);

CREATE TABLE IF NOT EXISTS telemetry_jobs (
    id uuid PRIMARY KEY,
    mission_id uuid NOT NULL REFERENCES missions(id),
    satellite_id uuid NOT NULL REFERENCES satellites(id),
    task_code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'completed', 'link_handoff_pending', 'accepted', 'in_progress', 'verified', 'rejected', 'archived')),
    completed_at timestamptz,
    accepted_at timestamptz,
    expires_at timestamptz NOT NULL,
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS link_handoff_events (
    id uuid PRIMARY KEY,
    telemetry_job_id uuid NOT NULL REFERENCES telemetry_jobs(id) ON DELETE CASCADE,
    from_operator uuid REFERENCES ground_station_operators(id),
    to_operator uuid NOT NULL REFERENCES ground_station_operators(id),
    location text NOT NULL,
    recorded_at timestamptz NOT NULL,
    note text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS command_windows (
    id uuid PRIMARY KEY,
    code text NOT NULL UNIQUE,
    status text NOT NULL CHECK (status IN ('queued', 'running', 'completed', 'cancelled')),
    method text NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    started_at timestamptz,
    completed_at timestamptz,
    version bigint NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS command_window_items (
    command_window_id uuid NOT NULL REFERENCES command_windows(id) ON DELETE CASCADE,
    telemetry_job_id uuid NOT NULL REFERENCES telemetry_jobs(id),
    PRIMARY KEY (command_window_id, telemetry_job_id)
);

CREATE TABLE IF NOT EXISTS telemetry_readings (
    id uuid PRIMARY KEY,
    telemetry_job_id uuid NOT NULL REFERENCES telemetry_jobs(id),
    command_window_id uuid NOT NULL REFERENCES command_windows(id),
    recorded_by uuid NOT NULL REFERENCES ground_station_operators(id),
    status text NOT NULL CHECK (status IN ('pending', 'verified', 'rejected')),
    value numeric(18,6) NOT NULL,
    unit text NOT NULL,
    limit_value numeric(18,6) NOT NULL,
    measured_at timestamptz NOT NULL,
    reviewed_at timestamptz,
    version bigint NOT NULL DEFAULT 1,
    UNIQUE (telemetry_job_id, command_window_id)
);

CREATE TABLE IF NOT EXISTS telemetry_alerts (
    id uuid PRIMARY KEY,
    telemetry_job_id uuid NOT NULL REFERENCES telemetry_jobs(id),
    kind text NOT NULL CHECK (kind IN ('retask', 'repeat_satellite', 'safety_adjustment', 'close_record')),
    status text NOT NULL CHECK (status IN ('open', 'in_progress', 'closed')),
    reason text NOT NULL,
    due_at timestamptz NOT NULL,
    closed_at timestamptz,
    UNIQUE (telemetry_job_id, kind, status)
);

CREATE TABLE IF NOT EXISTS audit_events (
    id uuid PRIMARY KEY,
    request_id text NOT NULL,
    ground_station_operator_id uuid REFERENCES ground_station_operators(id),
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

CREATE INDEX IF NOT EXISTS telemetry_jobs_mission_status_idx ON telemetry_jobs(mission_id, status);
CREATE INDEX IF NOT EXISTS telemetry_jobs_expiry_idx ON telemetry_jobs(status, expires_at);
CREATE INDEX IF NOT EXISTS link_handoff_task_time_idx ON link_handoff_events(telemetry_job_id, recorded_at DESC);
CREATE INDEX IF NOT EXISTS telemetry_readings_status_idx ON telemetry_readings(status, measured_at);
CREATE INDEX IF NOT EXISTS telemetry_alerts_due_idx ON telemetry_alerts(status, due_at);
CREATE INDEX IF NOT EXISTS audit_object_idx ON audit_events(object_type, object_id, created_at DESC);
