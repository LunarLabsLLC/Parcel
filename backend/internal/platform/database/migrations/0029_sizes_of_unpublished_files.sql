ALTER TABLE storage_cleanup ADD COLUMN reservation_id uuid;

CREATE OR REPLACE VIEW deleted_files AS
SELECT organization_id, project_id, bucket_id, bytes FROM storage_cleanup c
WHERE bytes > 0 AND NOT EXISTS (SELECT 1 FROM upload_reservations r WHERE r.id = c.reservation_id)
UNION ALL
SELECT organization_id, project_id, bucket_id, size FROM moderation_cases
WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL;
