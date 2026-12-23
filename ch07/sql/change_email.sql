-- Exercise 1: the website can't change the table itself anymore. All
-- it can do is ask for this one change.
CREATE FUNCTION portal.change_email(acct text, seen text, addr text)
RETURNS boolean
LANGUAGE plpgsql SECURITY DEFINER
-- The old triggers need public. Nobody else may create things in it.
SET search_path = pg_catalog, public, pg_temp AS $$
BEGIN
    UPDATE public.account
    SET email = addr, changed_by = 'PORTAL'
    WHERE acct_no = acct::bpchar AND xmin::text = seen;
    RETURN FOUND;
END $$;

REVOKE ALL ON FUNCTION portal.change_email FROM PUBLIC;
GRANT EXECUTE ON FUNCTION portal.change_email TO portal;
REVOKE UPDATE (email, changed_by) ON public.account FROM portal;
