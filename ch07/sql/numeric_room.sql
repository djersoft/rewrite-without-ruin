-- Exercise 3: the first number that's too big for each column.
SELECT table_name || '.' || column_name AS name,
       (10::numeric ^ (numeric_precision - numeric_scale))::bigint
           AS too_big
FROM information_schema.columns
WHERE table_schema = 'public' AND data_type = 'numeric'
ORDER BY name;
