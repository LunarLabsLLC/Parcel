CREATE TABLE instance_invitations (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    email text NOT NULL,
    token_hash bytea NOT NULL,
    invited_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    expires_at timestamptz NOT NULL,
    CONSTRAINT instance_invitations_email_normalized CHECK (email = lower(btrim(email))),
    CONSTRAINT instance_invitations_token_hash_length CHECK (octet_length(token_hash) = 32)
);
CREATE UNIQUE INDEX instance_invitations_email_key ON instance_invitations (email);
CREATE UNIQUE INDEX instance_invitations_token_hash_key ON instance_invitations (token_hash);
