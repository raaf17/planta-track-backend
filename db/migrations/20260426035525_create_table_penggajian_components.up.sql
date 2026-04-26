CREATE TABLE penggajian_components (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    penggajian_id        UUID          NOT NULL REFERENCES penggajian(id) ON DELETE CASCADE,
    payroll_component_id UUID          NOT NULL REFERENCES payroll_components(id),
    nama                 VARCHAR(150)  NOT NULL,
    tipe                 payroll_component_type NOT NULL,
    jumlah               DECIMAL(15,2) NOT NULL DEFAULT 0,
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_pc_penggajian ON penggajian_components(penggajian_id);