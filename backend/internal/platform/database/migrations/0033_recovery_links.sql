CREATE TABLE recovery_links (
    selector bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash bytea NOT NULL,
    issued_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    used_at timestamptz,
    CONSTRAINT recovery_links_token_hash_length CHECK (octet_length(token_hash) = 32),
    CONSTRAINT recovery_links_issued_by_another CHECK (issued_by <> user_id)
);
CREATE UNIQUE INDEX recovery_links_one_unused ON recovery_links (user_id) WHERE used_at IS NULL;
CREATE INDEX recovery_links_user_idx ON recovery_links (user_id);
