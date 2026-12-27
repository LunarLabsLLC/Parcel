CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    name text NOT NULL,
    password_hash text,
    instance_admin boolean NOT NULL DEFAULT false,
    disabled_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT users_email_normalized CHECK (email = lower(btrim(email)) AND length(email) BETWEEN 3 AND 254),
    CONSTRAINT users_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);
CREATE UNIQUE INDEX users_email_key ON users (email);

CREATE TABLE user_identities (
    issuer text NOT NULL,
    subject text NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (issuer, subject)
);
CREATE INDEX user_identities_user_idx ON user_identities (user_id);

CREATE TABLE sessions (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    token_hash bytea NOT NULL,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    ip inet,
    user_agent text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    last_seen_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT sessions_token_hash_length CHECK (octet_length(token_hash) = 32)
);
CREATE UNIQUE INDEX sessions_token_hash_key ON sessions (token_hash);
CREATE INDEX sessions_user_idx ON sessions (user_id, created_at DESC);
CREATE INDEX sessions_expires_idx ON sessions (expires_at);

CREATE TABLE organizations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text NOT NULL,
    name text NOT NULL,
    kind text NOT NULL,
    personal_user_id uuid REFERENCES users (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT organizations_kind CHECK (kind IN ('personal', 'team')),
    CONSTRAINT organizations_personal_owner CHECK ((kind = 'personal') = (personal_user_id IS NOT NULL)),
    CONSTRAINT organizations_slug_format CHECK (slug ~ '^[a-z0-9][a-z0-9-]{0,46}[a-z0-9]$'),
    CONSTRAINT organizations_name_length CHECK (char_length(name) BETWEEN 1 AND 100)
);
CREATE UNIQUE INDEX organizations_slug_key ON organizations (slug);
CREATE UNIQUE INDEX organizations_personal_user_key ON organizations (personal_user_id);

CREATE TABLE roles (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid REFERENCES organizations (id) ON DELETE CASCADE,
    key text NOT NULL,
    name text NOT NULL,
    permissions text[] NOT NULL,
    position integer NOT NULL DEFAULT 100,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT roles_key_format CHECK (key ~ '^[a-z][a-z0-9-]{1,46}$'),
    UNIQUE NULLS NOT DISTINCT (organization_id, key)
);

CREATE TABLE memberships (
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES roles (id) ON DELETE RESTRICT,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (organization_id, user_id)
);
CREATE INDEX memberships_user_idx ON memberships (user_id);
CREATE INDEX memberships_role_idx ON memberships (role_id);

CREATE TABLE invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    email text NOT NULL,
    role_id uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL,
    invited_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT invitations_email_normalized CHECK (email = lower(btrim(email)))
);
CREATE UNIQUE INDEX invitations_token_hash_key ON invitations (token_hash);
CREATE UNIQUE INDEX invitations_org_email_key ON invitations (organization_id, email);

CREATE TABLE projects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE RESTRICT,
    slug text NOT NULL,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT projects_slug_format CHECK (slug ~ '^[a-z0-9][a-z0-9-]{0,46}[a-z0-9]$'),
    CONSTRAINT projects_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT projects_description_length CHECK (char_length(description) <= 500),
    UNIQUE (organization_id, slug),
    UNIQUE (id, organization_id)
);
CREATE INDEX projects_org_created_idx ON projects (organization_id, created_at DESC, id DESC);

CREATE TABLE api_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    project_id uuid,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    prefix text NOT NULL,
    secret_hash bytea NOT NULL,
    previous_prefix text,
    previous_secret_hash bytea,
    previous_expires_at timestamptz,
    scopes text[] NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    last_used_at timestamptz,
    revoked_at timestamptz,
    CONSTRAINT api_keys_scopes_present CHECK (cardinality(scopes) > 0),
    CONSTRAINT api_keys_previous_complete CHECK (
        (previous_prefix IS NULL) = (previous_secret_hash IS NULL)
        AND (previous_prefix IS NULL) = (previous_expires_at IS NULL)
    ),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX api_keys_prefix_key ON api_keys (prefix);
CREATE UNIQUE INDEX api_keys_previous_prefix_key ON api_keys (previous_prefix);
CREATE INDEX api_keys_org_created_idx ON api_keys (organization_id, created_at DESC, id DESC);

