CREATE TABLE IF NOT EXISTS messages (
    id SERIAL PRIMARY KEY,
    app VARCHAR(255) NOT NULL,
    content JSONB NOT NULL, -- content contains timestamp
    content_sha256 BYTEA NOT NULL,
    parent_id INT DEFAULT NULL REFERENCES messages(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE VIEW conversations AS
SELECT app, max((content->>'timestamp')::timestamptz) AS last_message_sent_at
FROM messages
GROUP BY app;

CREATE INDEX IF NOT EXISTS idx_messages_parent_id ON messages(parent_id);

CREATE INDEX IF NOT EXISTS idx_messages_app ON messages(app);

CREATE INDEX IF NOT EXISTS idx_messages_app_content_sha256_parent_id ON messages(app, content_sha256, parent_id);