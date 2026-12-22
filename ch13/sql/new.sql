-- In the new database: whether the customer lives here yet.
ALTER TABLE customer ADD COLUMN here boolean NOT NULL DEFAULT false;

-- As long as we may have to go back, everything has to fit.
ALTER TABLE customer ADD CONSTRAINT fits_the_old_system
    CHECK (length(name) <= 30 AND length(email) <= 40);

CREATE FUNCTION is_copier() RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT coalesce(current_setting('tallow.copier', true), '') = 'on'
$$;

CREATE FUNCTION check_home() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.here AND is_copier()
        AND (TG_OP = 'DELETE' OR NEW.here) THEN
        RETURN NULL; -- old news from the other side, so ignore it
    ELSIF NOT OLD.here AND NOT is_copier() THEN
        RAISE EXCEPTION 'account % is in the old system', OLD.account;
    END IF;
    RETURN CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END;
END $$;

CREATE TRIGGER check_home BEFORE UPDATE OR DELETE ON customer
    FOR EACH ROW EXECUTE FUNCTION check_home();
