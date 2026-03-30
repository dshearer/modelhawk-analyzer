CREATE TABLE IF NOT EXISTS messages (
    sha256 BYTEA PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL,
    content JSONB NOT NULL,
    parent_sha256 BYTEA,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_messages_sha256 ON messages(sha256);

CREATE TABLE IF NOT EXISTS conversations (
    id SERIAL PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    latest_message_sha256 BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_conversations_app ON conversations(app);