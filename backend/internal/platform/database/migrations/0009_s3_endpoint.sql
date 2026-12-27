ALTER TABLE audit_events
    DROP CONSTRAINT audit_events_actor_type,
    ADD CONSTRAINT audit_events_actor_type CHECK (actor_type IN ('user', 'api_key', 's3_key', 'signed_url', 'system'));

CREATE TABLE s3_access_keys (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    project_id uuid,
    bucket_id uuid,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    name text NOT NULL,
    access_key_id text NOT NULL,
    sealed_secret bytea,
    scopes text[] NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz,
    last_used_at timestamptz,
    revoked_at timestamptz,
    CONSTRAINT s3_access_keys_scopes CHECK (
        cardinality(scopes) > 0 AND scopes <@ ARRAY['bucket:read', 'object:read', 'object:write', 'object:delete']),
    CONSTRAINT s3_access_keys_bucket_has_project CHECK (bucket_id IS NULL OR project_id IS NOT NULL),
    CONSTRAINT s3_access_keys_revoked_has_no_secret CHECK ((revoked_at IS NULL) = (sealed_secret IS NOT NULL)),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX s3_access_keys_access_key_id_key ON s3_access_keys (access_key_id);
CREATE INDEX s3_access_keys_org_created_idx ON s3_access_keys (organization_id, created_at DESC, id DESC);

ALTER TABLE multipart_uploads
    ADD COLUMN checksum_algorithm text,
    ADD COLUMN checksum_type text,
    ADD COLUMN pending_bytes bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT multipart_uploads_pending_bytes CHECK (pending_bytes >= 0);
CREATE INDEX multipart_uploads_key_idx ON multipart_uploads (bucket_id, key, id);

ALTER TABLE objects
    ADD COLUMN client_checksum jsonb,
    ADD COLUMN completed_from bytea;

ALTER TABLE multipart_parts
    ADD COLUMN checksum_md5 bytea,
    ADD COLUMN client_checksum bytea;
UPDATE multipart_parts SET checksum_md5 = substring(checksum_sha256 FROM 1 FOR 16);
ALTER TABLE multipart_parts
    ALTER COLUMN checksum_md5 SET NOT NULL,
    ADD CONSTRAINT multipart_parts_md5_length CHECK (octet_length(checksum_md5) = 16);
