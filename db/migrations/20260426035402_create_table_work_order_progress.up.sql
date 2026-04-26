CREATE TABLE work_order_progress (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    work_order_id  UUID          NOT NULL REFERENCES work_orders(id) ON DELETE CASCADE,
    user_id        UUID          NOT NULL REFERENCES users(id),
    jumlah_selesai DECIMAL(12,2) NOT NULL DEFAULT 0,
    catatan        TEXT,
    foto_key       VARCHAR(500),
    reported_at    TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
    created_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_wop_wo   ON work_order_progress(work_order_id, reported_at DESC);
CREATE INDEX idx_wop_user ON work_order_progress(user_id, reported_at DESC);