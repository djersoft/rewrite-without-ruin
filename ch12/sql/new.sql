-- The new system's own database.
CREATE TABLE customer (
    account       text   PRIMARY KEY,
    name          text   NOT NULL CHECK (name <> ''),
    email         text   CHECK (email <> ''),
    balance_cents bigint NOT NULL,
    closed_on     date
);

-- Accounts that we couldn't copy, and why.
CREATE TABLE not_copied (
    account text PRIMARY KEY,
    reason  text NOT NULL
);

-- How far the backfill has got.
CREATE TABLE backfill (
    only_row   boolean PRIMARY KEY DEFAULT true CHECK (only_row),
    last_done  text    NOT NULL DEFAULT '',
    finished   boolean NOT NULL DEFAULT false
);
INSERT INTO backfill DEFAULT VALUES;
