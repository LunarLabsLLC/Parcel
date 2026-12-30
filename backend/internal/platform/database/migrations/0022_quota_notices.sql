ALTER TABLE quota_settings ADD COLUMN notice_percents integer[] NOT NULL DEFAULT '{75,90,100}';
ALTER TABLE organization_quotas DROP COLUMN noticed_state;

CREATE TABLE quota_notices (
    organization_id uuid NOT NULL REFERENCES organization_quotas ON DELETE CASCADE,
    subject_id uuid NOT NULL,
    kind text NOT NULL,
    quota bigint NOT NULL,
    percent integer NOT NULL,
    PRIMARY KEY (subject_id, kind),
    CONSTRAINT quota_notices_kind CHECK (kind IN ('bytes', 'objects'))
);
CREATE INDEX quota_notices_organization_idx ON quota_notices (organization_id);

CREATE FUNCTION forget_quota_notices() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    DELETE FROM quota_notices WHERE subject_id = OLD.id;
    RETURN NULL;
END
$$;
CREATE TRIGGER buckets_forget_quota_notices AFTER DELETE ON buckets
    FOR EACH ROW EXECUTE FUNCTION forget_quota_notices();
CREATE TRIGGER projects_forget_quota_notices AFTER DELETE ON projects
    FOR EACH ROW EXECUTE FUNCTION forget_quota_notices();

CREATE FUNCTION quota_notice(quota bigint, counted bigint) RETURNS integer LANGUAGE sql STABLE AS $$
    SELECT max(percent) FROM quota_settings, unnest(notice_percents) percent WHERE counted::numeric * 100 >= quota::numeric * percent
$$;

DROP FUNCTION quota_state(bigint, bigint, bigint, bigint);
CREATE FUNCTION quota_standing(limit_bytes bigint, bytes bigint, limit_objects bigint, objects bigint)
RETURNS TABLE (quota_state text, bytes_notice_percent integer, objects_notice_percent integer) LANGUAGE sql STABLE AS $$
    SELECT CASE WHEN num_nonnulls(limit_bytes, limit_objects) = 0 THEN 'no_limit'
        WHEN greatest(b, o) = 100 THEN 'reached' WHEN greatest(b, o) > 0 THEN 'near_limit' ELSE 'ok' END, b, o
    FROM (SELECT quota_notice(limit_bytes, bytes) AS b, quota_notice(limit_objects, objects) AS o) n
$$;

DROP FUNCTION quota_levels(uuid);
CREATE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, subject_id uuid, kind text, quota bigint, counted bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.id, k.kind, k.quota, k.counted
    FROM buckets b
    CROSS JOIN LATERAL (VALUES ('bytes', b.quota_bytes, b.used_bytes + b.reserved_bytes), ('objects', b.quota_objects, b.object_count + b.reserved_objects)) k (kind, quota, counted)
    WHERE b.id = bucket AND k.quota IS NOT NULL
    UNION ALL
    SELECT 'project', b.project_id, k.kind, k.quota, k.counted
    FROM buckets b JOIN projects p ON p.id = b.project_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.project_id = b.project_id
    ) u
    CROSS JOIN LATERAL (VALUES ('bytes', p.quota_bytes, u.bytes), ('objects', p.quota_objects, u.objects)) k (kind, quota, counted)
    WHERE b.id = bucket AND num_nonnulls(p.quota_bytes, p.quota_objects) > 0 AND k.quota IS NOT NULL
    UNION ALL
    SELECT k.level, b.organization_id, k.kind, k.quota, k.counted
    FROM buckets b JOIN organization_limits l ON l.organization_id = b.organization_id
    CROSS JOIN LATERAL (
        SELECT sum(c.used_bytes + c.reserved_bytes)::bigint AS bytes, sum(c.object_count + c.reserved_objects)::bigint AS objects
        FROM counted_buckets c WHERE c.organization_id = b.organization_id
    ) u
    CROSS JOIN LATERAL (VALUES ('instance', 'bytes', l.instance_bytes, u.bytes), ('instance', 'objects', l.instance_objects, u.objects),
        ('organization', 'bytes', l.own_bytes, u.bytes), ('organization', 'objects', l.own_objects, u.objects)) k (level, kind, quota, counted)
    WHERE b.id = bucket AND num_nonnulls(l.limit_bytes, l.limit_objects) > 0 AND k.quota IS NOT NULL
$$;
