-- In the old database: the accounts that live in the new system now.
CREATE TABLE moved (
    acct_no char(7) PRIMARY KEY
);

CREATE FUNCTION is_copier() RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT coalesce(current_setting('tallow.copier', true), '') = 'on'
$$;

-- Accounts that have moved can only be changed by the copier, and the
-- others only by everybody else.
CREATE FUNCTION check_home() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    away boolean := EXISTS (
        SELECT FROM moved WHERE acct_no = OLD.acct_no);
BEGIN
    IF away AND NOT is_copier() THEN
        RAISE EXCEPTION 'account % is in the new system', OLD.acct_no;
    ELSIF is_copier() AND NOT away THEN
        RAISE EXCEPTION 'account % is in the old system', OLD.acct_no;
    END IF;
    RETURN CASE WHEN TG_OP = 'DELETE' THEN OLD ELSE NEW END;
END $$;

CREATE TRIGGER check_home BEFORE UPDATE OR DELETE ON account
    FOR EACH ROW EXECUTE FUNCTION check_home();
