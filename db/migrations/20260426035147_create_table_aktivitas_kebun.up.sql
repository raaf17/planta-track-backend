CREATE TYPE aktivitas_status AS ENUM ('draft', 'submitted', 'approved', 'rejected');

CREATE TABLE aktivitas_kebun (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID            NOT NULL REFERENCES users(id),
    kebun_id            UUID            NOT NULL REFERENCES kebun(id),
    blok_id             UUID            REFERENCES blok(id),
    jenis_aktivitas_id  UUID            NOT NULL REFERENCES jenis_aktivitas(id),
    work_order_id       UUID,
    tanggal             DATE            NOT NULL,
    jumlah              DECIMAL(12,2)   NOT NULL DEFAULT 0,
    satuan              VARCHAR(50),
    upah_per_satuan     DECIMAL(15,2)   DEFAULT 0,
    total_upah          DECIMAL(15,2)   DEFAULT 0,
    keterangan          TEXT,
    status              aktivitas_status NOT NULL DEFAULT 'draft',
    approved_by         UUID            REFERENCES users(id),
    approved_at         TIMESTAMPTZ,
    rejection_reason    TEXT,
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX idx_aktivitas_user  ON aktivitas_kebun(user_id, tanggal) WHERE deleted_at IS NULL;
CREATE INDEX idx_aktivitas_kebun ON aktivitas_kebun(kebun_id, tanggal) WHERE deleted_at IS NULL;
CREATE INDEX idx_aktivitas_wo    ON aktivitas_kebun(work_order_id) WHERE work_order_id IS NOT NULL;