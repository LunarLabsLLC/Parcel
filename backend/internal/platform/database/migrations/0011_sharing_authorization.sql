ALTER TABLE share_settings
    ADD COLUMN bucket_id uuid,
    ADD COLUMN require_revocable_links boolean,
    ADD COLUMN share_attached_files boolean,
    DROP CONSTRAINT share_settings_scope,
    ADD CONSTRAINT share_settings_scope UNIQUE NULLS NOT DISTINCT (organization_id, project_id, bucket_id),
    ADD CONSTRAINT share_settings_attached_files CHECK (share_attached_files IS NULL OR project_id IS NOT NULL),
    ADD CONSTRAINT share_settings_of_bucket CHECK (bucket_id IS NULL OR project_id IS NOT NULL AND num_nonnulls(default_bucket_id,
        default_expires_in_seconds, max_expires_in_seconds, visibility, require_password, naming, folder, date_pattern, projects_may_override,
        members_may_override, require_revocable_links) = 0),
    ADD FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE;
