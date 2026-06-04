CREATE TABLE IF NOT EXISTS audit_logs (
    id TEXT PRIMARY KEY,
    action TEXT NOT NULL,
    doc_type TEXT NOT NULL,
    doc_id TEXT NOT NULL,
    doc_no TEXT NOT NULL,
    actor_id TEXT NOT NULL,
    detail_json TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_logs_action ON audit_logs (action);
CREATE INDEX IF NOT EXISTS idx_audit_logs_doc_type ON audit_logs (doc_type);
CREATE INDEX IF NOT EXISTS idx_audit_logs_doc_id ON audit_logs (doc_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_doc_no ON audit_logs (doc_no);
CREATE INDEX IF NOT EXISTS idx_audit_logs_actor_id ON audit_logs (actor_id);
CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs (created_at);

CREATE TABLE IF NOT EXISTS audit_changes (
    id TEXT PRIMARY KEY,
    audit_id TEXT NOT NULL,
    field_path TEXT NOT NULL,
    before_val TEXT NOT NULL DEFAULT '',
    after_val TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_audit_changes_log ON audit_changes (audit_id);

CREATE TABLE IF NOT EXISTS ai_query_logs (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    question TEXT NOT NULL,
    generated_sql TEXT NOT NULL DEFAULT '',
    executed_sql TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    reject_reason TEXT NOT NULL DEFAULT '',
    row_count BIGINT NOT NULL DEFAULT 0,
    duration_ms BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_query_logs_user ON ai_query_logs (user_id);
CREATE INDEX IF NOT EXISTS idx_ai_query_logs_status ON ai_query_logs (status);
CREATE INDEX IF NOT EXISTS idx_ai_query_logs_created ON ai_query_logs (created_at);

CREATE TABLE IF NOT EXISTS freight_records (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    biz_type TEXT NOT NULL,
    biz_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    carrier TEXT NOT NULL DEFAULT '',
    tracking_no TEXT NOT NULL DEFAULT '',
    amount_cents BIGINT NOT NULL DEFAULT 0,
    payment_status TEXT NOT NULL,
    paid_at TIMESTAMPTZ,
    payer_user_id TEXT,
    remark TEXT NOT NULL DEFAULT '',
    attachment_url TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_freight_biz ON freight_records (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_freight_records_org_node_id ON freight_records (org_node_id);
CREATE INDEX IF NOT EXISTS idx_freight_records_payment_status ON freight_records (payment_status);
CREATE INDEX IF NOT EXISTS idx_freight_records_payer_user_id ON freight_records (payer_user_id);
CREATE INDEX IF NOT EXISTS idx_freight_records_created_by ON freight_records (created_by);
CREATE INDEX IF NOT EXISTS idx_freight_records_deleted_at ON freight_records (deleted_at);

CREATE TABLE IF NOT EXISTS notification_states (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    source_type TEXT NOT NULL,
    source_id TEXT NOT NULL,
    read_at TIMESTAMPTZ,
    dismissed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_notification_state_source ON notification_states (user_id, source_type, source_id);
CREATE INDEX IF NOT EXISTS idx_notification_states_user_read ON notification_states (user_id, read_at);

CREATE TABLE IF NOT EXISTS settlement_ledgers (
    id TEXT PRIMARY KEY,
    direction TEXT NOT NULL,
    counterparty_type TEXT NOT NULL,
    counterparty_id TEXT NOT NULL,
    counterparty_name TEXT NOT NULL,
    source_doc_type TEXT NOT NULL,
    source_doc_id TEXT NOT NULL,
    source_doc_no TEXT NOT NULL,
    currency TEXT NOT NULL,
    amount_due_cents BIGINT NOT NULL DEFAULT 0,
    amount_settled_cents BIGINT NOT NULL DEFAULT 0,
    amount_outstanding_cents BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    due_at TIMESTAMPTZ NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    last_settled_at TIMESTAMPTZ NOT NULL,
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_source_direction ON settlement_ledgers (direction, source_doc_id);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_direction ON settlement_ledgers (direction);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_counterparty_type ON settlement_ledgers (counterparty_type);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_counterparty_id ON settlement_ledgers (counterparty_id);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_counterparty_name ON settlement_ledgers (counterparty_name);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_source_doc_type ON settlement_ledgers (source_doc_type);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_source_doc_id ON settlement_ledgers (source_doc_id);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_source_doc_no ON settlement_ledgers (source_doc_no);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_status ON settlement_ledgers (status);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_due_at ON settlement_ledgers (due_at);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_occurred_at ON settlement_ledgers (occurred_at);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_last_settled_at ON settlement_ledgers (last_settled_at);
CREATE INDEX IF NOT EXISTS idx_settlement_ledgers_created_by ON settlement_ledgers (created_by);

CREATE TABLE IF NOT EXISTS settlement_transactions (
    id TEXT PRIMARY KEY,
    ledger_id TEXT NOT NULL,
    direction TEXT NOT NULL,
    idempotency_key TEXT,
    amount_cents BIGINT NOT NULL DEFAULT 0,
    occurred_at TIMESTAMPTZ NOT NULL,
    remark TEXT NOT NULL DEFAULT '',
    attachments JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uniq_ledger_direction_idempotency
    ON settlement_transactions (ledger_id, direction, idempotency_key);
CREATE INDEX IF NOT EXISTS idx_settlement_transactions_occurred_at ON settlement_transactions (occurred_at);
CREATE INDEX IF NOT EXISTS idx_settlement_transactions_created_by ON settlement_transactions (created_by);

CREATE TABLE IF NOT EXISTS system_settings (
    key TEXT PRIMARY KEY,
    value_json TEXT NOT NULL DEFAULT '',
    updated_by TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_system_settings_updated_by ON system_settings (updated_by);
CREATE INDEX IF NOT EXISTS idx_system_settings_updated_at ON system_settings (updated_at);
