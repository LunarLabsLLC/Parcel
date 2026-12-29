ALTER TABLE organization_quotas
    ADD COLUMN own_quota_bytes bigint,
    ADD COLUMN own_quota_objects bigint,
    ADD CONSTRAINT organization_quotas_own_positive CHECK (least(own_quota_bytes, own_quota_objects) > 0);
ALTER TABLE projects
    ADD COLUMN quota_bytes bigint,
    ADD COLUMN quota_objects bigint,
    ADD CONSTRAINT projects_quota_positive CHECK (least(quota_bytes, quota_objects) > 0);

CREATE OR REPLACE VIEW organization_limits AS
SELECT o.id AS organization_id, least(q.own_quota_bytes, i.bytes) AS limit_bytes, least(q.own_quota_objects, i.objects) AS limit_objects,
    q.own_quota_bytes AS own_bytes, q.own_quota_objects AS own_objects, i.bytes AS instance_bytes, i.objects AS instance_objects
FROM organizations o JOIN organization_quotas q ON q.organization_id = o.id CROSS JOIN quota_settings s
CROSS JOIN LATERAL (
    SELECT coalesce(q.quota_bytes, CASE o.kind WHEN 'personal' THEN s.personal_bytes ELSE s.team_bytes END) AS bytes,
        coalesce(q.quota_objects, CASE o.kind WHEN 'personal' THEN s.personal_objects ELSE s.team_objects END) AS objects
) i;

CREATE OR REPLACE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, limit_bytes bigint, limit_objects bigint, bytes bigint, objects bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.quota_bytes, b.quota_objects, b.used_bytes + b.reserved_bytes, b.object_count + b.reserved_objects
    FROM buckets b WHERE b.id = bucket AND num_nonnulls(b.quota_bytes, b.quota_objects) > 0
    UNION ALL
    SELECT 'project', p.quota_bytes, p.quota_objects, u.bytes, u.objects
    FROM buckets b JOIN projects p ON p.id = b.project_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.project_id = b.project_id
    ) u
    WHERE b.id = bucket AND num_nonnulls(p.quota_bytes, p.quota_objects) > 0
    UNION ALL
    SELECT v.level, v.limit_bytes, v.limit_objects, u.bytes, u.objects
    FROM buckets b JOIN organization_limits l ON l.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    CROSS JOIN LATERAL (VALUES ('instance', l.instance_bytes, l.instance_objects), ('organization', l.own_bytes, l.own_objects)) v (level, limit_bytes, limit_objects)
    WHERE b.id = bucket AND num_nonnulls(v.limit_bytes, v.limit_objects) > 0
$$;
