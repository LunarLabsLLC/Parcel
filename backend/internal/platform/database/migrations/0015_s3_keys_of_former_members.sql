UPDATE s3_access_keys k SET revoked_at = now(), sealed_secret = NULL
WHERE k.revoked_at IS NULL AND NOT EXISTS (SELECT 1 FROM memberships m WHERE m.organization_id = k.organization_id AND m.user_id = k.created_by);
