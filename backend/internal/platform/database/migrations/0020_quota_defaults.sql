CREATE TABLE quota_settings (
    singleton boolean PRIMARY KEY DEFAULT true,
    team_bytes bigint,
    team_objects bigint,
    personal_bytes bigint,
    personal_objects bigint,
    CONSTRAINT quota_settings_single_row CHECK (singleton),
    CONSTRAINT quota_settings_positive CHECK (least(team_bytes, team_objects, personal_bytes, personal_objects) > 0)
);
INSERT INTO quota_settings DEFAULT VALUES;

CREATE VIEW organization_limits AS
SELECT o.id AS organization_id,
    coalesce(q.quota_bytes, CASE o.kind WHEN 'personal' THEN s.personal_bytes ELSE s.team_bytes END) AS limit_bytes,
    coalesce(q.quota_objects, CASE o.kind WHEN 'personal' THEN s.personal_objects ELSE s.team_objects END) AS limit_objects
FROM organizations o JOIN organization_quotas q ON q.organization_id = o.id CROSS JOIN quota_settings s;

CREATE OR REPLACE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, limit_bytes bigint, limit_objects bigint, bytes bigint, objects bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.quota_bytes, b.quota_objects, b.used_bytes + b.reserved_bytes, b.object_count + b.reserved_objects
    FROM buckets b WHERE b.id = bucket AND num_nonnulls(b.quota_bytes, b.quota_objects) > 0
    UNION ALL
    SELECT 'organization', l.limit_bytes, l.limit_objects, u.bytes, u.objects
    FROM buckets b JOIN organization_limits l ON l.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    WHERE b.id = bucket AND num_nonnulls(l.limit_bytes, l.limit_objects) > 0
$$;

CREATE INDEX audit_events_quota_idx ON audit_events (organization_id, created_at DESC, id DESC)
    WHERE action IN ('instance.quota_update', 'organization.quota_update');

CREATE VIEW default_quota_events AS
SELECT o.id AS organization_id, e.id, e.project_id, e.action, e.actor_id, e.resource_type, e.resource_id, e.created_at
FROM organizations o JOIN audit_events e ON e.organization_id IS NULL AND e.action = 'instance.quota_update'
    AND e.metadata->>'kind' = o.kind AND e.created_at >= o.created_at
WHERE EXISTS (
    SELECT 1 FROM unnest(ARRAY['quota_bytes', 'quota_objects']) quota
    WHERE e.metadata->'from'->quota IS DISTINCT FROM e.metadata->'to'->quota AND (
        SELECT c.metadata->'to'->>quota FROM audit_events c
        WHERE c.organization_id = o.id AND c.action = 'organization.quota_update' AND c.created_at < e.created_at
        ORDER BY c.created_at DESC, c.id DESC LIMIT 1
    ) IS NULL
);
