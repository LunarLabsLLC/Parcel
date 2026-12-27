ALTER TABLE objects
    ADD COLUMN moderation_state text NOT NULL DEFAULT 'unscanned',
    ADD COLUMN moderation_notice text,
    ADD COLUMN scan_attempts integer NOT NULL DEFAULT 0,
    ADD COLUMN scan_not_before timestamptz NOT NULL DEFAULT now(),
    ADD CONSTRAINT objects_moderation_state CHECK (moderation_state IN ('unscanned', 'pending', 'clean', 'flagged', 'quarantined', 'error'));
CREATE INDEX objects_scan_due_idx ON objects (scan_not_before) WHERE moderation_state IN ('pending', 'error');
CREATE INDEX objects_quarantined_idx ON objects (organization_id) WHERE moderation_state = 'quarantined';

CREATE TABLE moderation_policy (
    singleton boolean PRIMARY KEY DEFAULT true,
    scan_public boolean,
    scan_private boolean NOT NULL DEFAULT false,
    public_without_scan text NOT NULL DEFAULT 'block',
    malware_action text NOT NULL DEFAULT 'quarantine',
    oversize_action text NOT NULL DEFAULT 'flag',
    allowed_content_types text[] NOT NULL DEFAULT '{}',
    blocked_content_types text[] NOT NULL DEFAULT '{}',
    max_object_bytes bigint,
    retention_days integer NOT NULL DEFAULT 365,
    updated_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT moderation_policy_single_row CHECK (singleton),
    CONSTRAINT moderation_policy_public_without_scan CHECK (public_without_scan IN ('block', 'allow')),
    CONSTRAINT moderation_policy_malware_action CHECK (malware_action IN ('quarantine', 'flag')),
    CONSTRAINT moderation_policy_oversize_action CHECK (oversize_action IN ('flag', 'allow')),
    CONSTRAINT moderation_policy_max_object_bytes CHECK (max_object_bytes > 0),
    CONSTRAINT moderation_policy_retention_days CHECK (retention_days BETWEEN 1 AND 3650)
);
INSERT INTO moderation_policy DEFAULT VALUES;

CREATE TABLE moderation_cases (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    status text NOT NULL DEFAULT 'open',
    category text NOT NULL,
    source text NOT NULL,
    bucket_id uuid NOT NULL,
    object_key text COLLATE "C" NOT NULL,
    organization_id uuid,
    organization_name text,
    project_id uuid,
    bucket_name text,
    object_id uuid,
    size bigint,
    content_type text,
    checksum_sha256 bytea,
    checksum_type text,
    storage_key text,
    findings jsonb NOT NULL DEFAULT '[]',
    report_count integer NOT NULL DEFAULT 0,
    legal_hold boolean NOT NULL DEFAULT false,
    detached_at timestamptz,
    retain_until timestamptz,
    content_deleted_at timestamptz,
    opened_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    resolved_at timestamptz,
    CONSTRAINT moderation_cases_status CHECK (status IN ('open', 'quarantined', 'dismissed', 'removed')),
    CONSTRAINT moderation_cases_source CHECK (source IN ('scanner', 'report')),
    CONSTRAINT moderation_cases_category CHECK (category IN (
        'child_safety', 'known_hash', 'malware', 'unscannable', 'phishing', 'copyright', 'personal_data', 'illegal', 'other')),
    CONSTRAINT moderation_cases_subject_complete CHECK (num_nulls(
        organization_id, organization_name, project_id, bucket_name, object_id, size, content_type, checksum_sha256, checksum_type, storage_key
    ) IN (0, 10)),
    CONSTRAINT moderation_cases_hold_keeps_content CHECK (NOT (legal_hold AND content_deleted_at IS NOT NULL))
);
CREATE UNIQUE INDEX moderation_cases_active_key ON moderation_cases (bucket_id, object_key, coalesce(storage_key, ''))
    WHERE status IN ('open', 'quarantined');
CREATE INDEX moderation_cases_opened_idx ON moderation_cases (opened_at DESC, id DESC);
CREATE INDEX moderation_cases_status_idx ON moderation_cases (status, opened_at DESC, id DESC);
CREATE INDEX moderation_cases_storage_key_idx ON moderation_cases (storage_key) WHERE content_deleted_at IS NULL;
CREATE INDEX moderation_cases_retention_idx ON moderation_cases (retain_until)
    WHERE detached_at IS NOT NULL AND content_deleted_at IS NULL AND NOT legal_hold;

CREATE TABLE abuse_reports (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    case_id uuid NOT NULL REFERENCES moderation_cases (id) ON DELETE RESTRICT,
    category text NOT NULL,
    description text NOT NULL,
    reporter_name text,
    reporter_email text,
    copyright_work text,
    copyright_signature text,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX abuse_reports_case_idx ON abuse_reports (case_id, created_at DESC, id DESC);

CREATE TABLE organization_suspensions (
    organization_id uuid PRIMARY KEY REFERENCES organizations (id) ON DELETE CASCADE,
    case_id uuid NOT NULL REFERENCES moderation_cases (id) ON DELETE RESTRICT,
    reason text NOT NULL,
    notice text,
    disabled_accounts uuid[] NOT NULL DEFAULT '{}',
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX audit_events_resource_idx ON audit_events (resource_id, created_at DESC, id DESC) WHERE resource_id IS NOT NULL;
