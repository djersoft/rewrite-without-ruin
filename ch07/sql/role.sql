-- The login for the new website, with limits that protect everyone else.
CREATE ROLE portal LOGIN PASSWORD 'throwaway-test-only'
    CONNECTION LIMIT 5;
ALTER ROLE portal SET statement_timeout = '2s';
ALTER ROLE portal SET lock_timeout = '500ms';
ALTER ROLE portal SET idle_in_transaction_session_timeout = '5s';
