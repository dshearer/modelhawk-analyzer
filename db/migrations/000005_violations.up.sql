CREATE TABLE IF NOT EXISTS frozen_policy (
    id SERIAL PRIMARY KEY,
    policy_name VARCHAR(255) NOT NULL,
    content JSONB NOT NULL,
    sha256 BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (sha256)
);

CREATE TABLE IF NOT EXISTS message_rule_violation (
    id SERIAL PRIMARY KEY,
    frozen_policy_id INT NOT NULL REFERENCES frozen_policy(id),
    rule_index INT NOT NULL,
    message_id INT NOT NULL REFERENCES messages(id),
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (frozen_policy_id, rule_index, message_id)
);

CREATE TABLE IF NOT EXISTS conversation_rule_violation (
    id SERIAL PRIMARY KEY,
    frozen_policy_id INT NOT NULL REFERENCES frozen_policy(id),
    rule_index INT NOT NULL,
    conversation_id INT NOT NULL REFERENCES conversations(id),
    description TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (frozen_policy_id, rule_index, conversation_id)
);