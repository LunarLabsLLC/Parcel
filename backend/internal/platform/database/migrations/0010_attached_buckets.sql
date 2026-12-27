CREATE TABLE bucket_attachments (
    bucket_id uuid PRIMARY KEY,
    organization_id uuid NOT NULL,
    endpoint text NOT NULL,
    region text NOT NULL,
    remote_bucket text NOT NULL,
    prefix text NOT NULL,
    path_style boolean NOT NULL,
    sealed_credentials bytea NOT NULL,
    access_key_hint text NOT NULL,
    trusted boolean NOT NULL,
    sync_state text NOT NULL DEFAULT 'pending',
    sync_run uuid,
    sync_position jsonb NOT NULL DEFAULT '{}',
    sync_not_before timestamptz NOT NULL DEFAULT now(),
    last_error text,
    synced_at timestamptz,
    last_attempt_at timestamptz,
    found_objects bigint NOT NULL DEFAULT 0,
    skipped_objects bigint NOT NULL DEFAULT 0,
    CONSTRAINT bucket_attachments_sync_state CHECK (sync_state IN ('pending', 'syncing', 'ready', 'failed')),
    CONSTRAINT bucket_attachments_last_error CHECK ((sync_state = 'failed') = (last_error IS NOT NULL)),
    FOREIGN KEY (bucket_id, organization_id) REFERENCES buckets (id, organization_id) ON DELETE CASCADE
);
CREATE INDEX bucket_attachments_due_idx ON bucket_attachments (sync_not_before);

CREATE TABLE organization_turns (
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    work text NOT NULL,
    holder uuid NOT NULL,
    ends_at timestamptz NOT NULL,
    PRIMARY KEY (organization_id, work),
    CONSTRAINT organization_turns_work CHECK (work IN ('sync', 'scan'))
);

DROP INDEX objects_scan_due_idx;
CREATE INDEX objects_scan_due_idx ON objects (scan_not_before)
    WHERE moderation_state IN ('pending', 'error') AND storage_key NOT LIKE 'attached/%';
CREATE INDEX objects_attached_scan_due_idx ON objects (organization_id, scan_not_before)
    WHERE moderation_state IN ('pending', 'error') AND storage_key LIKE 'attached/%';

ALTER TABLE objects
    ALTER COLUMN checksum_sha256 DROP NOT NULL,
    DROP CONSTRAINT objects_checksum_type,
    ADD CONSTRAINT objects_checksum_type CHECK (checksum_type IN ('full', 'composite', 'unknown')),
    ADD CONSTRAINT objects_checksum_known CHECK ((checksum_type = 'unknown') = (checksum_sha256 IS NULL));

ALTER TABLE moderation_cases
    ADD COLUMN content_changed boolean NOT NULL DEFAULT false,
    DROP CONSTRAINT moderation_cases_subject_complete,
    ADD CONSTRAINT moderation_cases_subject_complete CHECK (num_nulls(
        organization_id, organization_name, project_id, bucket_name, object_id, size, content_type, checksum_type, storage_key
    ) IN (0, 9) AND (checksum_sha256 IS NULL) = (coalesce(checksum_type, 'unknown') = 'unknown'));
