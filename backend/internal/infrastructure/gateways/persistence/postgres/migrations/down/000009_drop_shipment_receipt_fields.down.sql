ALTER TABLE shipments
    DROP COLUMN IF EXISTS receipt_variance;

ALTER TABLE shipments
    DROP COLUMN IF EXISTS received_package_count;
