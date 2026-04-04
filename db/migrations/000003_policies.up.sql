CREATE TABLE IF NOT EXISTS message_policies (
    id SERIAL PRIMARY KEY,
    policy TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS conversation_policies (
    id SERIAL PRIMARY KEY,
    policy TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS alerts (
    id SERIAL PRIMARY KEY,
    violation_description TEXT NOT NULL,
    dismissed BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS policy_message_evals (
    id SERIAL PRIMARY KEY,
    message_policy_id INT NOT NULL REFERENCES message_policies(id),
    message_sha256 BYTEA NOT NULL REFERENCES messages(sha256),
    alert_id INT REFERENCES alerts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_policy_message_evals_policy_id ON policy_message_evals(message_policy_id);
CREATE INDEX IF NOT EXISTS idx_policy_message_evals_message_sha256 ON policy_message_evals(message_sha256);

CREATE TABLE IF NOT EXISTS policy_conversation_evals (
    id SERIAL PRIMARY KEY,
    conversation_policy_id INT NOT NULL REFERENCES conversation_policies(id),
    conversation_id INT NOT NULL REFERENCES conversations(id),
    alert_id INT REFERENCES alerts(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_policy_conversation_evals_policy_id ON policy_conversation_evals(conversation_policy_id);
CREATE INDEX IF NOT EXISTS idx_policy_conversation_evals_conversation_id ON policy_conversation_evals(conversation_id);