-- Ensure ID backfills are complete before enforcing stricter constraints.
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

ALTER TABLE conversations
    ALTER COLUMN latest_message_id SET NOT NULL;

ALTER TABLE message_rule_violation
    ALTER COLUMN message_id SET NOT NULL;

-- Retire SHA-based relational integrity for violations.
ALTER TABLE message_rule_violation
    DROP CONSTRAINT IF EXISTS message_rule_violation_message_sha256_fkey;

-- Move dedupe enforcement to message_id keying.
ALTER TABLE message_rule_violation
    DROP CONSTRAINT IF EXISTS message_rule_violation_frozen_policy_id_rule_index_message_sha256_key;

DROP INDEX IF EXISTS idx_message_rule_violation_unique_message_id;

ALTER TABLE message_rule_violation
    ADD CONSTRAINT message_rule_violation_frozen_policy_id_rule_index_message_id_key
    UNIQUE (frozen_policy_id, rule_index, message_id);
