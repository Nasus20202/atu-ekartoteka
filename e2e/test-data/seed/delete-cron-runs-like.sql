DELETE FROM "CronRun"
WHERE
  "key" LIKE $1;
