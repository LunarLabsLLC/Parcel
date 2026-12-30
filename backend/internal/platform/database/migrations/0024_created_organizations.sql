CREATE OR REPLACE FUNCTION organizations_created(account uuid) RETURNS integer LANGUAGE sql STABLE AS $$
    SELECT count(*)::integer FROM organizations WHERE created_by = account AND kind = 'team'
$$;
