ALTER TABLE purchase_inbounds
    ADD COLUMN IF NOT EXISTS idempotency_key TEXT,
    ADD COLUMN IF NOT EXISTS idempotency_fingerprint TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_inbound_idempotency
    ON purchase_inbounds (created_by, idempotency_key)
    WHERE idempotency_key IS NOT NULL;

CREATE TABLE IF NOT EXISTS purchase_inbound_action_idempotencies (
    id TEXT PRIMARY KEY,
    created_by TEXT NOT NULL,
    idempotency_key TEXT NOT NULL,
    document_id TEXT NOT NULL,
    action TEXT NOT NULL,
    fingerprint TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_purchase_inbound_action_idempotency
    ON purchase_inbound_action_idempotencies (created_by, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_purchase_inbound_action_idempotencies_document
    ON purchase_inbound_action_idempotencies (document_id, action);
