DROP INDEX IF EXISTS uniq_purchase_inbound_idempotency;
DROP INDEX IF EXISTS idx_purchase_inbound_action_idempotencies_document;
DROP INDEX IF EXISTS uniq_purchase_inbound_action_idempotency;
DROP TABLE IF EXISTS purchase_inbound_action_idempotencies;

ALTER TABLE purchase_inbounds
    DROP COLUMN IF EXISTS idempotency_fingerprint,
    DROP COLUMN IF EXISTS idempotency_key;
