CREATE TABLE login_attempts (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username     VARCHAR(50)  NOT NULL,
    ip_address   INET,
    is_success   BOOLEAN      NOT NULL DEFAULT FALSE,
    attempted_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_login_attempts_username ON login_attempts(username, attempted_at DESC);
CREATE INDEX idx_login_attempts_ip       ON login_attempts(ip_address, attempted_at DESC);
