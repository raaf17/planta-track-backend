CREATE TABLE blok (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kebun_id      UUID         NOT NULL REFERENCES kebun(id) ON DELETE CASCADE,
    kode          VARCHAR(20)  NOT NULL,
    nama          VARCHAR(100) NOT NULL,
    luas_ha       DECIMAL(10,2),
    jenis_tanaman_id UUID,
    tahun_tanam   SMALLINT,
    jumlah_pohon  INT,
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at    TIMESTAMPTZ,
    UNIQUE (kebun_id, kode)
);
CREATE INDEX idx_blok_kebun_id ON blok(kebun_id) WHERE deleted_at IS NULL;