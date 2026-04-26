CREATE TABLE penggajian_detail (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    penggajian_id   UUID          NOT NULL REFERENCES penggajian(id) ON DELETE CASCADE,
    aktivitas_id    UUID          REFERENCES aktivitas_kebun(id),
    tanggal         DATE          NOT NULL,
    jenis_aktivitas VARCHAR(150)  NOT NULL,
    jumlah          DECIMAL(12,2) NOT NULL DEFAULT 0,
    satuan          VARCHAR(50),
    upah_per_satuan DECIMAL(15,2) NOT NULL DEFAULT 0,
    total           DECIMAL(15,2) NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_pd_penggajian ON penggajian_detail(penggajian_id);