CREATE TABLE audit_log (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID         REFERENCES users(id),
    entity_type  VARCHAR(50)  NOT NULL,
    entity_id    UUID,
    action       VARCHAR(50)  NOT NULL,  -- create, update, delete, approve, reject
    old_data     JSONB,
    new_data     JSONB,
    ip_address   INET,
    user_agent   TEXT,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_audit_entity ON audit_log(entity_type, entity_id);
CREATE INDEX idx_audit_user   ON audit_log(user_id, created_at DESC);
CREATE INDEX idx_audit_ts     ON audit_log(created_at DESC);