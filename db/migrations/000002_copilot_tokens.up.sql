CREATE TABLE IF NOT EXISTS copilot_runtime_tokens (
    id SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    runtime_token TEXT NOT NULL,
    base_url TEXT NOT NULL,
    source TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
