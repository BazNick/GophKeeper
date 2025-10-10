-- Rollback script for initial schema
-- Version: 001

DROP TRIGGER IF EXISTS update_data_items_updated_at ON data_items;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS data_items;
DROP TABLE IF EXISTS users;

