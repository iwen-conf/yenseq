ALTER TABLE assets
    ADD COLUMN IF NOT EXISTS photo_attachments TEXT NOT NULL DEFAULT '[]';

ALTER TABLE asset_claims
    ADD COLUMN IF NOT EXISTS evidence_attachments TEXT NOT NULL DEFAULT '[]';

ALTER TABLE asset_repairs
    ADD COLUMN IF NOT EXISTS evidence_attachments TEXT NOT NULL DEFAULT '[]';

ALTER TABLE asset_scraps
    ADD COLUMN IF NOT EXISTS evidence_attachments TEXT NOT NULL DEFAULT '[]';
