ALTER TABLE api_keys
    ADD COLUMN bucket_id uuid,
    ADD CONSTRAINT api_keys_bucket_in_project CHECK (bucket_id IS NULL OR project_id IS NOT NULL),
    ADD FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE;

CREATE TABLE share_links (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    slug text COLLATE "C" NOT NULL UNIQUE,
    organization_id uuid NOT NULL,
    project_id uuid NOT NULL,
    bucket_id uuid NOT NULL,
    object_id uuid REFERENCES objects (id) ON DELETE SET NULL,
    object_key text COLLATE "C" NOT NULL,
    password_hash text,
    expires_at timestamptz,
    max_downloads bigint,
    downloads bigint NOT NULL DEFAULT 0,
    last_downloaded_at timestamptz,
    show_sender boolean NOT NULL DEFAULT false,
    embed jsonb,
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_with uuid REFERENCES api_keys (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    revoked_at timestamptz,
    CONSTRAINT share_links_slug_format CHECK (slug ~ '^[a-z2-7]{16}$'),
    CONSTRAINT share_links_limit_positive CHECK (max_downloads > 0),
    CONSTRAINT share_links_downloads_not_negative CHECK (downloads >= 0),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE
);
CREATE INDEX share_links_project_created_idx ON share_links (project_id, created_at DESC, id DESC);
CREATE INDEX share_links_bucket_idx ON share_links (bucket_id);
CREATE INDEX share_links_object_idx ON share_links (object_id);
