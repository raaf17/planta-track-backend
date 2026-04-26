CREATE TABLE system_settings (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key         VARCHAR(100) NOT NULL UNIQUE,
    value       TEXT         NOT NULL,
    description TEXT,
    group_name  VARCHAR(50)  NOT NULL DEFAULT 'general',
    is_public   BOOLEAN      NOT NULL DEFAULT FALSE,
    updated_by  UUID         REFERENCES users(id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_settings_group ON system_settings(group_name);

INSERT INTO system_settings (key, value, description, group_name, is_public) VALUES
    ('checkin_radius_meter',      '100',                    'Radius maksimum check-in dari lokasi kebun (meter)', 'absensi',    FALSE),
    ('checkout_radius_meter',     '100',                    'Radius maksimum check-out dari lokasi kebun (meter)','absensi',    FALSE),
    ('overtime_start_hour',       '8',                      'Jam kerja normal per hari sebelum overtime',          'absensi',    FALSE),
    ('overtime_rate_multiplier',  '1.5',                    'Multiplier upah untuk overtime',                      'penggajian', FALSE),
    ('logo_key',                  '',                       'File key logo perusahaan di MinIO',                   'company',    TRUE),
    ('company_name',              'PT. Kebun Sejahtera',    'Nama perusahaan',                                     'company',    TRUE),
    ('gps_tracking_enabled',      'true',                   'Aktifkan GPS tracking',                               'tracker',    FALSE),
    ('gps_interval_second',       '30',                     'Interval pengiriman GPS (detik)',                     'tracker',    FALSE),
    ('max_foto_per_aktivitas',    '5',                      'Maksimum foto per laporan aktivitas',                 'aktivitas',  FALSE);