UPDATE roles SET key = 'custom-' || id WHERE organization_id IS NOT NULL AND key = 'project-member';
ALTER TABLE roles
    ADD COLUMN updated_at timestamptz NOT NULL DEFAULT now(),
    DROP CONSTRAINT roles_custom_key,
    ADD CONSTRAINT roles_custom_key CHECK (organization_id IS NULL OR key NOT IN ('owner', 'admin', 'developer', 'viewer', 'project-member'));

ALTER TABLE team_members ADD COLUMN lead boolean NOT NULL DEFAULT false;

ALTER TABLE service_accounts ADD COLUMN disabled_at timestamptz;

ALTER TABLE organizations
    ADD COLUMN service_key_max_days integer NOT NULL DEFAULT 366,
    ADD CONSTRAINT organizations_service_key_max_days CHECK (service_key_max_days BETWEEN 1 AND 366);

ALTER TABLE memberships ADD COLUMN key_notices_seen_at timestamptz;

ALTER TABLE api_keys
    ADD COLUMN next_notice_at timestamptz,
    ADD COLUMN noticed_at timestamptz;
CREATE INDEX api_keys_next_notice_idx ON api_keys (next_notice_at) WHERE next_notice_at IS NOT NULL;

ALTER TABLE s3_access_keys
    ALTER COLUMN created_by DROP NOT NULL,
    ADD COLUMN service_account_id uuid,
    ADD COLUMN prefix text,
    ADD COLUMN previous_access_key_id text,
    ADD COLUMN previous_sealed_secret bytea,
    ADD COLUMN previous_expires_at timestamptz,
    ADD COLUMN next_notice_at timestamptz,
    ADD COLUMN noticed_at timestamptz,
    DROP CONSTRAINT s3_access_keys_scopes,
    ADD CONSTRAINT s3_access_keys_scopes CHECK (cardinality(scopes) > 0 AND scopes <@ CASE WHEN service_account_id IS NULL
        THEN ARRAY['bucket:read', 'object:read', 'object:write', 'object:delete'] ELSE ARRAY['object:list', 'object:read', 'object:write', 'object:delete'] END),
    ADD CONSTRAINT s3_access_keys_one_owner CHECK (num_nonnulls(created_by, service_account_id) = 1),
    ADD CONSTRAINT s3_access_keys_service_account_limits CHECK (service_account_id IS NULL OR expires_at IS NOT NULL AND bucket_id IS NOT NULL),
    ADD CONSTRAINT s3_access_keys_prefix CHECK (prefix IS NULL OR service_account_id IS NOT NULL AND prefix LIKE '_%/' AND octet_length(prefix) <= 1024),
    ADD CONSTRAINT s3_access_keys_previous_together CHECK (num_nonnulls(previous_access_key_id, previous_sealed_secret, previous_expires_at) IN (0, 3)),
    ADD CONSTRAINT s3_access_keys_revoked_has_no_previous CHECK (revoked_at IS NULL OR previous_sealed_secret IS NULL),
    ADD FOREIGN KEY (service_account_id, organization_id) REFERENCES service_accounts (id, organization_id) ON DELETE CASCADE;
CREATE UNIQUE INDEX s3_access_keys_previous_access_key_id_key ON s3_access_keys (previous_access_key_id) WHERE previous_access_key_id IS NOT NULL;
CREATE INDEX s3_access_keys_service_account_idx ON s3_access_keys (service_account_id) WHERE service_account_id IS NOT NULL;
CREATE INDEX s3_access_keys_next_notice_idx ON s3_access_keys (next_notice_at) WHERE next_notice_at IS NOT NULL;
