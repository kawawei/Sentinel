/**
 * @file 001_init_postgresql_schema.up.sql
 * @description Sentinel NVR 核心資料庫初始化遷移腳本 / PostgreSQL 16 Schema Initialization
 * @description_en Initializes PostgreSQL 16 schema with 7 core entities, pgcrypto, GIN indexes, compound indexes, and auto-updating timestamp triggers
 * @description_zh 初始化 PostgreSQL 16 資料庫架構，包含 7 大核心實體表、pgcrypto 擴展、GIN 索引、複合時間索引與自動更新時間戳觸發器
 */

-- ==============================================================================
-- 1. 啟用加密擴充套件 / Enable Crypto Extension
-- ==============================================================================
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- ==============================================================================
-- 2. 通用 updated_at 觸發器函數 / Generic updated_at Trigger Function
-- ==============================================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- ==============================================================================
-- 3. 使用者與角色權限表 / Users & RBAC Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    username VARCHAR(64) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(32) NOT NULL DEFAULT 'OPERATOR',
    full_name VARCHAR(128) NOT NULL DEFAULT '',
    phone_number VARCHAR(32),
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_users_role CHECK (role IN ('ADMIN', 'SAFETY_ENG', 'OPERATOR', 'AUDITOR'))
);

-- 軟刪除偏置唯一索引 (只針對未刪除記錄唯一)
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_username_active ON users (username) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_email_active ON users (email) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_users_permissions_gin ON users USING gin (permissions);

CREATE TRIGGER trg_users_updated_at
BEFORE UPDATE ON users
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 4. 雙光相機設備表 / Dual-Spectrum Cameras Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS cameras (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(128) NOT NULL,
    vendor VARCHAR(64) NOT NULL DEFAULT 'hikvision',
    ip INET NOT NULL,
    http_port INT NOT NULL DEFAULT 80,
    rtsp_port INT NOT NULL DEFAULT 554,
    username VARCHAR(64) NOT NULL,
    password_enc VARCHAR(255) NOT NULL,
    visible_channel VARCHAR(32) NOT NULL DEFAULT '101',
    thermal_channel VARCHAR(32) NOT NULL DEFAULT '201',
    homography_matrix JSONB,
    modbus_relay_channel INT,
    status VARCHAR(32) NOT NULL DEFAULT 'offline',
    config JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT chk_cameras_vendor CHECK (vendor IN ('hikvision', 'dahua', 'onvif')),
    CONSTRAINT chk_cameras_status CHECK (status IN ('online', 'offline', 'error'))
);

