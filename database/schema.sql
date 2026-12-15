CREATE TABLE users
(
    id            UUID PRIMARY KEY,
    webauthn_name TEXT -- unique name used for webauthn reasons
);

CREATE TABLE webauthn_credentials
(
    id                   UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    credential_id        BYTEA       UNIQUE NOT NULL,
    user_id              UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    nickname             TEXT,
    public_key           BYTEA       NOT NULL,
    attestation_type     TEXT,
    aaguid               UUID,
    sign_count           BIGINT      NOT NULL DEFAULT 0,
    transports           TEXT[],
    user_present_flag    BOOLEAN     NOT NULL DEFAULT false,
    user_verified_flag   BOOLEAN     NOT NULL DEFAULT false,
    backup_eligible_flag BOOLEAN     NOT NULL DEFAULT false,
    backup_state_flag    BOOLEAN     NOT NULL DEFAULT false,
    clone_warning        BOOLEAN     NOT NULL DEFAULT false,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at         TIMESTAMPTZ
);

CREATE INDEX idx_webauthn_credentials_user_id ON webauthn_credentials (user_id);