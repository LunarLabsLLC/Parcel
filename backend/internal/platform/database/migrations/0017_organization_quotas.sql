CREATE TABLE organization_quotas (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    quota_bytes bigint NOT NULL,
    noticed_state text NOT NULL DEFAULT 'ok',
    CONSTRAINT organization_quotas_positive CHECK (quota_bytes > 0),
    CONSTRAINT organization_quotas_noticed_state CHECK (noticed_state IN ('ok', 'near_limit', 'reached'))
);

CREATE TABLE upload_reservations (
    storage_key text PRIMARY KEY,
    organization_id uuid NOT NULL,
    bucket_id uuid NOT NULL,
    replaces uuid,
    bytes bigint NOT NULL,
    expires_at timestamptz NOT NULL,
    CONSTRAINT upload_reservations_not_negative CHECK (bytes >= 0),
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE
);
CREATE UNIQUE INDEX upload_reservations_replaces_key ON upload_reservations (replaces) WHERE replaces IS NOT NULL;
CREATE INDEX upload_reservations_bucket_idx ON upload_reservations (bucket_id);
CREATE INDEX upload_reservations_expires_idx ON upload_reservations (expires_at);

CREATE VIEW counted_buckets AS
SELECT b.id, b.organization_id, b.project_id, b.used_bytes, b.reserved_bytes, b.object_count
FROM buckets b WHERE NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id);

CREATE FUNCTION organization_counted_bytes(org uuid) RETURNS bigint LANGUAGE sql STABLE AS $$
    SELECT coalesce(sum(used_bytes + reserved_bytes), 0)::bigint FROM counted_buckets WHERE organization_id = org
$$;

CREATE FUNCTION quota_state(quota bigint, counted bigint) RETURNS text LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN quota IS NULL THEN 'no_limit'
        WHEN counted >= quota THEN 'reached'
        WHEN counted >= quota - quota / 5 THEN 'near_limit'
        ELSE 'ok' END
$$;
