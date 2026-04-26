CREATE TABLE kebun (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kode        VARCHAR(20)  NOT NULL UNIQUE,
    nama        VARCHAR(150) NOT NULL,
    alamat      TEXT,
    luas_ha     DECIMAL(10,2),
    provinsi    VARCHAR(100),
    kabupaten   VARCHAR(100),
    kecamatan   VARCHAR(100),
    latitude    DECIMAL(10,8),
    longitude   DECIMAL(11,8),
    is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    deleted_at  TIMESTAMPTZ
);
CREATE INDEX idx_kebun_kode ON kebun(kode) WHERE deleted_at IS NULL;