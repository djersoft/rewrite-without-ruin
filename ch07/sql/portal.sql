-- What the new customer website is allowed to see and do.
CREATE SCHEMA portal;

CREATE VIEW portal.account AS
SELECT acct_no::text                 AS account,
       rtrim(cust_name)              AS name,
       nullif(rtrim(email), '')      AS email,
       (balance * 100)::bigint       AS balance_cents,
       status = 'C'                  AS closed,
       to_date(nullif(closed_on, '00000000'), 'YYYYMMDD')
                                     AS closed_on,
       xmin::text                    AS version
FROM public.account;

GRANT USAGE ON SCHEMA portal TO portal;
GRANT SELECT ON portal.account TO portal;
GRANT SELECT (acct_no, xmin) ON public.account TO portal;
GRANT UPDATE (email, changed_by) ON public.account TO portal;

-- A trigger on account writes to the event log, using our permissions.
GRANT INSERT (event_no, acct_no, what) ON public.event_log TO portal;
GRANT USAGE ON SEQUENCE public.event_log_event_no_seq TO portal;
