ALTER TABLE storage_cleanup
    ADD COLUMN organization_id uuid,
    ADD COLUMN project_id uuid,
    ADD COLUMN bucket_id uuid,
    ADD COLUMN bytes bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT storage_cleanup_bytes CHECK (bytes = 0 OR bytes > 0 AND num_nulls(organization_id, project_id, bucket_id) = 0);
CREATE INDEX storage_cleanup_organization_idx ON storage_cleanup (organization_id) WHERE bytes > 0;

CREATE VIEW deleted_files AS
SELECT organization_id, project_id, bucket_id, bytes FROM storage_cleanup WHERE bytes > 0;

CREATE FUNCTION deleting_bytes(org uuid, bucket uuid) RETURNS bigint LANGUAGE sql STABLE AS $$
    SELECT coalesce(sum(bytes), 0)::bigint FROM deleted_files WHERE organization_id = org AND bucket_id = bucket
$$;

CREATE OR REPLACE VIEW counted_buckets AS
SELECT b.id, b.organization_id, b.project_id, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects, 0::bigint AS deleting_bytes
FROM buckets b WHERE NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id)
UNION ALL
SELECT NULL, r.organization_id, r.project_id, 0, r.bytes, 0, r.objects, 0 FROM upload_reservations r WHERE r.bucket_id IS NULL
UNION ALL
SELECT NULL, d.organization_id, d.project_id, 0, 0, 0, 0, d.bytes FROM deleted_files d;

CREATE OR REPLACE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, subject_id uuid, kind text, quota bigint, counted bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.id, k.kind, k.quota, k.counted
    FROM buckets b
    CROSS JOIN LATERAL (VALUES ('bytes', b.quota_bytes, b.used_bytes + b.reserved_bytes + CASE WHEN b.quota_bytes IS NULL THEN 0 ELSE deleting_bytes(b.organization_id, b.id) END),
        ('objects', b.quota_objects, b.object_count + b.reserved_objects)) k (kind, quota, counted)
    WHERE b.id = bucket AND k.quota IS NOT NULL
    UNION ALL
    SELECT 'project', b.project_id, k.kind, k.quota, k.counted
    FROM buckets b JOIN projects p ON p.id = b.project_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes + c.deleting_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id AND c.project_id = b.project_id
    ) u
    CROSS JOIN LATERAL (VALUES ('bytes', p.quota_bytes, u.bytes), ('objects', p.quota_objects, u.objects)) k (kind, quota, counted)
    WHERE b.id = bucket AND num_nonnulls(p.quota_bytes, p.quota_objects) > 0 AND k.quota IS NOT NULL
    UNION ALL
    SELECT k.level, b.organization_id, k.kind, k.quota, k.counted
    FROM buckets b JOIN organization_limits l ON l.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes + c.deleting_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    CROSS JOIN LATERAL (VALUES ('instance', 'bytes', l.instance_bytes, u.bytes), ('instance', 'objects', l.instance_objects, u.objects),
        ('organization', 'bytes', l.own_bytes, u.bytes), ('organization', 'objects', l.own_objects, u.objects)) k (level, kind, quota, counted)
    WHERE b.id = bucket AND num_nonnulls(l.limit_bytes, l.limit_objects) > 0 AND k.quota IS NOT NULL
$$;
