ALTER TABLE asset_scraps
    DROP COLUMN IF EXISTS evidence_attachments;

ALTER TABLE asset_repairs
    DROP COLUMN IF EXISTS evidence_attachments;

ALTER TABLE asset_claims
    DROP COLUMN IF EXISTS evidence_attachments;

ALTER TABLE assets
    DROP COLUMN IF EXISTS photo_attachments;
