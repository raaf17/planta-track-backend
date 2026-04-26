CREATE TYPE sync_status AS ENUM ('pending', 'processing', 'success', 'failed');
CREATE TYPE sync_entity AS ENUM ('absensi', 'aktivitas', 'tracker');

CREATE TABLE sync_log (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID        NOT NULL REFERENCES users(id),
    entity_type   sync_entity NOT NULL,
    entity_id     UUID        NOT NULL,
    payload       JSONB       NOT NULL,
    status        sync_status NOT NULL DEFAULT 'pending',
    error_message TEXT,
    attempt_count SMALLINT    NOT NULL DEFAULT 0,
    synced_at     TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_sync_user_status ON sync_log(user_id, status);
CREATE INDEX idx_sync_entity      ON sync_log(entity_type, entity_id);