CREATE TABLE work_order_assignments (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id  UUID        NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    user_id        UUID        NOT NULL REFERENCES users(id),
    assigned_by    UUID        NOT NULL REFERENCES users(id),
    assigned_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (work_order_id, user_id)
);
CREATE INDEX idx_woa_user  ON work_order_assignments(user_id);
CREATE INDEX idx_woa_wo    ON work_order_assignments(work_order_id);