-- Exercise 2: refuse the save, instead of quietly keeping our address.
CREATE OR REPLACE FUNCTION keep_email() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'account % has a new email address', OLD.acct_no
        USING HINT = 'Open the account again and repeat the change.';
END $$;
