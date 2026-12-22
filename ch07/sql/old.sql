-- The customer service database, as the old system made it.
CREATE TABLE account (
    acct_no    char(7)      PRIMARY KEY,
    cust_name  char(30)     NOT NULL,
    email      char(40)     NOT NULL DEFAULT '',
    balance    numeric(9,2) NOT NULL DEFAULT 0,
    status     char(1)      NOT NULL DEFAULT 'A',
    closed_on  char(8)      NOT NULL DEFAULT '00000000',
    changed_by char(8)      NOT NULL DEFAULT ''
);

CREATE TABLE meter (
    meter_no char(8) PRIMARY KEY,
    acct_no  char(7) NOT NULL REFERENCES account ON DELETE CASCADE
);

CREATE TABLE bill (
    bill_no   serial PRIMARY KEY,
    acct_no   char(7) NOT NULL REFERENCES account ON DELETE CASCADE,
    billed_on char(8) NOT NULL,
    amount    numeric(9,2) NOT NULL
);

-- Every change to an account is written here by a trigger.
CREATE TABLE event_log (
    event_no serial PRIMARY KEY,
    acct_no  char(7) NOT NULL,
    what     text NOT NULL
);

CREATE FUNCTION log_account() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    INSERT INTO event_log (acct_no, what)
    VALUES (NEW.acct_no, 'CHANGED BY ' || NEW.changed_by);
    RETURN NEW;
END $$;

CREATE TRIGGER account_changed AFTER UPDATE ON account
    FOR EACH ROW EXECUTE FUNCTION log_account();

-- 1,000 invented customers. 40 have closed their accounts, and 25 of
-- those did so before 2020.
INSERT INTO account (acct_no, cust_name, email, balance)
SELECT lpad((40000 + n)::text, 7, '0'), 'CUSTOMER ' || n,
       CASE WHEN n % 3 = 0 THEN '' ELSE 'c' || n || '@example.com' END,
       (n * 7919 % 40009 - 6000) / 100.0
FROM generate_series(1, 1000) n;

UPDATE account SET status = 'C', closed_on = '20150630'
WHERE acct_no BETWEEN '0040101' AND '0040125';
UPDATE account SET status = 'C', closed_on = '20240315'
WHERE acct_no BETWEEN '0040126' AND '0040140';

INSERT INTO meter
SELECT 'M' || acct_no, acct_no FROM account;

INSERT INTO bill (acct_no, billed_on, amount)
SELECT acct_no, '20261' || m || '01', 25.00
FROM account, generate_series(0, 2) m;

-- The event log has been filling up for a long time.
SELECT setval('event_log_event_no_seq', 2100000000);
INSERT INTO event_log (acct_no, what) VALUES ('0040001', 'READ');
