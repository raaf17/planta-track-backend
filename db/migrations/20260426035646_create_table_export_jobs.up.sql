CREATE TYPE export_status AS ENUM ('queued', 'processing', 'done', 'failed');
CREATE TYPE export_type   AS ENUM ('absensi', 'aktivitas', 'penggajian', 'rekap_kehadiran');

CREATE TABLE export_jobs (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID          NOT NULL REFERENCES users(id),
    type          export_type   NOT NULL,
    status        export_status NOT NULL DEFAULT 'queued',
    params        JSONB,
    file_key      VARCHAR(500),
    file_name     VARCHAR(255),
    file_size_kb  INT,
    error_message TEXT,
    expires_at    TIMESTAMPTZ,
    started_at    TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_export_user   ON export_jobs(user_id, created_at DESC);
CREATE INDEX idx_export_status ON export_jobs(status, created_at DESC);
CREATE INDEX idx_export_expire ON export_jobs(expires_at) WHERE status = 'done';