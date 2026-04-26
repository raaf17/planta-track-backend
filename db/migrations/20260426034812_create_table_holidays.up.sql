CREATE TABLE holidays (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    tanggal     DATE         NOT NULL UNIQUE,
    nama        VARCHAR(150) NOT NULL,
    is_nasional BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_holidays_tanggal ON holidays(tanggal);