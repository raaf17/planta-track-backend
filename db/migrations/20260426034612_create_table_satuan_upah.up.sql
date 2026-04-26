CREATE TABLE satuan_upah (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    jenis_aktivitas_id  UUID         NOT NULL REFERENCES jenis_aktivitas(id),
    nama                VARCHAR(100) NOT NULL,
    upah_per_satuan     DECIMAL(15,2) NOT NULL DEFAULT 0,
    berlaku_mulai       DATE         NOT NULL,
    berlaku_sampai      DATE,
    is_active           BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_satuan_upah_aktivitas ON satuan_upah(jenis_aktivitas_id, berlaku_mulai DESC);