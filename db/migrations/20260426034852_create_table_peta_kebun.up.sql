CREATE TABLE peta_kebun (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kebun_id    UUID         NOT NULL REFERENCES kebun(id) ON DELETE CASCADE,
    geometry    GEOMETRY(Polygon, 4326) NOT NULL,
    luas_calc_ha DECIMAL(10,4),
    center_lat  DECIMAL(10,8),
    center_lng  DECIMAL(11,8),
    zoom_level  SMALLINT     DEFAULT 14,
    geojson     JSONB,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (kebun_id)
);
CREATE INDEX idx_peta_geom ON peta_kebun USING GIST(geometry);