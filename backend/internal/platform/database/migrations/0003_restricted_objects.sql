DROP INDEX objects_quarantined_idx;
CREATE INDEX objects_restricted_idx ON objects (organization_id, updated_at DESC, id DESC)
    WHERE moderation_state IN ('flagged', 'quarantined');
