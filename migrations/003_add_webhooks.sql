-- Migration: Add webhook system tables
-- Description: Creates tables for webhook endpoints and events

-- Create webhook_endpoints table
CREATE TABLE IF NOT EXISTS webhook_endpoints (
    id SERIAL PRIMARY KEY,
    url VARCHAR(500) NOT NULL,
    secret VARCHAR(255) NOT NULL,
    events TEXT[] NOT NULL,
    is_active BOOLEAN DEFAULT true,
    max_retries INT DEFAULT 3 CHECK (max_retries >= 0 AND max_retries <= 10),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create webhook_events table for queuing webhook deliveries
CREATE TABLE IF NOT EXISTS webhook_events (
    id SERIAL PRIMARY KEY,
    endpoint_id INT NOT NULL REFERENCES webhook_endpoints(id) ON DELETE CASCADE,
    event_type VARCHAR(100) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'delivered', 'failed')),
    attempts INT DEFAULT 0,
    last_attempt TIMESTAMP WITH TIME ZONE,
    last_error TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    CONSTRAINT valid_attempts CHECK (attempts >= 0)
);

-- Indexes for performance
CREATE INDEX idx_webhook_endpoints_events ON webhook_endpoints USING GIN (events);
CREATE INDEX idx_webhook_endpoints_active ON webhook_endpoints(is_active) WHERE is_active = true;
CREATE INDEX idx_webhook_events_status ON webhook_events(status, created_at) WHERE status = 'pending';
CREATE INDEX idx_webhook_events_endpoint ON webhook_events(endpoint_id);

-- Comments for documentation
COMMENT ON TABLE webhook_endpoints IS 'Stores registered webhook endpoints';
COMMENT ON TABLE webhook_events IS 'Queue for webhook events to be delivered';

COMMENT ON COLUMN webhook_endpoints.events IS 'Array of event types this endpoint subscribes to';
COMMENT ON COLUMN webhook_endpoints.max_retries IS 'Maximum number of retry attempts for failed deliveries';
COMMENT ON COLUMN webhook_events.payload IS 'JSON payload to be sent to the webhook endpoint';
COMMENT ON COLUMN webhook_events.status IS 'Current status of the webhook delivery';

-- Grant permissions to app_writer role
GRANT ALL PRIVILEGES ON webhook_endpoints TO app_writer;
GRANT ALL PRIVILEGES ON webhook_events TO app_writer;
GRANT ALL PRIVILEGES ON webhook_endpoints_id_seq TO app_writer;
GRANT ALL PRIVILEGES ON webhook_events_id_seq TO app_writer;