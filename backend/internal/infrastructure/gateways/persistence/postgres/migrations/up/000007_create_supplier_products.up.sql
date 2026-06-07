CREATE TABLE IF NOT EXISTS supplier_products (
    id TEXT PRIMARY KEY,
    supplier_id TEXT NOT NULL,
    supplier_name TEXT NOT NULL DEFAULT '',
    product_id TEXT NOT NULL,
    product_name TEXT NOT NULL DEFAULT '',
    supplier_sku TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'active',
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    price_cents BIGINT NOT NULL DEFAULT 0,
    tax_rate_bps BIGINT NOT NULL DEFAULT 0,
    min_order_qty BIGINT NOT NULL DEFAULT 0,
    lead_days BIGINT NOT NULL DEFAULT 0,
    delivery_weekdays TEXT NOT NULL DEFAULT '',
    cutoff_time TEXT NOT NULL DEFAULT '',
    valid_from TIMESTAMPTZ,
    valid_to TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_supplier_products_supplier_product
    ON supplier_products (supplier_id, product_id);
CREATE INDEX IF NOT EXISTS idx_supplier_products_supplier_id
    ON supplier_products (supplier_id);
CREATE INDEX IF NOT EXISTS idx_supplier_products_product_id
    ON supplier_products (product_id);
CREATE INDEX IF NOT EXISTS idx_supplier_products_supplier_sku
    ON supplier_products (supplier_sku);
CREATE INDEX IF NOT EXISTS idx_supplier_products_status
    ON supplier_products (status);
CREATE INDEX IF NOT EXISTS idx_supplier_products_valid_from
    ON supplier_products (valid_from);
CREATE INDEX IF NOT EXISTS idx_supplier_products_valid_to
    ON supplier_products (valid_to);

ALTER TABLE supplier_products
    ADD CONSTRAINT fk_supplier_products_supplier
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id);

ALTER TABLE supplier_products
    ADD CONSTRAINT fk_supplier_products_product
    FOREIGN KEY (product_id) REFERENCES products(id);
