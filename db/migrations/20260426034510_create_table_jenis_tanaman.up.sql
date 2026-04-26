CREATE TABLE jenis_tanaman (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nama       VARCHAR(100) NOT NULL UNIQUE,
    deskripsi  TEXT,
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
ALTER TABLE blok ADD CONSTRAINT fk_blok_jenis_tanaman
    FOREIGN KEY (jenis_tanaman_id) REFERENCES jenis_tanaman(id);