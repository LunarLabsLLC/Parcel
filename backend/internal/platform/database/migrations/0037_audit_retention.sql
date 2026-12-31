CREATE TABLE audit_settings (
    singleton boolean PRIMARY KEY DEFAULT true,
    retention_days integer NOT NULL DEFAULT 365,
    replaced_days integer NOT NULL DEFAULT 365,
    deletion_starts_at timestamptz,
    CONSTRAINT audit_settings_single_row CHECK (singleton),
    CONSTRAINT audit_settings_retention_days CHECK (retention_days BETWEEN 30 AND 3650)
);
INSERT INTO audit_settings DEFAULT VALUES;

CREATE TABLE attachment_settings (
    singleton boolean PRIMARY KEY DEFAULT true,
    trusted_endpoints text[] NOT NULL DEFAULT '{}',
    only_trusted boolean NOT NULL DEFAULT true,
    CONSTRAINT attachment_settings_single_row CHECK (singleton)
);
INSERT INTO attachment_settings (trusted_endpoints, only_trusted)
SELECT ARRAY(SELECT jsonb_array_elements_text(last.setting->'endpoints')), coalesce((last.setting->>'only_trusted')::boolean, true)
FROM (SELECT (
    SELECT metadata->'after' FROM audit_events WHERE organization_id IS NULL AND action = 'attachments.endpoints_update'
    ORDER BY created_at DESC, id DESC LIMIT 1
) AS setting) last;
