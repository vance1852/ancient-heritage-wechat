CREATE TABLE console_users (
    id uuid PRIMARY KEY,
    username text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    real_name text NOT NULL,
    phone text NOT NULL DEFAULT '',
    role text NOT NULL CHECK (role IN ('curator', 'conservator', 'reviewer')),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_sessions (
    token_hash text PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES console_users(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    CHECK (expires_at > created_at)
);

CREATE TABLE console_manuscripts (
    id uuid PRIMARY KEY,
    title text NOT NULL,
    material_class integer NOT NULL CHECK (material_class IN (1, 2)),
    cataloged_on date,
    accession_number text NOT NULL DEFAULT '',
    repository_code text NOT NULL DEFAULT '',
    storage_zone text NOT NULL DEFAULT '',
    donor_name text NOT NULL DEFAULT '',
    curator_contact text NOT NULL DEFAULT '',
    condition_status integer NOT NULL DEFAULT 1 CHECK (condition_status BETWEEN 1 AND 3),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_conservators (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    specialty_level integer NOT NULL CHECK (specialty_level IN (1, 2)),
    phone text NOT NULL DEFAULT '',
    skills text NOT NULL DEFAULT '',
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_treatments (
    id uuid PRIMARY KEY,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    risk_budget numeric(10,2) NOT NULL DEFAULT 0 CHECK (risk_budget >= 0),
    duration_minutes integer NOT NULL DEFAULT 60 CHECK (duration_minutes BETWEEN 1 AND 1440),
    status integer NOT NULL DEFAULT 1 CHECK (status IN (0, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE TABLE console_work_orders (
    id uuid PRIMARY KEY,
    work_order_no text NOT NULL UNIQUE,
    manuscript_id uuid NOT NULL REFERENCES console_manuscripts(id) ON DELETE RESTRICT,
    treatment_id uuid NOT NULL REFERENCES console_treatments(id) ON DELETE RESTRICT,
    conservator_id uuid REFERENCES console_conservators(id) ON DELETE SET NULL,
    scheduled_at timestamptz,
    status integer NOT NULL DEFAULT 0 CHECK (status BETWEEN 0 AND 3),
    remark text NOT NULL DEFAULT '',
    version bigint NOT NULL DEFAULT 1,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_condition_records (
    id uuid PRIMARY KEY,
    manuscript_id uuid NOT NULL REFERENCES console_manuscripts(id) ON DELETE RESTRICT,
    relative_humidity numeric(5,1),
    temperature_c numeric(5,1),
    illuminance_lux numeric(8,1),
    acidity_ph numeric(8,3),
    pest_index numeric(8,3),
    remark text NOT NULL DEFAULT '',
    recorded_at timestamptz NOT NULL DEFAULT now(),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE console_logs (
    id uuid PRIMARY KEY,
    username text NOT NULL,
    operation text NOT NULL,
    method text NOT NULL,
    ip text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX console_sessions_user_expiry_idx ON console_sessions(user_id, expires_at) WHERE revoked_at IS NULL;
CREATE INDEX console_manuscripts_search_idx ON console_manuscripts(title, accession_number) WHERE deleted_at IS NULL;
CREATE INDEX console_conservators_search_idx ON console_conservators(name, phone) WHERE deleted_at IS NULL;
CREATE INDEX console_treatments_search_idx ON console_treatments(name) WHERE deleted_at IS NULL;
CREATE INDEX console_work_orders_status_time_idx ON console_work_orders(status, scheduled_at DESC);
CREATE INDEX console_condition_manuscript_time_idx ON console_condition_records(manuscript_id, recorded_at DESC);
CREATE INDEX console_logs_time_idx ON console_logs(created_at DESC);

INSERT INTO console_users(id, username, password_hash, real_name, phone, role) VALUES
('10000000-0000-0000-0000-000000000001', 'admin', '$2a$10$.yXjTzrlVGyHtUlJ3DtbXu/BsE8n0891/6TRfIRXfwaT5b8fqT6Iu', '馆藏主管', '13800138000', 'curator'),
('10000000-0000-0000-0000-000000000002', 'repairer', '$2a$10$cLYkgpV5AiyvLDG4AgWHYu7lmGAS7J8vbDB1QMYRBbB4yayIyhZPy', '古籍修复师', '13800138001', 'conservator'),
('10000000-0000-0000-0000-000000000003', 'reviewer', '$2a$10$1mw/cjufLNttJ2KZ4U/jGeAozEZWGz1XzqWLRjNvvrSqeS/1V6iG2', '质量复核员', '13800138002', 'reviewer');

INSERT INTO console_manuscripts(id, title, material_class, cataloged_on, accession_number, repository_code, storage_zone, donor_name, curator_contact, condition_status) VALUES
('20000000-0000-0000-0000-000000000001', '永乐大典零本', 1, '2024-03-15', 'GJ-0001', 'BK-01', '善本库A-03', '历史馆藏', '010-10000001', 1),
('20000000-0000-0000-0000-000000000002', '宋刻文选残卷', 2, '2024-07-22', 'GJ-0002', 'BK-02', '修复暂存区B-02', '民间捐赠', '010-10000002', 2),
('20000000-0000-0000-0000-000000000003', '明抄本农政全书', 1, '2025-01-08', 'GJ-0003', 'BK-03', '善本库A-06', '历史馆藏', '010-10000003', 1);

INSERT INTO console_conservators(id, name, specialty_level, phone, skills) VALUES
('30000000-0000-0000-0000-000000000001', '王修远', 2, '13800138011', '纸张脱酸、虫蛀修补、染纸配色'),
('30000000-0000-0000-0000-000000000002', '刘清和', 2, '13800138012', '古籍装帧、书叶托裱、线装复原'),
('30000000-0000-0000-0000-000000000003', '陈墨香', 1, '13800138013', '病害评估、环境监测、修复记录');

INSERT INTO console_treatments(id, name, description, risk_budget, duration_minutes) VALUES
('40000000-0000-0000-0000-000000000001', '书叶干式清洁', '去除浮尘并记录纸张脆化区域', 20.00, 60),
('40000000-0000-0000-0000-000000000002', '虫蛀修补', '按纸张纤维和色泽选择补纸', 45.00, 120),
('40000000-0000-0000-0000-000000000003', '纸张脱酸', '在受控环境下完成酸度缓释处理', 65.00, 180),
('40000000-0000-0000-0000-000000000004', '装帧复原', '依据原装帧形制完成复原与复核', 80.00, 240);

INSERT INTO console_work_orders(id, work_order_no, manuscript_id, treatment_id, conservator_id, scheduled_at, status, remark) VALUES
('50000000-0000-0000-0000-000000000001', 'RESTORE-20260819001', '20000000-0000-0000-0000-000000000001', '40000000-0000-0000-0000-000000000001', '30000000-0000-0000-0000-000000000001', now() + interval '1 hour', 0, '等待修复台确认'),
('50000000-0000-0000-0000-000000000002', 'RESTORE-20260819002', '20000000-0000-0000-0000-000000000002', '40000000-0000-0000-0000-000000000002', '30000000-0000-0000-0000-000000000002', now() + interval '2 hours', 1, '修补处理中');

INSERT INTO console_condition_records(id, manuscript_id, relative_humidity, temperature_c, illuminance_lux, acidity_ph, pest_index, remark, recorded_at) VALUES
('60000000-0000-0000-0000-000000000001', '20000000-0000-0000-0000-000000000001', 48, 20.5, 45, 6.4, 0.1, '保存环境稳定', now() - interval '2 hours'),
('60000000-0000-0000-0000-000000000002', '20000000-0000-0000-0000-000000000002', 61, 23.2, 70, 5.2, 0.4, '湿度偏高，继续观察', now() - interval '1 hour');

INSERT INTO console_logs(id, username, operation, method, ip)
VALUES ('70000000-0000-0000-0000-000000000001', 'admin', '系统初始化', 'migration.003', '127.0.0.1');
