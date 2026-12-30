LOCK TABLE buckets IN ACCESS EXCLUSIVE MODE;
LOCK TABLE moderation_cases, upload_reservations, storage_cleanup IN SHARE ROW EXCLUSIVE MODE;

UPDATE storage_cleanup c SET reservation_id = NULL
WHERE reservation_id IS NOT NULL AND NOT EXISTS (SELECT 1 FROM upload_reservations r WHERE r.id = c.reservation_id);

CREATE OR REPLACE VIEW deleted_files AS
SELECT organization_id, project_id, bucket_id, bytes, storage_key FROM storage_cleanup
WHERE bytes > 0 AND reservation_id IS NULL
UNION ALL
SELECT organization_id, project_id, bucket_id, size, storage_key FROM moderation_cases
WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL;

DROP INDEX storage_cleanup_organization_idx, moderation_cases_under_review_idx;
CREATE INDEX storage_cleanup_bucket_idx ON storage_cleanup (bucket_id) WHERE bytes > 0;
CREATE INDEX storage_cleanup_reservation_idx ON storage_cleanup (reservation_id) WHERE reservation_id IS NOT NULL;
CREATE INDEX moderation_cases_under_review_idx ON moderation_cases (bucket_id)
    WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL;

ALTER TABLE buckets
    ADD COLUMN deleting_bytes bigint NOT NULL DEFAULT 0,
    ADD CONSTRAINT buckets_deleting_not_negative CHECK (deleting_bytes >= 0);
UPDATE buckets b SET deleting_bytes = d.bytes
FROM (SELECT bucket_id, sum(bytes)::bigint AS bytes FROM deleted_files GROUP BY bucket_id) d WHERE d.bucket_id = b.id;

CREATE TABLE deleted_buckets (
    id uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    project_id uuid NOT NULL,
    deleting_bytes bigint NOT NULL DEFAULT 0,
    CONSTRAINT deleted_buckets_deleting_not_negative CHECK (deleting_bytes >= 0)
);
CREATE INDEX deleted_buckets_organization_idx ON deleted_buckets (organization_id);
INSERT INTO deleted_buckets (id, organization_id, project_id, deleting_bytes)
SELECT d.bucket_id, d.organization_id, d.project_id, sum(d.bytes) FROM deleted_files d
WHERE NOT EXISTS (SELECT 1 FROM buckets b WHERE b.id = d.bucket_id) GROUP BY d.bucket_id, d.organization_id, d.project_id HAVING sum(d.bytes) > 0;

CREATE OR REPLACE VIEW counted_buckets AS
SELECT b.id, b.organization_id, b.project_id, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects, b.deleting_bytes
FROM buckets b WHERE NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id)
UNION ALL
SELECT NULL, r.organization_id, r.project_id, 0, r.bytes, 0, r.objects, 0 FROM upload_reservations r WHERE r.bucket_id IS NULL
UNION ALL
SELECT NULL, d.organization_id, d.project_id, 0, 0, 0, 0, d.deleting_bytes FROM deleted_buckets d;

CREATE OR REPLACE FUNCTION quota_levels(bucket uuid)
RETURNS TABLE (level text, subject_id uuid, kind text, quota bigint, counted bigint, stored bigint) LANGUAGE sql STABLE AS $$
    SELECT 'bucket', b.id, k.kind, k.quota, k.counted, k.stored
    FROM buckets b
    CROSS JOIN LATERAL (VALUES
        ('bytes', b.quota_bytes, b.used_bytes + b.reserved_bytes + b.deleting_bytes, b.used_bytes),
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

DROP FUNCTION deleting_bytes(uuid, uuid);
