CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    sha256 BYTEA UNIQUE NOT NULL, -- SHA-256 hash of (content, app, parent_sha256)
    app VARCHAR(255) NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL,
    content JSONB NOT NULL,
    parent_id INT DEFAULT NULL REFERENCES messages(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS conversations (
    id SERIAL PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    latest_message_id INT NOT NULL REFERENCES messages(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_conversations_app ON conversations(app);