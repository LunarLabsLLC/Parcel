ALTER TABLE buckets
    ADD COLUMN quota_objects bigint,
    ADD COLUMN reserved_objects bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT buckets_quota_objects_positive CHECK (quota_objects > 0),
    ADD CONSTRAINT buckets_reserved_objects_not_negative CHECK (reserved_objects >= 0);
UPDATE buckets b SET reserved_objects = m.count
FROM (SELECT bucket_id, count(*) FROM multipart_uploads GROUP BY bucket_id) m WHERE m.bucket_id = b.id;

ALTER TABLE upload_reservations
    ADD COLUMN objects bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT upload_reservations_objects CHECK (objects IN (0, 1));

ALTER TABLE organization_quotas
    ALTER COLUMN quota_bytes DROP NOT NULL,
    ADD COLUMN quota_objects bigint,
    ADD CONSTRAINT organization_quotas_objects_positive CHECK (quota_objects > 0);
INSERT INTO organization_quotas (organization_id) SELECT id FROM organizations ON CONFLICT DO NOTHING;

CREATE FUNCTION give_organization_quota() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO organization_quotas (organization_id) VALUES (NEW.id);
    RETURN NULL;
END
$$;
CREATE TRIGGER organizations_have_a_quota AFTER INSERT ON organizations
    FOR EACH ROW EXECUTE FUNCTION give_organization_quota();

CREATE OR REPLACE VIEW counted_buckets AS
SELECT b.id, b.organization_id, b.project_id, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects
FROM buckets b WHERE NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id);

DROP FUNCTION organization_counted_bytes(uuid);
DROP FUNCTION quota_state(bigint, bigint);

CREATE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, limit_bytes bigint, limit_objects bigint, bytes bigint, objects bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.quota_bytes, b.quota_objects, b.used_bytes + b.reserved_bytes, b.object_count + b.reserved_objects
    FROM buckets b WHERE b.id = bucket AND num_nonnulls(b.quota_bytes, b.quota_objects) > 0
    UNION ALL
    SELECT 'organization', q.quota_bytes, q.quota_objects, u.bytes, u.objects
    FROM buckets b JOIN organization_quotas q ON q.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    WHERE b.id = bucket AND num_nonnulls(q.quota_bytes, q.quota_objects) > 0
$$;

CREATE FUNCTION quota_state(limit_bytes bigint, bytes bigint, limit_objects bigint, objects bigint) RETURNS text LANGUAGE sql IMMUTABLE AS $$
    SELECT CASE WHEN num_nonnulls(limit_bytes, limit_objects) = 0 THEN 'no_limit'
        WHEN bytes >= limit_bytes OR objects >= limit_objects THEN 'reached'
        WHEN bytes >= limit_bytes - limit_bytes / 5 OR objects >= limit_objects - limit_objects / 5 THEN 'near_limit'
        ELSE 'ok' END
$$;
