ALTER TABLE stores
    ADD CONSTRAINT fk_stores_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE stores
    ADD CONSTRAINT fk_stores_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE user_store_memberships
    ADD CONSTRAINT fk_usm_user
    FOREIGN KEY (user_id) REFERENCES users(id);

ALTER TABLE user_store_memberships
    ADD CONSTRAINT fk_usm_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE products
    ADD CONSTRAINT fk_products_category
    FOREIGN KEY (category_id) REFERENCES product_categories(id);

ALTER TABLE assets
    ADD CONSTRAINT fk_assets_category
    FOREIGN KEY (category_id) REFERENCES asset_categories(id);

ALTER TABLE assets
    ADD CONSTRAINT fk_assets_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE assets
    ADD CONSTRAINT fk_assets_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE assets
    ADD CONSTRAINT fk_assets_holder_user
    FOREIGN KEY (holder_user_id) REFERENCES users(id);

ALTER TABLE assets
    ADD CONSTRAINT fk_assets_supplier
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id);

ALTER TABLE asset_events
    ADD CONSTRAINT fk_asset_events_asset
    FOREIGN KEY (asset_id) REFERENCES assets(id);

ALTER TABLE asset_events
    ADD CONSTRAINT fk_asset_events_actor_user
    FOREIGN KEY (actor_user_id) REFERENCES users(id);

ALTER TABLE asset_claims
    ADD CONSTRAINT fk_asset_claims_asset
    FOREIGN KEY (asset_id) REFERENCES assets(id);

ALTER TABLE asset_claims
    ADD CONSTRAINT fk_asset_claims_requester
    FOREIGN KEY (requester_id) REFERENCES users(id);

ALTER TABLE asset_claims
    ADD CONSTRAINT fk_asset_claims_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE asset_repairs
    ADD CONSTRAINT fk_asset_repairs_asset
    FOREIGN KEY (asset_id) REFERENCES assets(id);

ALTER TABLE asset_repairs
    ADD CONSTRAINT fk_asset_repairs_requester
    FOREIGN KEY (requester_id) REFERENCES users(id);

ALTER TABLE asset_repairs
    ADD CONSTRAINT fk_asset_repairs_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE asset_scraps
    ADD CONSTRAINT fk_asset_scraps_asset
    FOREIGN KEY (asset_id) REFERENCES assets(id);

ALTER TABLE asset_scraps
    ADD CONSTRAINT fk_asset_scraps_requester
    FOREIGN KEY (requester_id) REFERENCES users(id);

ALTER TABLE asset_scraps
    ADD CONSTRAINT fk_asset_scraps_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE purchase_inbounds
    ADD CONSTRAINT fk_purchase_inbounds_supplier
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id);

ALTER TABLE purchase_inbounds
    ADD CONSTRAINT fk_purchase_inbounds_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE purchase_inbounds
    ADD CONSTRAINT fk_purchase_inbounds_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE purchase_inbounds
    ADD CONSTRAINT fk_purchase_inbounds_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE purchase_inbound_lines
    ADD CONSTRAINT fk_purchase_inbound_lines_doc
    FOREIGN KEY (purchase_inbound_id) REFERENCES purchase_inbounds(id);

ALTER TABLE purchase_inbound_lines
    ADD CONSTRAINT fk_purchase_inbound_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE purchase_returns
    ADD CONSTRAINT fk_purchase_returns_supplier
    FOREIGN KEY (supplier_id) REFERENCES suppliers(id);

ALTER TABLE purchase_returns
    ADD CONSTRAINT fk_purchase_returns_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE purchase_returns
    ADD CONSTRAINT fk_purchase_returns_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE purchase_returns
    ADD CONSTRAINT fk_purchase_returns_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE purchase_returns
    ADD CONSTRAINT fk_purchase_returns_source_doc
    FOREIGN KEY (source_doc_id) REFERENCES purchase_inbounds(id);

ALTER TABLE purchase_return_lines
    ADD CONSTRAINT fk_purchase_return_lines_doc
    FOREIGN KEY (purchase_return_id) REFERENCES purchase_returns(id);

ALTER TABLE purchase_return_lines
    ADD CONSTRAINT fk_purchase_return_lines_source_line
    FOREIGN KEY (source_line_id) REFERENCES purchase_inbound_lines(id);

ALTER TABLE purchase_return_lines
    ADD CONSTRAINT fk_purchase_return_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE sales_outbounds
    ADD CONSTRAINT fk_sales_outbounds_customer
    FOREIGN KEY (customer_id) REFERENCES customers(id);

ALTER TABLE sales_outbounds
    ADD CONSTRAINT fk_sales_outbounds_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE sales_outbounds
    ADD CONSTRAINT fk_sales_outbounds_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE sales_outbounds
    ADD CONSTRAINT fk_sales_outbounds_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE sales_outbound_lines
    ADD CONSTRAINT fk_sales_outbound_lines_doc
    FOREIGN KEY (sales_outbound_id) REFERENCES sales_outbounds(id);

ALTER TABLE sales_outbound_lines
    ADD CONSTRAINT fk_sales_outbound_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE sales_returns
    ADD CONSTRAINT fk_sales_returns_customer
    FOREIGN KEY (customer_id) REFERENCES customers(id);

ALTER TABLE sales_returns
    ADD CONSTRAINT fk_sales_returns_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE sales_returns
    ADD CONSTRAINT fk_sales_returns_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE sales_returns
    ADD CONSTRAINT fk_sales_returns_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE sales_returns
    ADD CONSTRAINT fk_sales_returns_source_doc
    FOREIGN KEY (source_doc_id) REFERENCES sales_outbounds(id);

