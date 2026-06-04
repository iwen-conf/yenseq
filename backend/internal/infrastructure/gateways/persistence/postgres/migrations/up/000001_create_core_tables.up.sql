CREATE TABLE IF NOT EXISTS users (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    nickname TEXT NOT NULL,
    role TEXT NOT NULL,
    auth_provider TEXT NOT NULL DEFAULT '',
    oidc_subject TEXT,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_oidc_subject
    ON users (oidc_subject)
    WHERE oidc_subject IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
CREATE INDEX IF NOT EXISTS idx_users_role ON users (role);
CREATE INDEX IF NOT EXISTS idx_users_auth_provider ON users (auth_provider);

CREATE TABLE IF NOT EXISTS warehouses (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    name TEXT NOT NULL UNIQUE,
    remark TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_warehouses_status ON warehouses (status);

CREATE TABLE IF NOT EXISTS product_categories (
    id TEXT PRIMARY KEY,
    parent_id TEXT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    depth BIGINT NOT NULL DEFAULT 0,
    coding_prefix TEXT NOT NULL DEFAULT '',
    sku_sequence BIGINT NOT NULL DEFAULT 0,
    sku_padding BIGINT NOT NULL DEFAULT 0,
    sku_separator TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_product_categories_parent_code
    ON product_categories (parent_id, code);
CREATE INDEX IF NOT EXISTS idx_product_categories_name ON product_categories (name);
CREATE INDEX IF NOT EXISTS idx_product_categories_path ON product_categories (path);
CREATE INDEX IF NOT EXISTS idx_product_categories_status ON product_categories (status);

CREATE TABLE IF NOT EXISTS products (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    name TEXT NOT NULL UNIQUE,
    sku_code TEXT NOT NULL DEFAULT '',
    barcode TEXT NOT NULL DEFAULT '',
    category_id TEXT,
    category_name TEXT NOT NULL DEFAULT '',
    unit_name TEXT NOT NULL DEFAULT '',
    default_purchase_price_cents BIGINT NOT NULL DEFAULT 0,
    default_sale_price_cents BIGINT NOT NULL DEFAULT 0,
    default_tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    tax_mode TEXT NOT NULL DEFAULT '',
    low_stock_threshold BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_products_status ON products (status);
CREATE INDEX IF NOT EXISTS idx_products_sku_code ON products (sku_code);
CREATE INDEX IF NOT EXISTS idx_products_barcode ON products (barcode);
CREATE INDEX IF NOT EXISTS idx_products_category_id ON products (category_id);
CREATE INDEX IF NOT EXISTS idx_products_category_name ON products (category_name);

CREATE TABLE IF NOT EXISTS suppliers (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    name TEXT NOT NULL UNIQUE,
    contact_name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    tax_no TEXT NOT NULL DEFAULT '',
    payment_term_days BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_suppliers_status ON suppliers (status);

CREATE TABLE IF NOT EXISTS customers (
    id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    name TEXT NOT NULL UNIQUE,
    contact_name TEXT NOT NULL DEFAULT '',
    phone TEXT NOT NULL DEFAULT '',
    email TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    tax_no TEXT NOT NULL DEFAULT '',
    payment_term_days BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_customers_status ON customers (status);

CREATE TABLE IF NOT EXISTS asset_categories (
    id TEXT PRIMARY KEY,
    parent_id TEXT,
    code TEXT NOT NULL,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    depth BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_asset_categories_parent_code
    ON asset_categories (parent_id, code);
CREATE INDEX IF NOT EXISTS idx_asset_categories_name ON asset_categories (name);
CREATE INDEX IF NOT EXISTS idx_asset_categories_path ON asset_categories (path);
CREATE INDEX IF NOT EXISTS idx_asset_categories_status ON asset_categories (status);

CREATE TABLE IF NOT EXISTS org_nodes (
    id TEXT PRIMARY KEY,
    parent_id TEXT,
    kind TEXT NOT NULL,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    path TEXT NOT NULL,
    depth BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_org_nodes_parent ON org_nodes (parent_id);
CREATE INDEX IF NOT EXISTS idx_org_nodes_kind ON org_nodes (kind);
CREATE INDEX IF NOT EXISTS idx_org_nodes_path ON org_nodes (path);
CREATE INDEX IF NOT EXISTS idx_org_nodes_status ON org_nodes (status);

CREATE TABLE IF NOT EXISTS stores (
    id TEXT PRIMARY KEY,
    org_node_id TEXT NOT NULL UNIQUE,
    warehouse_id TEXT NOT NULL,
    contact TEXT NOT NULL DEFAULT '',
    address TEXT NOT NULL DEFAULT '',
    timezone TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_stores_warehouse_id ON stores (warehouse_id);
CREATE INDEX IF NOT EXISTS idx_stores_status ON stores (status);

CREATE TABLE IF NOT EXISTS user_store_memberships (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    role TEXT NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_usm_user ON user_store_memberships (user_id);
CREATE INDEX IF NOT EXISTS idx_usm_node ON user_store_memberships (org_node_id);

CREATE TABLE IF NOT EXISTS assets (
    id TEXT PRIMARY KEY,
    code TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    category_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    store_id TEXT,
    holder_user_id TEXT,
    status TEXT NOT NULL,
    purchase_date DATE,
    purchase_cost_cents BIGINT NOT NULL DEFAULT 0,
    supplier_id TEXT,
    warranty_until DATE,
    spec_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    remark TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_assets_name ON assets (name);
CREATE INDEX IF NOT EXISTS idx_assets_category_id ON assets (category_id);
CREATE INDEX IF NOT EXISTS idx_assets_org_node_id ON assets (org_node_id);
CREATE INDEX IF NOT EXISTS idx_assets_store_id ON assets (store_id);
CREATE INDEX IF NOT EXISTS idx_assets_holder_user_id ON assets (holder_user_id);
CREATE INDEX IF NOT EXISTS idx_assets_status ON assets (status);

CREATE TABLE IF NOT EXISTS asset_events (
    id TEXT PRIMARY KEY,
    asset_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    from_status TEXT,
    to_status TEXT NOT NULL,
    actor_user_id TEXT NOT NULL,
    biz_ref_type TEXT NOT NULL,
    biz_ref_id TEXT NOT NULL,
    payload_json JSONB NOT NULL DEFAULT '{}'::jsonb,
    occurred_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_asset_events_event_type ON asset_events (event_type);
CREATE INDEX IF NOT EXISTS idx_asset_events_actor_user_id ON asset_events (actor_user_id);
CREATE INDEX IF NOT EXISTS idx_asset_events_asset_occured ON asset_events (asset_id, occurred_at);

CREATE TABLE IF NOT EXISTS asset_claims (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    asset_id TEXT NOT NULL,
    requester_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    expected_return_date DATE,
    purpose TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_asset_claims_asset_id ON asset_claims (asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_claims_requester_id ON asset_claims (requester_id);
CREATE INDEX IF NOT EXISTS idx_asset_claims_org_node_id ON asset_claims (org_node_id);
CREATE INDEX IF NOT EXISTS idx_asset_claims_status ON asset_claims (status);

CREATE TABLE IF NOT EXISTS asset_repairs (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    asset_id TEXT NOT NULL,
    requester_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    problem TEXT NOT NULL DEFAULT '',
    vendor TEXT NOT NULL DEFAULT '',
    estimated_cost_cents BIGINT NOT NULL DEFAULT 0,
    actual_cost_cents BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    prior_asset_status TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_asset_repairs_asset_id ON asset_repairs (asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_repairs_requester_id ON asset_repairs (requester_id);
CREATE INDEX IF NOT EXISTS idx_asset_repairs_org_node_id ON asset_repairs (org_node_id);
CREATE INDEX IF NOT EXISTS idx_asset_repairs_status ON asset_repairs (status);

CREATE TABLE IF NOT EXISTS asset_scraps (
    id TEXT PRIMARY KEY,
    no TEXT NOT NULL UNIQUE,
    asset_id TEXT NOT NULL,
    requester_id TEXT NOT NULL,
    org_node_id TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT '',
    residual_value_cents BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_asset_scraps_asset_id ON asset_scraps (asset_id);
CREATE INDEX IF NOT EXISTS idx_asset_scraps_requester_id ON asset_scraps (requester_id);
CREATE INDEX IF NOT EXISTS idx_asset_scraps_org_node_id ON asset_scraps (org_node_id);
CREATE INDEX IF NOT EXISTS idx_asset_scraps_status ON asset_scraps (status);
