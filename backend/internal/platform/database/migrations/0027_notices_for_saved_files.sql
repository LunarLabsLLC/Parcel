DROP FUNCTION quota_levels(uuid);
CREATE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, subject_id uuid, kind text, quota bigint, counted bigint, stored bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.id, k.kind, k.quota, k.counted, k.stored
    FROM buckets b
    CROSS JOIN LATERAL (VALUES
        ('bytes', b.quota_bytes, b.used_bytes + b.reserved_bytes + CASE WHEN b.quota_bytes IS NULL THEN 0 ELSE deleting_bytes(b.organization_id, b.id) END, b.used_bytes),
        ('objects', b.quota_objects, b.object_count + b.reserved_objects, b.object_count)) k (kind, quota, counted, stored)
    WHERE b.id = bucket AND k.quota IS NOT NULL
    UNION ALL
    SELECT 'project', b.project_id, k.kind, k.quota, k.counted, k.stored
    FROM buckets b JOIN projects p ON p.id = b.project_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes + c.deleting_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects,
            sum(c.used_bytes)::bigint AS stored_bytes, sum(c.object_count)::bigint AS stored_objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id AND c.project_id = b.project_id
    ) u
    CROSS JOIN LATERAL (VALUES ('bytes', p.quota_bytes, u.bytes, u.stored_bytes), ('objects', p.quota_objects, u.objects, u.stored_objects)) k (kind, quota, counted, stored)
    WHERE b.id = bucket AND num_nonnulls(p.quota_bytes, p.quota_objects) > 0 AND k.quota IS NOT NULL
    UNION ALL
    SELECT k.level, b.organization_id, k.kind, k.quota, k.counted, k.stored
    FROM buckets b JOIN organization_limits l ON l.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes + c.deleting_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects,
            sum(c.used_bytes)::bigint AS stored_bytes, sum(c.object_count)::bigint AS stored_objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    CROSS JOIN LATERAL (VALUES ('instance', 'bytes', l.instance_bytes, u.bytes, u.stored_bytes), ('instance', 'objects', l.instance_objects, u.objects, u.stored_objects),
        ('organization', 'bytes', l.own_bytes, u.bytes, u.stored_bytes), ('organization', 'objects', l.own_objects, u.objects, u.stored_objects)) k (level, kind, quota, counted, stored)
    WHERE b.id = bucket AND num_nonnulls(l.limit_bytes, l.limit_objects) > 0 AND k.quota IS NOT NULL
$$;
