-- From now on, only the website changes email addresses. The old screens
-- still send one with every save, so we keep ours and make a note.
CREATE FUNCTION keep_email() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO event_log (acct_no, what)
    VALUES (OLD.acct_no, 'KEPT EMAIL, NOT ' || NEW.email);
    NEW.email := OLD.email;
    RETURN NEW;
END $$;

CREATE TRIGGER email_owner BEFORE UPDATE ON account
    FOR EACH ROW
    WHEN (NEW.email <> OLD.email AND current_user <> 'portal')
    EXECUTE FUNCTION keep_email();
