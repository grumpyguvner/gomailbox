-- Create citext extension for case-insensitive text
CREATE EXTENSION IF NOT EXISTS citext;

-- Domains table
CREATE TABLE domains (
    id SERIAL PRIMARY KEY,
    name CITEXT UNIQUE NOT NULL,
    status TEXT DEFAULT 'active' CHECK (status IN ('active', 'suspended')),
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Users table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    domain_id INT NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    username CITEXT NOT NULL,
    password_hash TEXT NOT NULL,
    quota_bytes BIGINT DEFAULT 0, -- 0 = unlimited
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(domain_id, username)
);

-- Aliases table
CREATE TABLE aliases (
    id SERIAL PRIMARY KEY,
    domain_id INT NOT NULL REFERENCES domains(id) ON DELETE CASCADE,
    src CITEXT NOT NULL,
    dst CITEXT NOT NULL,
    is_active BOOLEAN DEFAULT TRUE,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    UNIQUE(domain_id, src)
);

-- Delivery status table for tracking sent messages
CREATE TABLE delivery_status (
    id SERIAL PRIMARY KEY,
    queue_id TEXT UNIQUE NOT NULL,
    message_id TEXT NOT NULL,
    user_email CITEXT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('queued', 'sending', 'delivered', 'failed', 'bounced')),
    attempt_count INT DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- Create view for users with email
CREATE VIEW users_view AS
SELECT 
    u.*,
    u.username || '@' || d.name AS email
FROM users u
JOIN domains d ON u.domain_id = d.id;

-- Create indexes for performance
CREATE INDEX idx_users_domain_id ON users(domain_id);
CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_aliases_domain_id ON aliases(domain_id);
CREATE INDEX idx_delivery_status_queue_id ON delivery_status(queue_id);
CREATE INDEX idx_delivery_status_user_email ON delivery_status(user_email);
CREATE INDEX idx_delivery_status_created_at ON delivery_status(created_at);

-- Create database roles (idempotent - safe to run multiple times)
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'dovecot_reader') THEN
        CREATE ROLE dovecot_reader WITH LOGIN PASSWORD 'dovecot_pass';
    END IF;
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'app_writer') THEN
        CREATE ROLE app_writer WITH LOGIN PASSWORD 'app_pass';
    END IF;
END
$$;

-- Grant permissions to roles
GRANT CONNECT ON DATABASE maildb TO dovecot_reader;
GRANT CONNECT ON DATABASE maildb TO app_writer;
GRANT USAGE ON SCHEMA public TO dovecot_reader;
GRANT USAGE ON SCHEMA public TO app_writer;

-- Grant table permissions
GRANT SELECT ON domains, users, aliases, users_view TO dovecot_reader;
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO app_writer;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO app_writer;

-- Update triggers for updated_at columns
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_domains_updated_at BEFORE UPDATE ON domains
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_users_updated_at BEFORE UPDATE ON users
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_aliases_updated_at BEFORE UPDATE ON aliases
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_delivery_status_updated_at BEFORE UPDATE ON delivery_status
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();