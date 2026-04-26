CREATE TYPE absensi_status AS ENUM ('hadir', 'izin', 'sakit', 'alpha', 'libur', 'pending');
CREATE TYPE absensi_approval_status AS ENUM ('pending', 'approved', 'rejected');

CREATE TABLE absensi (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID           NOT NULL REFERENCES users(id),
    kebun_id            UUID           NOT NULL REFERENCES kebun(id),
    blok_id             UUID           REFERENCES blok(id),
    tanggal             DATE           NOT NULL,
    status              absensi_status NOT NULL DEFAULT 'pending',
    approval_status     absensi_approval_status NOT NULL DEFAULT 'pending',

    checkin_at          TIMESTAMPTZ,
    checkin_lat         DECIMAL(10,8),
    checkin_lng         DECIMAL(11,8),
    checkin_accuracy    DECIMAL(7,2),
    checkin_foto_key    VARCHAR(500),
    checkin_is_in_area  BOOLEAN        DEFAULT FALSE,
    checkin_keterangan  TEXT,

    checkout_at         TIMESTAMPTZ,
    checkout_lat        DECIMAL(10,8),
    checkout_lng        DECIMAL(11,8),
    checkout_accuracy   DECIMAL(7,2),
    checkout_foto_key   VARCHAR(500),
    checkout_is_in_area BOOLEAN        DEFAULT FALSE,
    checkout_keterangan TEXT,

    approved_by         UUID           REFERENCES users(id),
    approved_at         TIMESTAMPTZ,
    rejection_reason    TEXT,
    keterangan          TEXT,

    durasi_kerja_menit  INT            DEFAULT 0,
    overtime_menit      INT            DEFAULT 0,

    created_at          TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ,

    UNIQUE (user_id, tanggal)
);
CREATE INDEX idx_absensi_user_dt     ON absensi(user_id, tanggal);
CREATE INDEX idx_absensi_kebun_dt    ON absensi(kebun_id, tanggal);
CREATE INDEX idx_absensi_approval    ON absensi(approval_status) WHERE deleted_at IS NULL;
CREATE INDEX idx_absensi_tanggal     ON absensi(tanggal) WHERE deleted_at IS NULL;