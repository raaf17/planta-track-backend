CREATE TABLE gps_tracking (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    latitude    DECIMAL(10,8) NOT NULL,
    longitude   DECIMAL(11,8) NOT NULL,
    accuracy    DECIMAL(7,2),
    altitude    DECIMAL(8,2),
    speed       DECIMAL(7,2),
    bearing     DECIMAL(6,2),
    battery     SMALLINT,
    is_in_area  BOOLEAN       NOT NULL DEFAULT FALSE,
    kebun_id    UUID          REFERENCES kebun(id),
    blok_id     UUID          REFERENCES blok(id),
    timestamp   TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_gps_user_ts ON gps_tracking(user_id, timestamp DESC);
CREATE INDEX idx_gps_timestamp ON gps_tracking(timestamp DESC);