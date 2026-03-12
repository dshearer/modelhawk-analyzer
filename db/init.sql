-- Database initialization script
-- This file is automatically executed by PostgreSQL on first startup

CREATE TABLE IF NOT EXISTS responses (
    id SERIAL PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    context JSONB NOT NULL,
    message JSONB NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_responses_app_sent_t ON responses(app, sent_at);

CREATE TABLE IF NOT EXISTS tool_calls (
    id SERIAL PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    params JSONB NOT NULL,
    args JSONB NOT NULL,
    result TEXT,
    called_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_tool_calls_app_name_called_at ON tool_calls(app, name, called_at);