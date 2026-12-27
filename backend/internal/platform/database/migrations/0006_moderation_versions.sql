CREATE FUNCTION advance_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := greatest(clock_timestamp(), OLD.updated_at + interval '1 microsecond');
    RETURN NEW;
END
$$;
CREATE TRIGGER moderation_cases_advance BEFORE UPDATE ON moderation_cases
    FOR EACH ROW EXECUTE FUNCTION advance_updated_at();
CREATE TRIGGER moderation_policy_advance BEFORE UPDATE ON moderation_policy
    FOR EACH ROW EXECUTE FUNCTION advance_updated_at();

ALTER TABLE moderation_policy ADD COLUMN scanners text[] NOT NULL DEFAULT '{}';
