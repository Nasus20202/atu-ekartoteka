SELECT
  count(*)::int AS count
FROM
  "AppSettings"
WHERE
  id = 1
  AND "privacyPolicy" IS NOT DISTINCT FROM $1
