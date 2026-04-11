DROP INDEX IF EXISTS idx_message_rule_violation_unique_message_id;

ALTER TABLE message_rule_violation DROP CONSTRAINT IF EXISTS fk_message_rule_violation_message_id;
DROP INDEX IF EXISTS idx_message_rule_violation_message_id;
ALTER TABLE message_rule_violation DROP COLUMN IF EXISTS message_id;

ALTER TABLE conversations DROP CONSTRAINT IF EXISTS fk_conversations_latest_message_id;
DROP INDEX IF EXISTS idx_conversations_latest_message_id;
ALTER TABLE conversations DROP COLUMN IF EXISTS latest_message_id;

ALTER TABLE messages DROP CONSTRAINT IF EXISTS fk_messages_parent_id;
DROP INDEX IF EXISTS idx_messages_parent_id;
ALTER TABLE messages DROP COLUMN IF EXISTS parent_id;

DROP INDEX IF EXISTS idx_messages_id_unique;
ALTER TABLE messages ALTER COLUMN id DROP DEFAULT;
ALTER TABLE messages DROP COLUMN IF EXISTS id;
DROP SEQUENCE IF EXISTS messages_id_seq;
