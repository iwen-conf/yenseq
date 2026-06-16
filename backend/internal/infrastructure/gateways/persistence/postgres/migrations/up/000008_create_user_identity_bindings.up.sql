CREATE TABLE IF NOT EXISTS user_identity_bindings (
    id TEXT PRIMARY KEY,
    user_id TEXT NOT NULL,
    provider TEXT NOT NULL,
    subject TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_user_identity_provider_subject
    ON user_identity_bindings (provider, subject);

CREATE INDEX IF NOT EXISTS idx_user_identity_user_provider
    ON user_identity_bindings (user_id, provider);
