ALTER TABLE message_rule_violation
    DROP CONSTRAINT IF EXISTS message_rule_violation_frozen_policy_id_rule_index_message_id_key;

CREATE UNIQUE INDEX IF NOT EXISTS idx_message_rule_violation_unique_message_id
ON message_rule_violation(frozen_policy_id, rule_index, message_id)
WHERE message_id IS NOT NULL;

ALTER TABLE message_rule_violation
    ADD CONSTRAINT message_rule_violation_frozen_policy_id_rule_index_message_sha256_key
    UNIQUE (frozen_policy_id, rule_index, message_sha256);

ALTER TABLE message_rule_violation
    ADD CONSTRAINT message_rule_violation_message_sha256_fkey
    FOREIGN KEY (message_sha256) REFERENCES messages(sha256);

ALTER TABLE message_rule_violation
    ALTER COLUMN message_id DROP NOT NULL;

ALTER TABLE conversations
    ALTER COLUMN latest_message_id DROP NOT NULL;
