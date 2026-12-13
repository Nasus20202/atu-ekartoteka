-- Counts one payment row; used to wait until the replica shows a seed
-- Parameters: $1 = payment id
SELECT
  count(*)::int AS count
FROM
  "Payment"
WHERE
  id = $1
