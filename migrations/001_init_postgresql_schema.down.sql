/**
 * @file 001_init_postgresql_schema.down.sql
 * @description Sentinel NVR 核心資料庫復原/降級遷移腳本 / PostgreSQL 16 Schema Rollback
 * @description_en Rolls back PostgreSQL 16 schema by dropping all 7 core tables, triggers, and extensions
 * @description_zh 復原 PostgreSQL 16 資料庫架構，依序刪除 7 大核心實體表、觸發器函數與 pgcrypto 擴展
 */

-- ==============================================================================
-- 1. 依序刪除核心實體表 (由外鍵依賴反向刪除) / Drop Tables in Reverse Dependency Order
-- ==============================================================================
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS notification_contacts CASCADE;
DROP TABLE IF EXISTS alarm_events CASCADE;
DROP TABLE IF EXISTS recordings CASCADE;
DROP TABLE IF EXISTS thermal_rules CASCADE;
DROP TABLE IF EXISTS cameras CASCADE;
DROP TABLE IF EXISTS users CASCADE;

-- ==============================================================================
-- 2. 刪除通用觸發器函數 / Drop Trigger Function
-- ==============================================================================
DROP FUNCTION IF EXISTS update_updated_at_column CASCADE;

-- ==============================================================================
-- 3. 停用加密擴充套件 / Drop Extension
-- ==============================================================================
DROP EXTENSION IF EXISTS "pgcrypto";
