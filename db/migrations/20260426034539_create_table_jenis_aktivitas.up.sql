CREATE TABLE jenis_aktivitas (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kode            VARCHAR(20)  NOT NULL UNIQUE,
    nama            VARCHAR(150) NOT NULL,
    satuan          VARCHAR(50),  -- "pohon", "kg", "hektar", dll
    memerlukan_foto BOOLEAN      NOT NULL DEFAULT FALSE,
    is_active       BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at      TIMESTAMPTZ
);