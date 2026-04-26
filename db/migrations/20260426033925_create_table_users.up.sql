CREATE TABLE users (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name         VARCHAR(100)  NOT NULL,
    username     VARCHAR(50)   NOT NULL UNIQUE,
    email        VARCHAR(150)  UNIQUE,
    phone        VARCHAR(20),
    password     VARCHAR(255)  NOT NULL,
    avatar_key   VARCHAR(500),
    is_active    BOOLEAN       NOT NULL DEFAULT TRUE,
    created_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    deleted_at   TIMESTAMPTZ
);
CREATE INDEX idx_users_username   ON users(username) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_is_active  ON users(is_active) WHERE deleted_at IS NULL;