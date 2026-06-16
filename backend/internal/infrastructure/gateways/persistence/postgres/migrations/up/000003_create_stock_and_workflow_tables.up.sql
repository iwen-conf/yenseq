CREATE TABLE IF NOT EXISTS stock_counts (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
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

CREATE INDEX IF NOT EXISTS idx_stock_counts_status ON stock_counts (status);
CREATE INDEX IF NOT EXISTS idx_stock_counts_warehouse_id ON stock_counts (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_stock_counts_occurred_at ON stock_counts (occurred_at);
CREATE INDEX IF NOT EXISTS idx_stock_counts_created_by ON stock_counts (created_by);
CREATE INDEX IF NOT EXISTS idx_stock_counts_submitted_by ON stock_counts (submitted_by);
CREATE INDEX IF NOT EXISTS idx_stock_counts_approved_by ON stock_counts (approved_by);
CREATE INDEX IF NOT EXISTS idx_stock_counts_canceled_by ON stock_counts (canceled_by);

CREATE TABLE IF NOT EXISTS stock_count_lines (
    id TEXT PRIMARY KEY,
    stock_count_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    count_qty BIGINT NOT NULL DEFAULT 0,
    snapshot_qty BIGINT NOT NULL DEFAULT 0,
    difference_qty BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stock_count_lines_stock_count_id ON stock_count_lines (stock_count_id);
CREATE INDEX IF NOT EXISTS idx_stock_count_lines_product_id ON stock_count_lines (product_id);

CREATE TABLE IF NOT EXISTS stock_adjusts (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    status TEXT NOT NULL,
    warehouse_id TEXT NOT NULL,
    warehouse_name TEXT NOT NULL,
    reason TEXT NOT NULL,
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

CREATE INDEX IF NOT EXISTS idx_stock_adjusts_status ON stock_adjusts (status);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_warehouse_id ON stock_adjusts (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_occurred_at ON stock_adjusts (occurred_at);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_created_by ON stock_adjusts (created_by);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_submitted_by ON stock_adjusts (submitted_by);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_approved_by ON stock_adjusts (approved_by);
CREATE INDEX IF NOT EXISTS idx_stock_adjusts_canceled_by ON stock_adjusts (canceled_by);

CREATE TABLE IF NOT EXISTS stock_adjust_lines (
    id TEXT PRIMARY KEY,
    stock_adjust_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL,
    qty_delta BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stock_adjust_lines_stock_adjust_id ON stock_adjust_lines (stock_adjust_id);
CREATE INDEX IF NOT EXISTS idx_stock_adjust_lines_product_id ON stock_adjust_lines (product_id);

CREATE TABLE IF NOT EXISTS stock_movements (
    id TEXT PRIMARY KEY,
    movement_type TEXT NOT NULL,
    store_id TEXT,
    org_node_id TEXT,
    warehouse_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    qty_delta BIGINT NOT NULL,
    unit_cost_cents BIGINT NOT NULL DEFAULT 0,
    doc_type TEXT NOT NULL,
    doc_id TEXT NOT NULL,
    doc_no TEXT NOT NULL,
    occurred_at TIMESTAMPTZ NOT NULL,
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stock_movements_movement_type ON stock_movements (movement_type);
CREATE INDEX IF NOT EXISTS idx_stock_movements_store ON stock_movements (store_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_org ON stock_movements (org_node_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_warehouse_id ON stock_movements (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_product_id ON stock_movements (product_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_doc_id ON stock_movements (doc_id);
CREATE INDEX IF NOT EXISTS idx_stock_movements_doc_no ON stock_movements (doc_no);
CREATE INDEX IF NOT EXISTS idx_stock_movements_occurred_at ON stock_movements (occurred_at);
CREATE INDEX IF NOT EXISTS idx_stock_movements_created_by ON stock_movements (created_by);

CREATE TABLE IF NOT EXISTS order_requests (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    store_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    status TEXT NOT NULL,
    total_amount_cents BIGINT NOT NULL DEFAULT 0,
    remark TEXT NOT NULL DEFAULT '',
    evidence_attachments TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_or_store ON order_requests (store_id);
CREATE INDEX IF NOT EXISTS idx_order_requests_org_node_id ON order_requests (org_node_id);
CREATE INDEX IF NOT EXISTS idx_or_status ON order_requests (status);
CREATE INDEX IF NOT EXISTS idx_order_requests_created_by ON order_requests (created_by);

CREATE TABLE IF NOT EXISTS order_request_items (
    id TEXT PRIMARY KEY,
    request_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    quantity NUMERIC(18,4) NOT NULL,
    unit_price_cents BIGINT,
    remark TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_or_items_req ON order_request_items (request_id);
CREATE INDEX IF NOT EXISTS idx_order_request_items_product_id ON order_request_items (product_id);

CREATE TABLE IF NOT EXISTS store_transfers (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    from_store_id TEXT NOT NULL,
    to_store_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    status TEXT NOT NULL,
    total_amount_cents BIGINT NOT NULL DEFAULT 0,
    remark TEXT NOT NULL DEFAULT '',
    evidence_attachments TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_store_transfers_from_store_id ON store_transfers (from_store_id);
CREATE INDEX IF NOT EXISTS idx_store_transfers_to_store_id ON store_transfers (to_store_id);
CREATE INDEX IF NOT EXISTS idx_store_transfers_org_node_id ON store_transfers (org_node_id);
CREATE INDEX IF NOT EXISTS idx_store_transfers_status ON store_transfers (status);
CREATE INDEX IF NOT EXISTS idx_store_transfers_created_by ON store_transfers (created_by);

CREATE TABLE IF NOT EXISTS store_transfer_items (
    id TEXT PRIMARY KEY,
    transfer_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    quantity NUMERIC(18,4) NOT NULL,
    unit_price_cents BIGINT,
    remark TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_store_transfer_items_transfer_id ON store_transfer_items (transfer_id);
CREATE INDEX IF NOT EXISTS idx_store_transfer_items_product_id ON store_transfer_items (product_id);

CREATE TABLE IF NOT EXISTS stock_damages (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    store_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    status TEXT NOT NULL,
    total_amount_cents BIGINT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT '',
    remark TEXT NOT NULL DEFAULT '',
    evidence_attachments TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stock_damages_store_id ON stock_damages (store_id);
CREATE INDEX IF NOT EXISTS idx_stock_damages_org_node_id ON stock_damages (org_node_id);
CREATE INDEX IF NOT EXISTS idx_stock_damages_status ON stock_damages (status);
CREATE INDEX IF NOT EXISTS idx_stock_damages_created_by ON stock_damages (created_by);

CREATE TABLE IF NOT EXISTS stock_damage_items (
    id TEXT PRIMARY KEY,
    damage_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    quantity NUMERIC(18,4) NOT NULL,
    unit_price_cents BIGINT,
    remark TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_stock_damage_items_damage_id ON stock_damage_items (damage_id);
CREATE INDEX IF NOT EXISTS idx_stock_damage_items_product_id ON stock_damage_items (product_id);

CREATE TABLE IF NOT EXISTS ad_hoc_purchases (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    store_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    status TEXT NOT NULL,
    total_amount_cents BIGINT NOT NULL DEFAULT 0,
    reason TEXT NOT NULL DEFAULT '',
    remark TEXT NOT NULL DEFAULT '',
    evidence_attachments TEXT NOT NULL DEFAULT '[]',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchases_store_id ON ad_hoc_purchases (store_id);
CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchases_org_node ON ad_hoc_purchases (org_node_id);
CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchases_kind ON ad_hoc_purchases (kind);
CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchases_status ON ad_hoc_purchases (status);
CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchases_created_by ON ad_hoc_purchases (created_by);

CREATE TABLE IF NOT EXISTS ad_hoc_purchase_items (
    id TEXT PRIMARY KEY,
    purchase_id TEXT NOT NULL,
    product_id TEXT NOT NULL,
    quantity NUMERIC(18,4) NOT NULL,
    unit_price_cents BIGINT,
    remark TEXT NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchase_items_purchase_id ON ad_hoc_purchase_items (purchase_id);
CREATE INDEX IF NOT EXISTS idx_ad_hoc_purchase_items_product_id ON ad_hoc_purchase_items (product_id);

CREATE TABLE IF NOT EXISTS shipments (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL,
    biz_type TEXT NOT NULL,
    biz_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    from_store_id TEXT,
    to_store_id TEXT NOT NULL,
    status TEXT NOT NULL,
    carrier TEXT NOT NULL DEFAULT '',
    tracking_no TEXT NOT NULL DEFAULT '',
    remark TEXT NOT NULL DEFAULT '',
    allocated_by TEXT NOT NULL DEFAULT '',
    allocated_at TIMESTAMPTZ,
    shipped_by TEXT NOT NULL DEFAULT '',
    shipped_at TIMESTAMPTZ,
    received_by TEXT NOT NULL DEFAULT '',
    received_at TIMESTAMPTZ,
    receipt_attachments TEXT NOT NULL DEFAULT '[]',
    received_package_count BIGINT NOT NULL DEFAULT 0,
    receipt_variance TEXT NOT NULL DEFAULT '',
    created_by TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_shipments_biz ON shipments (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_shipments_biz ON shipments (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_shipments_org ON shipments (org_node_id);
CREATE INDEX IF NOT EXISTS idx_shipments_to ON shipments (to_store_id);
CREATE INDEX IF NOT EXISTS idx_shipments_status ON shipments (status);

CREATE TABLE IF NOT EXISTS workflow_definitions (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL,
    version BIGINT NOT NULL,
    name TEXT NOT NULL,
    body_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_wf_def_code_version ON workflow_definitions (code, version);
CREATE INDEX IF NOT EXISTS idx_workflow_definitions_status ON workflow_definitions (status);

CREATE TABLE IF NOT EXISTS workflow_instances (
    id TEXT PRIMARY KEY,
    definition_id TEXT NOT NULL,
    definition_code TEXT NOT NULL,
    definition_version BIGINT NOT NULL,
    definition_snapshot JSONB NOT NULL DEFAULT '{}'::jsonb,
    biz_type TEXT NOT NULL,
    biz_id TEXT NOT NULL,
    biz_org_node_id TEXT NOT NULL,
    current_node TEXT NOT NULL,
    status TEXT NOT NULL,
    context_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    started_by TEXT NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_workflow_instances_definition_id ON workflow_instances (definition_id);
CREATE INDEX IF NOT EXISTS idx_wf_inst_biz ON workflow_instances (biz_type, biz_id);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_biz_org_node_id ON workflow_instances (biz_org_node_id);
CREATE INDEX IF NOT EXISTS idx_wf_inst_status ON workflow_instances (status);
CREATE INDEX IF NOT EXISTS idx_workflow_instances_started_by ON workflow_instances (started_by);

CREATE TABLE IF NOT EXISTS workflow_tasks (
    id TEXT PRIMARY KEY,
    instance_id TEXT NOT NULL,
    node TEXT NOT NULL,
    assignee_type TEXT NOT NULL,
    assignee_ref TEXT NOT NULL,
    candidate_user_id TEXT,
    status TEXT NOT NULL,
    action TEXT NOT NULL DEFAULT '',
    comment TEXT NOT NULL DEFAULT '',
    acted_by TEXT NOT NULL DEFAULT '',
    acted_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_wf_task_inst ON workflow_tasks (instance_id);
CREATE INDEX IF NOT EXISTS idx_wf_task_candidate ON workflow_tasks (candidate_user_id, status);
