-- Final permissions setup
-- This migration ensures all permissions are properly set for all objects
-- It runs last to catch any tables created by other migrations

-- Ensure app_writer has all permissions on current objects
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO app_writer;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO app_writer;
GRANT ALL PRIVILEGES ON ALL FUNCTIONS IN SCHEMA public TO app_writer;

-- Set default privileges for future objects created by postgres user
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT ALL ON TABLES TO app_writer;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT ALL ON SEQUENCES TO app_writer;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT ALL ON FUNCTIONS TO app_writer;

-- Ensure dovecot_reader has read permissions on all tables
GRANT SELECT ON ALL TABLES IN SCHEMA public TO dovecot_reader;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public GRANT SELECT ON TABLES TO dovecot_reader;

-- Specific permissions for webhook tables (in case they were created)
DO $$
BEGIN
    -- Check if webhook tables exist and grant permissions
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'webhook_endpoints') THEN
        GRANT ALL PRIVILEGES ON webhook_endpoints TO app_writer;
        GRANT SELECT ON webhook_endpoints TO dovecot_reader;
    END IF;
    
    IF EXISTS (SELECT FROM information_schema.tables WHERE table_name = 'webhook_events') THEN
        GRANT ALL PRIVILEGES ON webhook_events TO app_writer;
        GRANT SELECT ON webhook_events TO dovecot_reader;
    END IF;
    
    -- Grant permissions on sequences if they exist
    IF EXISTS (SELECT FROM information_schema.sequences WHERE sequence_name = 'webhook_endpoints_id_seq') THEN
        GRANT ALL PRIVILEGES ON webhook_endpoints_id_seq TO app_writer;
    END IF;
    
    IF EXISTS (SELECT FROM information_schema.sequences WHERE sequence_name = 'webhook_events_id_seq') THEN
        GRANT ALL PRIVILEGES ON webhook_events_id_seq TO app_writer;
    END IF;
END
$$;