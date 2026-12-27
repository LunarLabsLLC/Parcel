ALTER TABLE share_links
    ADD COLUMN unlock_key uuid NOT NULL DEFAULT gen_random_uuid(),
    ADD COLUMN revoked_by uuid REFERENCES users (id) ON DELETE SET NULL;

ALTER TABLE api_keys
    ADD COLUMN share_expires_in_seconds bigint,
    ADD CONSTRAINT api_keys_share_lifetime CHECK (share_expires_in_seconds = 0 OR share_expires_in_seconds BETWEEN 60 AND 315360000);

CREATE TABLE share_settings (
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    project_id uuid,
    default_bucket_id uuid,
    default_expires_in_seconds bigint,
    max_expires_in_seconds bigint,
    visibility text,
    require_password boolean,
    naming text,
    folder text,
    date_pattern text,
    projects_may_override boolean,
    members_may_override boolean,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT share_settings_scope UNIQUE NULLS NOT DISTINCT (organization_id, project_id),
    CONSTRAINT share_settings_default_lifetime CHECK (default_expires_in_seconds = 0 OR default_expires_in_seconds BETWEEN 60 AND 315360000),
    CONSTRAINT share_settings_max_lifetime CHECK (max_expires_in_seconds = 0 OR max_expires_in_seconds BETWEEN 60 AND 315360000),
    CONSTRAINT share_settings_visibility CHECK (visibility IN ('public', 'password', 'members')),
    CONSTRAINT share_settings_naming CHECK (naming IN ('random', 'original')),
    CONSTRAINT share_settings_date_pattern CHECK (date_pattern IN ('none', 'YYYY-MM', 'YYYY-MM-DD', 'YYYY/MM', 'YYYY/MM/DD')),
    CONSTRAINT share_settings_organization_only CHECK (project_id IS NULL OR projects_may_override IS NULL),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (default_bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE SET NULL (default_bucket_id)
);
