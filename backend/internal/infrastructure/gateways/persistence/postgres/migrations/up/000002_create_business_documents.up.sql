CREATE TABLE IF NOT EXISTS purchase_inbounds (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    supplier_id TEXT NOT NULL,
    supplier_name TEXT NOT NULL,
    store_id TEXT,
    org_node_id TEXT,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
    amount_excl_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_total_cents BIGINT NOT NULL DEFAULT 0,
    due_at TIMESTAMPTZ NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    remark TEXT NOT NULL DEFAULT '',
    evidence_attachments TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    submitted_by TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    approved_by TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    canceled_by TEXT NOT NULL DEFAULT '',
    canceled_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00'
);

CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_status ON purchase_inbounds (status);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_supplier_id ON purchase_inbounds (supplier_id);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_store ON purchase_inbounds (store_id);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_org ON purchase_inbounds (org_node_id);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_warehouse_id ON purchase_inbounds (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_due_at ON purchase_inbounds (due_at);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_occurred_at ON purchase_inbounds (occurred_at);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_created_by ON purchase_inbounds (created_by);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_submitted_by ON purchase_inbounds (submitted_by);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_approved_by ON purchase_inbounds (approved_by);
CREATE INDEX IF NOT EXISTS idx_purchase_inbounds_canceled_by ON purchase_inbounds (canceled_by);

CREATE TABLE IF NOT EXISTS purchase_inbound_lines (
    id TEXT PRIMARY KEY,
    purchase_inbound_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    qty BIGINT NOT NULL,
    unit_price_cents BIGINT NOT NULL,
    tax_mode TEXT NOT NULL,
    tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    line_subtotal_cents BIGINT NOT NULL DEFAULT 0,
    line_tax_cents BIGINT NOT NULL DEFAULT 0,
    line_total_cents BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_purchase_inbound_lines_purchase_inbound_id ON purchase_inbound_lines (purchase_inbound_id);
CREATE INDEX IF NOT EXISTS idx_purchase_inbound_lines_product_id ON purchase_inbound_lines (product_id);

CREATE TABLE IF NOT EXISTS purchase_returns (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    source_doc_type TEXT NOT NULL,
    source_doc_id TEXT NOT NULL,
    source_doc_no TEXT NOT NULL,
    supplier_id TEXT NOT NULL,
    supplier_name TEXT NOT NULL,
    store_id TEXT,
    org_node_id TEXT,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
    amount_excl_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_total_cents BIGINT NOT NULL DEFAULT 0,
    due_at TIMESTAMPTZ NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    remark TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    submitted_by TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    approved_by TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    canceled_by TEXT NOT NULL DEFAULT '',
    canceled_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00'
);

CREATE INDEX IF NOT EXISTS idx_purchase_returns_status ON purchase_returns (status);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_source_doc_type ON purchase_returns (source_doc_type);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_source_doc_id ON purchase_returns (source_doc_id);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_source_doc_no ON purchase_returns (source_doc_no);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_supplier_id ON purchase_returns (supplier_id);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_store ON purchase_returns (store_id);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_org ON purchase_returns (org_node_id);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_warehouse_id ON purchase_returns (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_due_at ON purchase_returns (due_at);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_occurred_at ON purchase_returns (occurred_at);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_created_by ON purchase_returns (created_by);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_submitted_by ON purchase_returns (submitted_by);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_approved_by ON purchase_returns (approved_by);
CREATE INDEX IF NOT EXISTS idx_purchase_returns_canceled_by ON purchase_returns (canceled_by);

CREATE TABLE IF NOT EXISTS purchase_return_lines (
    id TEXT PRIMARY KEY,
    purchase_return_id TEXT NOT NULL,
    source_line_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    qty BIGINT NOT NULL,
    unit_price_cents BIGINT NOT NULL,
    tax_mode TEXT NOT NULL,
    tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    line_subtotal_cents BIGINT NOT NULL DEFAULT 0,
    line_tax_cents BIGINT NOT NULL DEFAULT 0,
    line_total_cents BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_purchase_return_lines_purchase_return_id ON purchase_return_lines (purchase_return_id);
CREATE INDEX IF NOT EXISTS idx_purchase_return_lines_source_line_id ON purchase_return_lines (source_line_id);
CREATE INDEX IF NOT EXISTS idx_purchase_return_lines_product_id ON purchase_return_lines (product_id);

CREATE TABLE IF NOT EXISTS sales_outbounds (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    customer_id TEXT NOT NULL,
    customer_name TEXT NOT NULL,
    store_id TEXT,
    org_node_id TEXT,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
    amount_excl_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_total_cents BIGINT NOT NULL DEFAULT 0,
    due_at TIMESTAMPTZ NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    remark TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    submitted_by TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    approved_by TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    canceled_by TEXT NOT NULL DEFAULT '',
    canceled_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00'
);

CREATE INDEX IF NOT EXISTS idx_sales_outbounds_status ON sales_outbounds (status);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_customer_id ON sales_outbounds (customer_id);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_store ON sales_outbounds (store_id);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_org ON sales_outbounds (org_node_id);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_warehouse_id ON sales_outbounds (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_due_at ON sales_outbounds (due_at);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_occurred_at ON sales_outbounds (occurred_at);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_created_by ON sales_outbounds (created_by);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_submitted_by ON sales_outbounds (submitted_by);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_approved_by ON sales_outbounds (approved_by);
CREATE INDEX IF NOT EXISTS idx_sales_outbounds_canceled_by ON sales_outbounds (canceled_by);

CREATE TABLE IF NOT EXISTS sales_outbound_lines (
    id TEXT PRIMARY KEY,
    sales_outbound_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    qty BIGINT NOT NULL,
    unit_price_cents BIGINT NOT NULL,
    unit_cost_cents BIGINT NOT NULL DEFAULT 0,
    tax_mode TEXT NOT NULL,
    tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    line_subtotal_cents BIGINT NOT NULL DEFAULT 0,
    line_tax_cents BIGINT NOT NULL DEFAULT 0,
    line_total_cents BIGINT NOT NULL DEFAULT 0,
    line_cost_cents BIGINT NOT NULL DEFAULT 0,
    line_gross_profit_cents BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sales_outbound_lines_sales_outbound_id ON sales_outbound_lines (sales_outbound_id);
CREATE INDEX IF NOT EXISTS idx_sales_outbound_lines_product_id ON sales_outbound_lines (product_id);

CREATE TABLE IF NOT EXISTS sales_returns (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    source_doc_type TEXT NOT NULL,
    source_doc_id TEXT NOT NULL,
    source_doc_no TEXT NOT NULL,
    customer_id TEXT NOT NULL,
    customer_name TEXT NOT NULL,
    store_id TEXT,
    org_node_id TEXT,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
    amount_excl_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_tax_cents BIGINT NOT NULL DEFAULT 0,
    amount_total_cents BIGINT NOT NULL DEFAULT 0,
    due_at TIMESTAMPTZ NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    remark TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    submitted_by TEXT NOT NULL DEFAULT '',
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    approved_by TEXT NOT NULL DEFAULT '',
    approved_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    canceled_by TEXT NOT NULL DEFAULT '',
    canceled_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00',
    completed_at TIMESTAMPTZ NOT NULL DEFAULT '0001-01-01 00:00:00+00'
);

CREATE INDEX IF NOT EXISTS idx_sales_returns_status ON sales_returns (status);
CREATE INDEX IF NOT EXISTS idx_sales_returns_source_doc_type ON sales_returns (source_doc_type);
CREATE INDEX IF NOT EXISTS idx_sales_returns_source_doc_id ON sales_returns (source_doc_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_source_doc_no ON sales_returns (source_doc_no);
CREATE INDEX IF NOT EXISTS idx_sales_returns_customer_id ON sales_returns (customer_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_store ON sales_returns (store_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_org ON sales_returns (org_node_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_warehouse_id ON sales_returns (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_sales_returns_due_at ON sales_returns (due_at);
CREATE INDEX IF NOT EXISTS idx_sales_returns_occurred_at ON sales_returns (occurred_at);
CREATE INDEX IF NOT EXISTS idx_sales_returns_created_by ON sales_returns (created_by);
CREATE INDEX IF NOT EXISTS idx_sales_returns_submitted_by ON sales_returns (submitted_by);
CREATE INDEX IF NOT EXISTS idx_sales_returns_approved_by ON sales_returns (approved_by);
CREATE INDEX IF NOT EXISTS idx_sales_returns_canceled_by ON sales_returns (canceled_by);

CREATE TABLE IF NOT EXISTS sales_return_lines (
    id TEXT PRIMARY KEY,
    sales_return_id TEXT NOT NULL,
    source_line_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    qty BIGINT NOT NULL,
    unit_price_cents BIGINT NOT NULL,
    unit_cost_cents BIGINT NOT NULL DEFAULT 0,
    tax_mode TEXT NOT NULL,
    tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    line_subtotal_cents BIGINT NOT NULL DEFAULT 0,
    line_tax_cents BIGINT NOT NULL DEFAULT 0,
    line_total_cents BIGINT NOT NULL DEFAULT 0,
    line_cost_cents BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_sales_return_lines_sales_return_id ON sales_return_lines (sales_return_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_lines_source_line_id ON sales_return_lines (source_line_id);
CREATE INDEX IF NOT EXISTS idx_sales_return_lines_product_id ON sales_return_lines (product_id);
