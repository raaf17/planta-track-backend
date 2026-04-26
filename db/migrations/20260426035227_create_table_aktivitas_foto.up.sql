CREATE TABLE aktivitas_foto (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    aktivitas_id UUID        NOT NULL REFERENCES aktivitas_kebun(id) ON DELETE CASCADE,
    foto_key     VARCHAR(500) NOT NULL,
    urutan       SMALLINT     NOT NULL DEFAULT 1,
    keterangan   TEXT,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_foto_aktivitas ON aktivitas_foto(aktivitas_id);