ALTER TABLE sales_return_lines
    ADD CONSTRAINT fk_sales_return_lines_doc
    FOREIGN KEY (sales_return_id) REFERENCES sales_returns(id);

ALTER TABLE sales_return_lines
    ADD CONSTRAINT fk_sales_return_lines_source_line
    FOREIGN KEY (source_line_id) REFERENCES sales_outbound_lines(id);

ALTER TABLE sales_return_lines
    ADD CONSTRAINT fk_sales_return_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE stock_count_lines
    ADD CONSTRAINT fk_stock_count_lines_doc
    FOREIGN KEY (stock_count_id) REFERENCES stock_counts(id);

ALTER TABLE stock_count_lines
    ADD CONSTRAINT fk_stock_count_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE stock_adjust_lines
    ADD CONSTRAINT fk_stock_adjust_lines_doc
    FOREIGN KEY (stock_adjust_id) REFERENCES stock_adjusts(id);

ALTER TABLE stock_adjust_lines
    ADD CONSTRAINT fk_stock_adjust_lines_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE stock_movements
    ADD CONSTRAINT fk_stock_movements_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE stock_movements
    ADD CONSTRAINT fk_stock_movements_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE stock_movements
    ADD CONSTRAINT fk_stock_movements_warehouse
    FOREIGN KEY (warehouse_id) REFERENCES warehouses(id);

ALTER TABLE stock_movements
    ADD CONSTRAINT fk_stock_movements_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE order_requests
    ADD CONSTRAINT fk_order_requests_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE order_requests
    ADD CONSTRAINT fk_order_requests_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE order_request_items
    ADD CONSTRAINT fk_order_request_items_doc
    FOREIGN KEY (request_id) REFERENCES order_requests(id);

ALTER TABLE order_request_items
    ADD CONSTRAINT fk_order_request_items_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE store_transfers
    ADD CONSTRAINT fk_store_transfers_from_store
    FOREIGN KEY (from_store_id) REFERENCES stores(id);

ALTER TABLE store_transfers
    ADD CONSTRAINT fk_store_transfers_to_store
    FOREIGN KEY (to_store_id) REFERENCES stores(id);

ALTER TABLE store_transfers
    ADD CONSTRAINT fk_store_transfers_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE store_transfer_items
    ADD CONSTRAINT fk_store_transfer_items_doc
    FOREIGN KEY (transfer_id) REFERENCES store_transfers(id);

ALTER TABLE store_transfer_items
    ADD CONSTRAINT fk_store_transfer_items_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE stock_damages
    ADD CONSTRAINT fk_stock_damages_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE stock_damages
    ADD CONSTRAINT fk_stock_damages_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE stock_damage_items
    ADD CONSTRAINT fk_stock_damage_items_doc
    FOREIGN KEY (damage_id) REFERENCES stock_damages(id);

ALTER TABLE stock_damage_items
    ADD CONSTRAINT fk_stock_damage_items_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE ad_hoc_purchases
    ADD CONSTRAINT fk_ad_hoc_purchases_store
    FOREIGN KEY (store_id) REFERENCES stores(id);

ALTER TABLE ad_hoc_purchases
    ADD CONSTRAINT fk_ad_hoc_purchases_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE ad_hoc_purchase_items
    ADD CONSTRAINT fk_ad_hoc_purchase_items_doc
    FOREIGN KEY (purchase_id) REFERENCES ad_hoc_purchases(id);

ALTER TABLE ad_hoc_purchase_items
    ADD CONSTRAINT fk_ad_hoc_purchase_items_product
    FOREIGN KEY (product_id) REFERENCES products(id);

ALTER TABLE shipments
    ADD CONSTRAINT fk_shipments_from_store
    FOREIGN KEY (from_store_id) REFERENCES stores(id);

ALTER TABLE shipments
    ADD CONSTRAINT fk_shipments_to_store
    FOREIGN KEY (to_store_id) REFERENCES stores(id);

ALTER TABLE shipments
    ADD CONSTRAINT fk_shipments_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE workflow_instances
    ADD CONSTRAINT fk_workflow_instances_definition
    FOREIGN KEY (definition_id) REFERENCES workflow_definitions(id);

ALTER TABLE workflow_tasks
    ADD CONSTRAINT fk_workflow_tasks_instance
    FOREIGN KEY (instance_id) REFERENCES workflow_instances(id);

ALTER TABLE workflow_tasks
    ADD CONSTRAINT fk_workflow_tasks_candidate_user
    FOREIGN KEY (candidate_user_id) REFERENCES users(id);

ALTER TABLE audit_changes
    ADD CONSTRAINT fk_audit_changes_audit
    FOREIGN KEY (audit_id) REFERENCES audit_logs(id);

ALTER TABLE freight_records
    ADD CONSTRAINT fk_freight_records_org_node
    FOREIGN KEY (org_node_id) REFERENCES org_nodes(id);

ALTER TABLE freight_records
    ADD CONSTRAINT fk_freight_records_payer_user
    FOREIGN KEY (payer_user_id) REFERENCES users(id);

ALTER TABLE notification_states
    ADD CONSTRAINT fk_notification_states_user
    FOREIGN KEY (user_id) REFERENCES users(id);

ALTER TABLE settlement_transactions
    ADD CONSTRAINT fk_settlement_transactions_ledger
    FOREIGN KEY (ledger_id) REFERENCES settlement_ledgers(id);
