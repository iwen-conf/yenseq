ALTER TABLE supplier_products DROP CONSTRAINT IF EXISTS fk_supplier_products_product;
ALTER TABLE supplier_products DROP CONSTRAINT IF EXISTS fk_supplier_products_supplier;
DROP TABLE IF EXISTS supplier_products;
