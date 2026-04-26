CREATE TYPE work_order_status AS ENUM ('draft', 'active', 'in_progress', 'completed', 'cancelled');
CREATE TYPE work_order_priority AS ENUM ('low', 'normal', 'high', 'urgent');

CREATE TABLE work_orders (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    kebun_id            UUID            NOT NULL REFERENCES kebun(id),
    blok_id             UUID            REFERENCES blok(id),
    jenis_aktivitas_id  UUID            NOT NULL REFERENCES jenis_aktivitas(id),
    kode                VARCHAR(30)     NOT NULL UNIQUE,
    judul               VARCHAR(200)    NOT NULL,
    deskripsi           TEXT,
    target_jumlah       DECIMAL(12,2)   DEFAULT 0,
    satuan              VARCHAR(50),
    status              work_order_status   NOT NULL DEFAULT 'draft',
    prioritas           work_order_priority NOT NULL DEFAULT 'normal',
    start_date          DATE            NOT NULL,
    end_date            DATE            NOT NULL,
    created_by          UUID            NOT NULL REFERENCES users(id),
    created_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
    deleted_at          TIMESTAMPTZ
);
CREATE INDEX idx_wo_status_date ON work_orders(status, end_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_wo_kebun       ON work_orders(kebun_id, start_date) WHERE deleted_at IS NULL;

ALTER TABLE aktivitas_kebun ADD CONSTRAINT fk_aktivitas_work_order
    FOREIGN KEY (work_order_id) REFERENCES work_orders(id);