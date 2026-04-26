CREATE TYPE penggajian_status AS ENUM ('draft', 'approved', 'paid', 'cancelled');

CREATE TABLE penggajian (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID            NOT NULL REFERENCES users(id),
    kebun_id        UUID            NOT NULL REFERENCES kebun(id),
    periode_bulan   SMALLINT        NOT NULL CHECK (periode_bulan BETWEEN 1 AND 12),
    periode_tahun   SMALLINT        NOT NULL,
    total_hari_kerja INT            NOT NULL DEFAULT 0,
    total_upah_aktivitas DECIMAL(15,2) NOT NULL DEFAULT 0,
    total_tunjangan  DECIMAL(15,2)  NOT NULL DEFAULT 0,
    total_potongan   DECIMAL(15,2)  NOT NULL DEFAULT 0,
    gaji_bersih      DECIMAL(15,2)  NOT NULL DEFAULT 0,
    status           penggajian_status NOT NULL DEFAULT 'draft',
    approved_by      UUID           REFERENCES users(id),
    approved_at      TIMESTAMPTZ,
    paid_at          TIMESTAMPTZ,
    slip_key         VARCHAR(500),
    catatan          TEXT,
    created_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at       TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    UNIQUE (user_id, periode_bulan, periode_tahun)
);
CREATE INDEX idx_penggajian_periode ON penggajian(periode_tahun, periode_bulan, status);
CREATE INDEX idx_penggajian_user    ON penggajian(user_id, periode_tahun, periode_bulan);