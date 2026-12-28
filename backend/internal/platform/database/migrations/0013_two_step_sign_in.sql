CREATE TABLE authenticator_apps (
    user_id uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    id uuid NOT NULL DEFAULT gen_random_uuid(),
    sealed_secret bytea NOT NULL,
    last_step bigint NOT NULL,
    failures integer NOT NULL DEFAULT 0,
    blocked_until timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz
);

CREATE TABLE passkeys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    host text NOT NULL,
    credential_id bytea NOT NULL,
    public_key bytea NOT NULL,
    flags smallint NOT NULL,
    sign_count bigint NOT NULL,
    transports text[] NOT NULL,
    name text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz,
    CONSTRAINT passkeys_credential_id_key UNIQUE (credential_id),
    CONSTRAINT passkeys_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);
CREATE INDEX passkeys_user_idx ON passkeys (user_id);

CREATE TABLE recovery_codes (
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    code_hash bytea NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    used_at timestamptz,
    PRIMARY KEY (user_id, code_hash),
    CONSTRAINT recovery_codes_hash_length CHECK (octet_length(code_hash) = 32)
);

CREATE TABLE sign_in_method_setups (
    session_id uuid NOT NULL REFERENCES sessions (id) ON DELETE CASCADE,
    method text NOT NULL,
    sealed_secret bytea,
    ceremony jsonb,
    expires_at timestamptz NOT NULL,
    PRIMARY KEY (session_id, method),
    CONSTRAINT sign_in_method_setups_method CHECK (
        (method = 'authenticator_app' AND sealed_secret IS NOT NULL AND ceremony IS NULL)
        OR (method = 'passkey' AND ceremony IS NOT NULL AND sealed_secret IS NULL))
);
CREATE INDEX sign_in_method_setups_expires_idx ON sign_in_method_setups (expires_at);

ALTER TABLE users ADD COLUMN two_step_notices_seen_at timestamptz;

ALTER TABLE sessions
    ADD COLUMN second_step text,
    ADD COLUMN second_step_method_ids uuid[] NOT NULL DEFAULT '{}',
    ADD CONSTRAINT sessions_second_step CHECK (second_step IN ('authenticator_app', 'passkey', 'recovery_code'));

ALTER TABLE sign_in_attempts
    ALTER COLUMN provider_id DROP NOT NULL,
    ADD COLUMN method text,
    ADD COLUMN ceremony jsonb,
    DROP CONSTRAINT sign_in_attempts_stage,
    ADD CONSTRAINT sign_in_attempts_stage CHECK (stage IN ('provider', 'returned', 'connect', 'connected', 'refused', 'second_step', 'passkey')),
    ADD CONSTRAINT sign_in_attempts_provider CHECK (provider_id IS NOT NULL OR stage IN ('second_step', 'passkey')),
    ADD CONSTRAINT sign_in_attempts_second_step CHECK (stage <> 'second_step' OR (user_id IS NOT NULL AND method IS NOT NULL)),
    ADD CONSTRAINT sign_in_attempts_method CHECK (method IN ('password', 'provider'));
CREATE INDEX sign_in_attempts_user_idx ON sign_in_attempts (user_id) WHERE user_id IS NOT NULL;

ALTER TABLE organizations
    ADD COLUMN two_step_required_at timestamptz,
    ADD COLUMN two_step_required_by uuid REFERENCES users (id) ON DELETE SET NULL,
    ADD CONSTRAINT organizations_two_step CHECK (kind <> 'personal' OR two_step_required_at IS NULL);

CREATE FUNCTION uses_two_step(account uuid) RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT EXISTS (SELECT 1 FROM authenticator_apps a WHERE a.user_id = account)
        OR EXISTS (SELECT 1 FROM passkeys k WHERE k.user_id = account)
$$;

DROP FUNCTION can_sign_in_without(uuid, uuid);
CREATE FUNCTION can_sign_in_without(account uuid, provider uuid, passkey_host text) RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT EXISTS (SELECT 1 FROM users u WHERE u.id = account AND u.password_hash IS NOT NULL)
        OR EXISTS (SELECT 1 FROM passkeys k WHERE k.user_id = account AND k.host = passkey_host)
        OR EXISTS (
            SELECT 1 FROM user_identities i JOIN identity_providers p ON p.id = i.provider_id
            WHERE i.user_id = account AND p.enabled AND p.id IS DISTINCT FROM provider
        )
$$;

CREATE FUNCTION reset_two_step(account uuid) RETURNS void LANGUAGE sql AS $$
    DELETE FROM authenticator_apps WHERE user_id = account;
    DELETE FROM passkeys WHERE user_id = account;
    DELETE FROM recovery_codes WHERE user_id = account;
    DELETE FROM sessions WHERE user_id = account;
    DELETE FROM sign_in_attempts WHERE user_id = account
$$;
