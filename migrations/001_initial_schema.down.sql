-- Drop triggers
DROP TRIGGER IF EXISTS update_domains_updated_at ON domains;
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP TRIGGER IF EXISTS update_aliases_updated_at ON aliases;
DROP TRIGGER IF EXISTS update_delivery_status_updated_at ON delivery_status;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop roles
DROP ROLE IF EXISTS dovecot_reader;
DROP ROLE IF EXISTS app_writer;

-- Drop indexes
DROP INDEX IF EXISTS idx_users_username;
DROP INDEX IF EXISTS idx_users_domain_id;
DROP INDEX IF EXISTS idx_aliases_domain_id;
DROP INDEX IF EXISTS idx_delivery_status_queue_id;
DROP INDEX IF EXISTS idx_delivery_status_user_email;
DROP INDEX IF EXISTS idx_delivery_status_created_at;

-- Drop view
DROP VIEW IF EXISTS users_view;

-- Drop tables
DROP TABLE IF EXISTS delivery_status;
DROP TABLE IF EXISTS aliases;
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS domains;

-- Drop extension
DROP EXTENSION IF EXISTS citext;