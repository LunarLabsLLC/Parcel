CREATE INDEX moderation_cases_under_review_idx ON moderation_cases (organization_id)
    WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL;

CREATE OR REPLACE VIEW deleted_files AS
SELECT organization_id, project_id, bucket_id, bytes FROM storage_cleanup WHERE bytes > 0
UNION ALL
SELECT organization_id, project_id, bucket_id, size FROM moderation_cases
WHERE status = 'open' AND detached_at IS NOT NULL AND content_deleted_at IS NULL;
