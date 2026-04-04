DROP INDEX IF EXISTS idx_policy_conversation_evals_conversation_id;
DROP INDEX IF EXISTS idx_policy_conversation_evals_policy_id;
DROP TABLE IF EXISTS policy_conversation_evals;

DROP INDEX IF EXISTS idx_policy_message_evals_message_id;
DROP INDEX IF EXISTS idx_policy_message_evals_policy_id;
DROP TABLE IF EXISTS policy_message_evals;

DROP TABLE IF EXISTS alerts;

DROP TABLE IF EXISTS conversation_policies;

DROP TABLE IF EXISTS message_policies;