CREATE INDEX IF NOT EXISTS idx_cameras_status ON cameras (status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_cameras_config_gin ON cameras USING gin (config);
CREATE INDEX IF NOT EXISTS idx_cameras_homography_gin ON cameras USING gin (homography_matrix);

CREATE TRIGGER trg_cameras_updated_at
BEFORE UPDATE ON cameras
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 5. 測溫規則表 / Thermal Temperature Measurement Rules Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS thermal_rules (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    rule_name VARCHAR(128) NOT NULL,
    rule_type VARCHAR(32) NOT NULL DEFAULT 'POLYGON',
    roi_polygon JSONB NOT NULL DEFAULT '[]'::jsonb,
    emissivity NUMERIC(3, 2) NOT NULL DEFAULT 0.95,
    distance_m NUMERIC(5, 2) NOT NULL DEFAULT 10.00,
    reflective_temp NUMERIC(5, 2) DEFAULT 25.00,
    warning_temp NUMERIC(5, 2) NOT NULL DEFAULT 70.00,
    alarm_temp NUMERIC(5, 2) NOT NULL DEFAULT 90.00,
    ror_threshold NUMERIC(5, 2) NOT NULL DEFAULT 5.00,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_thermal_rules_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT chk_thermal_rules_type CHECK (rule_type IN ('SPOT', 'LINE', 'POLYGON')),
    CONSTRAINT chk_thermal_rules_temp CHECK (alarm_temp >= warning_temp)
);

CREATE INDEX IF NOT EXISTS idx_thermal_rules_camera_id ON thermal_rules (camera_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_thermal_rules_polygon_gin ON thermal_rules USING gin (roi_polygon);

CREATE TRIGGER trg_thermal_rules_updated_at
BEFORE UPDATE ON thermal_rules
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 6. 30 天錄影切片表 / 30-Day Video Recordings Slices Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS recordings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    channel_id INT NOT NULL DEFAULT 101,
    file_path TEXT NOT NULL,
    file_size_bytes BIGINT NOT NULL DEFAULT 0,
    duration_sec NUMERIC(6, 2) NOT NULL DEFAULT 600.00,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    sha256_checksum VARCHAR(64),
    has_alarm BOOLEAN NOT NULL DEFAULT FALSE,
    alarm_locked_until TIMESTAMPTZ,
    metadata JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_recordings_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT chk_recordings_timeline CHECK (end_time >= start_time)
);

-- 複合時間查詢與火警鎖定索引
CREATE INDEX IF NOT EXISTS idx_recordings_cam_time ON recordings (camera_id, start_time, end_time) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_recordings_has_alarm ON recordings (has_alarm, created_at) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_recordings_metadata_gin ON recordings USING gin (metadata);

CREATE TRIGGER trg_recordings_updated_at
BEFORE UPDATE ON recordings
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 7. 警報事件表 (NFPA 72 狀態機) / Alarm Events Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS alarm_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    camera_id UUID NOT NULL,
    rule_id UUID,
    alarm_type VARCHAR(32) NOT NULL,
    severity VARCHAR(32) NOT NULL,
    trigger_temp NUMERIC(5, 2),
    trigger_value NUMERIC(6, 2),
    confidence NUMERIC(4, 3),
    bbox JSONB,
    status VARCHAR(32) NOT NULL DEFAULT 'TRIGGERED',
    acknowledged_by UUID,
    acknowledged_at TIMESTAMPTZ,
    resolved_at TIMESTAMPTZ,
    snapshot_path TEXT,
    pre_roll_clip_path TEXT,
    event_clip_path TEXT,
    raw_payload JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_alarm_events_camera FOREIGN KEY (camera_id) REFERENCES cameras (id) ON DELETE CASCADE,
    CONSTRAINT fk_alarm_events_rule FOREIGN KEY (rule_id) REFERENCES thermal_rules (id) ON DELETE SET NULL,
    CONSTRAINT fk_alarm_events_ack_user FOREIGN KEY (acknowledged_by) REFERENCES users (id) ON DELETE SET NULL,
    CONSTRAINT chk_alarm_events_type CHECK (alarm_type IN ('FLAME', 'SMOKE', 'OVER_TEMP', 'ROR')),
    CONSTRAINT chk_alarm_events_severity CHECK (severity IN ('LEVEL1_ALARM', 'LEVEL2_PREALARM')),
    CONSTRAINT chk_alarm_events_status CHECK (status IN ('TRIGGERED', 'ACK', 'SILENCED', 'RESET'))
);

-- 複合時序與狀態索引
CREATE INDEX IF NOT EXISTS idx_alarm_events_cam_time ON alarm_events (camera_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_alarm_events_status_severity ON alarm_events (status, severity) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_alarm_events_bbox_gin ON alarm_events USING gin (bbox);
CREATE INDEX IF NOT EXISTS idx_alarm_events_payload_gin ON alarm_events USING gin (raw_payload);

CREATE TRIGGER trg_alarm_events_updated_at
BEFORE UPDATE ON alarm_events
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 8. 緊急通知聯絡人表 / Emergency Notification Contacts Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS notification_contacts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(128) NOT NULL,
    phone VARCHAR(32) NOT NULL,
    email VARCHAR(255),
    priority_order INT NOT NULL DEFAULT 1,
    is_voice_call_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_sms_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_push_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    escalation_delay_sec INT NOT NULL DEFAULT 60,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_contacts_active_priority ON notification_contacts (priority_order ASC) WHERE is_active = TRUE AND deleted_at IS NULL;

CREATE TRIGGER trg_notification_contacts_updated_at
BEFORE UPDATE ON notification_contacts
FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- ==============================================================================
-- 9. 司法審計日誌表 / Judicial Audit Logs Table
-- ==============================================================================
CREATE TABLE IF NOT EXISTS audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id UUID,
    action VARCHAR(64) NOT NULL,
    resource VARCHAR(64) NOT NULL,
    resource_id VARCHAR(64),
    diff JSONB NOT NULL DEFAULT '{}'::jsonb,
    client_ip INET,
    user_agent TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_audit_logs_user FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_time ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_logs_resource ON audit_logs (resource, resource_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_diff_gin ON audit_logs USING gin (diff);
