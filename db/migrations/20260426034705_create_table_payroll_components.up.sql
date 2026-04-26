CREATE TYPE payroll_component_type AS ENUM ('tunjangan', 'potongan');

CREATE TABLE payroll_components (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kode        VARCHAR(20)             NOT NULL UNIQUE,
    nama        VARCHAR(150)            NOT NULL,
    tipe        payroll_component_type  NOT NULL,
    is_tetap    BOOLEAN                 NOT NULL DEFAULT TRUE,  -- tetap = fixed amount
    is_active   BOOLEAN                 NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ             NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ             NOT NULL DEFAULT NOW()
);