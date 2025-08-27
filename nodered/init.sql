-- Create the events table with all required columns for Node-RED flows
-- This table is used by Node-RED to store both API events and system metrics
CREATE TABLE IF NOT EXISTS events (
    time TIMESTAMPTZ NOT NULL,
    event_type TEXT,
    event_source TEXT,
    endpoint TEXT,
    method TEXT,
    query_params JSONB,
    payload JSONB,
    metadata JSONB,
    ip_address TEXT,
    cpu_usage DOUBLE PRECISION,
    memory_usage DOUBLE PRECISION,
    temperature DOUBLE PRECISION,
    status TEXT
);

-- Convert to hypertable for TimescaleDB optimization
SELECT create_hypertable('events', 'time', if_not_exists => TRUE);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_events_event_type ON events (event_type);
CREATE INDEX IF NOT EXISTS idx_events_time_desc ON events (time DESC);
CREATE INDEX IF NOT EXISTS idx_events_event_source ON events (event_source);