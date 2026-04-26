CREATE TABLE user_payroll_components (
    id                   UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id              UUID          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    payroll_component_id UUID          NOT NULL REFERENCES payroll_components(id),
    jumlah               DECIMAL(15,2) NOT NULL DEFAULT 0,
    berlaku_mulai        DATE          NOT NULL,
    berlaku_sampai       DATE,
    created_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    updated_at           TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_upc_user_id ON user_payroll_components(user_id);