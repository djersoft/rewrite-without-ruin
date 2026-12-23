-- Exercise 4: what the account table looks like, in one line.
SELECT string_agg(attname || ' ' || format_type(atttypid, atttypmod),
                  ', ' ORDER BY attnum)
FROM pg_attribute
WHERE attrelid = 'public.account'::regclass
  AND attnum > 0 AND NOT attisdropped;
