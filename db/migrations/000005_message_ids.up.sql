ALTER TABLE messages ADD COLUMN IF NOT EXISTS id BIGINT;

CREATE SEQUENCE IF NOT EXISTS messages_id_seq;
ALTER SEQUENCE messages_id_seq OWNED BY messages.id;
ALTER TABLE messages ALTER COLUMN id SET DEFAULT nextval('messages_id_seq');

UPDATE messages
SET id = nextval('messages_id_seq')
WHERE id IS NULL;

SELECT setval('messages_id_seq', COALESCE((SELECT MAX(id) FROM messages), 0) + 1, false);

ALTER TABLE messages ALTER COLUMN id SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_messages_id_unique ON messages(id);

ALTER TABLE messages ADD COLUMN IF NOT EXISTS parent_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_messages_parent_id ON messages(parent_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_messages_parent_id'
    ) THEN
        ALTER TABLE messages
            ADD CONSTRAINT fk_messages_parent_id
            FOREIGN KEY (parent_id) REFERENCES messages(id);
    END IF;
END $$;

ALTER TABLE conversations ADD COLUMN IF NOT EXISTS latest_message_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_conversations_latest_message_id ON conversations(latest_message_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_conversations_latest_message_id'
    ) THEN
        ALTER TABLE conversations
            ADD CONSTRAINT fk_conversations_latest_message_id
            FOREIGN KEY (latest_message_id) REFERENCES messages(id);
    END IF;
END $$;

ALTER TABLE message_rule_violation ADD COLUMN IF NOT EXISTS message_id BIGINT;
CREATE INDEX IF NOT EXISTS idx_message_rule_violation_message_id ON message_rule_violation(message_id);

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'fk_message_rule_violation_message_id'
    ) THEN
        ALTER TABLE message_rule_violation
            ADD CONSTRAINT fk_message_rule_violation_message_id
            FOREIGN KEY (message_id) REFERENCES messages(id);
    END IF;
END $$;

UPDATE messages child
SET parent_id = parent.id
FROM messages parent
WHERE child.parent_sha256 = parent.sha256
  AND child.parent_id IS NULL;

UPDATE conversations c
SET latest_message_id = m.id
FROM messages m
WHERE c.latest_message_sha256 = m.sha256
  AND c.latest_message_id IS NULL;

UPDATE message_rule_violation mrv
SET message_id = m.id
FROM messages m
WHERE mrv.message_sha256 = m.sha256
  AND mrv.message_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS idx_message_rule_violation_unique_message_id
ON message_rule_violation(frozen_policy_id, rule_index, message_id)
WHERE message_id IS NOT NULL;
