CREATE TABLE identity_providers (
    id uuid PRIMARY KEY,
    kind text NOT NULL,
    name text NOT NULL,
    issuer text NOT NULL,
    client_id text NOT NULL,
    sealed_client_secret bytea NOT NULL,
    enabled boolean NOT NULL DEFAULT false,
    states_auth_time boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT identity_providers_kind CHECK (kind IN ('oidc', 'google')),
    CONSTRAINT identity_providers_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT identity_providers_issuer_key UNIQUE (issuer)
);

ALTER TABLE user_identities
    DROP CONSTRAINT user_identities_pkey,
    DROP COLUMN issuer,
    ADD COLUMN provider_id uuid NOT NULL REFERENCES identity_providers (id) ON DELETE CASCADE,
    ADD COLUMN email text NOT NULL,
    ADD COLUMN last_used_at timestamptz,
    ADD CONSTRAINT user_identities_pkey PRIMARY KEY (provider_id, subject),
    ADD CONSTRAINT user_identities_one_per_provider UNIQUE (user_id, provider_id);
DROP INDEX user_identities_user_idx;

ALTER TABLE sessions
    ADD COLUMN provider_id uuid REFERENCES identity_providers (id) ON DELETE SET NULL,
    ADD COLUMN authenticated_at timestamptz;
CREATE INDEX sessions_provider_idx ON sessions (provider_id) WHERE provider_id IS NOT NULL;

ALTER TABLE users ADD COLUMN password_changed_at timestamptz;
UPDATE users u SET password_changed_at = coalesce(
    (SELECT max(e.created_at) FROM audit_events e WHERE e.action = 'account.password_change' AND e.resource_id = u.id), u.created_at)
WHERE password_hash IS NOT NULL;
ALTER TABLE users ADD CONSTRAINT users_password_changed CHECK ((password_hash IS NULL) = (password_changed_at IS NULL));

CREATE TABLE sign_in_attempts (
    token_hash bytea PRIMARY KEY,
    provider_id uuid NOT NULL REFERENCES identity_providers (id) ON DELETE CASCADE,
    session_id uuid REFERENCES sessions (id) ON DELETE CASCADE,
    invitation_hash bytea,
    stage text NOT NULL DEFAULT 'provider',
    reason text,
    subject text,
    email text,
    name text,
    user_id uuid REFERENCES users (id) ON DELETE CASCADE,
    authenticated_at timestamptz,
    expires_at timestamptz NOT NULL,
    CONSTRAINT sign_in_attempts_token_hash_length CHECK (octet_length(token_hash) = 32),
    CONSTRAINT sign_in_attempts_stage CHECK (stage IN ('provider', 'returned', 'connect', 'connected', 'refused')),
    CONSTRAINT sign_in_attempts_reason CHECK ((stage = 'refused') = (reason IS NOT NULL)),
    CONSTRAINT sign_in_attempts_identity CHECK (stage <> 'connect' OR (subject IS NOT NULL AND email IS NOT NULL AND name IS NOT NULL))
);
CREATE INDEX sign_in_attempts_expires_idx ON sign_in_attempts (expires_at);

CREATE FUNCTION can_sign_in_without(account uuid, provider uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = account AND u.password_hash IS NOT NULL)
        OR EXISTS (
            SELECT 1 FROM user_identities i JOIN identity_providers p ON p.id = i.provider_id
            WHERE i.user_id = account AND p.enabled AND p.id <> provider
        )
$$;
