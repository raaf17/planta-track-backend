CREATE TABLE peta_blok (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    blok_id      UUID         NOT NULL REFERENCES blok(id) ON DELETE CASCADE,
    kebun_id     UUID         NOT NULL REFERENCES kebun(id) ON DELETE CASCADE,
    geometry     GEOMETRY(Polygon, 4326) NOT NULL,
    luas_calc_ha DECIMAL(10,4),
    geojson      JSONB,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    UNIQUE (blok_id)
);
CREATE INDEX idx_blok_geom ON peta_blok USING GIST(geometry);