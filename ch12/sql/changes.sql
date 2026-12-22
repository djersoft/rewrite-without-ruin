-- In the old database: a list of the accounts that have changed. It says
-- which ones, and not what changed.
CREATE TABLE account_change (
    change_no bigserial PRIMARY KEY,
    acct_no   char(7) NOT NULL
);

CREATE FUNCTION note_change() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP <> 'INSERT' THEN
        INSERT INTO account_change (acct_no) VALUES (OLD.acct_no);
    END IF;
    IF TG_OP = 'INSERT' OR NEW.acct_no <> OLD.acct_no THEN
        INSERT INTO account_change (acct_no) VALUES (NEW.acct_no);
    END IF;
    RETURN NULL;
END $$;

CREATE TRIGGER account_moved
    AFTER INSERT OR UPDATE OR DELETE ON account
    FOR EACH ROW EXECUTE FUNCTION note_change();
