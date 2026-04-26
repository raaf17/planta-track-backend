CREATE TABLE permissions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(100) NOT NULL UNIQUE,  -- e.g. "absensi:approve"
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);