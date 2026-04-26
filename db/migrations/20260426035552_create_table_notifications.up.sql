CREATE TYPE notification_type AS ENUM (
    'absensi_checkin', 'absensi_checkout', 'absensi_approval',
    'aktivitas_approval', 'work_order_assigned', 'work_order_reminder',
    'penggajian_approved', 'penggajian_paid', 'broadcast', 'system'
);

CREATE TABLE notifications (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID              NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title          VARCHAR(200)      NOT NULL,
    body           TEXT              NOT NULL,
    type           notification_type NOT NULL DEFAULT 'system',
    reference_id   UUID,
    reference_type VARCHAR(50),
    data           JSONB,
    is_read        BOOLEAN           NOT NULL DEFAULT FALSE,
    read_at        TIMESTAMPTZ,
    sent_at        TIMESTAMPTZ,
    created_at     TIMESTAMPTZ       NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_notif_user_read ON notifications(user_id, is_read);
CREATE INDEX idx_notif_user_ts   ON notifications(user_id, created_at DESC);