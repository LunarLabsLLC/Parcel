UPDATE buckets b SET reserved_bytes = b.reserved_bytes - p.bytes
FROM (SELECT bucket_id, sum(pending_bytes)::bigint AS bytes FROM multipart_uploads GROUP BY bucket_id) p WHERE p.bucket_id = b.id;
ALTER TABLE multipart_uploads DROP COLUMN pending_bytes;

ALTER TABLE upload_reservations
    DROP CONSTRAINT upload_reservations_bucket_id_organization_id_fkey,
    DROP COLUMN storage_key,
    ADD COLUMN id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    ADD COLUMN project_id uuid,
    ALTER COLUMN bucket_id DROP NOT NULL,
    ADD FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE SET NULL (bucket_id);
UPDATE upload_reservations r SET project_id = b.project_id FROM buckets b WHERE b.id = r.bucket_id;
ALTER TABLE upload_reservations ALTER COLUMN project_id SET NOT NULL;
CREATE INDEX upload_reservations_without_bucket_idx ON upload_reservations (organization_id) WHERE bucket_id IS NULL;

CREATE OR REPLACE VIEW counted_buckets AS
SELECT b.id, b.organization_id, b.project_id, b.used_bytes, b.reserved_bytes, b.object_count, b.reserved_objects
FROM buckets b WHERE NOT EXISTS (SELECT 1 FROM bucket_attachments a WHERE a.bucket_id = b.id)
UNION ALL
SELECT NULL, r.organization_id, r.project_id, 0, r.bytes, 0, r.objects FROM upload_reservations r WHERE r.bucket_id IS NULL;
