SELECT
  count(*)::int AS count
FROM
  "CronRun"
WHERE
  "key" LIKE $1;
