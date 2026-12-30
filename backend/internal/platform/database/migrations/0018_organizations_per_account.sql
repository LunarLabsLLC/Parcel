ALTER TABLE users
    ADD COLUMN organization_limit integer,
    ADD CONSTRAINT users_organization_limit CHECK (organization_limit BETWEEN 0 AND 10000);

ALTER TABLE organizations ADD COLUMN created_by uuid REFERENCES users (id) ON DELETE SET NULL;
CREATE INDEX organizations_created_by_idx ON organizations (created_by);

UPDATE organizations o SET created_by = u.id FROM audit_events e JOIN users u ON u.id = e.actor_id
WHERE e.organization_id = o.id AND e.action = 'organization.create' AND e.actor_type = 'user' AND o.kind = 'team';
UPDATE organizations SET created_by = personal_user_id WHERE kind = 'personal';

CREATE FUNCTION organizations_created(account uuid) RETURNS integer LANGUAGE sql STABLE AS $$
    SELECT count(*)::integer FROM organizations o
    JOIN memberships m ON m.organization_id = o.id AND m.user_id = o.created_by
    JOIN roles r ON r.id = m.role_id
    WHERE o.created_by = account AND o.kind = 'team' AND r.organization_id IS NULL AND r.key = 'owner'
$$;
