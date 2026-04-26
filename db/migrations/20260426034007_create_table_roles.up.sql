CREATE TABLE roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR(50)  NOT NULL UNIQUE,
    description TEXT,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
INSERT INTO roles (name, description) VALUES
    ('superadmin', 'Super Administrator dengan akses penuh'),
    ('admin',      'Administrator kebun'),
    ('manajer',    'Manajer perkebunan'),
    ('mandor',     'Mandor / pengawas lapangan'),
    ('pekerja',    'Pekerja lapangan');