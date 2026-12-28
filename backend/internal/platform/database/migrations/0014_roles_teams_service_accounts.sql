ALTER TABLE roles
    ADD COLUMN description text NOT NULL DEFAULT '',
    ADD CONSTRAINT roles_description_length CHECK (char_length(description) <= 500);
UPDATE roles SET key = 'custom-' || id WHERE organization_id IS NOT NULL AND key IN ('owner', 'admin', 'developer', 'viewer');
ALTER TABLE roles
    ADD CONSTRAINT roles_custom_key CHECK (organization_id IS NULL OR key NOT IN ('owner', 'admin', 'developer', 'viewer'));
UPDATE roles r SET name = left(r.name, 91) || ' ' || left(r.id::text, 8)
FROM (SELECT id, row_number() OVER (PARTITION BY organization_id, lower(name) ORDER BY created_at, id) AS n FROM roles WHERE organization_id IS NOT NULL) same
WHERE same.id = r.id AND same.n > 1;
CREATE UNIQUE INDEX roles_custom_name_key ON roles (organization_id, lower(name)) WHERE organization_id IS NOT NULL;
CREATE INDEX invitations_role_idx ON invitations (role_id);

CREATE TABLE teams (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT teams_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT teams_description_length CHECK (char_length(description) <= 500),
    UNIQUE (id, organization_id)
);
CREATE UNIQUE INDEX teams_name_key ON teams (organization_id, lower(name));

CREATE TABLE team_members (
    team_id uuid NOT NULL,
    organization_id uuid NOT NULL,
    user_id uuid NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (team_id, user_id),
    FOREIGN KEY (team_id, organization_id) REFERENCES teams (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, user_id) REFERENCES memberships (organization_id, user_id) ON DELETE CASCADE
);
CREATE INDEX team_members_member_idx ON team_members (organization_id, user_id);

CREATE TABLE service_accounts (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    role_id uuid NOT NULL REFERENCES roles (id),
    name text NOT NULL,
    description text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT service_accounts_name_length CHECK (char_length(name) BETWEEN 1 AND 100),
    CONSTRAINT service_accounts_description_length CHECK (char_length(description) <= 500),
    UNIQUE (id, organization_id)
);
CREATE UNIQUE INDEX service_accounts_name_key ON service_accounts (organization_id, lower(name));
CREATE INDEX service_accounts_role_idx ON service_accounts (role_id);

CREATE TABLE project_access (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id uuid NOT NULL,
    project_id uuid NOT NULL,
    role_id uuid NOT NULL REFERENCES roles (id),
    team_id uuid,
    user_id uuid,
    service_account_id uuid,
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT project_access_one_holder CHECK (num_nonnulls(team_id, user_id, service_account_id) = 1),
    CONSTRAINT project_access_once UNIQUE NULLS NOT DISTINCT (project_id, team_id, user_id, service_account_id),
    FOREIGN KEY (project_id, organization_id) REFERENCES projects (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (team_id, organization_id) REFERENCES teams (id, organization_id) ON DELETE CASCADE,
    FOREIGN KEY (organization_id, user_id) REFERENCES memberships (organization_id, user_id) ON DELETE CASCADE,
    FOREIGN KEY (service_account_id, organization_id) REFERENCES service_accounts (id, organization_id) ON DELETE CASCADE
);
CREATE INDEX project_access_team_idx ON project_access (team_id) WHERE team_id IS NOT NULL;
CREATE INDEX project_access_member_idx ON project_access (organization_id, user_id) WHERE user_id IS NOT NULL;
CREATE INDEX project_access_service_account_idx ON project_access (service_account_id) WHERE service_account_id IS NOT NULL;
CREATE INDEX project_access_role_idx ON project_access (role_id);

CREATE VIEW project_permissions AS
    SELECT h.organization_id, h.project_id, h.actor_id, r.permissions
    FROM (
        SELECT organization_id, project_id, user_id AS actor_id, role_id FROM project_access WHERE user_id IS NOT NULL
        UNION ALL
        SELECT organization_id, project_id, service_account_id, role_id FROM project_access WHERE service_account_id IS NOT NULL
        UNION ALL
        SELECT a.organization_id, a.project_id, t.user_id, a.role_id FROM project_access a JOIN team_members t ON t.team_id = a.team_id
    ) h JOIN roles r ON r.id = h.role_id AND (r.organization_id IS NULL OR r.organization_id = h.organization_id);

ALTER TABLE api_keys
    ALTER COLUMN created_by DROP NOT NULL,
    ADD COLUMN service_account_id uuid,
    ADD CONSTRAINT api_keys_one_owner CHECK (num_nonnulls(created_by, service_account_id) = 1),
    ADD CONSTRAINT api_keys_service_account_ends CHECK (service_account_id IS NULL OR expires_at IS NOT NULL),
    ADD FOREIGN KEY (service_account_id, organization_id) REFERENCES service_accounts (id, organization_id) ON DELETE CASCADE;
CREATE INDEX api_keys_service_account_idx ON api_keys (service_account_id) WHERE service_account_id IS NOT NULL;

ALTER TABLE share_links
    ADD COLUMN service_account_id uuid,
    ADD COLUMN revoked_by_service_account_id uuid,
    ADD CONSTRAINT share_links_one_owner CHECK (num_nonnulls(created_by, service_account_id) <= 1),
    ADD FOREIGN KEY (service_account_id, organization_id) REFERENCES service_accounts (id, organization_id) ON DELETE SET NULL (service_account_id),
    ADD FOREIGN KEY (revoked_by_service_account_id, organization_id) REFERENCES service_accounts (id, organization_id)
        ON DELETE SET NULL (revoked_by_service_account_id);

ALTER TABLE audit_events
    DROP CONSTRAINT audit_events_actor_type,
    ADD CONSTRAINT audit_events_actor_type CHECK (actor_type IN ('user', 'api_key', 's3_key', 'service_account', 'signed_url', 'system'));