CREATE TABLE audit_events (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid,
    project_id uuid,
    action text NOT NULL,
    actor_type text NOT NULL,
    actor_id uuid,
    actor_name text NOT NULL,
    resource_type text NOT NULL,
    resource_id uuid,
    resource_name text NOT NULL DEFAULT '',
    metadata jsonb NOT NULL DEFAULT '{}',
    ip inet,
    user_agent text NOT NULL DEFAULT '',
    request_id text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT audit_events_actor_type CHECK (actor_type IN ('user', 'api_key', 'signed_url', 'system'))
);
CREATE INDEX audit_events_org_created_idx ON audit_events (organization_id, created_at DESC, id DESC);
CREATE FUNCTION refuse_audit_rewrite() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'audit events cannot be changed';
END
$$;
CREATE TRIGGER audit_events_no_rewrite BEFORE UPDATE ON audit_events
    FOR EACH STATEMENT EXECUTE FUNCTION refuse_audit_rewrite();

CREATE TABLE buckets (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL,
    project_id uuid NOT NULL,
    name text NOT NULL,
    visibility text NOT NULL DEFAULT 'private',
    quota_bytes bigint,
    used_bytes bigint NOT NULL DEFAULT 0,
    reserved_bytes bigint NOT NULL DEFAULT 0,
    object_count bigint NOT NULL DEFAULT 0,
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT buckets_name_format CHECK (name ~ '^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$'),
    CONSTRAINT buckets_visibility CHECK (visibility IN ('private', 'public')),
    CONSTRAINT buckets_quota_positive CHECK (quota_bytes > 0),
    CONSTRAINT buckets_usage_not_negative CHECK (used_bytes >= 0 AND reserved_bytes >= 0 AND object_count >= 0),
    UNIQUE (organization_id, name),
    UNIQUE (id, organization_id),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE RESTRICT
);
CREATE INDEX buckets_project_created_idx ON buckets (project_id, created_at DESC, id DESC);

CREATE TABLE objects (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL,
    bucket_id uuid NOT NULL,
    key text COLLATE "C" NOT NULL,
    size bigint NOT NULL,
    content_type text NOT NULL,
    checksum_sha256 bytea NOT NULL,
    checksum_type text NOT NULL,
    etag text NOT NULL,
    cache_control text,
    metadata jsonb NOT NULL DEFAULT '{}',
    storage_key text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT objects_key_length CHECK (octet_length(key) BETWEEN 1 AND 1024),
    CONSTRAINT objects_size_not_negative CHECK (size >= 0),
    CONSTRAINT objects_checksum_length CHECK (octet_length(checksum_sha256) = 32),
    CONSTRAINT objects_checksum_type CHECK (checksum_type IN ('full', 'composite')),
    UNIQUE (bucket_id, key),
    UNIQUE (storage_key),
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE RESTRICT
);

CREATE TABLE multipart_uploads (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL,
    bucket_id uuid NOT NULL,
    key text COLLATE "C" NOT NULL,
    content_type text NOT NULL,
    cache_control text,
    metadata jsonb NOT NULL DEFAULT '{}',
    storage_key text NOT NULL,
    storage_upload_id text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    UNIQUE (storage_key),
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE RESTRICT
);
CREATE INDEX multipart_uploads_bucket_idx ON multipart_uploads (bucket_id, created_at DESC, id DESC);
CREATE INDEX multipart_uploads_expires_idx ON multipart_uploads (expires_at);

CREATE TABLE multipart_parts (
    upload_id uuid NOT NULL REFERENCES multipart_uploads (id) ON DELETE CASCADE,
    number integer NOT NULL,
    size bigint NOT NULL,
    checksum_sha256 bytea NOT NULL,
    storage_etag text NOT NULL,
    uploaded_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (upload_id, number),
    CONSTRAINT multipart_parts_number CHECK (number BETWEEN 1 AND 10000),
    CONSTRAINT multipart_parts_size CHECK (size >= 0)
);

CREATE TABLE storage_cleanup (
    storage_key text PRIMARY KEY,
    storage_upload_id text,
    not_before timestamptz NOT NULL,
    attempts integer NOT NULL DEFAULT 0,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX storage_cleanup_due_idx ON storage_cleanup (not_before);

CREATE TABLE idempotency_keys (
    principal_id uuid NOT NULL,
    key text NOT NULL,
    request_hash bytea NOT NULL,
    response_status integer,
    response_body bytea,
    secret_withheld boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (principal_id, key)
);
CREATE INDEX idempotency_keys_created_idx ON idempotency_keys (created_at);
