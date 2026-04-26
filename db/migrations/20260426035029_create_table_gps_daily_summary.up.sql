CREATE TABLE gps_daily_summary (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID    NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tanggal             DATE    NOT NULL,
    total_distance_m    DECIMAL(12,2) DEFAULT 0,
    total_duration_min  INT           DEFAULT 0,
    first_location_at   TIMESTAMPTZ,
    last_location_at    TIMESTAMPTZ,
    total_points        INT           DEFAULT 0,
    time_in_area_min    INT           DEFAULT 0,
    created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, tanggal)
);
CREATE INDEX idx_gps_daily_user_date ON gps_daily_summary(user_id, tanggal DESC);